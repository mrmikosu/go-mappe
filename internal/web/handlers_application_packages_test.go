package web

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/pdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func TestApplicationPackageDownloadsAndSentSnapshot(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	manager, err := auth.NewManager("application-package-test-secret-32-characters")
	if err != nil {
		t.Fatal(err)
	}
	server, err := New(store, manager, "test-pepper", "http://example.test", os.DirFS("../.."), os.DirFS("../../static"))
	if err != nil {
		t.Fatal(err)
	}
	handler := server.Handler()

	account := func(email string) (*models.Profile, []*http.Cookie) {
		t.Helper()
		user, err := store.CreateUser(email, "hash", "Test")
		if err != nil {
			t.Fatal(err)
		}
		p, err := store.ProfileByUserID(user.ID)
		if err != nil || p == nil {
			t.Fatalf("profile: %v", err)
		}
		return p, authCookieFor(t, manager, user)
	}
	owner, cookies := account("owner@example.test")
	other, otherCookies := account("other@example.test")
	app := &models.Application{
		ProfileID: owner.ID, Company: "Muster GmbH", Position: "Entwicklerin",
		Status: "entwurf", CoverLetter: "Guten Tag,\n\nich interessiere mich für Ihre Stelle.",
	}
	if err := store.CreateApplication(app); err != nil {
		t.Fatal(err)
	}
	attachment, err := pdf.RenderCoverLetter(pdf.CoverLetter{Subject: "Lebenslauf", Body: "Berufserfahrung"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.AbsUpload("cv.pdf"), attachment, 0o600); err != nil {
		t.Fatal(err)
	}
	doc := &models.Document{ProfileID: owner.ID, Title: "Lebenslauf", FilePath: "cv.pdf", SizeBytes: int64(len(attachment))}
	foreignDoc := &models.Document{ProfileID: other.ID, Title: "Fremde Unterlage", FilePath: "cv.pdf"}
	for _, d := range []*models.Document{doc, foreignDoc} {
		if err := store.AddDocument(d); err != nil {
			t.Fatal(err)
		}
	}

	request := func(method, path string, fields url.Values, session []*http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "http://example.test"+path, strings.NewReader(fields.Encode()))
		if method == http.MethodPost {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Origin", "http://example.test")
		}
		addCookies(req, session)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}

	path := packagePath(app.ID)
	if page := request(http.MethodGet, path, nil, cookies); page.Code != 200 || !strings.Contains(page.Body.String(), "Lebenslauf") || strings.Contains(page.Body.String(), "Fremde Unterlage") {
		t.Fatalf("package page: %d %s", page.Code, page.Body)
	}
	foreign := request(http.MethodPost, path, url.Values{"document_id": {strconv.FormatInt(foreignDoc.ID, 10)}}, cookies)
	if foreign.Code != http.StatusSeeOther || foreign.Header().Get("Location") != path {
		t.Fatalf("foreign attachment: %d %s", foreign.Code, foreign.Header().Get("Location"))
	}
	create := request(http.MethodPost, path, url.Values{
		"include_cover": {"1"},
		"document_id":   {strconv.FormatInt(doc.ID, 10), strconv.FormatInt(doc.ID, 10)},
	}, cookies)
	packages, err := store.ListApplicationPackages(app.ID, owner.ID)
	if create.Code != http.StatusSeeOther || err != nil || len(packages) != 1 {
		t.Fatalf("package create: %d %s, packages: %v, error: %v", create.Code, create.Header().Get("Location"), packages, err)
	}

	snapshot := fmt.Sprintf("%s/%d", path, packages[0].ID)
	pdfDownload := request(http.MethodGet, snapshot+"/pdf", nil, cookies)
	if pdfDownload.Code != 200 || pdfDownload.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("PDF download: %d %s", pdfDownload.Code, pdfDownload.Header().Get("Content-Type"))
	}
	if pages, err := api.PageCount(bytes.NewReader(pdfDownload.Body.Bytes()), nil); err != nil || pages != 2 {
		t.Fatalf("combined page count: %d, %v", pages, err)
	}
	zipDownload := request(http.MethodGet, snapshot+"/zip", nil, cookies)
	if zipDownload.Code != 200 {
		t.Fatalf("ZIP download: %d", zipDownload.Code)
	}
	archive, err := zip.NewReader(bytes.NewReader(zipDownload.Body.Bytes()), int64(zipDownload.Body.Len()))
	if err != nil || len(archive.File) != 2 || archive.File[0].Name != "01-Anschreiben.pdf" || archive.File[1].Name != "02-Lebenslauf.pdf" {
		t.Fatalf("ZIP entries: %v", err)
	}
	direct := request(http.MethodGet, snapshot+"/datei/1", nil, cookies)
	if direct.Code != 200 || !bytes.Equal(direct.Body.Bytes(), attachment) {
		t.Fatalf("individual PDF: %d, original differs from download", direct.Code)
	}

	for _, suffix := range []string{"/pdf", "/zip", "/datei/0"} {
		if res := request(http.MethodGet, snapshot+suffix, nil, otherCookies); res.Code != http.StatusNotFound {
			t.Fatalf("other account download %s: %d", suffix, res.Code)
		}
	}
	if res := request(http.MethodPost, snapshot+"/versendet", nil, otherCookies); res.Code != http.StatusNotFound {
		t.Fatalf("other account mark sent: %d", res.Code)
	}
	for i := 0; i < 2; i++ {
		if res := request(http.MethodPost, snapshot+"/versendet", nil, cookies); res.Code != http.StatusSeeOther {
			t.Fatalf("mark sent: %d", res.Code)
		}
	}
	app, err = store.ApplicationByID(app.ID, owner.ID)
	if err != nil || app.Status != "beworben" || app.AppliedAt == "" {
		t.Fatalf("application after sending: %+v, %v", app, err)
	}
	events, err := store.ListApplicationEvents(app.ID, owner.ID)
	if err != nil || len(events) != 1 || events[0].Kind != "package_sent" {
		t.Fatalf("sent event: %+v, %v", events, err)
	}
	if page := request(http.MethodGet, path, nil, cookies); page.Code != 200 || !strings.Contains(page.Body.String(), "Versendet") || !strings.Contains(page.Body.String(), "/datei/1") {
		t.Fatalf("sent package page: %d %s", page.Code, page.Body)
	}

	app.CoverLetter = "Ein späterer Entwurf."
	if err := store.UpdateApplication(app); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteDocument(doc.ID, owner.ID); err != nil {
		t.Fatal(err)
	}
	if res := request(http.MethodGet, snapshot+"/pdf", nil, cookies); res.Code != 200 || !bytes.Equal(res.Body.Bytes(), pdfDownload.Body.Bytes()) {
		t.Fatalf("saved PDF changed: %d", res.Code)
	}
	if res := request(http.MethodGet, snapshot+"/zip", nil, cookies); res.Code != 200 || !bytes.Equal(res.Body.Bytes(), zipDownload.Body.Bytes()) {
		t.Fatalf("saved ZIP changed: %d", res.Code)
	}

	if err := store.DeleteApplication(app.ID, owner.ID); err != nil {
		t.Fatal(err)
	}
	if res := request(http.MethodGet, snapshot+"/pdf", nil, cookies); res.Code != http.StatusNotFound {
		t.Fatalf("deleted application download: %d", res.Code)
	}
}
