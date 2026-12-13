package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"log"
	"strings"
	"time"
)

type CheckResult struct {
	OK         bool     `json:"ok"`
	Errors     []string `json:"errors,omitempty"`
	DurationMS int64    `json:"durationMs"`
}

// RunResult — результат свободного запуска кода из редактора.
type RunResult struct {
	OK         bool     `json:"ok"`
	Output     string   `json:"output,omitempty"`
	Errors     []string `json:"errors,omitempty"`
	DurationMS int64    `json:"durationMs"`
}

// compileOnlyTest нужен заданиям без собственных тестов: он превращает
// отправку в `go test`, поэтому Playground проверяет, что код собирается,
// даже если в решении нет функции main.
const compileOnlyTest = `package main

import "testing"

func TestTask(t *testing.T) {}
`

// checker объединяет быстрые AST-проверки (локально) и запуск тестов в
// Go Playground. Результаты повторных одинаковых ответов кешируются.
type checker struct {
	registry   *Registry
	playground *playground
	cache      *resultCache
}

func newChecker(registry *Registry) *checker {
	return &checker{
		registry:   registry,
		playground: newPlayground(),
		cache: newResultCache(
			envInt("GOST_RESULT_CACHE_SIZE", defaultResultCacheSize),
			envDuration("GOST_RESULT_CACHE_TTL", defaultResultCacheTTL),
		),
	}
}

// Check — единая точка проверки ответа.
func (c *checker) Check(ctx context.Context, topic string, seed int64, code string) CheckResult {
	task := c.registry.genTask(topic, seed)
	if task == nil {
		return CheckResult{
			OK:     false,
			Errors: []string{"Задание не найдено. Начни тренировку заново."},
		}
	}
	return c.checkTask(ctx, task, code)
}

// Run компилирует и запускает свободный код без проверок задания.
func (c *checker) Run(ctx context.Context, code string) RunResult {
	started := time.Now()
	result := func(output string, errs ...string) RunResult {
		return RunResult{
			OK:         len(errs) == 0,
			Output:     output,
			Errors:     finishErrors(errs),
			DurationMS: time.Since(started).Milliseconds(),
		}
	}

	if strings.TrimSpace(code) == "" {
		return result("", "Поле с кодом пустое — напиши программу.")
	}

	src, offset := ensurePackage(code)
	if _, err := parser.ParseFile(token.NewFileSet(), "solution.go", src, parser.AllErrors); err != nil {
		return result("", formatParseErrors(err, offset)...)
	}
	if hasTxtarSeparator(code) {
		return result("", "В коде есть строка вида `-- файл --`. Она ломает формат отправки в песочницу — убери её.")
	}

	resp, err := c.playground.Compile(ctx, src)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return result("", "Запуск занял слишком много времени. Возможно, программа зависла — проверь циклы и каналы.")
		}
		log.Printf("gost: playground: %v", err)
		return result("", "Сервис запуска временно недоступен. Попробуй ещё раз через минуту.")
	}

	out := programOutput(resp)
	if strings.TrimSpace(resp.Errors) != "" {
		return result(out, parseBuildErrors(resp.Errors)...)
	}
	if resp.Status != 0 {
		errs := parseTestEvents(resp.Events)
		if len(errs) == 0 {
			errs = []string{"Программа завершилась с ошибкой."}
		}
		return result(out, errs...)
	}
	return result(out)
}

// programOutput склеивает всё, что программа вывела в stdout и stderr.
func programOutput(resp *playResponse) string {
	if resp == nil {
		return ""
	}
	var b strings.Builder
	for _, event := range resp.Events {
		b.WriteString(event.Message)
	}
	return b.String()
}

func (c *checker) checkTask(ctx context.Context, task *Task, code string) CheckResult {
	started := time.Now()
	result := func(errs ...string) CheckResult {
		errs = finishErrors(errs)
		return CheckResult{
			OK:         len(errs) == 0,
			Errors:     errs,
			DurationMS: time.Since(started).Milliseconds(),
		}
	}

	if strings.TrimSpace(code) == "" {
		return result("Поле с кодом пустое — напиши решение.")
	}

	src, offset := ensurePackage(code)
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "solution.go", src, parser.ParseComments|parser.AllErrors)
	if err != nil {
		return result(formatParseErrors(err, offset)...)
	}

	checkCtx := &checkCtx{src: src, fset: fset, file: file}
	checkCtx.info = typeInfo(fset, file)

	// Статические проверки дешёвые и дают точные подсказки. Если они уже
	// нашли проблемы, незачем отправлять код в Playground.
	var astErrs []string
	for _, check := range task.checks {
		astErrs = append(astErrs, check(checkCtx)...)
	}
	if len(astErrs) > 0 {
		return result(astErrs...)
	}

	// Задания вроде «объяви переменную в main» невозможно скомпилировать без
	// неиспользуемых переменных, поэтому для них достаточно AST-проверок.
	if task.skipCompile {
		return result()
	}

	if hasTxtarSeparator(code) {
		return result("В коде есть строка вида `-- файл --`. Она ломает формат отправки в песочницу — убери её.")
	}

	key := checkCacheKey(task, code)
	if cached, ok := c.cache.get(key); ok {
		cached.DurationMS = time.Since(started).Milliseconds()
		return cached
	}

	testSrc := task.testSrc
	if testSrc == "" {
		testSrc = compileOnlyTest
	}

	resp, err := c.playground.Compile(ctx, buildPlaygroundProgram(src, testSrc))
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return result("Проверка заняла слишком много времени. Возможно, решение зависло — проверь циклы и каналы.")
		}
		log.Printf("gost: playground: %v", err)
		return result("Сервис проверки временно недоступен. Попробуй ещё раз через минуту.")
	}

	errs := playgroundErrors(resp)
	out := result(errs...)
	if len(errs) == 0 {
		c.cache.put(key, out)
	}
	return out
}

// buildPlaygroundProgram собирает txtar-архив для Playground. Тесты кладутся
// в prog.go: по наличию Test-функции сервис запускает `go test`, а не просто
// собирает программу.
func buildPlaygroundProgram(code, testSrc string) string {
	var b strings.Builder
	b.Grow(len(code) + len(testSrc) + 64)
	b.WriteString("-- prog.go --\n")
	b.WriteString(strings.TrimSpace(testSrc))
	b.WriteString("\n\n-- solution.go --\n")
	b.WriteString(code)
	if !strings.HasSuffix(code, "\n") {
		b.WriteString("\n")
	}
	return b.String()
}

// hasTxtarSeparator не даёт ответу добавить собственные файлы в архив.
func hasTxtarSeparator(code string) bool {
	for _, line := range strings.Split(code, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "-- ") && strings.HasSuffix(line, " --") {
			return true
		}
	}
	return false
}

func checkCacheKey(task *Task, code string) string {
	sum := sha256.Sum256([]byte(code))
	// seed важен: от него зависят подставленные значения и тесты.
	return fmt.Sprintf("%s#%d#%x", task.id, task.Seed, sum[:16])
}

func finishErrors(errs []string) []string {
	errs = dedupeErrors(errs)
	if len(errs) > 12 {
		errs = append(errs[:12], "…и ещё ошибки. Исправь первые и проверь снова.")
	}
	return errs
}
