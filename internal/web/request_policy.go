package web

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/mappe"
)

func (s *Server) requestPolicy(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		objectSource := "'none'"
		if path == "/app/kurzinfos" && r.Method == http.MethodGet {
			// The print editor embeds only its locally generated PDF blob.
			objectSource = "blob:"
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'self'; frame-ancestors 'none'; form-action 'self' https:; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; media-src 'self' blob:; object-src "+objectSource)
		if !s.trustedProxy(r) {
			r.Header.Del("X-Forwarded-Proto")
			r.Header.Del("X-Real-IP")
		}
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		if strings.HasPrefix(path, "/m/") || strings.HasPrefix(path, "/q/") {
			w.Header().Set("Cache-Control", "private, no-store")
			w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive")
		}
		if r.Method == http.MethodPost {
			if !s.acceptOrigin(r) {
				http.Error(w, "Anfrage von fremder Herkunft abgelehnt.", http.StatusForbidden)
				return
			}
			limit := postLimit(path)
			if r.ContentLength > limit {
				http.Error(w, "Anfrage zu groß.", http.StatusRequestEntityTooLarge)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, limit)
			if strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
				if err := r.ParseForm(); err != nil {
					status := http.StatusBadRequest
					var limitErr *http.MaxBytesError
					if errors.As(err, &limitErr) {
						status = http.StatusRequestEntityTooLarge
					}
					http.Error(w, "Formular zu groß oder ungültig.", status)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// postLimit returns the maximum request size for a route. Upload routes have
// explicit budgets; ordinary state-changing requests receive a small default.
func postLimit(path string) int64 {
	switch path {
	case "/api/dwell":
		return 4 << 10
	case "/app/profil/video":
		return 80 << 20
	case "/app/settings/backup":
		return 128 << 20
	case "/app/bewerbungen", "/app/bewerbungen/proof":
		return 16 << 20
	case "/app/docs":
		return 12 << 20
	case "/app/profil/photo":
		return 8 << 20
	case "/app/refs/logo", "/app/kurzinfos", "/app/kurzinfos/generate", "/app/kurzinfos/preview", "/app/kurzinfos/qr-style":
		return 5 << 20
	default:
		return 1 << 20
	}
}

func (s *Server) trustedProxy(r *http.Request) bool {
	ip := net.ParseIP(clientIP(r))
	return s.TrustLocalProxy && ip != nil && ip.IsLoopback()
}

func (s *Server) acceptOrigin(r *http.Request) bool {
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return err == nil && u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == "" &&
		u.Scheme == scheme && strings.EqualFold(u.Host, r.Host)
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.Store.DB.PingContext(ctx); err != nil {
		http.Error(w, "Datenbank nicht bereit.", 503)
		return
	}
	if err := mappe.CheckRenderer(); err != nil {
		http.Error(w, "Renderer nicht bereit.", 503)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	_, _ = io.WriteString(w, "ready")
}
