package web

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func (s *Server) currentUser(r *http.Request) *models.User {
	return userFrom(r.Context())
}

func (s *Server) render(w http.ResponseWriter, name string, data any) {
	var html bytes.Buffer
	if err := s.Templates.ExecuteTemplate(&html, name, data); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "Die Seite konnte nicht geladen werden.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = html.WriteTo(w)
}

func (s *Server) page(w http.ResponseWriter, r *http.Request, name string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	data["Path"] = r.URL.Path
	data["BaseURL"] = s.publicBase()
	if _, ok := data["Flash"]; !ok {
		data["Flash"] = s.takeFlash(w, r)
	}
	if _, ok := data["User"]; !ok {
		if u := s.currentUser(r); u != nil {
			data["User"] = u
		}
	}
	s.render(w, name, data)
}

func fmtDuration(ms int) string {
	if ms < 1000 {
		return "< 1 s"
	}
	sec := ms / 1000
	if sec < 60 {
		return strconv.Itoa(sec) + " s"
	}
	return strconv.Itoa(sec/60) + " min " + strconv.Itoa(sec%60) + " s"
}

func (s *Server) flashRedirect(w http.ResponseWriter, r *http.Request, path, msg string) {
	http.SetCookie(w, &http.Cookie{Name: "mw_flash", Value: url.QueryEscape(msg), Path: "/", MaxAge: 60})
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func (s *Server) takeFlash(w http.ResponseWriter, r *http.Request) string {
	c, err := r.Cookie("mw_flash")
	if err != nil {
		return ""
	}
	http.SetCookie(w, &http.Cookie{Name: "mw_flash", Value: "", Path: "/", MaxAge: -1})
	msg, err := url.QueryUnescape(c.Value)
	if err != nil {
		return c.Value
	}
	return msg
}

func parseSkills(raw string) []string {
	var skills []string
	if raw == "" {
		return skills
	}
	_ = json.Unmarshal([]byte(raw), &skills)
	return skills
}

func splitSkills(raw string) []string {
	parts := strings.Split(raw, ",")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func deviceType(ua string) string {
	ua = strings.ToLower(ua)
	switch {
	case strings.Contains(ua, "ipad") || strings.Contains(ua, "tablet"):
		return "tablet"
	case strings.Contains(ua, "mobi") || strings.Contains(ua, "iphone") || strings.Contains(ua, "android"):
		return "mobile"
	default:
		return "desktop"
	}
}
