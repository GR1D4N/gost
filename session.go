package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	defaultMaxSessionsPerIP = 8
	defaultMaxSessions      = 1000
	defaultSessionTTL       = 12 * time.Hour
	defaultSessionIdleSleep = 5 * time.Minute
)

var (
	errSessionNotFound = errors.New("сессия не найдена или истекла")
	errTooManySessions = errors.New("слишком много сессий")
)

// Session — изолированный anonymous-пользователь. Регистрация не нужна.
//
// Сессия не хранится на сервере: она подписана HMAC и живёт в браузере.
// Поэтому один и тот же токен работает на любом instance Vercel, после
// холодного старта и при scale-to-zero. В токене нет прогресса пользователя —
// прогресс остаётся в браузере, а сервер лишь проверяет подпись и срок.
type Session struct {
	ID        string
	ClientKey string
	IP        string
	CreatedAt time.Time
	LastSeen  time.Time
	Idle      bool
	Token     string
}

func (s *Session) public() map[string]any {
	return map[string]any{
		"id":        s.ID,
		"createdAt": s.CreatedAt,
		"lastSeen":  s.LastSeen,
		"idle":      s.Idle,
	}
}

type sessionClaims struct {
	ID      string `json:"id"`
	Key     string `json:"key"`
	IP      string `json:"ip,omitempty"`
	Created int64  `json:"cat"`
	Issued  int64  `json:"iat"`
	Expires int64  `json:"exp"`
}

type seenSession struct {
	ip      string
	expires time.Time
}

// sessionStore выдаёт и проверяет подписанные токены. Небольшая in-memory
// таблица seen нужна только для best-effort лимита новых сессий на IP в
// пределах одного instance; корректность сессий от неё не зависит.
type sessionStore struct {
	secret    []byte
	ttl       time.Duration
	idleSleep time.Duration
	perIPMax  int
	max       int

	mu   sync.Mutex
	seen map[string]seenSession
}

func newSessionStore() *sessionStore {
	secret := strings.TrimSpace(os.Getenv("GOST_SESSION_SECRET"))
	if secret == "" {
		secret = strings.TrimSpace(generatedSessionSecret)
	}
	if secret == "" {
		// Локальный запуск без Docker: секрет живёт только этот процесс.
		// Для нескольких instance задайте GOST_SESSION_SECRET.
		secret = randomSecret()
	}

	ttl := envDuration("GOST_SESSION_TTL", defaultSessionTTL)
	if ttl <= 0 {
		ttl = defaultSessionTTL
	}

	return &sessionStore{
		secret:    []byte(secret),
		ttl:       ttl,
		idleSleep: envDuration("GOST_SESSION_IDLE_SLEEP", defaultSessionIdleSleep),
		perIPMax:  envInt("GOST_MAX_SESSIONS_PER_IP", defaultMaxSessionsPerIP),
		max:       envInt("GOST_MAX_SESSIONS", defaultMaxSessions),
		seen:      map[string]seenSession{},
	}
}

func randomSecret() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("gost: cannot generate session secret: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// create возвращает существующую сессию для валидного токена или создаёт
// новую. ID новой сессии детерминирован парой clientKey + IP, поэтому новая
// вкладка с тем же clientKey восстанавливает исходную сессию, а не плодит
// бесконечные новые.
func (s *sessionStore) create(ip, clientKey, existingID string) (*Session, error) {
	now := time.Now()

	if existingID != "" {
		if claims, ok := s.verify(existingID, now); ok && (clientKey == "" || claims.Key == clientKey) {
			sess := &Session{
				ID:        claims.ID,
				ClientKey: claims.Key,
				IP:        claims.IP,
				CreatedAt: time.Unix(claims.Created, 0),
				LastSeen:  now,
				Token:     s.issue(claims.ID, claims.Key, claims.IP, time.Unix(claims.Created, 0), now),
			}
			s.remember(sess.ID, sess.IP, now)
			return sess, nil
		}
	}

	if clientKey == "" {
		var err error
		clientKey, err = randomToken(32)
		if err != nil {
			return nil, err
		}
	}

	id := s.deriveID(ip, clientKey)
	if err := s.admit(ip, id, now); err != nil {
		return nil, err
	}

	sess := &Session{
		ID:        id,
		ClientKey: clientKey,
		IP:        ip,
		CreatedAt: now,
		LastSeen:  now,
		Token:     s.issue(id, clientKey, ip, now, now),
	}
	s.remember(sess.ID, sess.IP, now)
	return sess, nil
}

// refresh продлевает сессию активной вкладки и возвращает новый токен.
func (s *sessionStore) refresh(sess *Session) string {
	now := time.Now()
	sess.LastSeen = now
	sess.Idle = false
	sess.Token = s.issue(sess.ID, sess.ClientKey, sess.IP, sess.CreatedAt, now)
	s.remember(sess.ID, sess.IP, now)
	return sess.Token
}

func (s *sessionStore) admit(ip, id string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupLocked(now)

	count := 0
	for sid, seen := range s.seen {
		if sid == id {
			continue
		}
		if seen.ip == ip {
			count++
		}
	}
	if s.perIPMax > 0 && count >= s.perIPMax {
		return errTooManySessions
	}
	if s.max > 0 && len(s.seen) >= s.max {
		if _, ok := s.seen[id]; !ok {
			return errTooManySessions
		}
	}
	return nil
}

func (s *sessionStore) remember(id, ip string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupLocked(now)
	s.seen[id] = seenSession{ip: ip, expires: now.Add(s.ttl)}
}

func (s *sessionStore) cleanupLocked(now time.Time) {
	for id, seen := range s.seen {
		if !seen.expires.IsZero() && now.After(seen.expires) {
			delete(s.seen, id)
		}
	}
}

func (s *sessionStore) close(id, clientKey string) bool {
	claims, ok := s.verify(id, time.Now())
	if !ok {
		return false
	}
	if clientKey != "" && claims.Key != clientKey {
		return false
	}
	s.mu.Lock()
	delete(s.seen, claims.ID)
	s.mu.Unlock()
	return true
}

func (s *sessionStore) requireSession(r *http.Request) (*Session, error) {
	token := sessionIDFromRequest(r)
	if token == "" {
		return nil, errSessionNotFound
	}

	now := time.Now()
	claims, ok := s.verify(token, now)
	if !ok {
		return nil, errSessionNotFound
	}

	key := clientKeyFromRequest(r)
	if claims.Key != "" && key != claims.Key {
		return nil, errSessionNotFound
	}

	created := time.Unix(claims.Created, 0)
	if claims.Created <= 0 {
		created = time.Unix(claims.Issued, 0)
	}
	idle := s.idleSleep > 0 && now.Sub(time.Unix(claims.Issued, 0)) >= s.idleSleep

	return &Session{
		ID:        claims.ID,
		ClientKey: claims.Key,
		IP:        claims.IP,
		CreatedAt: created,
		LastSeen:  now,
		Idle:      idle,
		Token:     token,
	}, nil
}

func (s *sessionStore) verify(token string, now time.Time) (sessionClaims, bool) {
	dot := strings.LastIndexByte(token, '.')
	if dot <= 0 || dot == len(token)-1 {
		return sessionClaims{}, false
	}

	payload, err := base64.RawURLEncoding.DecodeString(token[:dot])
	if err != nil {
		return sessionClaims{}, false
	}
	sig, err := base64.RawURLEncoding.DecodeString(token[dot+1:])
	if err != nil {
		return sessionClaims{}, false
	}
	if !hmac.Equal(sig, s.sign(payload)) {
		return sessionClaims{}, false
	}

	var claims sessionClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return sessionClaims{}, false
	}
	if claims.ID == "" || claims.Key == "" {
		return sessionClaims{}, false
	}
	if claims.Expires <= 0 || now.Unix() >= claims.Expires {
		return sessionClaims{}, false
	}
	if claims.Created <= 0 || claims.Issued <= 0 {
		return sessionClaims{}, false
	}
	return claims, true
}

func (s *sessionStore) issue(id, clientKey, ip string, created, now time.Time) string {
	claims := sessionClaims{
		ID:      id,
		Key:     clientKey,
		IP:      ip,
		Created: created.Unix(),
		Issued:  now.Unix(),
		Expires: now.Add(s.ttl).Unix(),
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		panic("gost: cannot encode session: " + err.Error())
	}
	sig := s.sign(payload)
	return base64.RawURLEncoding.EncodeToString(payload) + "." +
		base64.RawURLEncoding.EncodeToString(sig)
}

func (s *sessionStore) sign(payload []byte) []byte {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write(payload)
	return mac.Sum(nil)
}

func (s *sessionStore) deriveID(ip, clientKey string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte("gost-session-id\x00"))
	mac.Write([]byte(ip))
	mac.Write([]byte{0})
	mac.Write([]byte(clientKey))
	sum := mac.Sum(nil)
	return base64.RawURLEncoding.EncodeToString(sum[:24])
}

func randomToken(byteLen int) (string, error) {
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func clientIP(r *http.Request, trustProxy bool) string {
	remote := r.RemoteAddr
	if host, _, err := net.SplitHostPort(remote); err == nil {
		remote = host
	}
	remote = strings.TrimSpace(remote)

	if trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			// Trusted reverse proxy appends the closest untrusted address at the end.
			// If only one proxy is trusted, use the first client IP.
			ip := strings.TrimSpace(parts[0])
			if parsed := net.ParseIP(ip); parsed != nil {
				return parsed.String()
			}
		}
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			if parsed := net.ParseIP(xri); parsed != nil {
				return parsed.String()
			}
		}
	}

	if parsed := net.ParseIP(remote); parsed != nil {
		return parsed.String()
	}
	return remote
}

func sessionIDFromRequest(r *http.Request) string {
	if id := r.Header.Get("X-Gost-Session"); id != "" {
		return strings.TrimSpace(id)
	}
	return strings.TrimSpace(r.URL.Query().Get("sessionId"))
}

func clientKeyFromRequest(r *http.Request) string {
	if key := r.Header.Get("X-Gost-Client"); key != "" {
		return strings.TrimSpace(key)
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeSessionError(w http.ResponseWriter, err error) {
	status := http.StatusUnauthorized
	if errors.Is(err, errTooManySessions) {
		status = http.StatusTooManyRequests
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func readJSONBody(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	return nil
}
