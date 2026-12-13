package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestPlaygroundCompileRetryThenSuccess(t *testing.T) {
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"Errors":"","Events":[],"Status":0}`)
	}))
	defer srv.Close()

	t.Setenv("GOST_PLAYGROUND_URL", srv.URL)
	t.Setenv("GOST_PLAYGROUND_ATTEMPTS", "2")
	t.Setenv("GOST_PLAYGROUND_TIMEOUT", "2s")
	p := newPlayground()
	resp, err := p.Compile(context.Background(), "package main\nfunc main(){}")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if resp.Status != 0 {
		t.Fatalf("unexpected resp %+v", resp)
	}
	if calls.Load() != 2 {
		t.Fatalf("ожидался ретрай, запросов %d", calls.Load())
	}
}

func TestPlaygroundCircuitBreakerOpens(t *testing.T) {
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	t.Setenv("GOST_PLAYGROUND_URL", srv.URL)
	t.Setenv("GOST_PLAYGROUND_ATTEMPTS", "1")
	t.Setenv("GOST_PLAYGROUND_TIMEOUT", "2s")
	p := newPlayground()
	for i := 0; i < 3; i++ {
		if _, err := p.Compile(context.Background(), "x"); err == nil {
			t.Fatal("ожидалась ошибка песочницы")
		}
	}
	before := calls.Load()
	_, err := p.Compile(context.Background(), "x")
	if !errors.Is(err, errExecutorUnavailable) {
		t.Fatalf("после 3 сбоев breaker должен открыться, получено %v", err)
	}
	if calls.Load() != before {
		t.Fatal("при открытом breaker запросы в песочницу идти не должны")
	}
	if p.breakerState() != "open" {
		t.Fatalf("состояние breaker: %s", p.breakerState())
	}
}

func TestPlaygroundBreakerHalfOpenProbe(t *testing.T) {
	b := newCircuitBreaker(2, 50*time.Millisecond)
	now := time.Now()
	b.recordFailure(now)
	b.recordFailure(now)
	if b.allow(now) {
		t.Fatal("открытый breaker не должен пропускать")
	}
	later := now.Add(60 * time.Millisecond)
	if !b.allow(later) {
		t.Fatal("после cooldown должен проходить пробный запрос")
	}
	if b.allow(later) {
		t.Fatal("второй параллельный пробный запрос не должен проходить")
	}
	b.recordSuccess()
	if b.state(later) != "closed" {
		t.Fatal("успешная проба должна закрывать breaker")
	}
}

func TestParseBuildErrorsOffset(t *testing.T) {
	errs := parseBuildErrorsOffset("# command-line-arguments\n./solution.go:7:2: undefined: foo", 2)
	if len(errs) != 1 || errs[0] != "Строка 5: undefined: foo" {
		t.Fatalf("сдвиг строк не применён: %v", errs)
	}
	errs = parseBuildErrorsOffset("./prog.go:9:2: undefined: bar", 2)
	if len(errs) != 1 || errs[0] != "Строка 9: undefined: bar" {
		t.Fatalf("строки тестового файла сдвигать нельзя: %v", errs)
	}
}

func TestIsPlaygroundTimeout(t *testing.T) {
	if !isPlaygroundTimeout("timeout running go build") {
		t.Error("build timeout не распознан")
	}
	if !isPlaygroundTimeout("process took too long") {
		t.Error("run timeout не распознан")
	}
	if isPlaygroundTimeout("solution.go:1: undefined: foo") {
		t.Error("обычная ошибка компиляции не должна считаться таймаутом")
	}
}
