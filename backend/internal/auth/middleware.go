package auth

import (
	"net"
	"net/http"
	"strings"
)

type Config struct {
	Mode       string
	DevSubject string
	DevEmail   string
	DevDisplay string
}

func Middleware(cfg Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var p Principal
			if cfg.Mode == "dev" {
				// The development principal has access to private documents and paid inference.
				if strings.HasPrefix(r.URL.Path, "/agent.v1.") {
					host, _, _ := net.SplitHostPort(r.RemoteAddr)
					if !net.ParseIP(host).IsLoopback() {
						http.Error(w, "Development agent requires a local connection", http.StatusForbidden)
						return
					}
				}
				p = Principal{
					Subject:     cfg.DevSubject,
					Email:       cfg.DevEmail,
					DisplayName: cfg.DevDisplay,
				}
			} else {
				subject := r.Header.Get("X-Auth-Subject")
				if subject == "" {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				p = Principal{
					Subject:     subject,
					Email:       r.Header.Get("X-Auth-Email"),
					DisplayName: r.Header.Get("X-Auth-Display-Name"),
				}
			}
			p.Mode = cfg.Mode
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
		})
	}
}
