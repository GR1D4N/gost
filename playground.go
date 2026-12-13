package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultPlaygroundURL      = "https://play.golang.org"
	defaultPlaygroundTimeout  = 25 * time.Second
	defaultPlaygroundAttempts = 2
	maxPlaygroundResponse     = 4 << 20
)

// playResponse — формат ответа /compile у Go Playground.
type playResponse struct {
	Errors      string      `json:"Errors"`
	Events      []playEvent `json:"Events"`
	Status      int         `json:"Status"`
	IsTest      bool        `json:"IsTest"`
	TestsFailed int         `json:"TestsFailed"`
}

type playEvent struct {
	Message string `json:"Message"`
	Kind    string `json:"Kind"`
	Delay   int64  `json:"Delay"`
}

// playground — клиент песочницы. Адрес можно заменить своим инстансом
// play.golang.org через GOST_PLAYGROUND_URL.
type playground struct {
	endpoint string
	client   *http.Client
	timeout  time.Duration
	attempts int
}

func newPlayground() *playground {
	base := envString("GOST_PLAYGROUND_URL", defaultPlaygroundURL)
	endpoint := strings.TrimRight(strings.TrimSpace(base), "/")
	if !strings.HasSuffix(endpoint, "/compile") {
		endpoint += "/compile"
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = 16
	transport.IdleConnTimeout = 90 * time.Second

	timeout := envDuration("GOST_PLAYGROUND_TIMEOUT", defaultPlaygroundTimeout)
	if timeout <= 0 {
		timeout = defaultPlaygroundTimeout
	}
	attempts := envInt("GOST_PLAYGROUND_ATTEMPTS", defaultPlaygroundAttempts)
	if attempts < 1 {
		attempts = 1
	}
	if attempts > 3 {
		attempts = 3
	}

	return &playground{
		endpoint: endpoint,
		client:   &http.Client{Transport: transport},
		timeout:  timeout,
		attempts: attempts,
	}
}

// Compile компилирует и запускает программу в песочнице.
func (p *playground) Compile(ctx context.Context, src string) (*playResponse, error) {
	var lastErr error
	for attempt := 1; attempt <= p.attempts; attempt++ {
		if attempt > 1 {
			if err := sleepContext(ctx, time.Duration(attempt-1)*300*time.Millisecond); err != nil {
				return nil, err
			}
		}
		resp, retry, err := p.compileOnce(ctx, src)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !retry || attempt == p.attempts {
			return nil, err
		}
	}
	return nil, lastErr
}

func (p *playground) compileOnce(ctx context.Context, src string) (*playResponse, bool, error) {
	reqCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	form := url.Values{}
	form.Set("version", "2")
	form.Set("body", src)
	form.Set("withVet", "false")

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, p.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "gost/1.0 (+https://github.com/golang/playground)")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		retry := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		return nil, retry, fmt.Errorf("playground ответил %s", resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPlaygroundResponse))
	if err != nil {
		return nil, true, err
	}
	var out playResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, false, fmt.Errorf("не удалось разобрать ответ playground: %w", err)
	}
	return &out, false, nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// playgroundErrors превращает ответ песочницы в понятные пользователю строки.
func playgroundErrors(resp *playResponse) []string {
	if resp == nil {
		return []string{"Сервис проверки вернул пустой ответ. Попробуй ещё раз."}
	}
	if strings.TrimSpace(resp.Errors) != "" {
		return parseBuildErrors(resp.Errors)
	}
	if resp.Status == 0 && resp.TestsFailed == 0 {
		return nil
	}
	errs := parseTestEvents(resp.Events)
	if len(errs) == 0 {
		errs = []string{"Тесты не прошли. Проверь решение и попробуй ещё раз."}
	}
	return finishErrors(errs)
}

func parseBuildErrors(raw string) []string {
	raw = strings.TrimSpace(raw)
	lower := strings.ToLower(raw)
	switch {
	case strings.Contains(lower, "timeout running go build"):
		return []string{"Компиляция заняла слишком много времени. Упрости решение и попробуй снова."}
	case strings.Contains(lower, "timeout running program"), strings.Contains(lower, "process took too long"):
		return []string{"Программа работала слишком долго. Проверь, нет ли бесконечного цикла или дедлока."}
	}

	errs := make([]string, 0, 8)
	for _, rawLine := range strings.Split(raw, "\n") {
		line := strings.TrimSpace(strings.TrimRight(rawLine, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if rest, ok := afterPrefix(line, "solution.go:"); ok {
			if parts := strings.SplitN(rest, ": ", 2); len(parts) == 2 {
				lineNo := strings.SplitN(parts[0], ":", 2)[0]
				errs = append(errs, fmt.Sprintf("Строка %s: %s", lineNo, cleanMessage(parts[1])))
				continue
			}
		}
		if rest, ok := afterPrefix(line, "prog.go:"); ok {
			if parts := strings.SplitN(rest, ": ", 2); len(parts) == 2 {
				lineNo := strings.SplitN(parts[0], ":", 2)[0]
				errs = append(errs, fmt.Sprintf("Строка %s: %s", lineNo, cleanMessage(parts[1])))
				continue
			}
		}
		errs = append(errs, cleanMessage(line))
	}
	if len(errs) == 0 {
		return []string{"Не удалось собрать решение. Проверь синтаксис и попробуй ещё раз."}
	}
	return finishErrors(errs)
}

func parseTestEvents(events []playEvent) []string {
	errs := make([]string, 0, 8)
	for _, event := range events {
		for _, rawLine := range strings.Split(event.Message, "\n") {
			line := strings.TrimRight(rawLine, "\r")
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || skipTestLine(line, trimmed) {
				continue
			}

			if rest, ok := afterPrefix(trimmed, "prog_test.go:"); ok {
				if j := strings.Index(rest, ": "); j >= 0 {
					rest = rest[j+2:]
				}
				errs = append(errs, cleanMessage(rest))
				continue
			}
			if rest, ok := afterPrefix(trimmed, "solution.go:"); ok {
				if parts := strings.SplitN(rest, ": ", 2); len(parts) == 2 {
					lineNo := strings.SplitN(parts[0], ":", 2)[0]
					errs = append(errs, fmt.Sprintf("Строка %s: %s", lineNo, cleanMessage(parts[1])))
				}
				continue
			}
			if strings.HasPrefix(trimmed, "panic:") || strings.HasPrefix(trimmed, "fatal error:") {
				errs = append(errs, cleanMessage(trimmed))
				continue
			}
		}
	}
	return errs
}

func skipTestLine(line, trimmed string) bool {
	if strings.HasPrefix(line, "\t") {
		// Стек-трейсы panic не нужны пользователю.
		return true
	}
	prefixes := []string{
		"=== ", "--- PASS", "--- FAIL", "PASS", "FAIL", "ok ", "exit status",
		"testing.", "runtime.", "goroutine ", "main.", "created by ",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(trimmed, p) {
			return true
		}
	}
	return false
}

func afterPrefix(s, prefix string) (string, bool) {
	idx := strings.Index(s, prefix)
	if idx < 0 {
		return "", false
	}
	return s[idx+len(prefix):], true
}

func cleanMessage(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}
