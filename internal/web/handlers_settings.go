package web

import (
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/backup"
)

func (s *Server) handleSettingsGet(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	cfg, _ := s.Store.GetAppSettings()
	s.page(w, r, "settings.html", map[string]any{
		"User": u, "AppSettings": cfg,
	})
}

func (s *Server) handlePasswordPost(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	_ = r.ParseForm()
	cur := r.FormValue("current_password")
	nw := r.FormValue("new_password")
	if !auth.CheckPassword(u.PasswordHash, cur) {
		s.flashRedirect(w, r, "/app/settings", "Aktuelles Passwort falsch.")
		return
	}
	if len(nw) < 10 {
		s.flashRedirect(w, r, "/app/settings", "Neues Passwort mind. 10 Zeichen.")
		return
	}
	hash, err := auth.HashPassword(nw)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	_ = s.Store.UpdatePassword(u.ID, hash)
	u2, _ := s.Store.UserByID(u.ID)
	_ = s.Auth.SetSession(w, u2.ID, u2.SessionVersion)
	s.flashRedirect(w, r, "/app/settings", "Passwort geändert.")
}

func (s *Server) handleAccountPost(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	_ = r.ParseForm()
	name := strings.TrimSpace(r.FormValue("display_name"))
	if name == "" {
		s.flashRedirect(w, r, "/app/settings", "Name erforderlich.")
		return
	}
	_ = s.Store.UpdateDisplayName(u.ID, name)
	s.flashRedirect(w, r, "/app/settings", "Konto aktualisiert.")
}

func (s *Server) handleLogoutAll(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	_ = s.Store.BumpSession(u.ID)
	s.Auth.ClearSession(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) handleOnboarding(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	_ = r.ParseForm()
	switch r.FormValue("action") {
	case "complete":
		_ = s.Store.CompleteOnboarding(u.ID)
		s.flashRedirect(w, r, "/app", "Willkommen — Onboarding erledigt.")
	case "reset":
		_ = s.Store.ResetOnboarding(u.ID)
		s.flashRedirect(w, r, "/app/settings", "Onboarding zurückgesetzt.")
	default:
		s.flashRedirect(w, r, "/app", "")
	}
}

func (s *Server) handleBaseURL(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	if !u.IsAdmin {
		s.flashRedirect(w, r, "/app/settings", "Nur Admin.")
		return
	}
	_ = r.ParseForm()
	url := strings.TrimRight(strings.TrimSpace(r.FormValue("base_url")), "/")
	_ = s.Store.SetAppBaseURL(url, u.ID)
	s.flashRedirect(w, r, "/app/settings", "Basis-URL gespeichert.")
}

func (s *Server) handleBackupExport(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="mappenwerk-backup.zip"`)
	if err := backup.Export(s.Store, u.ID, w); err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func (s *Server) handleBackupImport(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	if err := r.ParseMultipartForm(120 << 20); err != nil {
		http.Error(w, "Upload zu groß", 400)
		return
	}
	file, _, err := r.FormFile("backup")
	if err != nil {
		s.flashRedirect(w, r, "/app/settings", "Keine Datei.")
		return
	}
	defer file.Close()
	tmp, err := os.CreateTemp("", "mw-backup-*.zip")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	n, err := io.Copy(tmp, file)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	confirm := r.FormValue("confirm") == "1"
	f, err := os.Open(tmp.Name())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer f.Close()
	meta, err := backup.Import(s.Store, u.ID, f, n, confirm)
	if err != nil {
		s.flashRedirect(w, r, "/app/settings", "Import fehlgeschlagen: "+err.Error())
		return
	}
	if !confirm {
		s.flashRedirect(w, r, "/app/settings", "Vorschau OK ("+meta.Exported+") — erneut mit Bestätigung hochladen.")
		return
	}
	_ = time.Now()
	s.flashRedirect(w, r, "/app/settings", "Backup importiert.")
}
