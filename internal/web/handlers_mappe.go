package web

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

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
	versions, _ := s.Store.PublicationsByProfile(p.ID)
	var publicURL string
	stale := false
	if pub != nil {
		publicURL = s.publicBase() + "/m/" + pub.PublicToken
		stale = p.UpdatedAt.After(pub.PublishedAt)
	}
	docs, _ := s.Store.ListDocuments(p.ID)
	s.page(w, r, "mappe.html", map[string]any{
		"User": u, "Profile": p, "Pub": pub, "Versions": versions, "PublicURL": publicURL, "Stale": stale, "Docs": docs,
		"TemplateLabel": mappe.TemplateLabels[p.PublishTemplate],
		"Sections":      mappe.ParseSections(p.PublishSectionsJSON), "Templates": mappe.TemplateOrder,
		"TemplateLabels": mappe.TemplateLabels, "TemplateHints": mappe.TemplateHints, "SectionLabels": mappe.SectionLabels,
	})
}

func (s *Server) handleMappeVersionPreview(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	version, err := s.Store.PublicationByID(id)
	if err != nil || version == nil || version.ProfileID != p.ID {
		http.NotFound(w, r)
		return
	}
	var snap models.MappeSnapshot
	if err := json.Unmarshal([]byte(version.SnapshotJSON), &snap); err != nil {
		http.Error(w, "Version ungültig", http.StatusInternalServerError)
		return
	}
	html, err := mappe.RenderWithOptions(snap, "preview", s.publicBase(), true)
	if err != nil {
		http.Error(w, "Version konnte nicht gerendert werden", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write([]byte(html))
}

func (s *Server) handleMappePublishGet(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/app/mappe#veroeffentlichung", http.StatusSeeOther)
}

func parseRequestForm(r *http.Request) {
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		_ = r.ParseMultipartForm(2 << 20)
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
	if err := s.Store.SaveProfile(p); err != nil {
		http.Error(w, "Einstellungen konnten nicht gespeichert werden.", 500)
		return
	}
	if r.FormValue("publish") == "1" {
		s.handlePublish(w, r)
		return
	}
	s.flashRedirect(w, r, "/app/mappe#veroeffentlichung", "Einstellungen gespeichert.")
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
	if r.FormValue("video_crt") != "" || len(r.Form["section_id"]) > 0 {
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
	html, err := mappe.RenderWithOptions(snap, "preview", s.publicBase(), true)
	if err != nil {
		http.Error(w, "Vorschau konnte nicht gerendert werden.", 503)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(html))
}

func (s *Server) snapshotDir(token string) string {
	return filepath.Join(s.Store.UploadDir, "mappen", token)
}

func findSnapshotFile(dir, prefix string) string {
	matches, _ := filepath.Glob(filepath.Join(dir, prefix+".*"))
	if len(matches) > 0 {
		return matches[0]
	}
	return ""
}

func (s *Server) persistPublish(u *models.User, p *models.Profile, rotate bool) (string, error) {
	// Build and render into a private revision first. The active revision is
	// switched in SQLite only after every referenced file has been copied.
	s.publishMu.Lock()
	defer s.publishMu.Unlock()
	snap, err := s.buildSnapshot(u, p)
	if err != nil {
		return "", err
	}
	restrictSnapshot(&snap)
	existing, err := s.Store.ActivePublication(p.ID)
	if err != nil {
		return "", err
	}
	var token string
	if !rotate && existing != nil && existing.PublicToken != "" {
		token = existing.PublicToken
	} else {
		token, err = auth.NewToken()
		if err != nil {
			return "", err
		}
	}
	html, err := mappe.RenderWithOptions(snap, token, s.publicBase(), false)
	if err != nil {
		return "", err
	}
	root := s.snapshotDir(token)
	if err = os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(root, "rev-")
	if err != nil {
		return "", err
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.RemoveAll(dir)
		}
	}()
	if err = os.Mkdir(filepath.Join(dir, "docs"), 0700); err != nil {
		return "", err
	}
	if err = os.Mkdir(filepath.Join(dir, "refs"), 0700); err != nil {
		return "", err
	}
	htmlPath := filepath.Join(dir, "index.html")
	if err = os.WriteFile(htmlPath, []byte(html), 0600); err != nil {
		return "", err
	}
	rel, err := s.Store.RelPath(htmlPath)
	if err != nil {
		return "", err
	}
	if snap.HasPhoto {
		if err = copyFile(s.Store.AbsUpload(p.PhotoPath), filepath.Join(dir, "photo"+filepath.Ext(p.PhotoPath))); err != nil {
			return "", err
		}
	}
	if snap.HasVideo {
		if err = copyFile(s.Store.AbsUpload(p.VideoPath), filepath.Join(dir, "video"+filepath.Ext(p.VideoPath))); err != nil {
			return "", err
		}
	}
	for _, d := range snap.Documents {
		var path string
		err = s.Store.DB.QueryRow(`SELECT file_path FROM documents WHERE id=? AND profile_id=?`, d.ID, p.ID).Scan(&path)
		if err != nil {
			return "", err
		}
		if err = copyFile(s.Store.AbsUpload(path), filepath.Join(dir, "docs", fmt.Sprintf("%d.pdf", d.ID))); err != nil {
			return "", err
		}
	}
	for _, item := range snap.References {
		if !item.HasLogo {
			continue
		}
		ref, err := s.Store.ReferenceByID(item.ID, p.ID)
		if err != nil {
			return "", err
		}
		if ref == nil {
			return "", fmt.Errorf("Referenz nicht verfügbar")
		}
		if err = copyFile(s.Store.AbsUpload(ref.LogoPath), filepath.Join(dir, "refs", fmt.Sprintf("%d%s", ref.ID, filepath.Ext(ref.LogoPath)))); err != nil {
			return "", err
		}
	}
	hash := auth.HashToken(s.Pepper, token)
	if rotate {
		_, err = s.Store.RotatePublication(p.ID, token, hash, snap, rel)
	} else {
		_, err = s.Store.UpsertPublication(p.ID, token, hash, snap, rel)
	}
	if err != nil {
		return "", err
	}
	committed = true
	if existing != nil && existing.HTMLPath != "" {
		prior := filepath.Dir(s.Store.AbsUpload(existing.HTMLPath))
		if rotate {
			_ = os.RemoveAll(s.snapshotDir(existing.PublicToken))
		} else if strings.HasPrefix(filepath.Base(prior), "rev-") {
			_ = os.RemoveAll(prior)
		}
	}
	return token, nil
}

func restrictSnapshot(snap *models.MappeSnapshot) {
	if !sectionVisible(*snap, "photo") {
		snap.HasPhoto = false
	}
	if !sectionVisible(*snap, "video") {
		snap.HasVideo = false
		snap.VideoMime = ""
	}
	if !sectionVisible(*snap, "documents") {
		snap.Documents = nil
	}
	if !sectionVisible(*snap, "references") {
		snap.References = nil
	}
	if !sectionVisible(*snap, "contact") {
		snap.Email, snap.Phone, snap.Street, snap.City, snap.PostalCode, snap.Country, snap.LinkedInURL, snap.WebsiteURL = "", "", "", "", "", "", "", ""
	}
}

func sectionVisible(snap models.MappeSnapshot, id string) bool {
	for _, section := range snap.Sections {
		if section.ID == id {
			return section.Enabled
		}
	}
	return len(snap.Sections) == 0
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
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

func (s *Server) handleUnpublish(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	s.publishMu.Lock()
	defer s.publishMu.Unlock()
	existing, _ := s.Store.ActivePublication(p.ID)
	if err := s.Store.RetirePublications(p.ID); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if existing != nil && existing.PublicToken != "" {
		_ = os.RemoveAll(s.snapshotDir(existing.PublicToken))
	}
	s.flashRedirect(w, r, "/app/mappe", "Mappe offline genommen — der bisherige Link ist deaktiviert.")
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
	var snap models.MappeSnapshot
	if err := json.Unmarshal([]byte(pub.SnapshotJSON), &snap); err != nil {
		http.Error(w, "Snapshot ungültig", 500)
		return
	}
	// Current revisions were rendered from the restricted snapshot. Re-render legacy
	// snapshots with a hidden contact section because older layouts could embed its fields.
	if pub.HTMLPath != "" && (sectionVisible(snap, "contact") || strings.HasPrefix(filepath.Base(filepath.Dir(pub.HTMLPath)), "rev-")) {
		if b, err := os.ReadFile(s.Store.AbsUpload(pub.HTMLPath)); err == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(b)
			return
		}
	}
	restrictSnapshot(&snap)
	html, err := mappe.RenderWithOptions(snap, token, s.publicBase(), false)
	if err != nil {
		http.Error(w, "Mappe vorübergehend nicht verfügbar.", 503)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive")
	_, _ = w.Write([]byte(html))
}

func (s *Server) resolvePub(token string) (*models.Publication, error) {
	hash := auth.HashToken(s.Pepper, token)
	return s.Store.PublicationByTokenHash(hash)
}

func (s *Server) publicSnapshot(r *http.Request, section string) (*models.Publication, models.MappeSnapshot, bool) {
	var snap models.MappeSnapshot
	pub, err := s.resolvePub(r.PathValue("token"))
	ok := err == nil && pub != nil && pub.Status == "published" &&
		json.Unmarshal([]byte(pub.SnapshotJSON), &snap) == nil && sectionVisible(snap, section)
	return pub, snap, ok
}

func (s *Server) publishedDir(pub *models.Publication) string {
	if pub.HTMLPath != "" {
		return filepath.Dir(s.Store.AbsUpload(pub.HTMLPath))
	}
	return s.snapshotDir(pub.PublicToken)
}

func (s *Server) handlePublicPhoto(w http.ResponseWriter, r *http.Request) {
	pub, snap, ok := s.publicSnapshot(r, "photo")
	if ok && snap.HasPhoto {
		if path := findSnapshotFile(s.publishedDir(pub), "photo"); path != "" {
			http.ServeFile(w, r, path)
			return
		}
	}
	http.NotFound(w, r)
}

func (s *Server) handlePublicVideo(w http.ResponseWriter, r *http.Request) {
	pub, snap, ok := s.publicSnapshot(r, "video")
	if ok && snap.HasVideo {
		if path := findSnapshotFile(s.publishedDir(pub), "video"); path != "" {
			if snap.VideoMime != "" {
				w.Header().Set("Content-Type", snap.VideoMime)
			}
			http.ServeFile(w, r, path)
			return
		}
	}
	http.NotFound(w, r)
}

func (s *Server) handlePublicDoc(w http.ResponseWriter, r *http.Request) {
	pub, snap, ok := s.publicSnapshot(r, "documents")
	if !ok {
		http.NotFound(w, r)
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	for _, doc := range snap.Documents {
		if doc.ID != id {
			continue
		}
		f, err := os.Open(filepath.Join(s.publishedDir(pub), "docs", fmt.Sprintf("%d.pdf", id)))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		disposition, action := "inline", "inline"
		if r.URL.Query().Get("download") == "1" {
			disposition, action = "attachment", "download"
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": doc.Title + ".pdf"}))
		if r.Method == http.MethodGet {
			qrID := s.resolveQRID(r.URL.Query().Get("qr"), pub.ProfileID)
			if err := s.Store.RecordDocEvent(pub.ID, qrID, strconv.FormatInt(id, 10), doc.Title, action); err != nil {
				log.Printf("document analytics: %v", err)
			}
		}
		http.ServeContent(w, r, info.Name(), info.ModTime(), f)
		return
	}
	http.NotFound(w, r)
}

func (s *Server) handlePublicRef(w http.ResponseWriter, r *http.Request) {
	pub, snap, ok := s.publicSnapshot(r, "references")
	if !ok {
		http.NotFound(w, r)
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	for _, ref := range snap.References {
		if ref.ID == id && ref.HasLogo {
			if path := findSnapshotFile(filepath.Join(s.publishedDir(pub), "refs"), strconv.FormatInt(id, 10)); path != "" {
				http.ServeFile(w, r, path)
				return
			}
		}
	}
	http.NotFound(w, r)
}

func escapeVCard(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		"\r\n", `\n`,
		"\n", `\n`,
		"\r", `\n`,
		`;`, `\;`,
		`,`, `\,`,
	)
	return r.Replace(strings.TrimSpace(s))
}

func (s *Server) handlePublicVCard(w http.ResponseWriter, r *http.Request) {
	_, snap, ok := s.publicSnapshot(r, "contact")
	if !ok {
		http.NotFound(w, r)
		return
	}
	var b strings.Builder
	b.WriteString("BEGIN:VCARD\nVERSION:3.0\n")
	fmt.Fprintf(&b, "N:%s;%s;;;\n", escapeVCard(snap.LastName), escapeVCard(snap.FirstName))
	fmt.Fprintf(&b, "FN:%s\n", escapeVCard(strings.TrimSpace(snap.FirstName+" "+snap.LastName)))
	if strings.TrimSpace(snap.Phone) != "" {
		fmt.Fprintf(&b, "TEL:%s\n", escapeVCard(snap.Phone))
	}
	if strings.TrimSpace(snap.Email) != "" {
		fmt.Fprintf(&b, "EMAIL:%s\n", escapeVCard(snap.Email))
	}
	if strings.TrimSpace(snap.Headline) != "" {
		fmt.Fprintf(&b, "TITLE:%s\n", escapeVCard(snap.Headline))
	}
	if strings.TrimSpace(snap.Street) != "" || strings.TrimSpace(snap.City) != "" || strings.TrimSpace(snap.PostalCode) != "" || strings.TrimSpace(snap.Country) != "" {
		fmt.Fprintf(&b, "ADR;TYPE=HOME:;;%s;%s;;%s;%s\n",
			escapeVCard(snap.Street), escapeVCard(snap.City), escapeVCard(snap.PostalCode), escapeVCard(snap.Country))
	}
	if strings.TrimSpace(snap.WebsiteURL) != "" {
		fmt.Fprintf(&b, "URL:%s\n", escapeVCard(snap.WebsiteURL))
	}
	b.WriteString("END:VCARD\n")
	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="kontakt.vcf"`)
	_, _ = w.Write([]byte(b.String()))
}

func (s *Server) handleDwell(w http.ResponseWriter, r *http.Request) {
	if !dwellAttempts.allow(s.requestIP(r), 180, time.Minute) {
		http.Error(w, "Zu viele Anfragen.", 429)
		return
	}
	var raw map[string]any
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&raw); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	if dec.Decode(new(any)) != io.EOF {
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
					if t > 60000 {
						return 60000
					}
					if t < 0 {
						return 0
					}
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
	ended, _ := raw["ended"].(bool)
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
	eventID := str("eventId", "event_id")
	if visitor == "" || len(visitor) > 128 || len(eventID) > 128 {
		http.Error(w, "Ungültige Besucherkennung.", 400)
		return
	}
	qrID := s.resolveQRID(qrToken, pub.ProfileID)
	if err := s.Store.UpsertPageSession(pub.ID, qrID, auth.HashToken(s.Pepper, visitor), eventID, delta, ended); err != nil {
		log.Printf("dwell analytics: %v", err)
		http.Error(w, "Dienst vorübergehend nicht verfügbar.", 503)
		return
	}
	w.WriteHeader(204)
}

func (s *Server) resolveQRID(qrToken string, profileID int64) int64 {
	qrToken = strings.TrimSpace(qrToken)
	if qrToken == "" {
		return 0
	}
	qr, err := s.Store.QRByTokenHash(auth.HashToken(s.Pepper, qrToken))
	if err != nil || qr == nil || qr.ProfileID != profileID {
		return 0
	}
	return qr.ID
}
