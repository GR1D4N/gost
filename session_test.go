package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testSessionStore(t *testing.T) *sessionStore {
	t.Helper()
	t.Setenv("GOST_SESSION_SECRET", strings.Repeat("s", 64))
	return newSessionStore()
}

func TestSessionCreateRequireAndClientKey(t *testing.T) {
	store := testSessionStore(t)
	sess, err := store.create("203.0.113.7", "client-key-1", "")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/check", nil)
	req.Header.Set("X-Gost-Session", sess.Token)
	req.Header.Set("X-Gost-Client", "client-key-1")
	req.RemoteAddr = "203.0.113.7:1234"
	if _, err := store.requireSession(req); err != nil {
		t.Fatalf("валидная сессия отклонена: %v", err)
	}
	req.Header.Set("X-Gost-Client", "wrong-key")
	if _, err := store.requireSession(req); err == nil {
		t.Fatal("сессия с чужим clientKey не должна проходить")
	}
	if _, ok := store.verify(sess.Token+"x", time.Now()); ok {
		t.Fatal("подделанный токен не должен проходить проверку подписи")
	}
}

func TestSessionCloseRevokesGeneration(t *testing.T) {
	store := testSessionStore(t)
	sess, err := store.create("203.0.113.7", "client-key-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if !store.close(sess.Token, sess.ClientKey) {
		t.Fatal("close отклонил валидную сессию")
	}
	if _, ok := store.verify(sess.Token, time.Now()); ok {
		t.Fatal("токен после close должен быть отозван")
	}
	// Новая сессия того же браузера — новое поколение и работает сразу же.
	next, err := store.create("203.0.113.7", "client-key-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if next.ID != sess.ID {
		t.Fatalf("ID должен быть детерминирован: %s != %s", next.ID, sess.ID)
	}
	if next.Gen == sess.Gen {
		t.Fatal("новое поколение должно отличаться")
	}
	if _, ok := store.verify(next.Token, time.Now()); !ok {
		t.Fatal("новая сессия после close не должна быть заблокирована старым отзывом")
	}
	// Старый токен не воскресает через refresh-путь create.
	restored, err := store.create("203.0.113.7", "client-key-1", sess.Token)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Gen == sess.Gen {
		t.Fatal("отозванный токен не должен восстанавливать старое поколение")
	}
}

func TestSessionExistingRequiresClientKey(t *testing.T) {
	store := testSessionStore(t)
	sess, err := store.create("203.0.113.7", "client-key-1", "")
	if err != nil {
		t.Fatal(err)
	}
	// Один только токен, без clientKey, не должен минтить свежий токен той же сессии.
	byTokenOnly, err := store.create("203.0.113.7", "", sess.Token)
	if err != nil {
		t.Fatal(err)
	}
	if byTokenOnly.Gen == sess.Gen {
		t.Fatal("восстановление по одному токену без clientKey должно быть запрещено")
	}
	restored, err := store.create("203.0.113.7", "client-key-1", sess.Token)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Gen != sess.Gen {
		t.Fatal("восстановление с верным clientKey должно сохранять поколение")
	}
}

func TestSessionExpiryAndTamper(t *testing.T) {
	store := testSessionStore(t)
	now := time.Now()
	expired := store.issueWithGen("id1", "key1", "203.0.113.7", "gen1", now.Add(-48*time.Hour), now.Add(-13*time.Hour))
	if _, ok := store.verify(expired, now); ok {
		t.Fatal("истёкший токен не должен проходить")
	}
	good := store.issueWithGen("id1", "key1", "203.0.113.7", "gen1", now, now)
	if _, ok := store.verify(good, now); !ok {
		t.Fatal("свежий токен должен проходить")
	}
	parts := strings.SplitN(good, ".", 2)
	tampered := parts[0] + "x." + parts[1]
	if _, ok := store.verify(tampered, now); ok {
		t.Fatal("токен с изменённым payload не должен проходить")
	}
}

func TestShortSessionSecretPanics(t *testing.T) {
	t.Setenv("GOST_SESSION_SECRET", "short")
	defer func() {
		if recover() == nil {
			t.Fatal("короткий GOST_SESSION_SECRET должен отвергаться")
		}
	}()
	_ = newSessionStore()
}

func TestTaskTickets(t *testing.T) {
	store := testSessionStore(t)
	now := time.Now()
	ticket := store.issueTaskTicket("sess1", "vars", 42, now)
	if !store.verifyTaskTicket(ticket, "sess1", "vars", 42, now) {
		t.Fatal("валидный билет отклонён")
	}
	if store.verifyTaskTicket(ticket, "sess1", "vars", 43, now) {
		t.Fatal("билет с другим seed не должен проходить")
	}
	if store.verifyTaskTicket(ticket, "sess2", "vars", 42, now) {
		t.Fatal("билет чужой сессии не должен проходить")
	}
	if store.verifyTaskTicket(ticket, "sess1", "funcs", 42, now) {
		t.Fatal("билет другой темы не должен проходить")
	}
	if store.verifyTaskTicket(ticket, "sess1", "vars", 42, now.Add(25*time.Hour)) {
		t.Fatal("истёкший билет не должен проходить")
	}
	if store.verifyTaskTicket(ticket+"x", "sess1", "vars", 42, now) {
		t.Fatal("поддельный билет не должен проходить")
	}
}

func TestClientIPTrustProxy(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "198.51.100.9:5555"
	req.Header.Set("X-Forwarded-For", "203.0.113.1, 70.0.0.1")
	if got := clientIP(req, false); got != "198.51.100.9" {
		t.Errorf("без trustProxy XFF должен игнорироваться, получено %s", got)
	}
	if got := clientIP(req, true); got != "203.0.113.1" {
		t.Errorf("с trustProxy ожидается первый адрес XFF, получено %s", got)
	}
	req.Header.Set("X-Forwarded-For", "not-an-ip")
	req.Header.Set("X-Real-IP", "203.0.113.2")
	if got := clientIP(req, true); got != "203.0.113.2" {
		t.Errorf("fallback на X-Real-IP не сработал: %s", got)
	}
}

func TestRateLimitIPAggregation(t *testing.T) {
	if got := rateLimitIP("203.0.113.7"); got != "203.0.113.7" {
		t.Errorf("IPv4: %s", got)
	}
	a := rateLimitIP("2001:db8:85a3:0000:8a2e:370:7334:1")
	b := rateLimitIP("2001:db8:85a3:0000:ffff:ffff:ffff:ffff")
	if a != b {
		t.Errorf("IPv6 /64 должен агрегировать адреса: %s != %s", a, b)
	}
	if !strings.HasSuffix(a, "/64") {
		t.Errorf("ожидался суффикс /64: %s", a)
	}
	c := rateLimitIP("2001:db8:85a4:0000::1")
	if c == a {
		t.Error("разные /64 не должны сливаться")
	}
}
