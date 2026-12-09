package web

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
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

func makeTinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(1, 1, color.RGBA{R: 20, G: 180, B: 90, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func authCookieFor(t *testing.T, authMgr *auth.Manager, u *models.User) []*http.Cookie {
	t.Helper()
	rec := httptest.NewRecorder()
	if err := authMgr.SetSession(rec, u.ID, u.SessionVersion); err != nil {
		t.Fatal(err)
	}
	return rec.Result().Cookies()
}

func addCookies(req *http.Request, cookies []*http.Cookie) {
	for _, c := range cookies {
		req.AddCookie(c)
	}
}

func TestApplicationsCRUDProofsCSVAndTemplates(t *testing.T) {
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
	srv, err := New(store, authMgr, pepper, "http://localhost", os.DirFS(filepath.Join("..", "..")), fstest.MapFS{})
	if err != nil {
		t.Fatalf("web.New (template parse): %v", err)
	}
	h := srv.Handler()

	u1, err := store.CreateUser("alice@example.com", "hash", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	p1, _ := store.ProfileByUserID(u1.ID)
	pub1, err := store.UpsertPublication(p1.ID, "pub-1", auth.HashToken(pepper, "pub-1"), models.MappeSnapshot{FirstName: "Alice"}, "")
	if err != nil {
		t.Fatal(err)
	}
	qr := &models.QrCode{
		ProfileID: p1.ID, PublicationID: pub1.ID,
		TokenHash: auth.HashToken(pepper, "qr-1"), PublicToken: "qr-1",
		CopyCode: "KARTE-01", Label: "Messe", Status: "active",
	}
	if err := store.CreateQR(qr); err != nil {
		t.Fatal(err)
	}

	u2, err := store.CreateUser("bob@example.com", "hash", "Bob")
	if err != nil {
		t.Fatal(err)
	}
	cookies1 := authCookieFor(t, authMgr, u1)
	cookies2 := authCookieFor(t, authMgr, u2)

	// 1. Create application with PNG screenshot proof and linked QR code.
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("company", "Kulturbetrieb GmbH")
	_ = mw.WriteField("position", "Eventmanager")
	_ = mw.WriteField("status", "beworben")
	_ = mw.WriteField("applied_at", "2026-12-09")
	_ = mw.WriteField("source_type", "qr")
	_ = mw.WriteField("qr_code_id", strconv.FormatInt(qr.ID, 10))
	_ = mw.WriteField("source_detail", "Messe Berlin")
	_ = mw.WriteField("job_url", "https://example.com/job/1")
	_ = mw.WriteField("cover_letter", "Sehr geehrte Damen und Herren,\nhiermit bewerbe ich mich.")
	_ = mw.WriteField("job_description", "Planung und Durchführung von Events.")
	_ = mw.WriteField("contact_name", "Erika Muster")
	_ = mw.WriteField("contact_email", "jobs@kultur.example")
	_ = mw.WriteField("contact_phone", "030 12345")
	_ = mw.WriteField("contact_address", "Hauptstr. 1, Berlin")
	_ = mw.WriteField("is_amt_required", "1")
	_ = mw.WriteField("amt_status", "offen")
	_ = mw.WriteField("amt_note", "VV-2026-01")
	_ = mw.WriteField("proof_title", "Screenshot Eingangsbestätigung")
	fw, _ := mw.CreateFormFile("proof", "screen.png")
	_, _ = fw.Write(makeTinyPNG(t))
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/app/bewerbungen", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	addCookies(req, cookies1)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("create status = %d, want 303", rr.Code)
	}

	apps, err := store.ListApplications(p1.ID)
	if err != nil || len(apps) != 1 {
		t.Fatalf("expected 1 application, got %d (err=%v)", len(apps), err)
	}
	app := apps[0]
	if app.QRCodeID != qr.ID || app.QRCopyCode != "KARTE-01" || len(app.Proofs) != 1 {
		t.Fatalf("unexpected application record: %+v", app)
	}
	proof := app.Proofs[0]
	proofAbs := store.AbsUpload(proof.FilePath)
	if _, err := os.Stat(proofAbs); err != nil {
		t.Fatalf("expected proof file on disk at %q: %v", proofAbs, err)
	}

	// 2. Render /app/bewerbungen & ?edit={id} using real templates.
	req = httptest.NewRequest(http.MethodGet, "/app/bewerbungen", nil)
	addCookies(req, cookies1)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /app/bewerbungen status = %d, want 200", rr.Code)
	}
	html := rr.Body.String()
	for _, want := range []string{"Kulturbetrieb GmbH", "Eventmanager", "KARTE-01", "Screenshot Eingangsbestätigung", "Erika Muster", `id="app-table-wrap"`, `id="app-sort"`} {
		if !strings.Contains(html, want) {
			t.Fatalf("GET /app/bewerbungen missing %q", want)
		}
	}

	req = httptest.NewRequest(http.MethodGet, "/app/bewerbungen?copy="+strconv.FormatInt(app.ID, 10), nil)
	addCookies(req, cookies1)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Kopie: Kulturbetrieb GmbH") {
		t.Fatalf("copy template view failed: code=%d", rr.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/app", nil)
	addCookies(req, cookies1)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Bewerbungen") {
		t.Fatalf("dashboard missing Bewerbungen card: code=%d", rr.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/app/bewerbungen?edit="+strconv.FormatInt(app.ID, 10), nil)
	addCookies(req, cookies1)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Bewerbung bearbeiten") {
		t.Fatalf("edit view failed: code=%d", rr.Code)
	}

	// 3. Proof upload rejects invalid HTML/SVG payload.
	var badBody bytes.Buffer
	bmw := multipart.NewWriter(&badBody)
	_ = bmw.WriteField("application_id", strconv.FormatInt(app.ID, 10))
	bfw, _ := bmw.CreateFormFile("proof", "evil.html")
	_, _ = bfw.Write([]byte("<script>alert(1)</script>"))
	_ = bmw.Close()
	req = httptest.NewRequest(http.MethodPost, "/app/bewerbungen/proof", &badBody)
	req.Header.Set("Content-Type", bmw.FormDataContentType())
	addCookies(req, cookies1)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	afterBad, _ := store.ListApplicationProofs(app.ID, p1.ID)
	if len(afterBad) != 1 {
		t.Fatalf("expected bad proof upload to be rejected, count=%d", len(afterBad))
	}

	// 4. Proof access control: owner gets 200, other user gets 404.
	proofURL := "/app/bewerbungen/proof/" + strconv.FormatInt(proof.ID, 10)
	req = httptest.NewRequest(http.MethodGet, proofURL, nil)
	addCookies(req, cookies1)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("owner proof view = %d, want 200", rr.Code)
	}
	req = httptest.NewRequest(http.MethodGet, proofURL, nil)
	addCookies(req, cookies2)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("other user proof view = %d, want 404", rr.Code)
	}

	// 5. Status update & CSV export.
	req = httptest.NewRequest(http.MethodPost, "/app/bewerbungen/update", strings.NewReader("id="+strconv.FormatInt(app.ID, 10)+"&action=set_status&status=gespraech"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	addCookies(req, cookies1)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("set_status = %d", rr.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/app/bewerbungen/export.csv", nil)
	addCookies(req, cookies1)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("export.csv = %d", rr.Code)
	}
	csv := rr.Body.String()
	for _, want := range []string{"Kulturbetrieb GmbH", "Eventmanager", "Gespräch", "KARTE-01", "Erika Muster", "VV-2026-01"} {
		if !strings.Contains(csv, want) {
			t.Fatalf("CSV missing %q:\n%s", want, csv)
		}
	}

	// 6. Delete application removes DB record and proof file from disk.
	req = httptest.NewRequest(http.MethodPost, "/app/bewerbungen/delete", strings.NewReader("id="+strconv.FormatInt(app.ID, 10)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	addCookies(req, cookies1)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("delete = %d", rr.Code)
	}
	appsAfter, _ := store.ListApplications(p1.ID)
	if len(appsAfter) != 0 {
		t.Fatalf("expected 0 applications after delete, got %d", len(appsAfter))
	}
	if _, err := os.Stat(proofAbs); !os.IsNotExist(err) {
		t.Fatalf("expected proof file %q to be deleted", proofAbs)
	}
}

func TestApplicationSubpagesTemplatesCalendarMediaAndDashboard(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	pepper := "test-pepper-value"
	authMgr, err := auth.NewManager("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	srv, err := New(store, authMgr, pepper, "http://localhost", os.DirFS(filepath.Join("..", "..")), fstest.MapFS{})
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}
	h := srv.Handler()

	u, err := store.CreateUser("alice@example.com", "hash", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := store.ProfileByUserID(u.ID)
	p.FirstName = "Alice"
	p.LastName = "Muster"
	p.Headline = "Event- & Projektmanagerin"
	p.MiniBio = "10 Jahre Event-Erfahrung."
	p.SkillsJSON = `["Eventmanagement","Budgetplanung"]`
	_ = store.SaveProfile(p)

	// Add a PDF document for /app/bewerbungen/medien & /app/media/doc/{id}.
	docAbs := filepath.Join(store.UploadDir, "cv.pdf")
	_ = os.WriteFile(docAbs, []byte("%PDF-1.4 cv"), 0o644)
	doc := &models.Document{ProfileID: p.ID, Title: "Lebenslauf Alice", FilePath: "cv.pdf", SizeBytes: 11}
	_ = store.AddDocument(doc)

	cookies := authCookieFor(t, authMgr, u)

	// 1. Cover letter templates page renders live profile snippets & creates a template.
	req := httptest.NewRequest(http.MethodGet, "/app/bewerbungen/vorlagen", nil)
	addCookies(req, cookies)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "10 Jahre Event-Erfahrung.") {
		t.Fatalf("GET /app/bewerbungen/vorlagen failed: code=%d", rr.Code)
	}

	form := "title=Initiativ&kind=vorlage&subject=Bewerbung&body=Hallo+{{FIRMA}}+als+{{POSITION}}"
	req = httptest.NewRequest(http.MethodPost, "/app/bewerbungen/vorlagen", strings.NewReader(form))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	addCookies(req, cookies)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("POST /app/bewerbungen/vorlagen = %d", rr.Code)
	}
	tpls, _ := store.ListCoverTemplates(p.ID)
	if len(tpls) != 1 {
		t.Fatalf("expected 1 template, got %d", len(tpls))
	}

	// 2. ?tpl={id} pre-fills /app/bewerbungen new form.
	req = httptest.NewRequest(http.MethodGet, "/app/bewerbungen?tpl="+strconv.FormatInt(tpls[0].ID, 10), nil)
	addCookies(req, cookies)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Hallo {{FIRMA}} als {{POSITION}}") {
		t.Fatalf("GET /app/bewerbungen?tpl= failed: code=%d", rr.Code)
	}

	// 3. Create an application with a due follow-up, test calendar & dashboard & +7 days.
	app := &models.Application{
		ProfileID: p.ID, Company: "Muster AG", Position: "Projektleitung",
		Status: "beworben", AppliedAt: "2026-12-01", FollowUpAt: "2026-12-01",
		ContactEmail: "hr@muster.de",
	}
	_ = store.CreateApplication(app)

	req = httptest.NewRequest(http.MethodGet, "/app/bewerbungen/kalender?month=2026-12", nil)
	addCookies(req, cookies)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Muster AG") || !strings.Contains(rr.Body.String(), "Dezember 2026") {
		t.Fatalf("GET /app/bewerbungen/kalender failed: code=%d", rr.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/app", nil)
	addCookies(req, cookies)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Fällig: 2026-12-01") || !strings.Contains(rr.Body.String(), "Muster AG") {
		t.Fatalf("dashboard missing due follow-up: code=%d", rr.Code)
	}

	// 4. Media hub & /app/media/doc/{id}.
	req = httptest.NewRequest(http.MethodGet, "/app/bewerbungen/medien", nil)
	addCookies(req, cookies)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Lebenslauf Alice") {
		t.Fatalf("GET /app/bewerbungen/medien failed: code=%d", rr.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/app/media/doc/"+strconv.FormatInt(doc.ID, 10), nil)
	addCookies(req, cookies)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || rr.Body.String() != "%PDF-1.4 cv" {
		t.Fatalf("GET /app/media/doc failed: code=%d", rr.Code)
	}

	// 5. QR styling & logo upload + QR -> Bewerbung prefill + linked badge in /app/qr.
	var styleBody bytes.Buffer
	smw := multipart.NewWriter(&styleBody)
	_ = smw.WriteField("qr_fg", "#17202b")
	_ = smw.WriteField("qr_bg", "#f8fafc")
	sfw, _ := smw.CreateFormFile("qr_logo", "logo.png")
	_, _ = sfw.Write(makeTinyPNG(t))
	_ = smw.Close()
	req = httptest.NewRequest(http.MethodPost, "/app/kurzinfos/qr-style", &styleBody)
	req.Header.Set("Content-Type", smw.FormDataContentType())
	addCookies(req, cookies)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("POST /app/kurzinfos/qr-style = %d", rr.Code)
	}
	pUpdated, _ := store.ProfileByUserID(u.ID)
	if pUpdated.QRLogoPath == "" || !strings.Contains(pUpdated.QRStyleJSON, "#17202b") {
		t.Fatalf("QR style/logo not persisted: json=%q logo=%q", pUpdated.QRStyleJSON, pUpdated.QRLogoPath)
	}

	// Create QR and verify /app/qr -> ?qr_id= prefill & linked badge.
	pub, _ := store.UpsertPublication(p.ID, "pub-qr-1", auth.HashToken(pepper, "pub-qr-1"), models.MappeSnapshot{FirstName: "Alice"}, "")
	qr := &models.QrCode{
		ProfileID: p.ID, PublicationID: pub.ID,
		TokenHash: auth.HashToken(pepper, "qr-link-1"), PublicToken: "qr-link-1",
		CopyCode: "QR-99", Label: "Stand", RecipientName: "Berlin Events GmbH", GivenAt: "2026-12-08", Status: "active",
	}
	_ = store.CreateQR(qr)

	req = httptest.NewRequest(http.MethodGet, "/app/qr", nil)
	addCookies(req, cookies)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "/app/bewerbungen?qr_id="+strconv.FormatInt(qr.ID, 10)) {
		t.Fatalf("GET /app/qr missing Bewerbung erfassen link: code=%d", rr.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/app/bewerbungen?qr_id="+strconv.FormatInt(qr.ID, 10), nil)
	addCookies(req, cookies)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Berlin Events GmbH") {
		t.Fatalf("GET /app/bewerbungen?qr_id= prefill failed: code=%d", rr.Code)
	}

	// Verify /app/kurzinfos renders QR-Design card.
	req = httptest.NewRequest(http.MethodGet, "/app/kurzinfos", nil)
	addCookies(req, cookies)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Nur für diese Druckkarten-Serie") {
		t.Fatalf("GET /app/kurzinfos missing QR-Design card: code=%d", rr.Code)
	}
}
