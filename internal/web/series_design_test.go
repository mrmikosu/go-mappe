package web

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func TestSeriesDesignPreservesPrintedCodes(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	authMgr, err := auth.NewManager("test-secret-longer-than-thirty-two")
	if err != nil {
		t.Fatal(err)
	}
	u, err := store.CreateUser("series@example.com", "hash", "Series")
	if err != nil {
		t.Fatal(err)
	}
	p, err := store.ProfileByUserID(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{Store: store, Auth: authMgr, Pepper: "test-pepper", BaseURL: "https://example.test"}
	if _, err := store.UpsertPublication(p.ID, "public", auth.HashToken(srv.Pepper, "public"), models.MappeSnapshot{}, ""); err != nil {
		t.Fatal(err)
	}
	handler := srv.Handler()
	cookies := authCookieFor(t, authMgr, u)
	post := func(path string, fields map[string]string, image []byte) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		for key, value := range fields {
			if err := form.WriteField(key, value); err != nil {
				t.Fatal(err)
			}
		}
		if image != nil {
			file, err := form.CreateFormFile("qr_logo", "logo.png")
			if err != nil {
				t.Fatal(err)
			}
			if _, err = file.Write(image); err != nil {
				t.Fatal(err)
			}
		}
		if err := form.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, path, &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		addCookies(req, cookies)
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		return resp
	}
	form := map[string]string{
		"title": "Styled", "quantity": "2", "series_design": "1", "qr_fg": "#17202b", "qr_bg": "#ffffff", "qr_gradient": "1",
		"qr_gradient_end": "#263858", "qr_module": "dots", "qr_frame": "round", "qr_center": "rounded", "qr_logo_mode": "upload",
	}
	resp := post("/app/kurzinfos/preview", form, makeTinyPNG(t))
	if resp.Code != 200 || !bytes.HasPrefix(resp.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("preview: %d %s", resp.Code, resp.Body.String())
	}
	if resp := post("/app/kurzinfos", form, makeTinyPNG(t)); resp.Code != 303 {
		t.Fatalf("create: %d", resp.Code)
	}
	cards, err := store.ListShortCards(p.ID)
	if err != nil || len(cards) != 1 {
		t.Fatalf("cards: %v %v", cards, err)
	}
	id := fmt.Sprint(cards[0].ID)
	if resp := post("/app/kurzinfos/generate", map[string]string{"id": id}, nil); resp.Code != 303 {
		t.Fatalf("generate: %d %s", resp.Code, resp.Body.String())
	}
	before, err := store.ListQRs(p.ID)
	if err != nil || len(before) != 2 {
		t.Fatalf("QRs: %v %v", before, err)
	}
	svg, err := os.ReadFile(store.AbsUpload(before[0].SVGPath))
	if err != nil || !bytes.Contains(svg, []byte("linearGradient")) || !bytes.Contains(svg, []byte("data:image/png;base64,")) {
		t.Fatalf("styled SVG missing gradient or logo: %v", err)
	}
	before[0].Status = "paused"
	before[0].RecipientName = "Recipient"
	if err := store.UpdateQR(&before[0]); err != nil {
		t.Fatal(err)
	}
	form["id"] = id
	form["qr_fg"] = "#231758"
	form["qr_logo_mode"] = "none"
	if resp := post("/app/kurzinfos/generate", form, nil); resp.Code != 303 {
		t.Fatalf("regenerate: %d %s", resp.Code, resp.Body.String())
	}
	for _, previous := range before {
		current, err := store.QRByID(previous.ID, p.ID)
		if err != nil || current == nil || current.PublicToken != previous.PublicToken || current.Status != previous.Status || current.RecipientName != previous.RecipientName {
			t.Fatalf("identity changed: %+v %v", current, err)
		}
		svg, err := os.ReadFile(store.AbsUpload(current.SVGPath))
		if err != nil || !bytes.Contains(svg, []byte("#231758")) || bytes.Contains(svg, []byte("data:image/png;base64,")) {
			t.Fatalf("updated SVG: %v", err)
		}
	}
	generated, _ := store.ShortCardByID(cards[0].ID, p.ID)
	form["qr_logo_mode"] = "upload"
	if resp := post("/app/kurzinfos/generate", form, []byte("invalid image")); resp.Code != 303 {
		t.Fatalf("failed edit: %d", resp.Code)
	}
	after, _ := store.ShortCardByID(cards[0].ID, p.ID)
	if after.PDFPath != generated.PDFPath || !strings.Contains(after.ContentJSON, "#231758") {
		t.Fatal("failed edit changed active artefacts")
	}
}
