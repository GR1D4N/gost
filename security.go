package main

import (
	"context"
	crand "crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultMaxCodeBytes       = 256 << 10
	defaultMaxBodyBytes       = 320 << 10
	defaultMaxHeaderBytes     = 16 << 10
	defaultCheckDuration      = 40 * time.Second
	defaultMaxConcurrentCheck = 8
)

func envInt(name string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func envDuration(name string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return fallback
	}
	return d
}

func envBool(name string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func envString(name, fallback string) string {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return fallback
	}
	return v
}

// isVercel сообщает, что сервер запущен на Vercel (включая Container Runtime).
func isVercel() bool {
	return strings.TrimSpace(os.Getenv("VERCEL")) != ""
}

// trustProxyDefault: на Vercel перед приложением стоит доверенный reverse proxy,
// который выставляет X-Forwarded-For / X-Forwarded-Proto.
func trustProxyDefault() bool {
	return envBool("GOST_TRUST_PROXY", isVercel())
}

// rateLimiter — общий интерфейс лимитеров (in-memory или Redis).
type rateLimiter interface {
	Allow(key string) bool
}

// fixedWindowLimiter — простой in-memory rate limiter без внешних зависимостей.
// Для multi-instance deployment задайте GOST_REDIS_ADDR (redisRateLimiter)
// и/или режьте на reverse proxy.
type fixedWindowLimiter struct {
	mu sync.Mutex

	window  time.Duration
	max     int
	buckets map[string]*windowBucket
	maxKeys int
	lastGC  time.Time
	gcEvery time.Duration
}

type windowBucket struct {
	reset time.Time
	count int
}

func newFixedWindowLimiter(max int, window time.Duration, maxKeys int) *fixedWindowLimiter {
	return &fixedWindowLimiter{
		window:  window,
		max:     max,
		buckets: map[string]*windowBucket{},
		maxKeys: maxKeys,
		lastGC:  time.Now(),
		gcEvery: window,
	}
}

func (l *fixedWindowLimiter) Allow(key string) bool {
	if l.max <= 0 {
		return true
	}
	if key == "" {
		key = "unknown"
	}

	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastGC) >= l.gcEvery {
		for k, b := range l.buckets {
			if now.After(b.reset) {
				delete(l.buckets, k)
			}
		}
		l.lastGC = now
	}
	if l.maxKeys > 0 && len(l.buckets) >= l.maxKeys {
		// Conservative: reject new keys when limiter table is full.
		if _, ok := l.buckets[key]; !ok {
			return false
		}
	}

	b := l.buckets[key]
	if b == nil || now.After(b.reset) {
		l.buckets[key] = &windowBucket{reset: now.Add(l.window), count: 1}
		return true
	}
	if b.count >= l.max {
		return false
	}
	b.count++
	return true
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=(), serial=(), bluetooth=(), display-capture=(), fullscreen=(self)")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Content-Security-Policy", strings.Join([]string{
			"default-src 'self'",
			"script-src 'self'",
			"style-src 'self' 'unsafe-inline'",
			"img-src 'self' data:",
			"font-src 'self'",
			"connect-src 'self'",
			"base-uri 'none'",
			"form-action 'none'",
			"frame-ancestors 'none'",
			"object-src 'none'",
			"worker-src 'none'",
		}, "; "))
		if r.TLS != nil || (trustProxyDefault() && requestScheme(r) == "https") {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recovered", "err", fmt.Sprint(rec), "method", r.Method, "path", r.URL.Path, "stack", string(debug.Stack()))
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "внутренняя ошибка сервера"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (r *statusRecorder) WriteHeader(status int) {
	if !r.wrote {
		r.status = status
		r.wrote = true
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(p []byte) (int, error) {
	if !r.wrote {
		r.status = http.StatusOK
		r.wrote = true
	}
	return r.ResponseWriter.Write(p)
}

// requestLog присваивает X-Request-Id и пишет одну structured-строку на запрос.
func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(r.Header.Get("X-Request-Id"))
		if id == "" {
			var b [8]byte
			if _, err := crand.Read(b[:]); err == nil {
				id = hex.EncodeToString(b[:])
			}
		}
		if id != "" {
			w.Header().Set("X-Request-Id", id)
		}
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		next.ServeHTTP(rec, r)
		slog.Info("http request",
			"requestId", id,
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"durationMs", time.Since(start).Milliseconds(),
		)
	})
}

func requireSameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}

		// Block cross-site form/fetch POSTs. Same-origin browser requests pass.
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "same-site" && site != "none" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-origin request blocked"})
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			if !originMatchesRequest(origin, r) {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-origin request blocked"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func requestScheme(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	if trustProxyDefault() {
		if xf := r.Header.Get("X-Forwarded-Proto"); xf != "" {
			return strings.ToLower(strings.TrimSpace(strings.Split(xf, ",")[0]))
		}
	}
	return "http"
}

func originMatchesRequest(origin string, r *http.Request) bool {
	origin = strings.TrimRight(strings.ToLower(origin), "/")
	host := r.Host
	if trustProxyDefault() {
		// Some proxies preserve the public host only in X-Forwarded-Host.
		if xfh := r.Header.Get("X-Forwarded-Host"); xfh != "" {
			host = strings.TrimSpace(strings.Split(xfh, ",")[0])
		}
	}
	expected := requestScheme(r) + "://" + strings.ToLower(host)
	return origin == expected
}

func maxRequestSize(next http.Handler, maxBytes int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		next.ServeHTTP(w, r)
	})
}

// acquireSemWait ждёт свободный слот до timeout вместо мгновенного отказа:
// короткая очередь сглаживает синхронные всплески (класс нажал «Проверить»).
func acquireSemWait(sem chan struct{}, ctx context.Context, timeout time.Duration) bool {
	if timeout <= 0 {
		select {
		case sem <- struct{}{}:
			return true
		default:
			return false
		}
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case sem <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	case <-timer.C:
		return false
	}
}

func releaseSem(sem chan struct{}) {
	select {
	case <-sem:
	default:
	}
}

// keyedSemaphore ограничивает число параллельных операций для одного ключа
// (например, одну проверку на anonymous-сессию) без блокировки запроса.
type keyedSemaphore struct {
	mu     sync.Mutex
	size   int
	active map[string]int
}

func newKeyedSemaphore(size int) *keyedSemaphore {
	if size < 1 {
		size = 1
	}
	return &keyedSemaphore{
		size:   size,
		active: map[string]int{},
	}
}

func (k *keyedSemaphore) acquire(key string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.active[key] >= k.size {
		return false
	}
	k.active[key]++
	return true
}

func (k *keyedSemaphore) release(key string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.active[key] <= 1 {
		delete(k.active, key)
		return
	}
	k.active[key]--
}
