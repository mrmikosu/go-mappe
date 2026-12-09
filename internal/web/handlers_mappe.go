package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/mappe"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

var templatesList = []string{"dark", "classic", "modern", "folio", "stage", "nord", "mono"}

func (s *Server) buildSnapshot(u *models.User, p *models.Profile) (models.MappeSnapshot, error) {
	careers, err := s.Store.ListCareers(p.ID)
	if err != nil {
		return models.MappeSnapshot{}, err
	}
	docs, err := s.Store.ListDocuments(p.ID)
	if err != nil {
		return models.MappeSnapshot{}, err
	}
	refs, err := s.Store.ListReferences(p.ID)
	if err != nil {
		return models.MappeSnapshot{}, err
	}
	var docSnaps []models.DocSnap
	for _, d := range docs {
		docSnaps = append(docSnaps, models.DocSnap{ID: d.ID, Title: d.Title})
	}
	var refSnaps []models.RefSnap
	for _, r := range refs {
		refSnaps = append(refSnaps, models.RefSnap{ID: r.ID, Name: r.Name, Role: r.Role, URL: r.URL, HasLogo: r.LogoPath != ""})
	}
	return models.MappeSnapshot{
		Template: p.PublishTemplate, VideoCRT: p.PublishVideoCRT, Sections: mappe.ParseSections(p.PublishSectionsJSON),
		FirstName: p.FirstName, LastName: p.LastName, Headline: p.Headline, ClaimQuote: p.ClaimQuote,
		ShortBio: p.ShortBio, MiniBio: p.MiniBio, Phone: p.Phone, City: p.City, Street: p.Street,
		PostalCode: p.PostalCode, Country: p.Country, Email: u.Email, LinkedInURL: p.LinkedInURL, WebsiteURL: p.WebsiteURL,
		Skills: parseSkills(p.SkillsJSON), HasPhoto: p.PhotoPath != "", HasVideo: p.VideoPath != "",
		VideoMime: p.VideoMime, Careers: careers, References: refSnaps, Documents: docSnaps,
	}, nil
}

func (s *Server) handleMappeGet(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	pub, _ := s.Store.ActivePublication(p.ID)
	var publicURL string
	stale := false
	if pub != nil {
		publicURL = s.publicBase() + "/m/" + pub.PublicToken
		stale = p.UpdatedAt.After(pub.PublishedAt)
	}
	s.page(w, r, "mappe.html", map[string]any{
		"User": u, "Profile": p, "Pub": pub, "PublicURL": publicURL, "Stale": stale,
		"TemplateLabel": mappe.TemplateLabels[p.PublishTemplate],
	})
}

func (s *Server) handleMappePublishGet(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	pub, _ := s.Store.ActivePublication(p.ID)
	docs, _ := s.Store.ListDocuments(p.ID)
	secs := mappe.ParseSections(p.PublishSectionsJSON)
	var publicURL string
	if pub != nil {
		publicURL = s.publicBase() + "/m/" + pub.PublicToken
	}
	s.page(w, r, "mappe_publish.html", map[string]any{
		"User": u, "Profile": p, "Pub": pub, "PublicURL": publicURL, "Docs": docs,
		"Sections": secs, "Templates": mappe.TemplateOrder,
		"TemplateLabels": mappe.TemplateLabels, "TemplateHints": mappe.TemplateHints,
		"SectionLabels": mappe.SectionLabels,
	})
}

func parseRequestForm(r *http.Request) {
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		_ = r.ParseMultipartForm(32 << 20)
		return
	}
	_ = r.ParseForm()
}

func (s *Server) handleMappeSettings(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	parseRequestForm(r)
	tmpl := r.FormValue("template")
	ok := false
	for _, t := range templatesList {
		if t == tmpl {
			ok = true
			break
		}
	}
	if ok {
		p.PublishTemplate = tmpl
	}
	p.PublishVideoCRT = r.FormValue("video_crt") == "1"
	order := r.Form["section_id"]
	enabled := map[string]bool{}
	for _, id := range r.Form["section_enabled"] {
		enabled[id] = true
	}
	var secs []models.PublishSection
	if len(order) == 0 {
		secs = mappe.ParseSections(p.PublishSectionsJSON)
		for i := range secs {
			secs[i].Enabled = enabled[secs[i].ID] || r.FormValue("en_"+secs[i].ID) == "1"
		}
	} else {
		for _, id := range order {
			secs = append(secs, models.PublishSection{ID: id, Enabled: r.FormValue("en_"+id) == "1"})
		}
	}
	p.PublishSectionsJSON = mappe.SectionsJSON(secs)
	_ = s.Store.SaveProfile(p)
	s.flashRedirect(w, r, "/app/mappe/veroeffentlichen", "Einstellungen gespeichert.")
}

func (s *Server) handleMappePreview(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	parseRequestForm(r)
	if tmpl := r.FormValue("template"); tmpl != "" {
		for _, t := range templatesList {
			if t == tmpl {
				p.PublishTemplate = tmpl
				break
			}
		}
	}
	if r.FormValue("video_crt") != "" {
		p.PublishVideoCRT = r.FormValue("video_crt") == "1"
	}
	if order := r.Form["section_id"]; len(order) > 0 {
		var secs []models.PublishSection
		for _, id := range order {
			secs = append(secs, models.PublishSection{ID: id, Enabled: r.FormValue("en_"+id) == "1"})
		}
		p.PublishSectionsJSON = mappe.SectionsJSON(secs)
	}
	snap, err := s.buildSnapshot(u, p)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	html := mappe.Render(snap, "preview", s.publicBase())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(html))
}

func (s *Server) persistPublish(u *models.User, p *models.Profile, rotate bool) (string, error) {
	snap, err := s.buildSnapshot(u, p)
	if err != nil {
		return "", err
	}
	var token string
	existing, _ := s.Store.ActivePublication(p.ID)
	if !rotate && existing != nil {
		token = existing.PublicToken
	} else {
		token, err = auth.NewToken()
		if err != nil {
			return "", err
		}
	}
	html := mappe.Render(snap, token, s.publicBase())
	dir := filepath.Join(s.Store.UploadDir, "mappen", token)
	_ = os.MkdirAll(dir, 0o755)
	htmlPath := filepath.Join(dir, "index.html")
	if err := os.WriteFile(htmlPath, []byte(html), 0o644); err != nil {
		return "", err
	}
	rel, _ := s.Store.RelPath(htmlPath)
	// copy photo/video into mappe folder for snapshot isolation (optional best-effort)
	if p.PhotoPath != "" {
		_ = copyFile(s.Store.AbsUpload(p.PhotoPath), filepath.Join(dir, "photo"+filepath.Ext(p.PhotoPath)))
	}
	if p.VideoPath != "" {
		_ = copyFile(s.Store.AbsUpload(p.VideoPath), filepath.Join(dir, "video"+filepath.Ext(p.VideoPath)))
	}
	hash := auth.HashToken(s.Pepper, token)
	if rotate {
		_, err = s.Store.RotatePublication(p.ID, token, hash, snap, rel)
	} else {
		_, err = s.Store.UpsertPublication(p.ID, token, hash, snap, rel)
	}
	return token, err
}

func copyFile(src, dst string) error {
	in, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, in, 0o644)
}

func (s *Server) handlePublish(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if _, err := s.persistPublish(u, p, false); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.flashRedirect(w, r, "/app/mappe", "Mappe veröffentlicht / aktualisiert.")
}

func (s *Server) handleRotate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if _, err := s.persistPublish(u, p, true); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.flashRedirect(w, r, "/app/mappe", "Link rotiert — alte Mappe-URLs sind ungültig. Aktive QR zeigen auf die neue Mappe.")
}

func (s *Server) handlePublicMappe(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	hash := auth.HashToken(s.Pepper, token)
	pub, err := s.Store.PublicationByTokenHash(hash)
	if err != nil || pub == nil {
		http.Error(w, "Mappe nicht gefunden", 404)
		return
	}
	if pub.Status != "published" {
		http.Error(w, "Diese Mappe ist nicht mehr verfügbar.", 410)
		return
	}
	if pub.HTMLPath != "" {
		abs := s.Store.AbsUpload(pub.HTMLPath)
		if b, err := os.ReadFile(abs); err == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive")
			_, _ = w.Write(b)
			return
		}
	}
	var snap models.MappeSnapshot
	if err := json.Unmarshal([]byte(pub.SnapshotJSON), &snap); err != nil {
		http.Error(w, "Snapshot ungültig", 500)
		return
	}
	html := mappe.Render(snap, token, s.publicBase())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive")
	_, _ = w.Write([]byte(html))
}

func (s *Server) resolvePub(token string) (*models.Publication, error) {
	hash := auth.HashToken(s.Pepper, token)
	return s.Store.PublicationByTokenHash(hash)
}

func (s *Server) handlePublicPhoto(w http.ResponseWriter, r *http.Request) {
	pub, err := s.resolvePub(r.PathValue("token"))
	if err != nil || pub == nil || pub.Status != "published" {
		http.NotFound(w, r)
		return
	}
	p, _ := s.Store.ProfileByID(pub.ProfileID)
	if p == nil || p.PhotoPath == "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, s.Store.AbsUpload(p.PhotoPath))
}

func (s *Server) handlePublicVideo(w http.ResponseWriter, r *http.Request) {
	pub, err := s.resolvePub(r.PathValue("token"))
	if err != nil || pub == nil || pub.Status != "published" {
		http.NotFound(w, r)
		return
	}
	p, _ := s.Store.ProfileByID(pub.ProfileID)
	if p == nil || p.VideoPath == "" {
		http.NotFound(w, r)
		return
	}
	abs := s.Store.AbsUpload(p.VideoPath)
	if p.VideoMime != "" {
		w.Header().Set("Content-Type", p.VideoMime)
	}
	http.ServeFile(w, r, abs)
}

func (s *Server) handlePublicDoc(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	docID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	pub, err := s.resolvePub(token)
	if err != nil || pub == nil || pub.Status != "published" {
		http.NotFound(w, r)
		return
	}
	var path, title string
	err = s.Store.DB.QueryRow(
		`SELECT file_path, title FROM documents WHERE id=? AND profile_id=?`, docID, pub.ProfileID,
	).Scan(&path, &title)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	disposition := "inline"
	if r.URL.Query().Get("download") == "1" {
		disposition = "download"
	}
	_ = s.Store.RecordDocEvent(pub.ID, 0, fmt.Sprintf("%d", docID), title, disposition)
	w.Header().Set("Content-Type", "application/pdf")
	cd := "inline"
	if disposition == "download" {
		cd = "attachment"
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename="%s.pdf"`, cd, strings.ReplaceAll(title, `"`, "")))
	http.ServeFile(w, r, s.Store.AbsUpload(path))
}

func (s *Server) handlePublicRef(w http.ResponseWriter, r *http.Request) {
	pub, err := s.resolvePub(r.PathValue("token"))
	if err != nil || pub == nil {
		http.NotFound(w, r)
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	ref, _ := s.Store.ReferenceByID(id, pub.ProfileID)
	if ref == nil || ref.LogoPath == "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, s.Store.AbsUpload(ref.LogoPath))
}

func (s *Server) handlePublicVCard(w http.ResponseWriter, r *http.Request) {
	pub, err := s.resolvePub(r.PathValue("token"))
	if err != nil || pub == nil || pub.Status != "published" {
		http.NotFound(w, r)
		return
	}
	var snap models.MappeSnapshot
	_ = json.Unmarshal([]byte(pub.SnapshotJSON), &snap)
	vcf := fmt.Sprintf("BEGIN:VCARD\nVERSION:3.0\nN:%s;%s;;;\nFN:%s %s\nTEL:%s\nEMAIL:%s\nORG:%s\nURL:%s\nEND:VCARD\n",
		snap.LastName, snap.FirstName, snap.FirstName, snap.LastName, snap.Phone, snap.Email, snap.Headline, snap.WebsiteURL)
	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="kontakt.vcf"`)
	_, _ = w.Write([]byte(vcf))
}

func (s *Server) handleDwell(w http.ResponseWriter, r *http.Request) {
	var raw map[string]any
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	str := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := raw[k]; ok {
				switch t := v.(type) {
				case string:
					return t
				}
			}
		}
		return ""
	}
	num := func(keys ...string) int {
		for _, k := range keys {
			if v, ok := raw[k]; ok {
				switch t := v.(type) {
				case float64:
					return int(t)
				case int:
					return t
				case json.Number:
					i, _ := t.Int64()
					return int(i)
				}
			}
		}
		return 0
	}
	// Accept both Go snake_case and Next camelCase payloads from mappe.ts clientScripts.
	pubToken := str("publication_token", "publicationToken")
	qrToken := str("qr_token", "qrToken")
	visitor := str("visitor", "visitorSession")
	delta := num("delta_ms", "activeMsDelta")
	if delta < 0 {
		delta = 0
	}
	if delta > 60000 {
		delta = 60000
	}
	pub, err := s.resolvePub(pubToken)
	if err != nil || pub == nil || pub.Status != "published" {
		w.WriteHeader(204)
		return
	}
	var qrID int64
	if qrToken != "" {
		if qr, _ := s.Store.QRByTokenHash(auth.HashToken(s.Pepper, qrToken)); qr != nil {
			qrID = qr.ID
		}
	}
	_ = s.Store.UpsertPageSession(pub.ID, qrID, visitor, delta)
	w.WriteHeader(204)
}
