package backup

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

const Version = 1

type Payload struct {
	Version  int                  `json:"version"`
	Exported string               `json:"exported_at"`
	Profile  models.Profile       `json:"profile"`
	Careers  []models.CareerEntry `json:"careers"`
	Refs     []models.Reference   `json:"references"`
	Docs     []DocMeta            `json:"documents"`
}

type DocMeta struct {
	Title     string `json:"title"`
	FileName  string `json:"file_name"`
	MimeType  string `json:"mime_type"`
	SortOrder int    `json:"sort_order"`
}

// Export writes a self-contained profile archive. Missing referenced media is
// treated as an error so an apparently successful backup is never incomplete.
func Export(store *db.Store, userID int64, w io.Writer) error {
	p, err := store.ProfileByUserID(userID)
	if err != nil || p == nil {
		return fmt.Errorf("profile missing")
	}
	careers, err := store.ListCareers(p.ID)
	if err != nil {
		return err
	}
	refs, err := store.ListReferences(p.ID)
	if err != nil {
		return err
	}
	docs, err := store.ListDocuments(p.ID)

	if err != nil {
		return err
	}
	zw := zip.NewWriter(w)

	meta := Payload{
		Version: Version, Exported: time.Now().UTC().Format(time.RFC3339),
		Profile: *p, Careers: careers, Refs: refs,
	}
	for i, d := range docs {
		name := fmt.Sprintf("doc_%d%s", i, filepath.Ext(d.FilePath))
		meta.Docs = append(meta.Docs, DocMeta{Title: d.Title, FileName: name, MimeType: d.MimeType, SortOrder: d.SortOrder})
		if err := addFile(zw, "media/docs/"+name, store.AbsUpload(d.FilePath)); err != nil {
			return err
		}
	}
	if p.PhotoPath != "" {
		if err := addFile(zw, "media/photo"+safeExt(p.PhotoPath, ".jpg"), store.AbsUpload(p.PhotoPath)); err != nil {
			return err
		}
		meta.Profile.PhotoPath = "media/photo" + safeExt(p.PhotoPath, ".jpg")
	}
	if p.VideoPath != "" {
		if err := addFile(zw, "media/video"+safeExt(p.VideoPath, ".mp4"), store.AbsUpload(p.VideoPath)); err != nil {
			return err
		}
		meta.Profile.VideoPath = "media/video" + safeExt(p.VideoPath, ".mp4")
	}
	for i, r := range refs {
		if r.LogoPath == "" {
			continue
		}
		name := fmt.Sprintf("ref_%d%s", i, safeExt(r.LogoPath, ".png"))
		if err := addFile(zw, "media/refs/"+name, store.AbsUpload(r.LogoPath)); err != nil {
			return err
		}
		meta.Refs[i].LogoPath = "media/refs/" + name
	}
	if p.QRLogoPath != "" {
		name := "media/qr-logo" + safeExt(p.QRLogoPath, ".png")
		if err := addFile(zw, name, store.AbsUpload(p.QRLogoPath)); err != nil {
			return err
		}
		meta.Profile.QRLogoPath = name
	}
	raw, _ := json.MarshalIndent(meta, "", "  ")
	f, err := zw.Create("profile.json")
	if err != nil {
		return err
	}
	_, err = f.Write(raw)
	return errors.Join(err, zw.Close())
}

func safeExt(p, fallback string) string {
	ext := strings.ToLower(filepath.Ext(filepath.Base(p)))
	if ext == "" || strings.ContainsAny(ext, `/\`) {
		return fallback
	}
	for _, r := range ext[1:] {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
			return fallback
		}
	}
	return ext
}

func safeBaseName(name, fallback string) string {
	b := filepath.Base(strings.ReplaceAll(name, `\`, "/"))
	if b == "" || b == "." || b == ".." || strings.Contains(b, "..") {
		return fallback
	}
	return b
}

func addFile(zw *zip.Writer, name, abs string) error {
	in, err := os.Open(abs)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return err
}

const maxArchiveBytes int64 = 256 << 20

var importMu sync.Mutex

// Import validates the complete archive and stages all media before optionally
// replacing the profile. With confirm=false it performs a dry run only.
func Import(store *db.Store, userID int64, r io.ReaderAt, size int64, confirm bool) (*Payload, error) {
	if size > maxArchiveBytes {
		return nil, fmt.Errorf("ZIP ist zu groß")
	}
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, err
	}
	if len(zr.File) > 2000 {
		return nil, fmt.Errorf("ZIP enthält zu viele Einträge")
	}
	files := make(map[string]*zip.File)
	var total uint64
	for _, f := range zr.File {
		if f.UncompressedSize64 > uint64(maxArchiveBytes)-total {
			return nil, fmt.Errorf("Entpacktes ZIP ist zu groß")
		}
		total += f.UncompressedSize64
		if _, ok := files[f.Name]; ok {
			return nil, fmt.Errorf("Doppelter ZIP-Eintrag")
		}
		files[f.Name] = f
	}
	metadata := files["profile.json"]
	if metadata == nil || metadata.UncompressedSize64 > 4<<20 {
		return nil, fmt.Errorf("Ungültige Backup-Metadaten")
	}
	input, err := metadata.Open()
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(input, 4<<20+1))
	input.Close()
	if err != nil {
		return nil, err
	}
	var meta Payload
	if err = json.Unmarshal(raw, &meta); err != nil {
		return nil, err
	}
	if meta.Version != Version {
		return nil, fmt.Errorf("Nicht unterstützte Backup-Version")
	}

	importMu.Lock()
	defer importMu.Unlock()
	p, err := store.ProfileByUserID(userID)
	if err != nil || p == nil {
		return nil, fmt.Errorf("Profil nicht verfügbar")
	}
	dir, err := os.MkdirTemp(store.UploadDir, ".profile-import-")
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.RemoveAll(dir)
		}
	}()
	var copied int64
	copyMedia := func(name, target, kind string) (string, int64, error) {
		if name == "" {
			return "", 0, nil
		}
		f := files[name]
		if f == nil || !strings.HasPrefix(name, "media/") {
			return "", 0, fmt.Errorf("Referenziertes Medium fehlt im ZIP")
		}
		rc, err := f.Open()
		if err != nil {
			return "", 0, err
		}
		defer rc.Close()
		head := make([]byte, 512)
		n, err := io.ReadFull(rc, head)
		if err != nil && err != io.ErrUnexpectedEOF {
			return "", 0, err
		}
		head = head[:n]
		mime := http.DetectContentType(head)
		ext := filepath.Ext(target)
		switch kind {
		case "pdf":
			if !bytes.HasPrefix(head, []byte("%PDF-")) {
				return "", 0, fmt.Errorf("Ungültiges PDF im ZIP")
			}
			ext = ".pdf"
		case "image":
			ext = map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp"}[mime]
			if ext == "" {
				return "", 0, fmt.Errorf("Ungültiges Bild im ZIP")
			}
		case "video":
			switch {
			case len(head) >= 4 && bytes.HasPrefix(head, []byte{0x1a, 0x45, 0xdf, 0xa3}):
				ext = ".webm"
			case mime == "video/mp4":
				ext = ".mp4"
			case len(head) >= 12 && bytes.Equal(head[4:8], []byte("ftyp")):
				ext = ".mp4"
				if string(head[8:12]) == "qt  " {
					ext = ".mov"
				}
			default:
				return "", 0, fmt.Errorf("Ungültiges Video im ZIP")
			}
		}
		target = strings.TrimSuffix(target, filepath.Ext(target)) + ext
		path := filepath.Join(dir, target)
		out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return "", 0, err
		}
		count, err := io.Copy(out, io.LimitReader(io.MultiReader(bytes.NewReader(head), rc), maxArchiveBytes-copied+1))
		err = errors.Join(err, out.Close())
		copied += count
		if err != nil {
			return "", 0, err
		}
		if copied > maxArchiveBytes || uint64(count) != f.UncompressedSize64 {
			return "", 0, fmt.Errorf("Ungültige ZIP-Dateigröße")
		}
		rel, err := store.RelPath(path)
		return rel, count, err
	}

	np := meta.Profile
	np.ID, np.UserID = p.ID, p.UserID
	np.PhotoPath, _, err = copyMedia(np.PhotoPath, "photo"+safeExt(np.PhotoPath, ".jpg"), "image")
	if err != nil {
		return nil, err
	}
	np.VideoPath, _, err = copyMedia(np.VideoPath, "video"+safeExt(np.VideoPath, ".mp4"), "video")
	if err != nil {
		return nil, err
	}
	if np.VideoPath == "" {
		np.VideoMime = ""
	} else {
		np.VideoMime = map[string]string{".mp4": "video/mp4", ".webm": "video/webm", ".mov": "video/quicktime"}[filepath.Ext(np.VideoPath)]
	}
	np.QRLogoPath = ""
	if strings.HasPrefix(meta.Profile.QRLogoPath, "media/") {
		np.QRLogoPath, _, err = copyMedia(meta.Profile.QRLogoPath, "qr-logo"+safeExt(meta.Profile.QRLogoPath, ".png"), "image")
		if err != nil {
			return nil, err
		}
	}
	careers := append([]models.CareerEntry(nil), meta.Careers...)
	for i := range careers {
		careers[i].ProfileID = p.ID
		careers[i].SortOrder = i
	}
	refs := append([]models.Reference(nil), meta.Refs...)
	for i := range refs {
		ref := &refs[i]
		ref.ProfileID = p.ID
		ref.SortOrder = i
		ref.LogoPath, _, err = copyMedia(ref.LogoPath, fmt.Sprintf("ref_%d%s", i, safeExt(ref.LogoPath, ".png")), "image")
		if err != nil {
			return nil, err
		}
	}
	docs := make([]models.Document, 0, len(meta.Docs))
	for i, d := range meta.Docs {
		name := safeBaseName(d.FileName, fmt.Sprintf("doc_%d.pdf", i))
		rel, n, err := copyMedia("media/docs/"+name, fmt.Sprintf("doc_%d.pdf", i), "pdf")
		if err != nil {
			return nil, err
		}
		docs = append(docs, models.Document{ProfileID: p.ID, Title: d.Title, FilePath: rel, MimeType: "application/pdf", SizeBytes: n, SortOrder: i})
	}
	if !confirm {
		return &meta, nil
	}
	if err := store.RestoreProfile(&np, careers, refs, docs); err != nil {
		return nil, err
	}
	committed = true
	return &meta, nil
}
