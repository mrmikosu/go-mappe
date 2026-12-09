package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func TestWorkspaceReleaseSmoke(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	manager, err := auth.NewManager("workspace-smoke-test-secret-at-least-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	const email, password = "release@example.test", "workspace-smoke-test-password"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	user, err := store.CreateUser(email, hash, "Release-Test")
	if err != nil {
		t.Fatal(err)
	}
	profile, err := store.ProfileByUserID(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"beworben", "zurueckgezogen"} {
		app := &models.Application{
			ProfileID: profile.ID, Company: "Musterfirma", Position: "Entwicklung",
			Status: status, AppliedAt: "2020-01-01", FollowUpAt: "2020-01-02",
		}
		if err := store.CreateApplication(app); err != nil {
			t.Fatal(err)
		}
	}
	server, err := New(store, manager, "test-pepper", "http://example.test", os.DirFS("../.."), os.DirFS("../../static"))
	if err != nil {
		t.Fatal(err)
	}
	handler := server.Handler()
	var cookies []*http.Cookie
	request := func(method, path string, fields url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "http://example.test"+path, strings.NewReader(fields.Encode()))
		if method == http.MethodPost {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Origin", "http://example.test")
		}
		addCookies(req, cookies)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	login := request(http.MethodPost, "/login", url.Values{"email": {email}, "password": {password}})
	if login.Code != http.StatusSeeOther || login.Header().Get("Location") != "/app" {
		t.Fatalf("login: %d %s", login.Code, login.Header().Get("Location"))
	}
	cookies = login.Result().Cookies()

	for _, page := range []struct{ path, marker string }{
		{"/app", "Fällige Termine ansehen"},
		{"/app/profil", `id="profile-main-form"`},
		{"/app/mappe", `formaction="/app/mappe/preview"`},
		{"/app/bewerbungen", `data-kanban-column="zurueckgezogen"`},
		{"/app/bewerbungen/kalender", "</main>"},
		{"/app/bewerbungen/vorlagen", "</main>"},
		{"/app/bewerbungen/medien", "</main>"},
		{"/app/bewerbungen/import", "</main>"},
		{"/app/kurzinfos", `id="card-preview"`},
		{"/app/qr", "</main>"},
		{"/app/analytics", "</main>"},
		{"/app/settings", "Dunkelmodus"},
	} {
		t.Run(page.path, func(t *testing.T) {
			rec := request(http.MethodGet, page.path, nil)
			body := rec.Body.String()
			if rec.Code != http.StatusOK || !strings.Contains(body, page.marker) || !strings.Contains(body, "</html>") {
				t.Fatalf("incomplete page (HTTP %d), expected %q", rec.Code, page.marker)
			}
			objectPolicy := "object-src 'none'"
			if page.path == "/app/kurzinfos" {
				objectPolicy = "object-src blob:"
			}
			if policy := rec.Header().Get("Content-Security-Policy"); !strings.Contains(policy, objectPolicy) {
				t.Errorf("expected %q in CSP, got %q", objectPolicy, policy)
			}
			if page.path == "/app/bewerbungen" {
				_, pipeline, _ := strings.Cut(body, `id="app-kanban-wrap"`)
				if !strings.Contains(pipeline, `data-due="1"`) || !strings.Contains(pipeline, `data-kanban-card data-status="zurueckgezogen"`) {
					t.Error("pipeline is missing due or withdrawn applications")
				}
			}
		})
	}
	pdf := request(http.MethodPost, "/app/kurzinfos/preview", url.Values{
		"series_design": {"1"}, "qr_fg": {"#000000"}, "qr_bg": {"#ffffff"},
	})
	if pdf.Code != http.StatusOK || pdf.Header().Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(pdf.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("print preview: HTTP %d (%s)", pdf.Code, pdf.Header().Get("Content-Type"))
	}
	preview := request(http.MethodPost, "/app/mappe/preview", url.Values{"template": {"classic"}})
	if preview.Code != http.StatusOK || !strings.Contains(preview.Body.String(), "</html>") {
		t.Fatalf("portfolio preview: HTTP %d", preview.Code)
	}
	for _, path := range []string{"/health", "/ready", "/static/css/app.css", "/static/js/kurzinfos.js"} {
		if rec := request(http.MethodGet, path, nil); rec.Code != http.StatusOK || rec.Body.Len() == 0 {
			t.Errorf("%s: HTTP %d, %d bytes", path, rec.Code, rec.Body.Len())
		}
	}
}
