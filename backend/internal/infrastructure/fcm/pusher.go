// Package fcm отправляет push через Firebase Cloud Messaging (HTTP v1).
// Без ключа сервисного аккаунта push выключен — уведомления остаются в
// приложении и в Telegram.
package fcm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const scope = "https://www.googleapis.com/auth/firebase.messaging"

// Channel — канал уведомлений Android: создаёт приложение, звук системный.
const Channel = "mamu_default"

// Pusher отправляет push на токен устройства.
type Pusher struct {
	endpoint string
	tokens   oauth2.TokenSource
	http     *http.Client
	forget   func(ctx context.Context, token string) error
	log      *slog.Logger
}

// New читает ключ сервисного аккаунта. forget удаляет токен, которого у
// Google больше нет (приложение удалено, данные стёрты), — иначе на него
// слали бы вечно.
func New(credentialsPath, projectID string, forget func(ctx context.Context, token string) error, log *slog.Logger) (*Pusher, error) {
	if credentialsPath == "" || projectID == "" {
		return nil, fmt.Errorf("FCM not configured")
	}
	raw, err := os.ReadFile(credentialsPath)
	if err != nil {
		return nil, fmt.Errorf("fcm credentials: %w", err)
	}
	creds, err := google.CredentialsFromJSONWithType(context.Background(), raw, google.ServiceAccount, scope)
	if err != nil {
		return nil, fmt.Errorf("fcm credentials: %w", err)
	}
	endpoint := "https://fcm.googleapis.com/v1/projects/" + projectID + "/messages:send"
	return newPusher(endpoint, creds.TokenSource, forget, log), nil
}

func newPusher(endpoint string, ts oauth2.TokenSource, forget func(context.Context, string) error, log *slog.Logger) *Pusher {
	return &Pusher{endpoint: endpoint, tokens: oauth2.ReuseTokenSource(nil, ts),
		http: &http.Client{Timeout: 15 * time.Second}, forget: forget, log: log}
}

// Send — одно уведомление на одно устройство. data — ссылки для перехода
// (group_id, assignment_id…): FCM принимает в data только строки.
func (p *Pusher) Send(ctx context.Context, token, title, body string, data any) error {
	msg := map[string]any{"message": map[string]any{
		"token":        token,
		"notification": map[string]string{"title": title, "body": body},
		"data":         stringData(data),
		"android": map[string]any{
			"priority":     "high",
			"notification": map[string]string{"channel_id": Channel, "sound": "default"},
		},
	}}
	raw, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("fcm marshal: %w", err)
	}
	tok, err := p.tokens.Token()
	if err != nil {
		return fmt.Errorf("fcm auth: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("fcm request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	tok.SetAuthHeader(req)
	resp, err := p.http.Do(req)
	if err != nil {
		return fmt.Errorf("fcm send: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	// Токена у Google больше нет — удалить и не повторять.
	if resp.StatusCode == http.StatusNotFound || strings.Contains(string(errBody), "UNREGISTERED") {
		if p.forget != nil {
			if err := p.forget(ctx, token); err != nil {
				p.log.WarnContext(ctx, "fcm: forget token", slog.Any("err", err))
			}
		}
		return nil
	}
	return fmt.Errorf("fcm send: status %d: %s", resp.StatusCode, errBody)
}

func stringData(data any) map[string]string {
	out := map[string]string{}
	raw, err := json.Marshal(data)
	if err != nil {
		return out
	}
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return out
	}
	for k, v := range m {
		if s, ok := v.(string); ok {
			out[k] = s
		} else if v != nil {
			b, _ := json.Marshal(v)
			out[k] = string(b)
		}
	}
	return out
}
