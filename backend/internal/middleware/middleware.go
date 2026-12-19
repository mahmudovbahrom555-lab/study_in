// Package middleware содержит HTTP middleware: логирование, авторизация,
// rate limiting, recovery, CORS.
package middleware

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/monitoring"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/pkg/response"
)

// Logging middleware пишет в лог каждый HTTP запрос со статусом и длительностью.
func Logging(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			next.ServeHTTP(ww, r)

			log.Info("http request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", ww.Status()),
				slog.Int("bytes", ww.BytesWritten()),
				slog.Duration("duration", time.Since(start)),
				slog.String("remote", r.RemoteAddr),
			)
		})
	}
}

// MaxJSONBody — предел тела обычного запроса. Загрузки (multipart) ставят
// свой предел сами — по размеру файла.
const MaxJSONBody = 1 << 20

// LimitBody не даёт прислать тело больше MaxJSONBody: без него один запрос
// мог занять сколько угодно памяти сервера. Multipart пропускает — у
// обработчиков загрузки свои лимиты (MaxBytesReader).
func LimitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			r.Body = http.MaxBytesReader(w, r.Body, MaxJSONBody)
		}
		next.ServeHTTP(w, r)
	})
}

// Recovery middleware ловит панику и возвращает 500 вместо падения сервера.
func Recovery(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					log.Error("panic recovered",
						slog.Any("error", rec),
						slog.String("path", r.URL.Path),
					)
					monitoring.ReportPanic(r, rec)
					response.Error(w, domain.ErrInternal)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
