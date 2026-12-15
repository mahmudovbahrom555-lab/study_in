package middleware_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/middleware"
)

// readAll — обработчик, который читает всё тело и отвечает 413, если оно
// оказалось больше предела.
var readAll = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	if _, err := io.ReadAll(r.Body); err != nil {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		return
	}
	w.WriteHeader(http.StatusOK)
})

func send(contentType string, size int) int {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Repeat("a", size)))
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	middleware.LimitBody(readAll).ServeHTTP(rec, req)
	return rec.Code
}

func TestLimitBody(t *testing.T) {
	if got := send("application/json", middleware.MaxJSONBody); got != http.StatusOK {
		t.Errorf("JSON at the limit: %d", got)
	}
	if got := send("application/json", middleware.MaxJSONBody+1); got != http.StatusRequestEntityTooLarge {
		t.Errorf("JSON over the limit: %d", got)
	}
	// Загрузки ограничивают свои обработчики — общий предел их не режет.
	if got := send("multipart/form-data; boundary=x", 2*middleware.MaxJSONBody); got != http.StatusOK {
		t.Errorf("multipart: %d", got)
	}
}
