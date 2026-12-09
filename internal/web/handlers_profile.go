package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	pub, _ := s.Store.ActivePublication(p.ID)
	careers, _ := s.Store.ListCareers(p.ID)
	docs, _ := s.Store.ListDocuments(p.ID)
	refs, _ := s.Store.ListReferences(p.ID)
	cards, _ := s.Store.ListShortCards(p.ID)
	qrs, _ := s.Store.ListQRs(p.ID)
	bundle, _ := s.Store.AnalyticsBundle(p.ID)
	var publicURL string
	stale := false
	if pub != nil {
		publicURL = s.publicBase() + "/m/" + pub.PublicToken
		stale = p.UpdatedAt.After(pub.PublishedAt)
	}
	readyCards := 0
	assigned := 0
	for _, c := range cards {
		if c.Status == "generated" {
			readyCards++
		}
	}
	for _, q := range qrs {
		if q.RecipientName != "" {
			assigned++
		}
	}
	type step struct {
		Done   bool
		Label  string
		Detail string
		Href   string
		CTA    string
	}
	photoNote, videoNote, pubDetail, pubCTA := "", "", "Noch nicht veröffentlicht", "Jetzt veröffentlichen"
	if p.PhotoPath != "" {
		photoNote = " · Foto vorhanden"
	}
	if p.VideoPath != "" {
		videoNote = " · Video aktiv"
	}
	if pub != nil {
		pubDetail = "Zuletzt aktualisiert am " + pub.PublishedAt.Format("02.01.2006")
		pubCTA = "Einstellungen"
	}
	steps := []step{
		{Done: strings.TrimSpace(p.ShortBio) != "" && len(careers) > 0, Label: "Profil & Werdegang pflegen",
			Detail: fmt.Sprintf("%d Stationen%s", len(careers), photoNote), Href: "/app/profil", CTA: "Profil öffnen"},
		{Done: len(docs) > 0 || p.VideoPath != "", Label: "Unterlagen (PDF) oder Video ergänzen",
			Detail: fmt.Sprintf("%d PDFs%s", len(docs), videoNote), Href: "/app/profil", CTA: "Medien prüfen"},
		{Done: pub != nil, Label: "Bewerbungsmappe veröffentlichen", Detail: pubDetail, Href: "/app/mappe/veroeffentlichen", CTA: pubCTA},
		{Done: readyCards > 0, Label: "Druckkarten-Serie mit QR drucken",
			Detail: fmt.Sprintf("%d fertige Serien · %d QR-Codes", readyCards, len(qrs)), Href: "/app/kurzinfos", CTA: "Druckkarten"},
	}
	doneSteps := 0
	for _, st := range steps {
		if st.Done {
			doneSteps++
		}
	}
	s.page(w, r, "dashboard.html", map[string]any{
		"User": u, "Profile": p, "Pub": pub, "PublicURL": publicURL, "Stale": stale,
		"Scans": bundle.TotalScans, "Sessions": bundle.SessionCount, "DocClicks": bundle.DocViews + bundle.DocDownloads,
		"QRCount": len(qrs), "AssignedQR": assigned,
		"CareerCount": len(careers), "RefCount": len(refs), "Steps": steps, "DoneSteps": doneSteps,
		"NeedsOnboarding": u.OnboardingCompletedAt == nil,
	})
}

func (s *Server) handleMediaPhoto(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if p == nil || p.PhotoPath == "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, s.Store.AbsUpload(p.PhotoPath))
}

func (s *Server) handleMediaVideo(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if p == nil || p.VideoPath == "" {
		http.NotFound(w, r)
		return
	}
	if p.VideoMime != "" {
		w.Header().Set("Content-Type", p.VideoMime)
	}
	http.ServeFile(w, r, s.Store.AbsUpload(p.VideoPath))
}

func (s *Server) handleMediaRef(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	ref, _ := s.Store.ReferenceByID(id, p.ID)
	if ref == nil || ref.LogoPath == "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, s.Store.AbsUpload(ref.LogoPath))
}

func (s *Server) handleProfileGet(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	careers, _ := s.Store.ListCareers(p.ID)
	docs, _ := s.Store.ListDocuments(p.ID)
	refs, _ := s.Store.ListReferences(p.ID)
	skills := parseSkills(p.SkillsJSON)
	editCareer, _ := strconv.ParseInt(r.URL.Query().Get("edit"), 10, 64)
	editRef, _ := strconv.ParseInt(r.URL.Query().Get("edit_ref"), 10, 64)
	s.page(w, r, "profile.html", map[string]any{
		"User": u, "Profile": p, "Careers": careers, "Docs": docs, "Refs": refs,
		"Skills": strings.Join(skills, ", "), "EditCareerID": editCareer, "EditRefID": editRef,
		"CareerCount": len(careers), "DocCount": len(docs),
	})
}

func (s *Server) handleProfilePost(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	p.FirstName = strings.TrimSpace(r.FormValue("first_name"))
	p.LastName = strings.TrimSpace(r.FormValue("last_name"))
	p.Headline = strings.TrimSpace(r.FormValue("headline"))
	p.ClaimQuote = strings.TrimSpace(r.FormValue("claim_quote"))
	p.ShortBio = strings.TrimSpace(r.FormValue("short_bio"))
	p.MiniBio = strings.TrimSpace(r.FormValue("mini_bio"))
	p.Phone = strings.TrimSpace(r.FormValue("phone"))
	p.City = strings.TrimSpace(r.FormValue("city"))
	p.Street = strings.TrimSpace(r.FormValue("street"))
	p.PostalCode = strings.TrimSpace(r.FormValue("postal_code"))
	p.Country = strings.TrimSpace(r.FormValue("country"))
	p.LinkedInURL = strings.TrimSpace(r.FormValue("linkedin_url"))
	p.WebsiteURL = strings.TrimSpace(r.FormValue("website_url"))
	b, _ := json.Marshal(splitSkills(r.FormValue("skills")))
	p.SkillsJSON = string(b)
	if err := s.Store.SaveProfile(p); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.flashRedirect(w, r, "/app/profil", "Profil gespeichert.")
}

func (s *Server) handlePhotoUpload(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		http.Error(w, "Upload zu groß", 400)
		return
	}
	file, hdr, err := r.FormFile("photo")
	if err != nil {
		s.flashRedirect(w, r, "/app/profil", "Kein Foto gewählt.")
		return
	}
	defer file.Close()
	ext := strings.ToLower(filepath.Ext(hdr.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		s.flashRedirect(w, r, "/app/profil", "Nur JPG/PNG/WebP.")
		return
	}
	dir := filepath.Join(s.Store.UploadDir, fmt.Sprintf("p%d", p.ID))
	_ = os.MkdirAll(dir, 0o755)
	abs := filepath.Join(dir, "photo"+ext)
	out, err := os.Create(abs)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer out.Close()
	if _, err := io.Copy(out, file); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	rel, _ := s.Store.RelPath(abs)
	p.PhotoPath = rel
	_ = s.Store.SaveProfile(p)
	s.flashRedirect(w, r, "/app/profil", "Foto gespeichert.")
}

func (s *Server) handlePhotoDelete(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if p.PhotoPath != "" {
		_ = os.Remove(s.Store.AbsUpload(p.PhotoPath))
		p.PhotoPath = ""
		_ = s.Store.SaveProfile(p)
	}
	s.flashRedirect(w, r, "/app/profil", "Foto gelöscht.")
}

func (s *Server) handleVideoUpload(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if err := r.ParseMultipartForm(80 << 20); err != nil {
		http.Error(w, "Upload zu groß (max. 80 MB)", 400)
		return
	}
	file, hdr, err := r.FormFile("video")
	if err != nil {
		s.flashRedirect(w, r, "/app/profil", "Kein Video gewählt.")
		return
	}
	defer file.Close()
	ext := strings.ToLower(filepath.Ext(hdr.Filename))
	mime := "video/mp4"
	switch ext {
	case ".mp4":
		mime = "video/mp4"
	case ".webm":
		mime = "video/webm"
	case ".mov":
		mime = "video/quicktime"
	default:
		s.flashRedirect(w, r, "/app/profil", "Nur MP4/WebM/MOV.")
		return
	}
	dir := filepath.Join(s.Store.UploadDir, fmt.Sprintf("p%d", p.ID))
	_ = os.MkdirAll(dir, 0o755)
	abs := filepath.Join(dir, "video"+ext)
	out, err := os.Create(abs)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer out.Close()
	if _, err := io.Copy(out, file); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	rel, _ := s.Store.RelPath(abs)
	p.VideoPath = rel
	p.VideoMime = mime
	_ = s.Store.SaveProfile(p)
	s.flashRedirect(w, r, "/app/profil#video", "Video gespeichert.")
}

func (s *Server) handleVideoDelete(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if p.VideoPath != "" {
		_ = os.Remove(s.Store.AbsUpload(p.VideoPath))
		p.VideoPath = ""
		p.VideoMime = ""
		_ = s.Store.SaveProfile(p)
	}
	s.flashRedirect(w, r, "/app/profil#video", "Video gelöscht.")
}

func (s *Server) handleCareerAdd(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	existing, _ := s.Store.ListCareers(p.ID)
	c := &models.CareerEntry{
		ProfileID: p.ID, Kind: r.FormValue("kind"), Title: strings.TrimSpace(r.FormValue("title")),
		Org: strings.TrimSpace(r.FormValue("org")), StartDate: strings.TrimSpace(r.FormValue("start_date")),
		EndDate: strings.TrimSpace(r.FormValue("end_date")), Description: strings.TrimSpace(r.FormValue("description")),
		Featured: r.FormValue("featured") == "1", IsHighestDegree: r.FormValue("is_highest_degree") == "1",
		SortOrder: len(existing),
	}
	if c.Kind == "" {
		c.Kind = "job"
	}
	_ = s.Store.AddCareer(c)
	s.flashRedirect(w, r, "/app/profil#career", "Station hinzugefügt.")
}

func (s *Server) handleCareerUpdate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	existing, _ := s.Store.CareerByID(id, p.ID)
	if existing == nil {
		s.flashRedirect(w, r, "/app/profil#career", "Station nicht gefunden.")
		return
	}
	action := r.FormValue("action")
	switch action {
	case "toggle_featured":
		existing.Featured = !existing.Featured
		_ = s.Store.UpdateCareer(existing)
		msg := "Als Schwerpunkt markiert."
		if !existing.Featured {
			msg = "Schwerpunkt entfernt."
		}
		s.flashRedirect(w, r, "/app/profil#career", msg)
		return
	case "toggle_degree":
		existing.IsHighestDegree = !existing.IsHighestDegree
		_ = s.Store.UpdateCareer(existing)
		msg := "Höchster Abschluss markiert."
		if !existing.IsHighestDegree {
			msg = "Abschluss-Markierung entfernt."
		}
		s.flashRedirect(w, r, "/app/profil#career", msg)
		return
	case "move_up", "move_down":
		list, _ := s.Store.ListCareers(p.ID)
		idx := -1
		for i := range list {
			if list[i].ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			s.flashRedirect(w, r, "/app/profil#career", "Station nicht gefunden.")
			return
		}
		swap := idx - 1
		if action == "move_down" {
			swap = idx + 1
		}
		if swap < 0 || swap >= len(list) {
			s.flashRedirect(w, r, "/app/profil#career", "Reihenfolge unverändert.")
			return
		}
		list[idx], list[swap] = list[swap], list[idx]
		ids := make([]int64, len(list))
		for i, c := range list {
			ids[i] = c.ID
		}
		_ = s.Store.ReorderCareers(p.ID, ids)
		s.flashRedirect(w, r, "/app/profil#career", "Reihenfolge gespeichert.")
		return
	}

	existing.Kind = r.FormValue("kind")
	if existing.Kind == "" {
		existing.Kind = "job"
	}
	existing.Title = strings.TrimSpace(r.FormValue("title"))
	existing.Org = strings.TrimSpace(r.FormValue("org"))
	existing.StartDate = strings.TrimSpace(r.FormValue("start_date"))
	existing.EndDate = strings.TrimSpace(r.FormValue("end_date"))
	existing.Description = strings.TrimSpace(r.FormValue("description"))
	existing.Featured = r.FormValue("featured") == "1"
	existing.IsHighestDegree = r.FormValue("is_highest_degree") == "1"
	_ = s.Store.UpdateCareer(existing)
	s.flashRedirect(w, r, "/app/profil#career", "Station aktualisiert.")
}

func (s *Server) handleCareerDelete(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	_ = s.Store.DeleteCareer(id, p.ID)
	s.flashRedirect(w, r, "/app/profil#career", "Station gelöscht.")
}

func (s *Server) handleCareerReorder(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	var ids []int64
	for _, raw := range r.Form["ids"] {
		id, _ := strconv.ParseInt(raw, 10, 64)
		if id > 0 {
			ids = append(ids, id)
		}
	}
	_ = s.Store.ReorderCareers(p.ID, ids)
	s.flashRedirect(w, r, "/app/profil#career", "Reihenfolge gespeichert.")
}

func (s *Server) handleRefAdd(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	refs, _ := s.Store.ListReferences(p.ID)
	if len(refs) >= 10 {
		s.flashRedirect(w, r, "/app/profil", "Maximal 10 Referenzen.")
		return
	}
	_ = r.ParseForm()
	ref := &models.Reference{
		ProfileID: p.ID, Name: strings.TrimSpace(r.FormValue("name")),
		Role: strings.TrimSpace(r.FormValue("role")), URL: strings.TrimSpace(r.FormValue("url")),
		SortOrder: len(refs),
	}
	if ref.Name == "" {
		s.flashRedirect(w, r, "/app/profil", "Name erforderlich.")
		return
	}
	_ = s.Store.AddReference(ref)
	s.flashRedirect(w, r, "/app/profil#refs", "Referenz hinzugefügt.")
}

func (s *Server) handleRefUpdate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	ref, _ := s.Store.ReferenceByID(id, p.ID)
	if ref == nil {
		s.flashRedirect(w, r, "/app/profil#refs", "Referenz nicht gefunden.")
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		s.flashRedirect(w, r, "/app/profil#refs", "Name erforderlich.")
		return
	}
	ref.Name = name
	ref.Role = strings.TrimSpace(r.FormValue("role"))
	ref.URL = strings.TrimSpace(r.FormValue("url"))
	_ = s.Store.UpdateReference(ref)
	s.flashRedirect(w, r, "/app/profil#refs", "Referenz gespeichert.")
}

func (s *Server) handleRefDelete(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	_ = s.Store.DeleteReference(id, p.ID)
	s.flashRedirect(w, r, "/app/profil#refs", "Referenz gelöscht.")
}

func (s *Server) handleRefLogo(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		http.Error(w, "Upload zu groß", 400)
		return
	}
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	ref, _ := s.Store.ReferenceByID(id, p.ID)
	if ref == nil {
		s.flashRedirect(w, r, "/app/profil", "Referenz nicht gefunden.")
		return
	}
	file, hdr, err := r.FormFile("logo")
	if err != nil {
		s.flashRedirect(w, r, "/app/profil", "Keine Datei.")
		return
	}
	defer file.Close()
	ext := strings.ToLower(filepath.Ext(hdr.Filename))
	dir := filepath.Join(s.Store.UploadDir, fmt.Sprintf("p%d", p.ID), "refs")
	_ = os.MkdirAll(dir, 0o755)
	abs := filepath.Join(dir, fmt.Sprintf("ref-%d%s", id, ext))
	out, err := os.Create(abs)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer out.Close()
	_, _ = io.Copy(out, file)
	rel, _ := s.Store.RelPath(abs)
	ref.LogoPath = rel
	_ = s.Store.UpdateReference(ref)
	s.flashRedirect(w, r, "/app/profil#refs", "Logo gespeichert.")
}

func (s *Server) handleDocUpload(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if err := r.ParseMultipartForm(12 << 20); err != nil {
		http.Error(w, "Upload zu groß", 400)
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		s.flashRedirect(w, r, "/app/profil", "Keine Datei.")
		return
	}
	defer file.Close()
	if !strings.EqualFold(filepath.Ext(hdr.Filename), ".pdf") {
		s.flashRedirect(w, r, "/app/profil", "Nur PDF.")
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		title = strings.TrimSuffix(hdr.Filename, filepath.Ext(hdr.Filename))
	}
	dir := filepath.Join(s.Store.UploadDir, fmt.Sprintf("p%d", p.ID), "docs")
	_ = os.MkdirAll(dir, 0o755)
	abs := filepath.Join(dir, fmt.Sprintf("doc-%d.pdf", time.Now().UnixNano()))
	out, err := os.Create(abs)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer out.Close()
	n, err := io.Copy(out, file)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	rel, _ := s.Store.RelPath(abs)
	docs, _ := s.Store.ListDocuments(p.ID)
	_ = s.Store.AddDocument(&models.Document{ProfileID: p.ID, Title: title, FilePath: rel, SizeBytes: n, SortOrder: len(docs)})
	s.flashRedirect(w, r, "/app/profil#docs", "Dokument hochgeladen.")
}

func (s *Server) handleDocDelete(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	_ = s.Store.DeleteDocument(id, p.ID)
	s.flashRedirect(w, r, "/app/profil#docs", "Dokument gelöscht.")
}

func (s *Server) handleDocRename(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		s.flashRedirect(w, r, "/app/profil#docs", "Titel erforderlich.")
		return
	}
	docs, _ := s.Store.ListDocuments(p.ID)
	for _, d := range docs {
		if d.ID == id {
			d.Title = title
			_ = s.Store.UpdateDocument(&d)
			s.flashRedirect(w, r, "/app/profil#docs", "Dokument umbenannt.")
			return
		}
	}
	s.flashRedirect(w, r, "/app/profil#docs", "Dokument nicht gefunden.")
}

func (s *Server) handleDocReorder(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	action := r.FormValue("action")
	if id > 0 && (action == "move_up" || action == "move_down") {
		list, _ := s.Store.ListDocuments(p.ID)
		idx := -1
		for i := range list {
			if list[i].ID == id {
				idx = i
				break
			}
		}
		if idx >= 0 {
			swap := idx - 1
			if action == "move_down" {
				swap = idx + 1
			}
			if swap >= 0 && swap < len(list) {
				list[idx], list[swap] = list[swap], list[idx]
				ids := make([]int64, len(list))
				for i, d := range list {
					ids[i] = d.ID
				}
				_ = s.Store.ReorderDocuments(p.ID, ids)
				s.flashRedirect(w, r, "/app/profil#docs", "Reihenfolge gespeichert.")
				return
			}
		}
	}
	var ids []int64
	for _, raw := range r.Form["ids"] {
		nid, _ := strconv.ParseInt(raw, 10, 64)
		if nid > 0 {
			ids = append(ids, nid)
		}
	}
	if len(ids) > 0 {
		_ = s.Store.ReorderDocuments(p.ID, ids)
	}
	s.flashRedirect(w, r, "/app/profil#docs", "Dokumentreihenfolge gespeichert.")
}
