package notifications_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/notifications"
)

// ─── Mocks ───────────────────────────────────────────────────────────────────

type mockRepo struct {
	lang          domain.Language // язык получателя; пусто — русский
	notifications []*domain.Notification
	tokens        map[string][]string // userID → tokens
}

func (r *mockRepo) Contact(_ context.Context, _ uuid.UUID) (domain.Language, *string, error) {
	phone := "+998901112233"
	if r.lang != "" {
		return r.lang, &phone, nil
	}
	return domain.LanguageRu, &phone, nil
}

func newMockRepo() *mockRepo {
	return &mockRepo{tokens: map[string][]string{}}
}

func (m *mockRepo) Create(_ context.Context, n *domain.Notification) error {
	n.ID = uuid.New()
	n.CreatedAt = time.Now()
	m.notifications = append(m.notifications, n)
	return nil
}

func (m *mockRepo) ListUnread(_ context.Context, userID uuid.UUID, limit int) ([]*domain.Notification, error) {
	var out []*domain.Notification
	for _, n := range m.notifications {
		if n.UserID == userID && !n.IsRead {
			out = append(out, n)
		}
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (m *mockRepo) MarkRead(_ context.Context, id, userID uuid.UUID) error {
	for _, n := range m.notifications {
		if n.ID == id && n.UserID == userID {
			n.IsRead = true
		}
	}
	return nil
}

func (m *mockRepo) MarkAllRead(_ context.Context, userID uuid.UUID) error {
	for _, n := range m.notifications {
		if n.UserID == userID {
			n.IsRead = true
		}
	}
	return nil
}

func (m *mockRepo) CountUnread(_ context.Context, userID uuid.UUID) (int, error) {
	count := 0
	for _, n := range m.notifications {
		if n.UserID == userID && !n.IsRead {
			count++
		}
	}
	return count, nil
}

func (m *mockRepo) UpsertDeviceToken(_ context.Context, userID uuid.UUID, token, _ string) error {
	uid := userID.String()
	for _, t := range m.tokens[uid] {
		if t == token {
			return nil
		}
	}
	m.tokens[uid] = append(m.tokens[uid], token)
	return nil
}

func (m *mockRepo) DeleteUserDeviceToken(_ context.Context, userID uuid.UUID, token string) error {
	for uid, ts := range m.tokens {
		if uid != userID.String() {
			continue
		}
		filtered := ts[:0]
		for _, t := range ts {
			if t != token {
				filtered = append(filtered, t)
			}
		}
		m.tokens[uid] = filtered
	}
	return nil
}

func (m *mockRepo) ListDeviceTokens(_ context.Context, userID uuid.UUID) ([]string, error) {
	return m.tokens[userID.String()], nil
}

type mockEnqueuer struct{ sent, texts []string }

func (e *mockEnqueuer) EnqueuePush(_ context.Context, token, title, body string, _ any) error {
	e.sent = append(e.sent, token)
	e.texts = append(e.texts, title+" | "+body)
	return nil
}

// ─── Tests ────────────────────────────────────────────────────────────────────

func TestSend_CreatesNotificationAndEnqueuesPush(t *testing.T) {
	repo := newMockRepo()
	enq := &mockEnqueuer{}
	svc := notifications.NewService(repo, enq)

	userID := uuid.New()
	_ = repo.UpsertDeviceToken(context.Background(), userID, "tok-abc", "android")

	if err := svc.Send(context.Background(), userID, "New grade", "You got 95/100", nil); err != nil {
		t.Fatalf("Send: %v", err)
	}

	if len(repo.notifications) != 1 {
		t.Fatalf("expected 1 notification, got %d", len(repo.notifications))
	}
	if len(enq.sent) != 1 || enq.sent[0] != "tok-abc" {
		t.Fatalf("expected push to tok-abc, got %v", enq.sent)
	}
}

func TestNotify_KeepsLinksInDataNotInText(t *testing.T) {
	repo := newMockRepo()
	svc := notifications.NewService(repo, &mockEnqueuer{})
	userID, groupID, assignmentID := uuid.New(), uuid.New(), uuid.New()

	err := svc.Notify(context.Background(), userID, "homework_graded", map[string]string{
		"title": "Эссе", "score": "90/100",
		"group_id": groupID.String(), "assignment_id": assignmentID.String(),
	})
	if err != nil {
		t.Fatal(err)
	}
	n := repo.notifications[0]
	if strings.Contains(n.Body, groupID.String()) || strings.Contains(n.Title, assignmentID.String()) {
		t.Errorf("ids leaked into text: %q / %q", n.Title, n.Body)
	}
	// Приложение получает только ссылки (данные события остаются на сервере).
	listed, _ := svc.List(context.Background(), userID)
	var got map[string]string
	if err := json.Unmarshal([]byte(listed[0].Data), &got); err != nil {
		t.Fatalf("data %q: %v", listed[0].Data, err)
	}
	want := map[string]string{"type": "homework_graded", "group_id": groupID.String(), "assignment_id": assignmentID.String()}
	if len(got) != len(want) || got["group_id"] != want["group_id"] ||
		got["assignment_id"] != want["assignment_id"] || got["type"] != want["type"] {
		t.Errorf("data = %v, want %v", got, want)
	}

	// Send без данных — пустой объект, а не "null".
	_ = svc.Send(context.Background(), userID, "A", "b", nil)
	if d := repo.notifications[1].Data; d != "{}" {
		t.Errorf("nil data stored as %q", d)
	}
}

func TestList_ReturnsOnlyUnread(t *testing.T) {
	repo := newMockRepo()
	svc := notifications.NewService(repo, &mockEnqueuer{})

	userID := uuid.New()
	_ = svc.Send(context.Background(), userID, "A", "body", nil)
	_ = svc.Send(context.Background(), userID, "B", "body", nil)

	// Mark first as read
	_ = repo.MarkRead(context.Background(), repo.notifications[0].ID, userID)

	ns, err := svc.List(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(ns) != 1 || ns[0].Title != "B" {
		t.Fatalf("expected 1 unread notification 'B', got %v", ns)
	}
}

func TestMarkAllRead(t *testing.T) {
	repo := newMockRepo()
	svc := notifications.NewService(repo, &mockEnqueuer{})

	userID := uuid.New()
	_ = svc.Send(context.Background(), userID, "A", "body", nil)
	_ = svc.Send(context.Background(), userID, "B", "body", nil)

	if err := svc.MarkAllRead(context.Background(), userID); err != nil {
		t.Fatal(err)
	}

	count, _ := svc.UnreadCount(context.Background(), userID)
	if count != 0 {
		t.Fatalf("expected 0 unread, got %d", count)
	}
}

func TestRegisterDevice_DeduplicatesTokens(t *testing.T) {
	repo := newMockRepo()
	svc := notifications.NewService(repo, &mockEnqueuer{})

	userID := uuid.New()
	_ = svc.RegisterDevice(context.Background(), userID, "tok-xyz", "ios")
	_ = svc.RegisterDevice(context.Background(), userID, "tok-xyz", "ios")

	tokens, _ := repo.ListDeviceTokens(context.Background(), userID)
	if len(tokens) != 1 {
		t.Fatalf("expected 1 token after duplicate register, got %d", len(tokens))
	}
}

func TestUnregisterDevice(t *testing.T) {
	repo := newMockRepo()
	svc := notifications.NewService(repo, &mockEnqueuer{})

	userID := uuid.New()
	_ = svc.RegisterDevice(context.Background(), userID, "tok-del", "android")
	// чужой не удаляет
	_ = svc.UnregisterDevice(context.Background(), uuid.New(), "tok-del")
	if tokens, _ := repo.ListDeviceTokens(context.Background(), userID); len(tokens) != 1 {
		t.Fatalf("someone else removed my token: %v", tokens)
	}
	_ = svc.UnregisterDevice(context.Background(), userID, "tok-del")

	tokens, _ := repo.ListDeviceTokens(context.Background(), userID)
	if len(tokens) != 0 {
		t.Fatalf("expected 0 tokens after unregister, got %d", len(tokens))
	}
}

// Веб — не телефон: в базе только android/ios, иначе было 500.
func TestRegisterDevice_PlatformChecked(t *testing.T) {
	svc := notifications.NewService(newMockRepo(), &mockEnqueuer{})
	err := svc.RegisterDevice(context.Background(), uuid.New(), "tok", "web")
	var de *domain.Error
	if !errors.As(err, &de) || de.Code != "INVALID_REQUEST" {
		t.Fatalf("want INVALID_REQUEST, got %v", err)
	}
}

// Сменил язык — старые уведомления показываются на новом (до исправления
// текст навсегда оставался на языке в момент отправки).
func TestList_TextInTheCurrentLanguage(t *testing.T) {
	repo := newMockRepo()
	svc := notifications.NewService(repo, &mockEnqueuer{})
	userID := uuid.New()
	_ = svc.Notify(context.Background(), userID, "weekly_digest", map[string]string{
		"student": "Asila", "week": "14.12–20.12", "grades": "0", "avg": "—",
		"absences": "0", "late": "0", "overdue": "0", "package": "—",
	})
	_ = svc.Notify(context.Background(), userID, "child_absent", map[string]string{
		"student": "Asila", "status": "absent", "date": "23.12", "group": "G",
	})
	if !strings.HasPrefix(repo.notifications[0].Title, "Итоги недели") {
		t.Fatalf("sent in Russian: %q", repo.notifications[0].Title)
	}
	repo.lang = domain.LanguageUz
	ns, _ := svc.List(context.Background(), userID)
	if !strings.HasPrefix(ns[0].Title, "Hafta yakunlari") || !strings.Contains(ns[0].Body, "baholar") {
		t.Fatalf("shown in Uzbek now: %q / %q", ns[0].Title, ns[0].Body)
	}
	if ns[1].Title != "Asila: darsga kelmadi" {
		t.Fatalf("the absence word is translated too: %q", ns[1].Title)
	}

	// Старые уведомления без данных события — как были.
	_ = svc.Send(context.Background(), userID, "Старый текст", "b", map[string]string{"type": "weekly_digest"})
	ns, _ = svc.List(context.Background(), userID)
	if ns[2].Title != "Старый текст" {
		t.Fatalf("legacy text kept: %q", ns[2].Title)
	}
}

// Ссылка онлайн-урока: в тексте — нажать в Telegram; в data — открыть из MaMu.
func TestNotify_LessonStartedLinkInTextAndData(t *testing.T) {
	repo := newMockRepo()
	svc := notifications.NewService(repo, &mockEnqueuer{})
	userID := uuid.New()
	url := "https://us05web.zoom.us/j/8812345?pwd=abc"
	if err := svc.Notify(context.Background(), userID, "lesson_started", map[string]string{
		"group": "IELTS", "url": url, "group_id": uuid.New().String(),
	}); err != nil {
		t.Fatal(err)
	}
	n := repo.notifications[0]
	if !strings.Contains(n.Body, url) {
		t.Errorf("link not in text: %q", n.Body)
	}
	listed, _ := svc.List(context.Background(), userID)
	var got map[string]any
	_ = json.Unmarshal([]byte(listed[0].Data), &got)
	if got["url"] != url {
		t.Errorf("data = %v", got)
	}
}

// Push проходит через Google и виден на заблокированном экране: только вид
// события, без оценки и имени ученика. Подробности — в приложении.
func TestNotify_PushHasNoGradesOrNames(t *testing.T) {
	repo := newMockRepo()
	enq := &mockEnqueuer{}
	svc := notifications.NewService(repo, enq)
	u := uuid.New()
	_ = svc.RegisterDevice(context.Background(), u, "tok", "android")

	_ = svc.Notify(context.Background(), u, "homework_graded", map[string]string{"title": "Essay", "score": "87/100"})
	_ = svc.Notify(context.Background(), u, "student_late", map[string]string{"student": "Ali Valiyev", "group": "IELTS", "date": "26.12"})
	if len(enq.texts) != 2 {
		t.Fatalf("pushes: %v", enq.texts)
	}
	if enq.texts[0] != "Работа проверена | Новое уведомление — откройте MaMu." {
		t.Fatalf("graded push: %q", enq.texts[0])
	}
	if enq.texts[1] != "MaMu Learn | Новое уведомление — откройте MaMu." {
		t.Fatalf("late push: %q", enq.texts[1])
	}
	// В приложении — полный текст, как раньше.
	ns, _ := svc.List(context.Background(), u)
	full := false
	for _, n := range ns {
		if strings.Contains(n.Body, "87/100") {
			full = true
		}
	}
	if !full {
		t.Fatal("in-app notification lost its details")
	}
}
