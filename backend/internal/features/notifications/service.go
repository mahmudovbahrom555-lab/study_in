package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

const timeFormat = "2006-01-02T15:04:05Z07:00"

var errBadDevice = domain.NewError("INVALID_REQUEST", "token and platform (android or ios) are required", domain.ErrValidation)

// Service handles in-app notifications and push delivery.
type Service struct {
	repo     Repository
	enqueue  TaskEnqueuer
	telegram TelegramSender
	openURL  string
}

// TelegramSender — бот MaMu: сообщение в чат человека, который входил через
// него (чат найден по номеру телефона). false — такого чата нет.
type TelegramSender interface {
	SendToPhone(ctx context.Context, phone, text, buttonURL string) (bool, error)
}

// WithTelegram дублирует уведомления в Telegram — push в приложении пока нет,
// а бот у большинства уже открыт (через него приходит код входа).
func (s *Service) WithTelegram(t TelegramSender, openURL string) *Service {
	s.telegram, s.openURL = t, openURL
	return s
}

func NewService(repo Repository, enqueue TaskEnqueuer) *Service {
	return &Service{repo: repo, enqueue: enqueue}
}

// RegisterDevice saves or updates a device FCM token for the user.
func (s *Service) RegisterDevice(ctx context.Context, userID uuid.UUID, token, platform string) error {
	if token == "" || (platform != "android" && platform != "ios") {
		return errBadDevice
	}
	if err := s.repo.UpsertDeviceToken(ctx, userID, token, platform); err != nil {
		return fmt.Errorf("register device: %w", err)
	}
	return nil
}

// UnregisterDevice — выход из аккаунта: телефон больше не получает push
// этого пользователя (важно для общего семейного телефона).
func (s *Service) UnregisterDevice(ctx context.Context, userID uuid.UUID, token string) error {
	if err := s.repo.DeleteUserDeviceToken(ctx, userID, token); err != nil {
		return fmt.Errorf("unregister device: %w", err)
	}
	return nil
}

// Send creates an in-app notification and enqueues a push to all user devices.
func (s *Service) Send(ctx context.Context, userID uuid.UUID, title, body string, data any) error {
	// Текст пишет вызывающий — в push только общий, без подробностей.
	g := pushGeneric["ru"]
	if lang, _, err := s.repo.Contact(ctx, userID); err == nil {
		if t, ok := pushGeneric[string(lang)]; ok {
			g = t
		}
	}
	return s.send(ctx, userID, title, body, data, data, g)
}

// send: stored — что сохраняется в базе (у Notify там ещё вид события и его
// данные, чтобы при показе собрать текст на текущем языке); push — что уходит
// в push: только ссылки для перехода.
func (s *Service) send(ctx context.Context, userID uuid.UUID, title, body string, stored, push any, pushed text) error {
	n := &domain.Notification{
		UserID: userID,
		Title:  title,
		Body:   body,
		Data:   "{}",
	}
	if raw, err := json.Marshal(stored); err == nil && string(raw) != "null" {
		n.Data = string(raw)
	}
	if err := s.repo.Create(ctx, n); err != nil {
		return fmt.Errorf("create notification: %w", err)
	}

	tokens, err := s.repo.ListDeviceTokens(ctx, userID)
	if err != nil {
		return fmt.Errorf("list device tokens: %w", err)
	}
	for _, tok := range tokens {
		_ = s.enqueue.EnqueuePush(ctx, tok, pushed.title, pushed.body, push)
	}
	s.toTelegram(ctx, userID, title, body)
	return nil
}

// Notify — событие для пользователя: текст на его языке, в приложении и в
// Telegram. Ошибка доставки не должна ломать действие, которое его вызвало —
// вызывающие её только журналируют.
func (s *Service) Notify(ctx context.Context, userID uuid.UUID, kind string, params map[string]string) error {
	lang, _, err := s.repo.Contact(ctx, userID)
	if err != nil {
		return err
	}
	title, body, ok := localized(Kind(kind), string(lang), params)
	if !ok {
		return fmt.Errorf("notifications: unknown kind %q", kind)
	}
	// Ссылки (group_id, assignment_id…) — в data: по ним приложение открывает,
	// о чём уведомление. url — адрес онлайн-урока: приложение открывает его.
	data := map[string]string{"type": kind}
	for k, v := range params {
		if strings.HasSuffix(k, "_id") || k == "url" {
			data[k] = v
		}
	}
	stored := map[string]any{paramsKey: params}
	for k, v := range data {
		stored[k] = v
	}
	pt, pb := pushText(Kind(kind), string(lang))
	return s.send(ctx, userID, title, body, stored, data, text{pt, pb})
}

// paramsKey — данные события в data уведомления: по ним при показе текст
// собирается на текущем языке получателя (сменил язык — перевелись и старые).
const paramsKey = "params"

// localized — текст события на языке lang; params не меняется.
func localized(kind Kind, lang string, params map[string]string) (string, string, bool) {
	if kind == KindChildAbsent {
		p := make(map[string]string, len(params))
		for k, v := range params {
			p[k] = v
		}
		p["status"] = StatusWord(params["status"], lang)
		params = p
	}
	return render(kind, lang, params)
}

// toTelegram отправляет в фоне: медленный Telegram не задерживает запрос.
func (s *Service) toTelegram(ctx context.Context, userID uuid.UUID, title, body string) {
	if s.telegram == nil {
		return
	}
	_, phone, err := s.repo.Contact(ctx, userID)
	if err != nil || phone == nil || *phone == "" {
		return
	}
	go func(phone string) {
		tctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, _ = s.telegram.SendToPhone(tctx, phone, title+"\n"+body, s.openURL)
	}(*phone)
}

// List returns unread notifications for the caller.
func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]*domain.Notification, error) {
	ns, err := s.repo.ListUnread(ctx, userID, 50)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	lang, _, err := s.repo.Contact(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, n := range ns {
		relocalize(n, string(lang))
	}
	return ns, nil
}

// relocalize собирает текст уведомления на текущем языке, если в нём есть
// данные события (уведомления до 2026-12-23 их не хранят — остаются как были),
// и убирает эти данные из ответа: приложению нужны только ссылки.
func relocalize(n *domain.Notification, lang string) {
	var data map[string]any
	if json.Unmarshal([]byte(n.Data), &data) != nil {
		return
	}
	raw, ok := data[paramsKey].(map[string]any)
	if !ok {
		return
	}
	params := make(map[string]string, len(raw))
	for k, v := range raw {
		if s, ok := v.(string); ok {
			params[k] = s
		}
	}
	kind, _ := data["type"].(string)
	if title, body, ok := localized(Kind(kind), lang, params); ok {
		n.Title, n.Body = title, body
	}
	delete(data, paramsKey)
	if b, err := json.Marshal(data); err == nil {
		n.Data = string(b)
	}
}

// MarkRead marks a single notification as read.
func (s *Service) MarkRead(ctx context.Context, notificationID, userID uuid.UUID) error {
	if err := s.repo.MarkRead(ctx, notificationID, userID); err != nil {
		return fmt.Errorf("mark read: %w", err)
	}
	return nil
}

// MarkAllRead marks all of the user's notifications as read.
func (s *Service) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.MarkAllRead(ctx, userID); err != nil {
		return fmt.Errorf("mark all read: %w", err)
	}
	return nil
}

// UnreadCount returns the badge count for the user.
func (s *Service) UnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	count, err := s.repo.CountUnread(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("unread count: %w", err)
	}
	return count, nil
}

// NotificationDTO is the API representation.
type NotificationDTO struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	IsRead    bool   `json:"is_read"`
	CreatedAt string `json:"created_at"`
	// Data — тип события и ссылки на то, о чём оно: type, group_id, assignment_id…
	Data map[string]string `json:"data,omitempty"`
}

func toDTO(n *domain.Notification) NotificationDTO {
	dto := NotificationDTO{
		ID:        n.ID.String(),
		Title:     n.Title,
		Body:      n.Body,
		IsRead:    n.IsRead,
		CreatedAt: n.CreatedAt.Format(timeFormat),
	}
	_ = json.Unmarshal([]byte(n.Data), &dto.Data) // старые записи — "{}"
	return dto
}

func toDTOs(ns []*domain.Notification) []NotificationDTO {
	out := make([]NotificationDTO, len(ns))
	for i, n := range ns {
		out[i] = toDTO(n)
	}
	return out
}
