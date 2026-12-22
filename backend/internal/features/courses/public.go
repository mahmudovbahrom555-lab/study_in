package courses

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/pkg/response"
)

// Публичная проверка сертификата по QR — без входа: страница и PDF по номеру.
// Номер случайный, поэтому перебором имена учеников не собрать.

// RegisterPublicRoutes — маршруты без авторизации.
func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/certificates/{number}", h.checkPage)
	r.Get("/certificates/{number}/pdf", h.certificatePDF)
}

// verifyURL — адрес страницы проверки (его кодирует QR) по запросу,
// пришедшему через Caddy.
func verifyURL(r *http.Request, number string) string {
	scheme := "https"
	if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
		scheme = p
	} else if r.TLS == nil {
		scheme = "http"
	}
	return scheme + "://" + r.Host + "/api/v1/certificates/" + number
}

func (h *Handler) byNumber(w http.ResponseWriter, r *http.Request) (*domain.Certificate, bool) {
	number := strings.ToUpper(strings.TrimSpace(chi.URLParam(r, "number")))
	c, err := h.svc.CertificateByNumber(r.Context(), number)
	if err != nil {
		response.Error(w, err)
		return nil, false
	}
	if c == nil {
		http.Error(w, "Sertifikat topilmadi / Сертификат не найден", http.StatusNotFound)
		return nil, false
	}
	return c, true
}

var checkTmpl = template.Must(template.New("check").Parse(`<!doctype html>
<html lang="uz"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex">
<title>{{.Number}} — MaMu Learn</title>
<style>body{font-family:system-ui,sans-serif;max-width:560px;margin:40px auto;padding:0 16px;color:#111827}
.ok{color:#15803d;font-weight:600}dt{color:#6b7280;margin-top:12px}dd{margin:2px 0 0;font-size:18px}
small{color:#6b7280}</style></head><body>
<p class="ok">✓ Sertifikat haqiqiy / Сертификат действителен</p>
<h1>№ {{.Number}}</h1>
<dl>
<dt>F.I.Sh. / ФИО</dt><dd>{{.StudentName}}</dd>
<dt>Kurs / Курс</dt><dd>{{.CourseTitle}}</dd>
<dt>Guruh / Группа</dt><dd>{{.GroupName}}</dd>
<dt>O‘qituvchi / Преподаватель</dt><dd>{{.TeacherName}}</dd>
<dt>Sana / Дата</dt><dd>{{.IssuedAt.Format "02.01.2006"}}</dd>
</dl>
<p><a href="{{.PDF}}">PDF</a></p>
<p><small>Nazariy kurs tugaganini tasdiqlaydi; texnikani boshqarish guvohnomasi emas.<br>
Подтверждает прохождение теоретического курса; не является удостоверением на право управления техникой.</small></p>
</body></html>`))

// GET /certificates/{number} — страница проверки (её открывает QR).
func (h *Handler) checkPage(w http.ResponseWriter, r *http.Request) {
	c, ok := h.byNumber(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = checkTmpl.Execute(w, struct {
		*domain.Certificate
		PDF string
	}{c, verifyURL(r, c.Number) + "/pdf"})
}

// GET /certificates/{number}/pdf — сам сертификат.
func (h *Handler) certificatePDF(w http.ResponseWriter, r *http.Request) {
	c, ok := h.byNumber(w, r)
	if !ok {
		return
	}
	pdf, err := CertificatePDF(c, verifyURL(r, c.Number))
	if err != nil {
		response.Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="`+c.Number+`.pdf"`)
	_, _ = w.Write(pdf)
}
