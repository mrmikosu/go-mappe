package web

import (
	"html/template"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
)

type Server struct {
	TrustLocalProxy bool
	seriesMu        sync.Mutex
	publishMu       sync.Mutex
	Store           *db.Store
	Auth            *auth.Manager
	Pepper          string
	BaseURL         string
	Templates       *template.Template
	Static          fs.FS
}

func New(store *db.Store, authMgr *auth.Manager, pepper, baseURL string, tmplFS, staticFS fs.FS) (*Server, error) {
	funcs := template.FuncMap{
		"join":        strings.Join,
		"hasPrefix":   strings.HasPrefix,
		"year":        func() int { return time.Now().Year() },
		"add":         func(a, b int) int { return a + b },
		"list":        func(values ...string) []string { return values },
		"followUpDue": isFollowUpDue,
		"slice": func(s string, a, b int) string {
			r := []rune(s)
			if a < 0 {
				a = 0
			}
			if b > len(r) {
				b = len(r)
			}
			if a >= b {
				return ""
			}
			return string(r[a:b])
		},
	}
	t, err := template.New("root").Funcs(funcs).ParseFS(tmplFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Server{
		Store: store, Auth: authMgr, Pepper: pepper, BaseURL: strings.TrimRight(baseURL, "/"),
		Templates: t, Static: staticFS,
	}, nil
}

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		return fsys
	}
	return sub
}

func (s *Server) publicBase() string {
	if cfg, err := s.Store.GetAppSettings(); err == nil && cfg != nil && strings.TrimSpace(cfg.BaseURL) != "" {
		return strings.TrimRight(cfg.BaseURL, "/")
	}
	return s.BaseURL
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(s.Static))))
	// Next mappe.ts loads webfonts from /fonts/* — mirror that path.
	mux.Handle("GET /fonts/", http.StripPrefix("/fonts/", http.FileServer(http.FS(mustSub(s.Static, "fonts")))))
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("GET /ready", s.handleReady)

	mux.HandleFunc("GET /{$}", s.handleHome)
	mux.HandleFunc("GET /login", s.handleLoginGet)
	mux.HandleFunc("POST /login", s.handleLoginPost)
	mux.HandleFunc("POST /logout", s.requireAuth(s.handleLogout))
	mux.HandleFunc("GET /impressum", s.handleImpressum)
	mux.HandleFunc("GET /datenschutz", s.handleDatenschutz)

	mux.HandleFunc("GET /app", s.requireAuth(s.handleDashboard))
	mux.HandleFunc("GET /app/profil", s.requireAuth(s.handleProfileGet))
	mux.HandleFunc("POST /app/profil", s.requireAuth(s.handleProfilePost))
	mux.HandleFunc("POST /app/profil/photo", s.requireAuth(s.handlePhotoUpload))
	mux.HandleFunc("POST /app/profil/photo/delete", s.requireAuth(s.handlePhotoDelete))
	mux.HandleFunc("POST /app/profil/video", s.requireAuth(s.handleVideoUpload))
	mux.HandleFunc("POST /app/profil/video/delete", s.requireAuth(s.handleVideoDelete))
	mux.HandleFunc("GET /app/media/photo", s.requireAuth(s.handleMediaPhoto))
	mux.HandleFunc("GET /app/media/video", s.requireAuth(s.handleMediaVideo))
	mux.HandleFunc("GET /app/media/ref/{id}", s.requireAuth(s.handleMediaRef))
	mux.HandleFunc("GET /app/media/doc/{id}", s.requireAuth(s.handleMediaDoc))
	mux.HandleFunc("GET /app/media/qr-logo", s.requireAuth(s.handleMediaQRLogo))
	mux.HandleFunc("POST /app/career", s.requireAuth(s.handleCareerAdd))
	mux.HandleFunc("POST /app/career/update", s.requireAuth(s.handleCareerUpdate))
	mux.HandleFunc("POST /app/career/delete", s.requireAuth(s.handleCareerDelete))
	mux.HandleFunc("POST /app/career/reorder", s.requireAuth(s.handleCareerReorder))
	mux.HandleFunc("POST /app/refs", s.requireAuth(s.handleRefAdd))
	mux.HandleFunc("POST /app/refs/update", s.requireAuth(s.handleRefUpdate))
	mux.HandleFunc("POST /app/refs/delete", s.requireAuth(s.handleRefDelete))
	mux.HandleFunc("POST /app/refs/logo", s.requireAuth(s.handleRefLogo))
	mux.HandleFunc("POST /app/docs", s.requireAuth(s.handleDocUpload))
	mux.HandleFunc("POST /app/docs/delete", s.requireAuth(s.handleDocDelete))
	mux.HandleFunc("POST /app/docs/rename", s.requireAuth(s.handleDocRename))
	mux.HandleFunc("POST /app/docs/reorder", s.requireAuth(s.handleDocReorder))

	mux.HandleFunc("GET /app/mappe", s.requireAuth(s.handleMappeGet))
	mux.HandleFunc("GET /app/mappe/version/{id}", s.requireAuth(s.handleMappeVersionPreview))
	mux.HandleFunc("GET /app/mappe/veroeffentlichen", s.requireAuth(s.handleMappePublishGet))
	mux.HandleFunc("POST /app/mappe/settings", s.requireAuth(s.handleMappeSettings))
	mux.HandleFunc("POST /app/mappe/preview", s.requireAuth(s.handleMappePreview))
	mux.HandleFunc("POST /app/mappe/publish", s.requireAuth(s.handlePublish))
	mux.HandleFunc("POST /app/mappe/rotate", s.requireAuth(s.handleRotate))
	mux.HandleFunc("POST /app/mappe/unpublish", s.requireAuth(s.handleUnpublish))

	mux.HandleFunc("GET /app/kurzinfos", s.requireAuth(s.handleKurzinfosGet))
	mux.HandleFunc("POST /app/kurzinfos", s.requireAuth(s.handleKurzinfoCreate))
	mux.HandleFunc("POST /app/kurzinfos/generate", s.requireAuth(s.handleKurzinfoGenerate))
	mux.HandleFunc("POST /app/kurzinfos/delete", s.requireAuth(s.handleKurzinfoDelete))
	mux.HandleFunc("GET /app/kurzinfos/{id}/pdf", s.requireAuth(s.handleKurzinfoPDF))
	mux.HandleFunc("POST /app/kurzinfos/preview", s.requireAuth(s.handleKurzinfoPreview))
	mux.HandleFunc("POST /app/kurzinfos/qr-style", s.requireAuth(s.handleQRStyleSave))

	mux.HandleFunc("GET /app/qr", s.requireAuth(s.handleQRGet))
	mux.HandleFunc("POST /app/qr", s.requireAuth(s.handleQRCreate))
	mux.HandleFunc("POST /app/qr/update", s.requireAuth(s.handleQRUpdate))
	mux.HandleFunc("POST /app/qr/delete", s.requireAuth(s.handleQRDelete))
	mux.HandleFunc("GET /app/qr/{id}/svg", s.requireAuth(s.handleQRSVG))

	mux.HandleFunc("GET /app/bewerbungen", s.requireAuth(s.handleApplicationsGet))
	mux.HandleFunc("GET /app/bewerbungen/pakete/{id}", s.requireAuth(s.handleApplicationPackageGet))
	mux.HandleFunc("POST /app/bewerbungen/pakete/{id}", s.requireAuth(s.handleApplicationPackageCreate))
	mux.HandleFunc("GET /app/bewerbungen/pakete/{id}/{package}/{format}", s.requireAuth(s.handleApplicationPackageDownload))
	mux.HandleFunc("GET /app/bewerbungen/pakete/{id}/{package}/datei/{file}", s.requireAuth(s.handleApplicationPackageDownload))
	mux.HandleFunc("POST /app/bewerbungen/pakete/{id}/{package}/versendet", s.requireAuth(s.handleApplicationPackageSent))
	mux.HandleFunc("GET /app/bewerbungen/import", s.requireAuth(s.handleJobImportGet))
	mux.HandleFunc("POST /app/bewerbungen/import", s.requireAuth(s.handleJobImportPost))
	mux.HandleFunc("POST /app/bewerbungen", s.requireAuth(s.handleApplicationCreate))
	mux.HandleFunc("POST /app/bewerbungen/update", s.requireAuth(s.handleApplicationUpdate))
	mux.HandleFunc("POST /app/bewerbungen/delete", s.requireAuth(s.handleApplicationDelete))
	mux.HandleFunc("POST /app/bewerbungen/proof", s.requireAuth(s.handleApplicationProofUpload))
	mux.HandleFunc("POST /app/bewerbungen/proof/delete", s.requireAuth(s.handleApplicationProofDelete))
	mux.HandleFunc("GET /app/bewerbungen/proof/{id}", s.requireAuth(s.handleApplicationProofView))
	mux.HandleFunc("GET /app/bewerbungen/export.csv", s.requireAuth(s.handleApplicationsCSV))
	mux.HandleFunc("GET /app/bewerbungen/export-all.csv", s.requireAuth(s.handleApplicationsAllCSV))
	mux.HandleFunc("GET /app/bewerbungen/vorlagen", s.requireAuth(s.handleApplicationTemplatesGet))
	mux.HandleFunc("POST /app/bewerbungen/vorlagen", s.requireAuth(s.handleApplicationTemplateCreate))
	mux.HandleFunc("POST /app/bewerbungen/vorlagen/update", s.requireAuth(s.handleApplicationTemplateUpdate))
	mux.HandleFunc("POST /app/bewerbungen/vorlagen/delete", s.requireAuth(s.handleApplicationTemplateDelete))
	mux.HandleFunc("GET /app/bewerbungen/kalender", s.requireAuth(s.handleApplicationCalendarGet))
	mux.HandleFunc("GET /app/bewerbungen/kalender.ics", s.requireAuth(s.handleApplicationCalendarICS))
	mux.HandleFunc("GET /app/bewerbungen/medien", s.requireAuth(s.handleApplicationMediaGet))

	mux.HandleFunc("GET /app/analytics", s.requireAuth(s.handleAnalytics))
	mux.HandleFunc("GET /app/analytics/export.csv", s.requireAuth(s.handleAnalyticsCSV))
	mux.HandleFunc("GET /app/analytics/export-sessions.csv", s.requireAuth(s.handleAnalyticsSessionsCSV))
	mux.HandleFunc("GET /app/analytics/export-events.csv", s.requireAuth(s.handleAnalyticsEventsCSV))
	mux.HandleFunc("GET /app/settings", s.requireAuth(s.handleSettingsGet))
	mux.HandleFunc("POST /app/settings/password", s.requireAuth(s.handlePasswordPost))
	mux.HandleFunc("POST /app/settings/account", s.requireAuth(s.handleAccountPost))
	mux.HandleFunc("POST /app/settings/logout-all", s.requireAuth(s.handleLogoutAll))
	mux.HandleFunc("POST /app/settings/onboarding", s.requireAuth(s.handleOnboarding))
	mux.HandleFunc("POST /app/settings/base-url", s.requireAuth(s.handleBaseURL))
	mux.HandleFunc("GET /app/settings/backup", s.requireAuth(s.handleBackupExport))
	mux.HandleFunc("POST /app/settings/backup", s.requireAuth(s.handleBackupImport))

	mux.HandleFunc("GET /m/{token}", s.handlePublicMappe)
	mux.HandleFunc("GET /m/{token}/photo", s.handlePublicPhoto)
	mux.HandleFunc("GET /m/{token}/video", s.handlePublicVideo)
	mux.HandleFunc("GET /m/{token}/doc/{id}", s.handlePublicDoc)
	mux.HandleFunc("GET /m/{token}/ref/{id}", s.handlePublicRef)
	mux.HandleFunc("GET /m/{token}/vcard", s.handlePublicVCard)
	mux.HandleFunc("GET /q/{token}", s.handleQRRedirect)
	mux.HandleFunc("POST /api/dwell", s.handleDwell)

	return s.requestPolicy(mux)
}

type ctxKey int

const userKey ctxKey = 1

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, _ := s.Auth.SessionFromRequest(r)
		if sess == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		u, err := s.Store.UserByID(sess.UserID)
		if err != nil || u == nil || u.SessionVersion != sess.SessionVersion {
			s.Auth.ClearSession(w)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost && strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			if err := r.ParseMultipartForm(2 << 20); err != nil {
				if r.MultipartForm != nil {
					_ = r.MultipartForm.RemoveAll()
				}
				http.Error(w, "Upload zu groß oder ungültig.", http.StatusRequestEntityTooLarge)
				return
			}
			defer r.MultipartForm.RemoveAll()
		}

		r = r.WithContext(withUser(r.Context(), u))
		next(w, r)
	}
}
