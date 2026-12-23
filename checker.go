package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"log/slog"
	"strings"
	"sync"
	"time"
)

// Статусы результатов проверки. "unavailable" — инфра недоступна, это не
// ошибка студента и не должно попадать в статистику попыток.
const (
	statusPassed      = "passed"
	statusFailed      = "failed"
	statusUnavailable = "unavailable"
)

type CheckResult struct {
	OK          bool     `json:"ok"`
	Status      string   `json:"status,omitempty"`
	Errors      []string `json:"errors,omitempty"`
	Explanation string   `json:"explanation,omitempty"`
	DurationMS  int64    `json:"durationMs"`
}

// answerInput — ответ студента в формате конкретного типа задания.
type answerInput struct {
	Code     string
	Answer   string
	Selected []int
}

const maxTextAnswerBytes = 4096

// RunResult — результат свободного запуска кода из редактора.
type RunResult struct {
	OK         bool     `json:"ok"`
	Status     string   `json:"status,omitempty"`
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

// checker объединяет быстрые AST-проверки (локально) и запуск тестов во
// внешней песочнице (Executor). Результаты повторных одинаковых ответов
// кешируются; параллельные одинаковые проверки объединяются singleflight-ом.
type checker struct {
	registry *Registry
	executor Executor
	cache    *resultCache

	mu       sync.Mutex
	inflight map[string]*inflightCall
}

type inflightCall struct {
	done   chan struct{}
	result CheckResult
}

func newCheckerWithExecutor(registry *Registry, executor Executor) *checker {
	if executor == nil {
		executor = newPlayground()
	}
	return &checker{
		registry: registry,
		executor: executor,
		cache: newResultCache(
			envInt("GOST_RESULT_CACHE_SIZE", defaultResultCacheSize),
			envDuration("GOST_RESULT_CACHE_TTL", defaultResultCacheTTL),
		),
		inflight: map[string]*inflightCall{},
	}
}

func (c *checker) executorState() string {
	if p, ok := c.executor.(*playground); ok {
		return p.breakerState()
	}
	return "custom"
}

func (c *checker) flightStart(key string) (*inflightCall, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.inflight == nil {
		c.inflight = map[string]*inflightCall{}
	}
	if call, ok := c.inflight[key]; ok {
		return call, false
	}
	call := &inflightCall{done: make(chan struct{})}
	c.inflight[key] = call
	return call, true
}

func (c *checker) flightFinish(key string, call *inflightCall, result CheckResult) {
	call.result = result
	c.mu.Lock()
	if c.inflight[key] == call {
		delete(c.inflight, key)
	}
	c.mu.Unlock()
	close(call.done)
}

// Check — проверка кодового ответа (совместимость с прежним API).
func (c *checker) Check(ctx context.Context, topic string, seed int64, code string) CheckResult {
	return c.CheckAnswer(ctx, topic, seed, answerInput{Code: code})
}

// CheckAnswer — единая точка проверки ответа любого типа задания.
func (c *checker) CheckAnswer(ctx context.Context, topic string, seed int64, in answerInput) CheckResult {
	task := c.registry.genTask(topic, seed)
	if task == nil {
		return CheckResult{
			OK:     false,
			Status: statusFailed,
			Errors: []string{"Задание не найдено. Начни тренировку заново."},
		}
	}
	return c.checkTaskInput(ctx, task, in)
}

// Run компилирует и запускает свободный код без проверок задания.
func (c *checker) Run(ctx context.Context, code string) RunResult {
	started := time.Now()
	result := func(output string, errs ...string) RunResult {
		status := statusPassed
		if len(errs) > 0 {
			status = statusFailed
		}
		return RunResult{
			OK:         len(errs) == 0,
			Status:     status,
			Output:     output,
			Errors:     finishErrors(errs),
			DurationMS: time.Since(started).Milliseconds(),
		}
	}
	resultStatus := func(status, output string, errs ...string) RunResult {
		r := result(output, errs...)
		r.Status = status
		r.OK = status == statusPassed
		return r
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

	resp, err := c.executor.Compile(ctx, src)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return resultStatus(statusUnavailable, "", "Запуск занял слишком много времени. Возможно, программа зависла — проверь циклы и каналы.")
		}
		slog.Warn("executor unavailable", "err", err)
		return resultStatus(statusUnavailable, "", "Сервис запуска временно недоступен. Попробуй ещё раз через минуту.")
	}

	out := programOutput(resp)
	if strings.TrimSpace(resp.Errors) != "" {
		if isPlaygroundTimeout(resp.Errors) {
			return resultStatus(statusUnavailable, out, "Запуск занял слишком много времени. Возможно, программа зависла — проверь циклы и каналы.")
		}
		return result(out, parseBuildErrorsOffset(resp.Errors, offset)...)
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
	return c.checkTaskInput(ctx, task, answerInput{Code: code})
}

func checkQuizTask(task *Task, selected []int) CheckResult {
	started := time.Now()
	result := func(explanation string, errs ...string) CheckResult {
		errs = finishErrors(errs)
		status := statusPassed
		if len(errs) > 0 {
			status = statusFailed
		}
		return CheckResult{
			OK:          len(errs) == 0,
			Status:      status,
			Errors:      errs,
			Explanation: explanation,
			DurationMS:  time.Since(started).Milliseconds(),
		}
	}

	if len(selected) == 0 {
		return result("", "Выбери вариант ответа.")
	}
	if !task.Multiple && len(selected) != 1 {
		return result("", "Выбери ровно один вариант ответа.")
	}
	if len(selected) > len(task.Options) {
		return result("", "Некорректный выбор варианта.")
	}
	chosen := make([]bool, len(task.Options))
	for _, idx := range selected {
		if idx < 0 || idx >= len(task.Options) {
			return result("", "Некорректный выбор варианта.")
		}
		if chosen[idx] {
			return result("", "Один и тот же вариант выбран несколько раз.")
		}
		chosen[idx] = true
	}
	if len(selected) != len(task.correct) {
		return result("", "Неверный ответ. Попробуй ещё раз.")
	}
	for _, idx := range task.correct {
		if idx < 0 || idx >= len(chosen) || !chosen[idx] {
			return result("", "Неверный ответ. Попробуй ещё раз.")
		}
	}
	return result(task.explanation)
}

func checkTextTask(task *Task, answer string) CheckResult {
	started := time.Now()
	result := func(explanation string, errs ...string) CheckResult {
		errs = finishErrors(errs)
		status := statusPassed
		if len(errs) > 0 {
			status = statusFailed
		}
		return CheckResult{
			OK:          len(errs) == 0,
			Status:      status,
			Errors:      errs,
			Explanation: explanation,
			DurationMS:  time.Since(started).Milliseconds(),
		}
	}

	answer = strings.TrimSpace(answer)
	if answer == "" {
		return result("", "Поле с ответом пустое — напиши ответ.")
	}
	if len(answer) > maxTextAnswerBytes {
		return result("", "Ответ слишком длинный.")
	}
	candidate := formatTextAnswerCandidate(answer)
	if task.formatRE != nil && !task.formatRE.MatchString(candidate) {
		return result("", task.formatMessage)
	}
	got := normalizeTextAnswer(answer)
	for _, want := range task.answers {
		if got == normalizeTextAnswer(want) {
			return result(task.explanation)
		}
	}
	return result("", "Неверный ответ. Попробуй ещё раз.")
}

func (c *checker) checkTaskInput(ctx context.Context, task *Task, in answerInput) CheckResult {
	switch task.Type {
	case taskTypeQuiz:
		return checkQuizTask(task, in.Selected)
	case taskTypeText:
		return checkTextTask(task, in.Answer)
	}
	code := in.Code
	started := time.Now()
	result := func(errs ...string) CheckResult {
		errs = finishErrors(errs)
		status := statusPassed
		if len(errs) > 0 {
			status = statusFailed
		}
		return CheckResult{
			OK:         len(errs) == 0,
			Status:     status,
			Errors:     errs,
			DurationMS: time.Since(started).Milliseconds(),
		}
	}
	resultStatus := func(status string, errs ...string) CheckResult {
		r := result(errs...)
		r.Status = status
		r.OK = status == statusPassed
		return r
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
	program := buildPlaygroundProgram(src, testSrc)

	// Singleflight: параллельные одинаковые проверки ждут лидера,
	// а не ходят в песочницу по отдельности.
	call, leader := c.flightStart(key)
	if !leader {
		select {
		case <-ctx.Done():
			return resultStatus(statusUnavailable, "Проверка прервана. Попробуй ещё раз.")
		case <-call.done:
		}
		if cached, ok := c.cache.get(key); ok {
			cached.DurationMS = time.Since(started).Milliseconds()
			return cached
		}
		out := call.result
		out.DurationMS = time.Since(started).Milliseconds()
		return out
	}

	var out CheckResult
	defer func() { c.flightFinish(key, call, out) }()

	resp, err := c.executor.Compile(ctx, program)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			out = resultStatus(statusUnavailable, "Проверка заняла слишком много времени. Возможно, решение зависло — проверь циклы и каналы.")
			return out
		}
		slog.Warn("executor unavailable", "err", err)
		out = resultStatus(statusUnavailable, "Сервис проверки временно недоступен. Попробуй ещё раз через минуту.")
		return out
	}

	if isPlaygroundTimeout(resp.Errors) {
		// Под нагрузкой песочница может не уложиться в свой лимит сборки —
		// это недоступность сервиса, а не неверное решение.
		out = resultStatus(statusUnavailable, "Сервис проверки перегружен и не успел собрать решение. Попробуй ещё раз через минуту.")
		return out
	}

	errs := playgroundErrorsOffset(resp, offset)
	out = result(errs...)
	// Кешируем детерминированные исходы: успех и ошибки компиляции.
	// Падения тестов (в т.ч. конкурентных) специально не кешируем.
	if len(errs) == 0 || strings.TrimSpace(resp.Errors) != "" {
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
