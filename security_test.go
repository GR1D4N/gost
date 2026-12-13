package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFixedWindowLimiter(t *testing.T) {
	l := newFixedWindowLimiter(2, 60*time.Millisecond, 100)
	if !l.Allow("k") {
		t.Fatal("первый запрос должен проходить")
	}
	if !l.Allow("k") {
		t.Fatal("второй запрос должен проходить")
	}
	if l.Allow("k") {
		t.Fatal("третий запрос в окне должен отклоняться")
	}
	time.Sleep(70 * time.Millisecond)
	if !l.Allow("k") {
		t.Fatal("после окна запрос должен проходить")
	}
}

func TestFixedWindowLimiterMaxKeysFailsClosed(t *testing.T) {
	l := newFixedWindowLimiter(10, time.Minute, 1)
	if !l.Allow("a") {
		t.Fatal("первый ключ должен проходить")
	}
	if l.Allow("b") {
		t.Fatal("новый ключ при полной таблице должен отклоняться (fail-closed)")
	}
	if !l.Allow("a") {
		t.Fatal("существующий ключ не должен страдать от полной таблицы")
	}
}

func TestKeyedSemaphore(t *testing.T) {
	s := newKeyedSemaphore(1)
	if !s.acquire("a") || s.acquire("a") {
		t.Fatal("один слот на ключ")
	}
	if !s.acquire("b") {
		t.Fatal("другой ключ должен получать свой слот")
	}
	s.release("a")
	if !s.acquire("a") {
		t.Fatal("после release слот свободен")
	}
}

func TestAcquireSemWaitTimeout(t *testing.T) {
	sem := make(chan struct{}, 1)
	sem <- struct{}{}
	start := time.Now()
	if acquireSemWait(sem, context.Background(), 40*time.Millisecond) {
		t.Fatal("при занятом слоте должен быть отказ по таймауту")
	}
	if time.Since(start) < 35*time.Millisecond {
		t.Fatal("таймаут должен реально ждать")
	}
	<-sem
	if !acquireSemWait(sem, context.Background(), time.Second) {
		t.Fatal("свободный слот должен захватываться сразу")
	}
}

func TestSecurityHeadersAndOrigin(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	h := securityHeaders(requireSameOrigin(next))

	req := httptest.NewRequest(http.MethodPost, "http://example.com/api/check", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("чужой Origin должен блокироваться, получено %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "http://example.com/api/check", nil)
	req.Header.Set("Origin", "http://example.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("свой Origin должен проходить, получено %d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("нет X-Content-Type-Options")
	}
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "default-src 'self'") {
		t.Error("нет строгого CSP")
	}
}

func TestSecurityHeadersHSTSOnlyHTTPS(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	h := securityHeaders(next)
	req := httptest.NewRequest(http.MethodGet, "https://example.com/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Strict-Transport-Security") == "" {
		t.Error("HSTS ожидается на HTTPS")
	}
	req = httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	if isVercel() {
		t.Skip("на Vercel схема может определяться доверенным прокси")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Strict-Transport-Security") != "" {
		t.Error("HSTS не должен выставляться на HTTP")
	}
}
