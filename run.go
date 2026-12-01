package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const goModFile = `module gost/task

go 1.24
`

func runGoTest(ctx context.Context, code, testSrc string, race bool) []string {
	if _, err := exec.LookPath("go"); err != nil {
		return []string{"Не найден Go. Установи Go и перезапусти тренажёр — проверка запускает компилятор локально."}
	}
	dir, err := makeCheckDir()
	if err != nil {
		return []string{"Не удалось создать временную папку для проверки: " + err.Error()}
	}
	defer os.RemoveAll(dir)

	if err := writeCheckFiles(dir, code, testSrc); err != nil {
		return []string{"Не удалось подготовить файлы для проверки: " + err.Error()}
	}

	testTimeout := envDuration("GOST_TEST_TIMEOUT", 8*time.Second).String()
	args := []string{"test", "-count=1", "-p=1", "-parallel=1", "-vet=off", "-timeout", testTimeout, "-run", "TestTask"}
	if race {
		testTimeout = envDuration("GOST_RACE_TEST_TIMEOUT", 10*time.Second).String()
		args = []string{"test", "-race", "-count=1", "-p=1", "-parallel=1", "-vet=off", "-timeout", testTimeout, "-run", "TestTask"}
	}

	out, err := runCommand(ctx, dir, "go", args...)
	if err == nil {
		return nil
	}
	if isTimeoutErr(err) {
		return []string{"Проверка заняла слишком много времени. Возможно, решение зависло (дедлок или бесконечный цикл)."}
	}
	errs := parseGoOutput(out, dir)
	if len(errs) == 0 {
		return []string{"Тесты не прошли, но вывод компилятора пуст. Попробуй ещё раз."}
	}
	return errs
}

func runGoBuild(ctx context.Context, code string) []string {
	if _, err := exec.LookPath("go"); err != nil {
		return []string{"Не найден Go. Установи Go и перезапусти тренажёр — проверка запускает компилятор локально."}
	}
	dir, err := makeCheckDir()
	if err != nil {
		return []string{"Не удалось создать временную папку для проверки: " + err.Error()}
	}
	defer os.RemoveAll(dir)

	if err := writeCheckFiles(dir, code, ""); err != nil {
		return []string{"Не удалось подготовить файлы для проверки: " + err.Error()}
	}

	out, err := runCommand(ctx, dir, "go", "build", "-o", os.DevNull, ".")
	if err == nil {
		return nil
	}
	if isTimeoutErr(err) {
		return []string{"Проверка заняла слишком много времени. Возможно, код завис при сборке."}
	}
	errs := parseGoOutput(out, dir)
	if len(errs) == 0 {
		return []string{"Компилятор вернул ошибку без вывода. Попробуй ещё раз."}
	}
	return errs
}

func makeCheckDir() (string, error) {
	root := envString("GOST_TMPDIR", os.TempDir())
	if root == "" {
		root = os.TempDir()
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(root, "gost-check-*")
	if err != nil {
		return "", err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

func writeCheckFiles(dir, code, testSrc string) error {
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goModFile), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "solution.go"), []byte(code), 0o600); err != nil {
		return err
	}
	if testSrc != "" {
		if err := os.WriteFile(filepath.Join(dir, "solution_test.go"), []byte(testSrc), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func runCommand(parent context.Context, dir, name string, args ...string) (string, error) {
	timeout := envDuration("GOST_COMMAND_TIMEOUT", commandTimeoutDefault())
	if timeout <= 0 {
		timeout = commandTimeoutDefault()
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = sandboxGoEnv(dir)
	cmd.WaitDelay = 5 * time.Second

	buf := newLimitedBuffer(envInt("GOST_MAX_OUTPUT_BYTES", defaultMaxOutputBytes))
	cmd.Stdout = buf
	cmd.Stderr = buf

	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return buf.String(), context.DeadlineExceeded
	}
	if parent.Err() != nil {
		return buf.String(), parent.Err()
	}
	if err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			return buf.String(), err
		}
	}
	return buf.String(), err
}

func commandTimeoutDefault() time.Duration {
	if isVercel() {
		// Первая проверка на холодном instance компилирует stdlib и testing.
		return 90 * time.Second
	}
	return defaultCommandTimeout
}

func sandboxGoEnv(dir string) []string {
	goMaxProcs := envInt("GOST_MAX_GO_THREADS", defaultMaxGoThreads)
	if goMaxProcs < 1 {
		goMaxProcs = 1
	}

	// TMPDIR нельзя указывать равным рабочей папке: Go считает такой каталог
	// системным temp root и игнорирует лежащий рядом go.mod.
	home := filepath.Join(dir, "home")
	tmpDir := filepath.Join(dir, "tmp")

	// Кеш общий для instance, чтобы повторные проверки не компилировали stdlib
	// заново. На Vercel instance живёт до 5 минут после последнего запроса.
	root := envString("GOST_TMPDIR", os.TempDir())
	if root == "" {
		root = os.TempDir()
	}
	gocache := envString("GOST_GOCACHE", envString("GOCACHE", filepath.Join(root, "gocache")))
	gomodcache := envString("GOST_GOMODCACHE", envString("GOMODCACHE", filepath.Join(root, "gomodcache")))
	_ = os.MkdirAll(gocache, 0o700)
	_ = os.MkdirAll(gomodcache, 0o700)
	_ = os.MkdirAll(home, 0o700)
	_ = os.MkdirAll(tmpDir, 0o700)

	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + home,
		"TMPDIR=" + tmpDir,
		"PWD=" + dir,
		"GOTMPDIR=" + tmpDir,
		"GOCACHE=" + gocache,
		"GOMODCACHE=" + gomodcache,
		"GOENV=off",
		"GOWORK=off",
		"GO111MODULE=on",
		"GOTOOLCHAIN=local",
		"GOPROXY=off",
		"GOSUMDB=off",
		"GONOSUMDB=*",
		"GONOPROXY=*",
		"GOPRIVATE=*",
		"GOFLAGS=-mod=mod",
		"GOMAXPROCS=" + fmt.Sprintf("%d", goMaxProcs),
		"GOTRACEBACK=none",
		"CGO_ENABLED=" + envString("CGO_ENABLED", "1"),
	}
	if goroot := os.Getenv("GOROOT"); goroot != "" {
		env = append(env, "GOROOT="+goroot)
	}
	if goos := os.Getenv("GOOS"); goos != "" {
		env = append(env, "GOOS="+goos)
	}
	if goarch := os.Getenv("GOARCH"); goarch != "" {
		env = append(env, "GOARCH="+goarch)
	}
	if cc := os.Getenv("CC"); cc != "" {
		env = append(env, "CC="+cc)
	}
	if cxx := os.Getenv("CXX"); cxx != "" {
		env = append(env, "CXX="+cxx)
	}
	return env
}

func isTimeoutErr(err error) bool {
	if err == nil {
		return false
	}
	if err == context.DeadlineExceeded || err == context.Canceled {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "deadline") ||
		strings.Contains(strings.ToLower(err.Error()), "timeout")
}

// limitedBuffer не даёт панике с горутинами засыпать нас мегабайтами текста.
type limitedBuffer struct {
	bytes.Buffer
	max int
}

func newLimitedBuffer(max int) *limitedBuffer {
	if max < 1024 {
		max = 1024
	}
	return &limitedBuffer{max: max}
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.Len() >= b.max {
		return len(p), nil
	}
	room := b.max - b.Len()
	if len(p) > room {
		_, _ = b.Buffer.Write(p[:room])
		return len(p), nil
	}
	return b.Buffer.Write(p)
}

func parseGoOutput(out, dir string) []string {
	out = strings.ReplaceAll(out, dir+string(os.PathSeparator), "")
	out = strings.ReplaceAll(out, dir, "")

	lines := strings.Split(out, "\n")
	errs := make([]string, 0, 8)
	for _, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") ||
			trimmed == "FAIL" ||
			strings.HasPrefix(trimmed, "FAIL\t") ||
			strings.HasPrefix(trimmed, "exit status") ||
			strings.HasPrefix(trimmed, "--- FAIL") ||
			trimmed == "PASS" {
			continue
		}

		if strings.Contains(trimmed, "WARNING: DATA RACE") {
			errs = append(errs, "Обнаружена гонка данных (data race). Защищай общие данные мьютексом или каналом.")
			continue
		}

		if idx := strings.Index(trimmed, "solution_test.go:"); idx >= 0 {
			rest := trimmed[idx+len("solution_test.go:"):]
			if j := strings.Index(rest, ": "); j >= 0 {
				rest = rest[j+2:]
			}
			errs = append(errs, cleanMessage(rest))
			continue
		}

		if idx := strings.Index(trimmed, "solution.go:"); idx >= 0 {
			rest := trimmed[idx+len("solution.go:"):]
			nums, msg, ok := strings.Cut(rest, ": ")
			if ok {
				lineNo := strings.SplitN(nums, ":", 2)[0]
				errs = append(errs, fmt.Sprintf("Строка %s: %s", lineNo, cleanMessage(msg)))
			} else {
				errs = append(errs, cleanMessage(rest))
			}
			continue
		}

		if strings.HasPrefix(trimmed, "./") {
			if idx := strings.Index(trimmed, ": "); idx >= 0 {
				errs = append(errs, cleanMessage(trimmed[idx+2:]))
				continue
			}
		}

		if strings.HasPrefix(trimmed, "panic:") || strings.HasPrefix(trimmed, "fatal error:") {
			errs = append(errs, cleanMessage(trimmed))
			continue
		}

		// panic stack traces: оставляем только первые содержательные строки
		if strings.HasPrefix(trimmed, "goroutine ") || strings.HasPrefix(trimmed, "runtime.") ||
			strings.HasPrefix(trimmed, "main.") || strings.HasPrefix(trimmed, "testing.") {
			continue
		}
	}

	if len(errs) > 12 {
		errs = append(errs[:12], "…и ещё ошибки.")
	}
	return errs
}

func cleanMessage(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}
