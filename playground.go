package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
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

// Executor выполняет и тестирует код во внешней песочнице. В проде это
// приватный инстанс Go Playground (GOST_PLAYGROUND_URL); публичный
// play.golang.org — только для локальной разработки.
type Executor interface {
	Compile(ctx context.Context, src string) (*playResponse, error)
}

// errExecutorUnavailable означает, что песочница недоступна или circuit
// breaker открыт: это не ошибка студента, а временная недоступность сервиса.
var errExecutorUnavailable = errors.New("executor unavailable")

// circuitBreaker после серии подряд идущих инфраструктурных сбоев быстро
// отклоняет запросы, не держа слоты семафора и не долбя дохлую песочницу.
type circuitBreaker struct {
	mu        sync.Mutex
	threshold int
	cooldown  time.Duration
	failures  int
	openUntil time.Time
	probing   bool
}

func newCircuitBreaker(threshold int, cooldown time.Duration) *circuitBreaker {
	if threshold < 1 {
		threshold = 1
	}
	return &circuitBreaker{threshold: threshold, cooldown: cooldown}
}

func (b *circuitBreaker) allow(now time.Time) bool {
	if b == nil {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.failures < b.threshold {
		return true
	}
	if now.Before(b.openUntil) {
		return false
	}
	if b.probing {
		return false // один пробный запрос за раз
	}
	b.probing = true
	return true
}

func (b *circuitBreaker) recordSuccess() {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures = 0
	b.openUntil = time.Time{}
	b.probing = false
}

func (b *circuitBreaker) recordFailure(now time.Time) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures++
	b.probing = false
	if b.failures >= b.threshold {
		b.openUntil = now.Add(b.cooldown)
	}
}

func (b *circuitBreaker) state(now time.Time) string {
	if b == nil {
		return "disabled"
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.failures < b.threshold {
		return "closed"
	}
	if now.Before(b.openUntil) {
		return "open"
	}
	return "half-open"
}

// playground — клиент песочницы. Адрес можно заменить своим инстансом
// play.golang.org через GOST_PLAYGROUND_URL.
type playground struct {
	endpoint string
	client   *http.Client
	timeout  time.Duration
	attempts int
	breaker  *circuitBreaker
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
		breaker:  newCircuitBreaker(3, 15*time.Second),
	}
}

// Compile компилирует и запускает программу в песочнице.
func (p *playground) Compile(ctx context.Context, src string) (*playResponse, error) {
	if !p.breaker.allow(time.Now()) {
		return nil, errExecutorUnavailable
	}
	var lastErr error
	for attempt := 1; attempt <= p.attempts; attempt++ {
		if attempt > 1 {
			if err := sleepContext(ctx, time.Duration(attempt-1)*300*time.Millisecond); err != nil {
				return nil, err
			}
		}
		resp, retry, err := p.compileOnce(ctx, src)
		if err == nil {
			p.breaker.recordSuccess()
			return resp, nil
		}
		lastErr = err
		if !retry || attempt == p.attempts {
			if ctx.Err() == nil {
				p.breaker.recordFailure(time.Now())
			}
			return nil, err
		}
	}
	return nil, lastErr
}

func (p *playground) breakerState() string {
	if p == nil {
		return "disabled"
	}
	return p.breaker.state(time.Now())
}

// isPlaygroundTimeout — таймауты внутри песочницы. Сборка, упёршаяся во
// внутренний лимит под нагрузкой, не является ошибкой студента.
func isPlaygroundTimeout(raw string) bool {
	lower := strings.ToLower(raw)
	return strings.Contains(lower, "timeout running go build") ||
		strings.Contains(lower, "timeout running program") ||
		strings.Contains(lower, "process took too long")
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
	req.Header.Set("User-Agent", "gost/"+appVersion+" (+https://github.com/golang/playground)")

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

// playgroundErrorsOffset превращает ответ песочницы в понятные пользователю строки.
func playgroundErrorsOffset(resp *playResponse, offset int) []string {
	if resp == nil {
		return []string{"Сервис проверки вернул пустой ответ. Попробуй ещё раз."}
	}
	if strings.TrimSpace(resp.Errors) != "" {
		return parseBuildErrorsOffset(resp.Errors, offset)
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
	return parseBuildErrorsOffset(raw, 0)
}

// parseBuildErrorsOffset учитывает сдвиг строк: checker добавляет
// `package main\n\n` перед кодом без пакета, и номера строк в solution.go
// надо вернуть в систему координат редактора. Файл prog.go (тесты) не сдвигается.
func parseBuildErrorsOffset(raw string, offset int) []string {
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
				errs = append(errs, fmt.Sprintf("Строка %s: %s", adjustLineNo(lineNo, offset), cleanMessage(parts[1])))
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

func adjustLineNo(lineNo string, offset int) string {
	if offset <= 0 {
		return lineNo
	}
	n, err := strconv.Atoi(strings.TrimSpace(lineNo))
	if err != nil {
		return lineNo
	}
	n -= offset
	if n < 1 {
		n = 1
	}
	return strconv.Itoa(n)
}

func cleanMessage(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}
