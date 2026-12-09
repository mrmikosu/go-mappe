package backup

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func TestImportSanitizesTraversalPaths(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	u, err := store.CreateUser("u@example.com", "hash", "User")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := store.ProfileByUserID(u.ID)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	meta := Payload{
		Version: Version,
		Profile: models.Profile{FirstName: "Max", LastName: "Muster"},
		Docs: []DocMeta{{
			Title:     "CV",
			FileName:  "../../escape.pdf",
			MimeType:  "application/pdf",
			SortOrder: 0,
		}},
	}
	raw, _ := json.Marshal(meta)
	f, _ := zw.Create("profile.json")
	_, _ = f.Write(raw)
	df, _ := zw.Create("media/docs/escape.pdf")
	_, _ = df.Write([]byte("%PDF-1.4 ok"))
	_ = zw.Close()

	b := buf.Bytes()
	if _, err := Import(store, u.ID, bytes.NewReader(b), int64(len(b)), true); err != nil {
		t.Fatalf("Import failed: %v", err)
	}

	docs, err := store.ListDocuments(p.ID)
	if err != nil || len(docs) != 1 {
		t.Fatalf("expected 1 imported doc, got %d (err=%v)", len(docs), err)
	}
	if strings.Contains(docs[0].FilePath, "..") {
		t.Fatalf("path traversal leaked into FilePath: %q", docs[0].FilePath)
	}
	abs := store.AbsUpload(docs[0].FilePath)
	relToUpload, err := filepath.Rel(store.UploadDir, abs)
	if err != nil || strings.HasPrefix(relToUpload, "..") {
		t.Fatalf("imported file escaped upload dir: %q", abs)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Fatalf("imported file missing at %q: %v", abs, err)
	}
}

func TestIncompleteImportPreservesProfile(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	u, err := store.CreateUser("backup@example.com", "hash", "Original")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := store.ProfileByUserID(u.ID)
	doc := models.Document{ProfileID: p.ID, Title: "Original", FilePath: "original.pdf"}
	if err := os.WriteFile(store.AbsUpload(doc.FilePath), []byte("%PDF-1.4 original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.AddDocument(&doc); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, err := zw.Create("profile.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewEncoder(f).Encode(Payload{
		Version: Version,
		Profile: models.Profile{FirstName: "Replacement"},
		Docs:    []DocMeta{{FileName: "missing.pdf"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(store, u.ID, bytes.NewReader(buf.Bytes()), int64(buf.Len()), true); err == nil {
		t.Fatal("accepted incomplete ZIP")
	}
	p, _ = store.ProfileByUserID(u.ID)
	docs, err := store.ListDocuments(p.ID)
	if err != nil || p.FirstName != "Original" || len(docs) != 1 || docs[0].ID != doc.ID {
		t.Fatalf("profile changed: %+v, %+v, %v", p, docs, err)
	}
	if _, err := os.Stat(store.AbsUpload(doc.FilePath)); err != nil {
		t.Fatal(err)
	}
}
