package web

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func TestPublicDocAndDwellAttributeQRCode(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer store.Close()

	pepper := "test-pepper-value"
	authMgr, err := auth.NewManager("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("auth.NewManager: %v", err)
	}
	srv := &Server{
		Store:   store,
		Auth:    authMgr,
		Pepper:  pepper,
		BaseURL: "http://localhost",
		Static:  fstest.MapFS{},
	}
	h := srv.Handler()

	// Create primary user, profile, document, publication, and QR code.
	u, err := store.CreateUser("alice@example.com", "hash", "Alice")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	prof, err := store.ProfileByUserID(u.ID)
	if err != nil {
		t.Fatalf("ProfileByUserID: %v", err)
	}
	pdfAbs := filepath.Join(store.UploadDir, "cv.pdf")
	if err := os.WriteFile(pdfAbs, []byte("%PDF-1.4 test"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	doc := &models.Document{ProfileID: prof.ID, Title: "Lebenslauf", FilePath: "cv.pdf"}
	if err := store.AddDocument(doc); err != nil {
		t.Fatalf("AddDocument: %v", err)
	}
	pubToken := "pub-token-alice"
	pub, err := store.UpsertPublication(prof.ID, pubToken, auth.HashToken(pepper, pubToken), models.MappeSnapshot{FirstName: "Alice", Documents: []models.DocSnap{{ID: doc.ID, Title: doc.Title}}}, "")
	if err != nil {
		t.Fatalf("UpsertPublication: %v", err)
	}
	publishedDocs := filepath.Join(srv.snapshotDir(pubToken), "docs")
	if err := os.MkdirAll(publishedDocs, 0700); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(pdfAbs, filepath.Join(publishedDocs, strconv.FormatInt(doc.ID, 10)+".pdf")); err != nil {
		t.Fatal(err)
	}
	qrToken := "qr-token-alice-1"
	qr := &models.QrCode{
		ProfileID:     prof.ID,
		PublicationID: pub.ID,
		TokenHash:     auth.HashToken(pepper, qrToken),
		PublicToken:   qrToken,
		CopyCode:      "ALICE-01",
		CopyIndex:     1,
		Label:         "Karte 1",
		Status:        "active",
	}
	if err := store.CreateQR(qr); err != nil {
		t.Fatalf("CreateQR: %v", err)
	}

	// Create a second user + QR to verify cross-profile QR tokens are ignored.
	u2, err := store.CreateUser("bob@example.com", "hash", "Bob")
	if err != nil {
		t.Fatalf("CreateUser(bob): %v", err)
	}
	prof2, _ := store.ProfileByUserID(u2.ID)
	pub2Token := "pub-token-bob"
	pub2, err := store.UpsertPublication(prof2.ID, pub2Token, auth.HashToken(pepper, pub2Token), models.MappeSnapshot{FirstName: "Bob"}, "")
	if err != nil {
		t.Fatalf("UpsertPublication(bob): %v", err)
	}
	foreignQRToken := "qr-token-bob-1"
	if err := store.CreateQR(&models.QrCode{
		ProfileID:     prof2.ID,
		PublicationID: pub2.ID,
		TokenHash:     auth.HashToken(pepper, foreignQRToken),
		PublicToken:   foreignQRToken,
		Label:         "Bob Karte",
		Status:        "active",
	}); err != nil {
		t.Fatalf("CreateQR(bob): %v", err)
	}

	docPath := "/m/" + pubToken + "/doc/" + strconv.FormatInt(doc.ID, 10)

	// 1. Inline view with Alice's QR token.
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, docPath+"?qr="+qrToken, nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("inline doc status = %d, want 200", rr.Code)
	}

	// 2. Download with Alice's QR token.
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, docPath+"?download=1&qr="+qrToken, nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("download doc status = %d, want 200", rr.Code)
	}

	// 3. View with foreign QR token must NOT be attributed to Bob's QR or Alice's QR.
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, docPath+"?qr="+foreignQRToken, nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("foreign qr doc status = %d, want 200", rr.Code)
	}

	// 4. Dwell beacon with Alice's QR token.
	dwellReq := httptest.NewRequest(http.MethodPost, "/api/dwell", bytes.NewBufferString(`{"publicationToken":"`+pubToken+`","visitorSession":"vis-1","activeMsDelta":5000,"qrToken":"`+qrToken+`"}`))
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, dwellReq)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("dwell status = %d, want 204", rr.Code)
	}

	bundle, err := store.AnalyticsBundleFiltered(prof.ID, "all", qr.ID)
	if err != nil {
		t.Fatalf("AnalyticsBundleFiltered: %v", err)
	}
	if bundle.DocViews != 1 || bundle.DocDownloads != 1 || bundle.DocClicks != 2 {
		t.Fatalf("got doc views=%d downloads=%d clicks=%d, want 1/1/2", bundle.DocViews, bundle.DocDownloads, bundle.DocClicks)
	}
	if len(bundle.QRs) != 1 || bundle.QRs[0].DocClicks != 2 || bundle.QRs[0].SessionCount != 1 {
		t.Fatalf("unexpected QR analytics row: %+v", bundle.QRs)
	}

	// Verify overall profile analytics includes the unattributed foreign-QR hit (total = 3),
	// while Bob's QR analytics remains empty.
	allBundle, err := store.AnalyticsBundleFiltered(prof.ID, "all", 0)
	if err != nil {
		t.Fatalf("AnalyticsBundleFiltered(all): %v", err)
	}
	if allBundle.DocClicks != 3 {
		t.Fatalf("allBundle.DocClicks = %d, want 3", allBundle.DocClicks)
	}
	bobBundle, err := store.AnalyticsBundleFiltered(prof2.ID, "all", 0)
	if err != nil {
		t.Fatalf("AnalyticsBundleFiltered(bob): %v", err)
	}
	if bobBundle.DocClicks != 0 {
		t.Fatalf("bobBundle.DocClicks = %d, want 0", bobBundle.DocClicks)
	}
}

func TestDwellEndedVCardUnpublishRateLimitAndSecurity(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer store.Close()

	pepper := "test-pepper-value"
	authMgr, err := auth.NewManager("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("auth.NewManager: %v", err)
	}
	srv := &Server{
		Store:   store,
		Auth:    authMgr,
		Pepper:  pepper,
		BaseURL: "http://localhost",
		Static:  fstest.MapFS{},
	}
	h := srv.Handler()

	u, err := store.CreateUser("alice@example.com", "hash", "Alice")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	prof, _ := store.ProfileByUserID(u.ID)
	pubToken := "pub-token-test"
	snap := models.MappeSnapshot{
		FirstName: "Alice", LastName: "Muster", Email: "alice@example.com",
		Headline: "Lead; Product, Ops", Street: "Musterstr. 1", PostalCode: "10115", City: "Berlin", Country: "DE",
	}
	pub, err := store.UpsertPublication(prof.ID, pubToken, auth.HashToken(pepper, pubToken), snap, "")
	if err != nil {
		t.Fatalf("UpsertPublication: %v", err)
	}

	// 1. vCard includes escaped fields and ADR line.
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/m/"+pubToken+"/vcard", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("vcard status = %d, want 200", rr.Code)
	}
	vcf := rr.Body.String()
	if !strings.Contains(vcf, `TITLE:Lead\; Product\, Ops`) || !strings.Contains(vcf, `ADR;TYPE=HOME:;;Musterstr. 1;Berlin;;10115;DE`) {
		t.Fatalf("unexpected vcard content:\n%s", vcf)
	}

	// 2. Dwell with ended=true closes the session so a second visit opens a new session.
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/dwell", bytes.NewBufferString(`{"publicationToken":"`+pubToken+`","visitorSession":"vis-1","activeMsDelta":4000,"ended":true}`)))
	if rr.Code != http.StatusNoContent {
		t.Fatalf("dwell 1 status = %d", rr.Code)
	}
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/dwell", bytes.NewBufferString(`{"publicationToken":"`+pubToken+`","visitorSession":"vis-1","activeMsDelta":2000,"ended":false}`)))
	if rr.Code != http.StatusNoContent {
		t.Fatalf("dwell 2 status = %d", rr.Code)
	}
	var sessCount int
	if err := store.DB.QueryRow(`SELECT COUNT(*) FROM page_sessions WHERE publication_id=?`, pub.ID).Scan(&sessCount); err != nil {
		t.Fatal(err)
	}
	if sessCount != 2 {
		t.Fatalf("page_sessions count = %d, want 2", sessCount)
	}

	// 3. clientIP strips ephemeral port for rate limiting.
	reqA := httptest.NewRequest(http.MethodPost, "/login", nil)
	reqA.RemoteAddr = "203.0.113.9:44100"
	reqB := httptest.NewRequest(http.MethodPost, "/login", nil)
	reqB.RemoteAddr = "203.0.113.9:55200"
	if clientIP(reqA) != "203.0.113.9" || clientIP(reqA) != clientIP(reqB) {
		t.Fatalf("clientIP mismatch: %q vs %q", clientIP(reqA), clientIP(reqB))
	}

	// 4. handleRefLogo rejects SVG/HTML upload.
	ref := &models.Reference{ProfileID: prof.ID, Name: "Ref GmbH"}
	if err := store.AddReference(ref); err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("id", strconv.FormatInt(ref.ID, 10))
	fw, _ := mw.CreateFormFile("logo", "evil.svg")
	_, _ = fw.Write([]byte(`<svg onload="alert(1)"></svg>`))
	_ = mw.Close()

	rec := httptest.NewRecorder()
	_ = authMgr.SetSession(rec, u.ID, u.SessionVersion)
	reqLogo := httptest.NewRequest(http.MethodPost, "/app/refs/logo", &body)
	reqLogo.Header.Set("Content-Type", mw.FormDataContentType())
	for _, c := range rec.Result().Cookies() {
		reqLogo.AddCookie(c)
	}
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, reqLogo)
	updatedRef, _ := store.ReferenceByID(ref.ID, prof.ID)
	if updatedRef.LogoPath != "" {
		t.Fatalf("expected SVG logo to be rejected, got LogoPath=%q", updatedRef.LogoPath)
	}

	// 5. DeleteShortCard cleans up linked QR codes and SVG files.
	sc := &models.ShortCard{ProfileID: prof.ID, PublicationID: pub.ID, Title: "TestSerie", PrintSize: "a6", PrintLayout: "a4_sheet", PrintMode: "color", TemplateID: "color_editorial", Quantity: 1}
	if err := store.CreateShortCard(sc); err != nil {
		t.Fatal(err)
	}
	svgAbs := filepath.Join(store.UploadDir, "test.svg")
	_ = os.WriteFile(svgAbs, []byte("<svg/>"), 0o644)
	if err := store.CreateQR(&models.QrCode{
		ProfileID: prof.ID, PublicationID: pub.ID, ShortCardID: sc.ID,
		TokenHash: auth.HashToken(pepper, "qr-sc-1"), PublicToken: "qr-sc-1", Status: "active", SVGPath: "test.svg",
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteShortCard(sc.ID, prof.ID); err != nil {
		t.Fatalf("DeleteShortCard: %v", err)
	}
	var qrLeft int
	_ = store.DB.QueryRow(`SELECT COUNT(*) FROM qr_codes WHERE short_card_id=?`, sc.ID).Scan(&qrLeft)
	if qrLeft != 0 {
		t.Fatalf("expected 0 orphan QR codes after DeleteShortCard, got %d", qrLeft)
	}
	if _, err := os.Stat(svgAbs); !os.IsNotExist(err) {
		t.Fatalf("expected SVG file to be removed after DeleteShortCard")
	}

	// 6. Unpublish retires active publication and makes /m/{token} return 410.
	reqUnpub := httptest.NewRequest(http.MethodPost, "/app/mappe/unpublish", nil)
	for _, c := range rec.Result().Cookies() {
		reqUnpub.AddCookie(c)
	}
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, reqUnpub)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("unpublish status = %d, want 303", rr.Code)
	}
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/m/"+pubToken, nil))
	if rr.Code != http.StatusGone {
		t.Fatalf("retired mappe status = %d, want 410", rr.Code)
	}
}

func TestPublicationRejectsHiddenAndUnpublishedMedia(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	user, err := store.CreateUser("private@example.com", "hash", "Private")
	if err != nil {
		t.Fatal(err)
	}
	prof, err := store.ProfileByUserID(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{Store: store, Pepper: "test", Static: fstest.MapFS{}}
	const token = "test-publication"
	hidden := models.MappeSnapshot{
		FirstName: "Private", Email: "private@example.com", HasPhoto: true,
		Sections: []models.PublishSection{{ID: "contact", Enabled: false}, {ID: "photo", Enabled: false}, {ID: "documents", Enabled: true}},
	}
	if _, err := store.UpsertPublication(prof.ID, token, auth.HashToken(srv.Pepper, token), hidden, ""); err != nil {
		t.Fatal(err)
	}
	dir := srv.snapshotDir(token)
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "photo.png"), []byte("private image"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "99.pdf"), []byte("unpublished file"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"/vcard", "/photo", "/doc/99"} {
		rr := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/m/"+token+suffix, nil))
		if rr.Code != 404 || rr.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatalf("%s: %d %s", suffix, rr.Code, rr.Body.String())
		}
	}
}

func TestPublicationEditorLivesOnMappePage(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	authMgr, err := auth.NewManager("test-secret-longer-than-thirty-two")
	if err != nil {
		t.Fatal(err)
	}
	user, err := store.CreateUser("editor@example.com", "hash", "Editor")
	if err != nil {
		t.Fatal(err)
	}
	srv, err := New(store, authMgr, "test", "http://example.test", os.DirFS(filepath.Join("..", "..")), fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	handler := srv.Handler()
	for path, expected := range map[string]int{"/app/mappe": 200, "/app/mappe/veroeffentlichen": 303} {
		req := httptest.NewRequest(http.MethodGet, "http://example.test"+path, nil)
		addCookies(req, authCookieFor(t, authMgr, user))
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != expected {
			t.Fatalf("%s: %d: %s", path, rr.Code, rr.Body.String())
		}
		if expected == 200 {
			for _, needle := range []string{"Veröffentlichungseinstellungen", "publish-form", "preview-frame", "Sektionen", "Speichern und veröffentlichen"} {
				if !strings.Contains(rr.Body.String(), needle) {
					t.Fatalf("main page missing %s", needle)
				}
			}
		} else if rr.Header().Get("Location") != "/app/mappe#veroeffentlichung" {
			t.Fatal("old route did not redirect to editor")
		}
	}
	req := httptest.NewRequest(http.MethodPost, "http://example.test/app/mappe/settings", nil)
	req.Header.Set("Origin", "https://other.example.test")
	addCookies(req, authCookieFor(t, authMgr, user))
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != 403 {
		t.Fatalf("foreign POST: %d", rr.Code)
	}
}

func TestPublishFailureKeepsActiveSnapshot(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	user, err := store.CreateUser("snapshot@example.com", "hash", "Snapshot")
	if err != nil {
		t.Fatal(err)
	}
	prof, err := store.ProfileByUserID(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{Store: store, Pepper: "test", BaseURL: "https://example.test"}
	token, err := srv.persistPublish(user, prof, false)
	if err != nil {
		t.Fatal(err)
	}
	before, err := store.ActivePublication(prof.ID)
	if err != nil || before == nil {
		t.Fatal("missing publication", err)
	}
	prof.PhotoPath = "missing.png"
	if _, err := srv.persistPublish(user, prof, false); err == nil {
		t.Fatal("accepted missing media")
	}
	after, err := store.ActivePublication(prof.ID)
	if err != nil || after == nil || after.HTMLPath != before.HTMLPath || after.PublicToken != token {
		t.Fatalf("prior publication changed: %+v %v", after, err)
	}
	if _, err := os.Stat(store.AbsUpload(before.HTMLPath)); err != nil {
		t.Fatal(err)
	}
}
