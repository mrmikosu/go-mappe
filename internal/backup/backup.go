package backup

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

const Version = 1

type Payload struct {
	Version  int                 `json:"version"`
	Exported string              `json:"exported_at"`
	Profile  models.Profile      `json:"profile"`
	Careers  []models.CareerEntry `json:"careers"`
	Refs     []models.Reference  `json:"references"`
	Docs     []DocMeta           `json:"documents"`
}

type DocMeta struct {
	Title    string `json:"title"`
	FileName string `json:"file_name"`
	MimeType string `json:"mime_type"`
	SortOrder int   `json:"sort_order"`
}

func Export(store *db.Store, userID int64, w io.Writer) error {
	p, err := store.ProfileByUserID(userID)
	if err != nil || p == nil {
		return fmt.Errorf("profile missing")
	}
	careers, _ := store.ListCareers(p.ID)
	refs, _ := store.ListReferences(p.ID)
	docs, _ := store.ListDocuments(p.ID)

	zw := zip.NewWriter(w)
	defer zw.Close()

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
		_ = addFile(zw, "media/photo"+filepath.Ext(p.PhotoPath), store.AbsUpload(p.PhotoPath))
		meta.Profile.PhotoPath = "media/photo" + filepath.Ext(p.PhotoPath)
	}
	if p.VideoPath != "" {
		_ = addFile(zw, "media/video"+filepath.Ext(p.VideoPath), store.AbsUpload(p.VideoPath))
		meta.Profile.VideoPath = "media/video" + filepath.Ext(p.VideoPath)
	}
	for i, r := range refs {
		if r.LogoPath == "" {
			continue
		}
		name := fmt.Sprintf("ref_%d%s", i, filepath.Ext(r.LogoPath))
		_ = addFile(zw, "media/refs/"+name, store.AbsUpload(r.LogoPath))
		meta.Refs[i].LogoPath = "media/refs/" + name
	}
	raw, _ := json.MarshalIndent(meta, "", "  ")
	f, err := zw.Create("profile.json")
	if err != nil {
		return err
	}
	_, err = f.Write(raw)
	return err
}

func addFile(zw *zip.Writer, name, abs string) error {
	in, err := os.Open(abs)
	if err != nil {
		return nil // skip missing
	}
	defer in.Close()
	out, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return err
}

func Import(store *db.Store, userID int64, r io.ReaderAt, size int64, confirm bool) (*Payload, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, err
	}
	var meta Payload
	for _, f := range zr.File {
		if f.Name == "profile.json" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			raw, _ := io.ReadAll(rc)
			rc.Close()
			if err := json.Unmarshal(raw, &meta); err != nil {
				return nil, err
			}
		}
	}
	if meta.Version == 0 {
		return nil, fmt.Errorf("ungültiges Backup")
	}
	if !confirm {
		return &meta, nil
	}
	p, err := store.ProfileByUserID(userID)
	if err != nil || p == nil {
		return nil, fmt.Errorf("profile missing")
	}
	dir := filepath.Join(store.UploadDir, fmt.Sprintf("p%d", p.ID))
	_ = os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, "refs"), 0o755)

	// clear careers/refs/docs
	_, _ = store.DB.Exec(`DELETE FROM career_entries WHERE profile_id=?`, p.ID)
	_, _ = store.DB.Exec(`DELETE FROM references_entries WHERE profile_id=?`, p.ID)
	docs, _ := store.ListDocuments(p.ID)
	for _, d := range docs {
		_ = store.DeleteDocument(d.ID, p.ID)
	}

	np := meta.Profile
	np.ID = p.ID
	np.UserID = p.UserID
	extract := func(zipPath, destRel string) string {
		for _, f := range zr.File {
			if f.Name != zipPath && !strings.HasSuffix(f.Name, strings.TrimPrefix(zipPath, "media/")) {
				if f.Name != zipPath {
					continue
				}
			}
			if f.Name != zipPath {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				return ""
			}
			defer rc.Close()
			abs := filepath.Join(store.UploadDir, destRel)
			_ = os.MkdirAll(filepath.Dir(abs), 0o755)
			out, err := os.Create(abs)
			if err != nil {
				return ""
			}
			_, _ = io.Copy(out, rc)
			out.Close()
			return destRel
		}
		return ""
	}
	if meta.Profile.PhotoPath != "" {
		rel := fmt.Sprintf("p%d/photo%s", p.ID, filepath.Ext(meta.Profile.PhotoPath))
		if path := copyZip(zr, meta.Profile.PhotoPath, store.AbsUpload(rel)); path != "" {
			np.PhotoPath = rel
		}
	}
	if meta.Profile.VideoPath != "" {
		rel := fmt.Sprintf("p%d/video%s", p.ID, filepath.Ext(meta.Profile.VideoPath))
		if path := copyZip(zr, meta.Profile.VideoPath, store.AbsUpload(rel)); path != "" {
			np.VideoPath = rel
		}
	}
	_ = store.SaveProfile(&np)
	for i, c := range meta.Careers {
		c.ProfileID = p.ID
		c.ID = 0
		c.SortOrder = i
		_ = store.AddCareer(&c)
	}
	for i, rref := range meta.Refs {
		rref.ProfileID = p.ID
		rref.ID = 0
		rref.SortOrder = i
		if rref.LogoPath != "" {
			rel := fmt.Sprintf("p%d/refs/ref_%d%s", p.ID, i, filepath.Ext(rref.LogoPath))
			if copyZip(zr, rref.LogoPath, store.AbsUpload(rel)) != "" {
				rref.LogoPath = rel
			} else {
				rref.LogoPath = ""
			}
		}
		_ = store.AddReference(&rref)
	}
	for i, d := range meta.Docs {
		rel := fmt.Sprintf("p%d/docs/%s", p.ID, d.FileName)
		src := "media/docs/" + d.FileName
		if copyZip(zr, src, store.AbsUpload(rel)) != "" {
			_ = store.AddDocument(&models.Document{
				ProfileID: p.ID, Title: d.Title, FilePath: rel, MimeType: d.MimeType, SortOrder: i,
			})
		}
	}
	_ = extract
	return &meta, nil
}

func copyZip(zr *zip.Reader, name, abs string) string {
	for _, f := range zr.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return ""
		}
		defer rc.Close()
		_ = os.MkdirAll(filepath.Dir(abs), 0o755)
		out, err := os.Create(abs)
		if err != nil {
			return ""
		}
		_, err = io.Copy(out, rc)
		out.Close()
		if err != nil {
			return ""
		}
		return abs
	}
	return ""
}
