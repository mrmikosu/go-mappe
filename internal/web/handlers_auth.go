package web

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
)

var loginAttempts sync.Map // ip -> []time.Time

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

func (s *Server) handleLoginPost(w http.ResponseWriter, r *http.Request) {
	ip := r.RemoteAddr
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
	_ = s.Auth.SetSession(w, u.ID, u.SessionVersion)
	http.Redirect(w, r, "/app", http.StatusSeeOther)
}

func allowLogin(ip string) bool {
	now := time.Now()
	v, _ := loginAttempts.LoadOrStore(ip, []time.Time{})
	times := v.([]time.Time)
	var recent []time.Time
	for _, t := range times {
		if now.Sub(t) < 15*time.Minute {
			recent = append(recent, t)
		}
	}
	if len(recent) >= 20 {
		loginAttempts.Store(ip, recent)
		return false
	}
	recent = append(recent, now)
	loginAttempts.Store(ip, recent)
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
