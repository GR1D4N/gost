package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

//go:embed static/*
var staticFiles embed.FS

type checkRequest struct {
	Topic     string `json:"topic"`
	Seed      int64  `json:"seed"`
	Code      string `json:"code"`
	SessionID string `json:"sessionId,omitempty"`
}

type runRequest struct {
	Code string `json:"code"`
}

type sessionCreateRequest struct {
	ClientKey string `json:"clientKey,omitempty"`
	SessionID string `json:"sessionId,omitempty"`
}

type sessionCloseRequest struct {
	ClientKey string `json:"clientKey,omitempty"`
	SessionID string `json:"sessionId,omitempty"`
}

type Server struct {
	registry   *Registry
	checker    *checker
	sessions   *sessionStore
	checkSem   chan struct{}
	sessChecks *keyedSemaphore

	createLimiter       *fixedWindowLimiter
	checkSessionLimiter *fixedWindowLimiter
	checkIPLimiter      *fixedWindowLimiter
	pingLimiter         *fixedWindowLimiter

	trustProxy   bool
	maxCodeBytes int64
	maxBodyBytes int64
	maxCheckTime time.Duration
}

func newServer(registry *Registry) *Server {
	maxConcurrent := envInt("GOST_MAX_CONCURRENT_CHECKS", defaultMaxConcurrentCheck)
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	maxCode := envInt("GOST_MAX_CODE_BYTES", defaultMaxCodeBytes)
	maxBody := envInt("GOST_MAX_BODY_BYTES", defaultMaxBodyBytes)
	if maxBody < maxCode+4096 {
		maxBody = maxCode + 4096
	}
	maxCheckTime := envDuration("GOST_MAX_CHECK_DURATION", defaultCheckDuration)

	return &Server{
		registry:   registry,
		checker:    newChecker(registry),
		sessions:   newSessionStore(),
		checkSem:   make(chan struct{}, maxConcurrent),
		sessChecks: newKeyedSemaphore(1),

		createLimiter: newFixedWindowLimiter(
			envInt("GOST_SESSION_CREATES_PER_MINUTE_PER_IP", 10),
			time.Minute,
			envInt("GOST_RATE_LIMIT_MAX_KEYS", 10000),
		),
		checkSessionLimiter: newFixedWindowLimiter(
			envInt("GOST_CHECKS_PER_MINUTE_PER_SESSION", 60),
			time.Minute,
			envInt("GOST_RATE_LIMIT_MAX_KEYS", 10000),
		),
		checkIPLimiter: newFixedWindowLimiter(
			envInt("GOST_CHECKS_PER_MINUTE_PER_IP", 120),
			time.Minute,
			envInt("GOST_RATE_LIMIT_MAX_KEYS", 10000),
		),
		pingLimiter: newFixedWindowLimiter(
			envInt("GOST_PINGS_PER_MINUTE_PER_SESSION", 120),
			time.Minute,
			envInt("GOST_RATE_LIMIT_MAX_KEYS", 10000),
		),

		trustProxy:   trustProxyDefault(),
		maxCodeBytes: int64(maxCode),
		maxBodyBytes: int64(maxBody),
		maxCheckTime: maxCheckTime,
	}
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}

	mux.HandleFunc("/api/topics", s.handleTopics)
	mux.HandleFunc("/api/session", s.handleSession)
	mux.HandleFunc("/api/session/ping", s.handleSessionPing)
	mux.HandleFunc("/api/session/close", s.handleSessionClose)
	mux.HandleFunc("/api/check", s.handleCheck)
	mux.HandleFunc("/api/run", s.handleRun)
	mux.Handle("/", noCache(http.FileServer(http.FS(static))))

	return securityHeaders(
		recoverPanic(
			requireSameOrigin(
				maxRequestSize(mux, s.maxBodyBytes),
			),
		),
	)
}

func (s *Server) handleTopics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"topics": s.registry.Topics()})
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.handleCreateSession(w, r)
	case http.MethodGet:
		s.handleBuildSession(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	if !requireJSONContentType(r) {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Content-Type must be application/json"})
		return
	}

	ip := clientIP(r, s.trustProxy)
	if !s.createLimiter.allow("create:" + ip) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "слишком много созданий сессий"})
		return
	}

	var req sessionCreateRequest
	if err := readJSONBody(w, r, &req, s.maxBodyBytes); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "не удалось прочитать запрос"})
		return
	}

	clientKey := strings.TrimSpace(req.ClientKey)
	if clientKey != "" && !safeToken(clientKey) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid client key"})
		return
	}
	existingID := strings.TrimSpace(req.SessionID)
	if existingID != "" && !safeToken(existingID) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid session id"})
		return
	}

	sess, err := s.sessions.create(ip, clientKey, existingID)
	if err != nil {
		writeSessionError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"sessionId": sess.Token,
		"clientKey": sess.ClientKey,
		"session":   sess.public(),
	})
}

func (s *Server) handleBuildSession(w http.ResponseWriter, r *http.Request) {
	sess, err := s.sessions.requireSession(r)
	if err != nil {
		writeSessionError(w, err)
		return
	}

	topic := r.URL.Query().Get("topic")
	if topic == "" {
		topic = mixedTopicID
	}
	size, err := strconv.Atoi(r.URL.Query().Get("size"))
	if err != nil || size < 1 {
		size = 10
	}
	if size > 30 {
		size = 30
	}

	tasks, err := s.registry.BuildSession(topic, size)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"sessionId": s.sessions.refresh(sess),
		"tasks":     tasks,
	})
}

func (s *Server) handleSessionPing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	sess, err := s.sessions.requireSession(r)
	if err != nil {
		writeSessionError(w, err)
		return
	}
	if !s.pingLimiter.allow("ping:" + sess.ID) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many pings"})
		return
	}
	token := s.sessions.refresh(sess)
	writeJSON(w, http.StatusOK, map[string]any{
		"sessionId": token,
		"session":   sess.public(),
		"ok":        true,
	})
}

func (s *Server) handleSessionClose(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req sessionCloseRequest
	if r.Body != nil {
		_ = readJSONBody(w, r, &req, s.maxBodyBytes)
	}

	id := strings.TrimSpace(req.SessionID)
	if id == "" {
		id = sessionIDFromRequest(r)
	}
	clientKey := strings.TrimSpace(req.ClientKey)
	if clientKey == "" {
		clientKey = clientKeyFromRequest(r)
	}

	if id != "" && safeToken(id) && clientKey != "" && safeToken(clientKey) {
		s.sessions.close(id, clientKey)
	}

	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !requireJSONContentType(r) {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Content-Type must be application/json"})
		return
	}

	sess, err := s.sessions.requireSession(r)
	if err != nil {
		writeSessionError(w, err)
		return
	}

	ip := clientIP(r, s.trustProxy)
	if !s.checkSessionLimiter.allow("check-session:" + sess.ID) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "слишком много проверок"})
		return
	}
	if !s.checkIPLimiter.allow("check-ip:" + ip) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "слишком много проверок"})
		return
	}

	var req checkRequest
	if err := readJSONBody(w, r, &req, s.maxBodyBytes); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "не удалось прочитать запрос"})
		return
	}
	if !s.registry.ValidTopic(req.Topic) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "неизвестная тема"})
		return
	}
	if int64(len(req.Code)) > s.maxCodeBytes {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "слишком большой код"})
		return
	}

	// One compiler job per anonymous session + global concurrency limit.
	if !s.sessChecks.acquire(sess.ID) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "проверка уже выполняется"})
		return
	}
	defer s.sessChecks.release(sess.ID)

	if !acquireSem(s.checkSem, r) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "сервер занят, попробуй ещё раз"})
		return
	}
	defer releaseSem(s.checkSem)

	ctx, cancel := context.WithTimeout(r.Context(), s.maxCheckTime)
	defer cancel()

	result := s.checker.Check(ctx, req.Topic, req.Seed, req.Code)
	writeJSON(w, http.StatusOK, result)
}

// handleRun выполняет свободный код из редактора без задания и тестов.
func (s *Server) handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !requireJSONContentType(r) {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Content-Type must be application/json"})
		return
	}

	sess, err := s.sessions.requireSession(r)
	if err != nil {
		writeSessionError(w, err)
		return
	}

	ip := clientIP(r, s.trustProxy)
	if !s.checkSessionLimiter.allow("check-session:" + sess.ID) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "слишком много запусков"})
		return
	}
	if !s.checkIPLimiter.allow("check-ip:" + ip) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "слишком много запусков"})
		return
	}

	var req runRequest
	if err := readJSONBody(w, r, &req, s.maxBodyBytes); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "не удалось прочитать запрос"})
		return
	}
	if int64(len(req.Code)) > s.maxCodeBytes {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "слишком большой код"})
		return
	}

	if !s.sessChecks.acquire(sess.ID) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "запуск уже выполняется"})
		return
	}
	defer s.sessChecks.release(sess.ID)

	if !acquireSem(s.checkSem, r) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "сервер занят, попробуй ещё раз"})
		return
	}
	defer releaseSem(s.checkSem)

	ctx, cancel := context.WithTimeout(r.Context(), s.maxCheckTime)
	defer cancel()

	writeJSON(w, http.StatusOK, s.checker.Run(ctx, req.Code))
}

func requireJSONContentType(r *http.Request) bool {
	ct := r.Header.Get("Content-Type")
	mediaType := strings.TrimSpace(strings.ToLower(strings.Split(ct, ";")[0]))
	return mediaType == "application/json" || strings.HasSuffix(mediaType, "+json")
}

func safeToken(s string) bool {
	// Подписанный токен сессии длиннее простого ID, поэтому лимит выше.
	if s == "" || len(s) > 2048 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return true
}

func main() {
	addr := flag.String("addr", "", "адрес сервера; по умолчанию PORT, затем GOST_ADDR")
	open := flag.Bool("open", envBool("GOST_OPEN", !isVercel()), "открыть браузер после запуска")
	tasksDir := flag.String("tasks", strings.TrimSpace(os.Getenv("GOST_TASKS_DIR")), "каталог с JSON-заданиями (по умолчанию встроенные)")
	flag.Parse()

	registry, err := loadRegistry(*tasksDir)
	if err != nil {
		log.Fatalf("не удалось загрузить задания: %v", err)
	}

	// Vercel Functions (Container Runtime) передают порт через PORT и ждут
	// HTTP-сервер на этом порту. Docker/local по-прежнему используют GOST_ADDR.
	listenAddr := strings.TrimSpace(*addr)
	if listenAddr == "" {
		if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
			if strings.Contains(port, ":") {
				listenAddr = port
			} else {
				listenAddr = net.JoinHostPort("0.0.0.0", port)
			}
		} else if isVercel() {
			// Vercel routes to 80 unless PORT is set in Project Settings.
			listenAddr = "0.0.0.0:80"
		} else {
			listenAddr = envString("GOST_ADDR", "127.0.0.1:8787")
		}
	}

	srv := newServer(registry)

	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("не удалось занять адрес %s: %v", listenAddr, err)
	}

	url := "http://" + ln.Addr().String()
	fmt.Println()
	fmt.Println("  gost — тренажёр синтаксиса Go")
	fmt.Printf("  заданий: %d, разделов: %d\n", registry.taskCount(), len(registry.Topics()))
	fmt.Println("  " + url)
	fmt.Println("  Ctrl+C — остановить")
	fmt.Println()

	if *open {
		go func() {
			time.Sleep(150 * time.Millisecond)
			openBrowser(url)
		}()
	}

	httpSrv := &http.Server{
		Handler:           srv.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      srv.maxCheckTime + 5*time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    defaultMaxHeaderBytes,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpSrv.Serve(ln)
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			_ = httpSrv.Close()
		}
		_ = ln.Close()
	}
}

// loadRegistry читает задания из встроенного каталога или из GOST_TASKS_DIR.
func loadRegistry(dir string) (*Registry, error) {
	if strings.TrimSpace(dir) == "" {
		sub, err := fs.Sub(tasksFS, "tasks")
		if err != nil {
			return nil, err
		}
		return LoadRegistry(sub)
	}
	return LoadRegistry(os.DirFS(dir))
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
