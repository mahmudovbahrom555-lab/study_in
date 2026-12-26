package middleware

import (
	"net"
	"net/http"
	"strings"
)

// RealIP — адрес клиента для лимитов, журнала согласий и логов.
//
// Перед API стоит только Caddy: он сам ставит X-Forwarded-For с настоящим
// адресом (присланный клиентом не принимает). Поэтому X-Forwarded-For
// читается, только если запрос пришёл из внутренней сети (от Caddy), и берётся
// последний адрес в нём. True-Client-IP и X-Real-IP не читаются никогда:
// chi.RealIP брал их, и клиент мог назваться любым IP (проверено на проде
// 2026-12-26 — лимиты по IP обходились).
func RealIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ip := forwardedFor(r); ip != "" {
			r.RemoteAddr = net.JoinHostPort(ip, "0")
		}
		next.ServeHTTP(w, r)
	})
}

func forwardedFor(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer := net.ParseIP(host)
	if peer == nil || (!peer.IsLoopback() && !peer.IsPrivate()) {
		return "" // пришёл не от прокси — его заголовкам не верим
	}
	xff := r.Header.Values("X-Forwarded-For")
	if len(xff) == 0 {
		return ""
	}
	parts := strings.Split(xff[len(xff)-1], ",")
	ip := net.ParseIP(strings.TrimSpace(parts[len(parts)-1]))
	if ip == nil {
		return ""
	}
	return ip.String()
}
