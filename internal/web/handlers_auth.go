package web

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
)

type requestLimiter struct {
	sync.Mutex
	entries map[string][]time.Time
	pruneAt time.Time
}

var loginAttempts = requestLimiter{entries: make(map[string][]time.Time)}
var dwellAttempts = requestLimiter{entries: make(map[string][]time.Time)}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	if sess, _ := s.Auth.SessionFromRequest(r); sess != nil {
		http.Redirect(w, r, "/app", http.StatusSeeOther)
		return
	}
	s.render(w, "landing.html", map[string]any{})
}

func (s *Server) handleLoginGet(w http.ResponseWriter, r *http.Request) {
	s.render(w, "login.html", map[string]any{"Error": "", "Flash": s.takeFlash(w, r)})
}

func clientIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr)); err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func (s *Server) requestIP(r *http.Request) string {
	if real := net.ParseIP(r.Header.Get("X-Real-IP")); s.trustedProxy(r) && real != nil {
		return real.String()
	}
	return clientIP(r)
}

func (s *Server) handleLoginPost(w http.ResponseWriter, r *http.Request) {
	ip := s.requestIP(r)
	if !allowLogin(ip) {
		s.render(w, "login.html", map[string]any{"Error": "Zu viele Versuche. Bitte kurz warten.", "Email": ""})
		return
	}
	_ = r.ParseForm()
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	u, err := s.Store.UserByEmail(email)
	if err != nil || u == nil || !auth.CheckPassword(u.PasswordHash, password) {
		s.render(w, "login.html", map[string]any{"Error": "E-Mail oder Passwort ungültig.", "Email": email})
		return
	}
	_ = s.Auth.SetSessionForRequest(w, r, u.ID, u.SessionVersion)
	http.Redirect(w, r, "/app", http.StatusSeeOther)
}

func allowLogin(ip string) bool {
	return loginAttempts.allow(ip, 20, 15*time.Minute)
}
func (lim *requestLimiter) allow(ip string, capacity int, window time.Duration) bool {
	now := time.Now()
	lim.Lock()
	defer lim.Unlock()
	if now.After(lim.pruneAt) {
		for k, attempts := range lim.entries {
			if now.Sub(attempts[len(attempts)-1]) >= window {
				delete(lim.entries, k)
			}
		}
		lim.pruneAt = now.Add(time.Minute)
	}
	attempts := lim.entries[ip]
	for len(attempts) > 0 && now.Sub(attempts[0]) >= window {
		attempts = attempts[1:]
	}
	if len(attempts) >= capacity {
		return false
	}
	lim.entries[ip] = append(attempts, now)
	return true
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.Auth.ClearSession(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) handleImpressum(w http.ResponseWriter, r *http.Request) {
	s.render(w, "legal.html", map[string]any{"Title": "Impressum", "Kind": "impressum"})
}

func (s *Server) handleDatenschutz(w http.ResponseWriter, r *http.Request) {
	s.render(w, "legal.html", map[string]any{"Title": "Datenschutz", "Kind": "datenschutz"})
}
