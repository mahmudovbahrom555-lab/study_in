package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func seen(remote string, h map[string]string) string {
	var got string
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = remote
	for k, v := range h {
		req.Header.Set(k, v)
	}
	RealIP(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.RemoteAddr })).ServeHTTP(httptest.NewRecorder(), req)
	return got
}

func TestRealIP(t *testing.T) {
	cases := []struct {
		name, remote string
		h            map[string]string
		want         string
	}{
		// так было на проде: клиент назвался 203.0.113.77 — и ему поверили
		{"spoofed headers ignored", "172.18.0.5:41000",
			map[string]string{"True-Client-IP": "203.0.113.77", "X-Real-IP": "198.51.100.88", "X-Forwarded-For": "84.54.70.10"},
			"84.54.70.10:0"},
		{"last X-Forwarded-For entry (the one Caddy adds)", "172.18.0.5:41000",
			map[string]string{"X-Forwarded-For": "1.2.3.4, 84.54.70.10"}, "84.54.70.10:0"},
		{"not from the proxy: headers not trusted", "84.54.70.10:5555",
			map[string]string{"X-Forwarded-For": "1.2.3.4"}, "84.54.70.10:5555"},
		{"garbage header", "172.18.0.5:41000",
			map[string]string{"X-Forwarded-For": "not-an-ip"}, "172.18.0.5:41000"},
		{"no header", "127.0.0.1:9000", nil, "127.0.0.1:9000"},
	}
	for _, c := range cases {
		if got := seen(c.remote, c.h); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}
