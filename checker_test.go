package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

type fakeExecutor struct {
	mu    sync.Mutex
	calls int
	resp  *playResponse
	err   error
	delay time.Duration
}

func (f *fakeExecutor) Compile(ctx context.Context, src string) (*playResponse, error) {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()
	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if f.err != nil {
		return nil, f.err
	}
	if f.resp != nil {
		return f.resp, nil
	}
	return &playResponse{Status: 0}, nil
}

func (f *fakeExecutor) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func findTask(t *testing.T, reg *Registry, topic, templateID string) *Task {
	t.Helper()
	for seed := int64(0); seed < 2000; seed++ {
		task := reg.genTask(topic, seed)
		if task != nil && task.id == templateID {
			return task
		}
	}
	t.Fatalf("шаблон %s не найден перебором seed", templateID)
	return nil
}

const addSolution = "package main\nfunc Add(a, b int) int { return a + b }\n"

func TestCheckerPassAndCache(t *testing.T) {
	reg := mustRegistry(t)
	exec := &fakeExecutor{resp: &playResponse{Status: 0}}
	checker := newCheckerWithExecutor(reg, exec)
	task := findTask(t, reg, "funcs", "funcs/func-add")

	out := checker.checkTask(context.Background(), task, addSolution)
	if !out.OK || out.Status != statusPassed {
		t.Fatalf("ожидался passed, получено %+v", out)
	}
	out2 := checker.checkTask(context.Background(), task, addSolution)
	if !out2.OK {
		t.Fatalf("кешированный результат не пройден: %+v", out2)
	}
	if exec.callCount() != 1 {
		t.Fatalf("повтор того же решения должен попадать в кеш, вызовов исполнителя %d", exec.callCount())
	}
}

func TestCheckerCompileErrorCached(t *testing.T) {
	reg := mustRegistry(t)
	exec := &fakeExecutor{resp: &playResponse{Errors: "./solution.go:2:44: undefined: missing\n"}}
	checker := newCheckerWithExecutor(reg, exec)
	task := findTask(t, reg, "funcs", "funcs/func-add")
	code := "package main\nfunc Add(a, b int) int { return a + b + missing }\n"

	out := checker.checkTask(context.Background(), task, code)
	if out.OK || out.Status != statusFailed {
		t.Fatalf("ожидался failed, получено %+v", out)
	}
	out = checker.checkTask(context.Background(), task, code)
	if out.OK {
		t.Fatalf("кешированная ошибка компиляции не должна проходить")
	}
	if exec.callCount() != 1 {
		t.Fatalf("детерминированная ошибка компиляции должна кешироваться, вызовов %d", exec.callCount())
	}
}

func TestCheckerUnavailableNotCachedAndNotCountedAsFailure(t *testing.T) {
	reg := mustRegistry(t)
	exec := &fakeExecutor{err: errors.New("connection refused")}
	checker := newCheckerWithExecutor(reg, exec)
	task := findTask(t, reg, "funcs", "funcs/func-add")

	out := checker.checkTask(context.Background(), task, addSolution)
	if out.Status != statusUnavailable || out.OK {
		t.Fatalf("сбой исполнителя должен быть unavailable, получено %+v", out)
	}
	_ = checker.checkTask(context.Background(), task, addSolution)
	if exec.callCount() != 2 {
		t.Fatalf("недоступность не должна кешироваться, вызовов %d", exec.callCount())
	}
}

func TestCheckerPlaygroundTimeoutIsUnavailable(t *testing.T) {
	reg := mustRegistry(t)
	exec := &fakeExecutor{resp: &playResponse{Errors: "timeout running go build\n"}}
	checker := newCheckerWithExecutor(reg, exec)
	task := findTask(t, reg, "funcs", "funcs/func-add")

	out := checker.checkTask(context.Background(), task, addSolution)
	if out.Status != statusUnavailable {
		t.Fatalf("таймаут сборки под нагрузкой должен быть unavailable, получено %+v", out)
	}
}

func TestCheckerSingleflight(t *testing.T) {
	reg := mustRegistry(t)
	exec := &fakeExecutor{resp: &playResponse{Status: 0}, delay: 60 * time.Millisecond}
	checker := newCheckerWithExecutor(reg, exec)
	task := findTask(t, reg, "funcs", "funcs/func-add")

	var wg sync.WaitGroup
	results := make([]CheckResult, 8)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = checker.checkTask(context.Background(), task, addSolution)
		}(i)
	}
	wg.Wait()
	for i, r := range results {
		if !r.OK {
			t.Fatalf("параллельный запрос %d не пройден: %+v", i, r)
		}
	}
	if exec.callCount() != 1 {
		t.Fatalf("singleflight должен объединить одинаковые проверки в одну, вызовов исполнителя %d", exec.callCount())
	}
}

func TestCheckerTxtarSeparatorBlocked(t *testing.T) {
	reg := mustRegistry(t)
	exec := &fakeExecutor{resp: &playResponse{Status: 0}}
	checker := newCheckerWithExecutor(reg, exec)
	task := findTask(t, reg, "funcs", "funcs/func-add")
	code := "package main\n/*\n-- prog.go --\n*/\nfunc Add(a, b int) int { return a + b }\n"

	out := checker.checkTask(context.Background(), task, code)
	if out.OK || out.Status != statusFailed {
		t.Fatalf("txtar-разделитель должен отклоняться, получено %+v", out)
	}
	if exec.callCount() != 0 {
		t.Fatal("при разделителе исполнитель вызываться не должен")
	}
}

func TestCheckerSkipCompileFunclitRejected(t *testing.T) {
	reg := mustRegistry(t)
	exec := &fakeExecutor{resp: &playResponse{Status: 0}}
	checker := newCheckerWithExecutor(reg, exec)
	task := findTask(t, reg, "vars", "vars/var-short")

	name := task.subs["name"]
	value := task.subs["value"]
	code := fmt.Sprintf("package main\nfunc main(){\n f := func(){ %s := %s; _ = %s }\n _ = f\n}\n", name, value, name)
	out := checker.checkTask(context.Background(), task, code)
	if out.OK {
		t.Fatalf("объявление во вложенной функции не должно проходить skipCompile-задание: %+v", out)
	}
	if exec.callCount() != 0 {
		t.Fatal("skipCompile-задание не должно ходить в исполнитель")
	}
}

func TestRunUnavailableStatus(t *testing.T) {
	reg := mustRegistry(t)
	exec := &fakeExecutor{err: errExecutorUnavailable}
	checker := newCheckerWithExecutor(reg, exec)

	out := checker.Run(context.Background(), "package main\nfunc main(){}\n")
	if out.Status != statusUnavailable || out.OK {
		t.Fatalf("Run при недоступном исполнителе должен быть unavailable, получено %+v", out)
	}
}
