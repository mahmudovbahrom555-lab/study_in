package notifications_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/notifications"
)

// В токене FCM есть «:»: приложение шлёт его закодированным. Раньше chi отдавал
// «%3A» как есть — токен не находился, и после выхода push приходили дальше
// (найдено на эмуляторе 2026-12-25).
func TestUnregisterDevice_EncodedToken(t *testing.T) {
	repo := newMockRepo()
	svc := notifications.NewService(repo, &mockEnqueuer{})
	const token = "d93C5m-dRg:APA91bG_x-y"
	// Без входа в контексте пустой ID — на него и регистрируем.
	if err := svc.RegisterDevice(context.Background(), uuid.Nil, token, "android"); err != nil {
		t.Fatal(err)
	}
	r := chi.NewRouter()
	notifications.NewHandler(svc).RegisterRoutes(r)

	req := httptest.NewRequest(http.MethodDelete, "/devices/"+url.PathEscape(token), nil)
	req.URL.RawPath = "/devices/" + "d93C5m-dRg%3AAPA91bG_x-y"
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d", rec.Code)
	}
	if left, _ := repo.ListDeviceTokens(context.Background(), uuid.Nil); len(left) != 0 {
		t.Fatalf("token still registered: %v", left)
	}
}
