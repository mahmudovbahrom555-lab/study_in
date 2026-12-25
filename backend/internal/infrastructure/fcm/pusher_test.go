package fcm

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/oauth2"
)

func fake(t *testing.T, status int, body string, got *map[string]any) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer t0k" {
			t.Errorf("no auth header: %q", r.Header.Get("Authorization"))
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, got)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

var ts = oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "t0k", TokenType: "Bearer"})

func TestSend_MessageShape(t *testing.T) {
	var got map[string]any
	srv := fake(t, 200, `{"name":"x"}`, &got)
	p := newPusher(srv.URL, ts, nil, slog.Default())
	err := p.Send(context.Background(), "dev1", "Новая заявка", "Ali хочет в IELTS",
		map[string]string{"type": "join_request", "group_id": "g1"})
	if err != nil {
		t.Fatal(err)
	}
	m := got["message"].(map[string]any)
	if m["token"] != "dev1" {
		t.Fatalf("token: %v", m["token"])
	}
	if d := m["data"].(map[string]any); d["group_id"] != "g1" || d["type"] != "join_request" {
		t.Fatalf("data: %v", d)
	}
	an := m["android"].(map[string]any)["notification"].(map[string]any)
	if an["channel_id"] != Channel || an["sound"] != "default" {
		t.Fatalf("android: %v", an)
	}
}

// Приложение удалено — Google отвечает UNREGISTERED: токен удаляется, без повторов.
func TestSend_UnregisteredTokenIsForgotten(t *testing.T) {
	var got map[string]any
	srv := fake(t, 404, `{"error":{"status":"NOT_FOUND","details":[{"errorCode":"UNREGISTERED"}]}}`, &got)
	var forgot string
	p := newPusher(srv.URL, ts, func(_ context.Context, tok string) error { forgot = tok; return nil }, slog.Default())
	if err := p.Send(context.Background(), "old", "t", "b", nil); err != nil {
		t.Fatalf("no retry for a dead token: %v", err)
	}
	if forgot != "old" {
		t.Fatalf("token not forgotten: %q", forgot)
	}
}

// Сбой у Google — ошибка, очередь повторит.
func TestSend_ServerErrorIsRetried(t *testing.T) {
	var got map[string]any
	srv := fake(t, 503, `unavailable`, &got)
	p := newPusher(srv.URL, ts, func(context.Context, string) error { t.Fatal("must not forget"); return nil }, slog.Default())
	if err := p.Send(context.Background(), "dev1", "t", "b", nil); err == nil {
		t.Fatal("503 must return an error for a retry")
	}
}
