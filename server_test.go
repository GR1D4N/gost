package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type sessionResp struct {
	SessionID string         `json:"sessionId"`
	ClientKey string         `json:"clientKey"`
	Session   map[string]any `json:"session"`
}

func doReq(t *testing.T, method, url string, body any, headers map[string]string) (int, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, data
}

func TestServerHealthReadyAndTicketFlow(t *testing.T) {
	t.Setenv("GOST_SESSION_SECRET", strings.Repeat("s", 64))
	reg := mustRegistry(t)
	exec := &fakeExecutor{resp: &playResponse{Status: 0}}
	srv := newServerWithExecutor(reg, exec)
	ts := httptest.NewServer(srv.routes())
	defer ts.Close()

	code, body := doReq(t, http.MethodGet, ts.URL+"/healthz", nil, nil)
	if code != http.StatusOK || !strings.Contains(string(body), `"version":"2.2.0"`) {
		t.Fatalf("healthz: %d %s", code, body)
	}
	code, _ = doReq(t, http.MethodGet, ts.URL+"/readyz", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("readyz: %d", code)
	}

	code, body = doReq(t, http.MethodPost, ts.URL+"/api/session", map[string]any{"clientKey": "test-client-1"}, nil)
	if code != http.StatusOK {
		t.Fatalf("create session: %d %s", code, body)
	}
	var created sessionResp
	if err := json.Unmarshal(body, &created); err != nil || created.SessionID == "" {
		t.Fatalf("bad session resp: %v %s", err, body)
	}
	hdr := map[string]string{"X-Gost-Session": created.SessionID, "X-Gost-Client": created.ClientKey}

	// Токен из query больше не принимается.
	code, _ = doReq(t, http.MethodGet, ts.URL+"/api/session?topic=vars&size=1&sessionId="+created.SessionID, nil,
		map[string]string{"X-Gost-Client": created.ClientKey})
	if code != http.StatusUnauthorized {
		t.Fatalf("query-токен должен отклоняться, получено %d", code)
	}

	code, body = doReq(t, http.MethodGet, ts.URL+"/api/session?topic=vars&size=3", nil, hdr)
	if code != http.StatusOK {
		t.Fatalf("build session: %d %s", code, body)
	}
	var built struct {
		SessionID string  `json:"sessionId"`
		Tasks     []*Task `json:"tasks"`
	}
	if err := json.Unmarshal(body, &built); err != nil || len(built.Tasks) != 3 {
		t.Fatalf("bad build resp: %v %s", err, body)
	}
	hdr["X-Gost-Session"] = built.SessionID
	task := built.Tasks[0]
	if task.Ticket == "" {
		t.Fatal("сервер обязан выдавать билет задания")
	}

	// Поддельный билет → 403.
	code, _ = doReq(t, http.MethodPost, ts.URL+"/api/check", map[string]any{
		"topic": task.Topic, "seed": task.Seed, "ticket": "forged.forged", "code": "package main\n",
	}, hdr)
	if code != http.StatusForbidden {
		t.Fatalf("поддельный билет: ожидался 403, получено %d", code)
	}
	// Чужой seed с честным билетом → 403.
	code, _ = doReq(t, http.MethodPost, ts.URL+"/api/check", map[string]any{
		"topic": task.Topic, "seed": task.Seed + 1, "ticket": task.Ticket, "code": "package main\n",
	}, hdr)
	if code != http.StatusForbidden {
		t.Fatalf("билет к чужому seed: ожидался 403, получено %d", code)
	}
	// Валидный билет + заведомо неверный код → 200 status=failed, без похода в исполнитель.
	code, body = doReq(t, http.MethodPost, ts.URL+"/api/check", map[string]any{
		"topic": task.Topic, "seed": task.Seed, "ticket": task.Ticket, "code": "package main\nfunc main(){}\n",
	}, hdr)
	if code != http.StatusOK {
		t.Fatalf("check с валидным билетом: %d %s", code, body)
	}
	var res CheckResult
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatal(err)
	}
	if res.OK || res.Status != statusFailed {
		t.Fatalf("ожидался failed, получено %+v", res)
	}
	if exec.callCount() != 0 {
		t.Fatal("AST-отказ не должен ходить в исполнитель")
	}
	// Без сессии → 401.
	code, _ = doReq(t, http.MethodPost, ts.URL+"/api/check", map[string]any{
		"topic": task.Topic, "seed": task.Seed, "ticket": task.Ticket, "code": "package main\n",
	}, nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("без сессии ожидался 401, получено %d", code)
	}
}

func TestServerCloseRevokesSession(t *testing.T) {
	t.Setenv("GOST_SESSION_SECRET", strings.Repeat("s", 64))
	reg := mustRegistry(t)
	srv := newServerWithExecutor(reg, &fakeExecutor{resp: &playResponse{Status: 0}})
	ts := httptest.NewServer(srv.routes())
	defer ts.Close()

	_, body := doReq(t, http.MethodPost, ts.URL+"/api/session", map[string]any{"clientKey": "test-client-2"}, nil)
	var created sessionResp
	if err := json.Unmarshal(body, &created); err != nil {
		t.Fatal(err)
	}
	hdr := map[string]string{"X-Gost-Session": created.SessionID, "X-Gost-Client": created.ClientKey}
	code, _ := doReq(t, http.MethodPost, ts.URL+"/api/session/ping", nil, hdr)
	if code != http.StatusOK {
		t.Fatalf("ping до close: %d", code)
	}
	code, _ = doReq(t, http.MethodPost, ts.URL+"/api/session/close", map[string]any{
		"sessionId": created.SessionID, "clientKey": created.ClientKey,
	}, hdr)
	if code != http.StatusNoContent {
		t.Fatalf("close: %d", code)
	}
	code, _ = doReq(t, http.MethodPost, ts.URL+"/api/session/ping", nil, hdr)
	if code != http.StatusUnauthorized {
		t.Fatalf("ping после close должен быть 401, получено %d", code)
	}
}
