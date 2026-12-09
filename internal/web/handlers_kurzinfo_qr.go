package web

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"image/color"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/pdf"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/qrstyle"
)

func (s *Server) qrStyleAndLogo(p *models.Profile) (qrstyle.Style, string) {
	st := qrstyle.Parse(p.QRStyleJSON)
	logo := ""
	if p.QRLogoPath != "" {
		logo = s.Store.AbsUpload(p.QRLogoPath)
	}
	return st, logo
}

func (s *Server) handleKurzinfosGet(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	pub, _ := s.Store.ActivePublication(p.ID)
	cards, _ := s.Store.ListShortCards(p.ID)
	editID, _ := strconv.ParseInt(r.URL.Query().Get("edit"), 10, 64)
	edit, _ := s.Store.ShortCardByID(editID, p.ID)
	design := s.loadSeriesDesign(p, edit)
	careers, _ := s.Store.ListCareers(p.ID)
	facts := pdf.BuildFacts(p, careers, parseSkills(p.SkillsJSON))
	stale := pub != nil && p.UpdatedAt.After(pub.PublishedAt)
	s.page(w, r, "kurzinfos.html", map[string]any{
		"User": u, "Profile": p, "Pub": pub, "Stale": stale, "Cards": cards, "Facts": facts,
		"Design": design, "EditCard": edit, "ConvertProfileLogo": profileLogoNeedsPNG(p), "LegacyQRStyle": qrstyle.Parse(p.QRStyleJSON),
		"ColorTemplates": pdf.TemplatesForMode("color"),
		"BWTemplates":    pdf.TemplatesForMode("bw"),
	})
}

func (s *Server) handleQRStyleSave(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		_ = r.ParseForm()
	}
	st := qrstyle.Parse(p.QRStyleJSON)
	if r.FormValue("reset_colors") == "1" {
		st = qrstyle.Parse("")
	} else {
		if fg := strings.TrimSpace(r.FormValue("qr_fg")); fg != "" {
			_, st.Foreground = qrstyle.ParseHexColor(fg, color.RGBA{0, 0, 0, 255})
		}
		if bg := strings.TrimSpace(r.FormValue("qr_bg")); bg != "" {
			_, st.Background = qrstyle.ParseHexColor(bg, color.RGBA{255, 255, 255, 255})
		}
	}
	if b, err := json.Marshal(st); err == nil {
		p.QRStyleJSON = string(b)
	}
	if r.FormValue("remove_logo") == "1" && p.QRLogoPath != "" {
		_ = os.Remove(s.Store.AbsUpload(p.QRLogoPath))
		p.QRLogoPath = ""
	}
	if file, _, err := r.FormFile("qr_logo"); err == nil {
		defer file.Close()
		head, sniffErr := sniffFileHead(file)
		if sniffErr != nil {
			s.flashRedirect(w, r, "/app/kurzinfos", "QR-Logo konnte nicht gelesen werden.")
			return
		}
		ct := http.DetectContentType(head)
		ext := ""
		switch ct {
		case "image/png":
			ext = ".png"
		case "image/jpeg":
			ext = ".jpg"
		case "image/gif":
			ext = ".gif"
		default:
			s.flashRedirect(w, r, "/app/kurzinfos", "QR-Logo muss PNG, JPG oder GIF sein.")
			return
		}
		abs := filepath.Join(s.Store.UploadDir, fmt.Sprintf("p%d", p.ID), "qr-logo"+ext)
		if _, werr := writeMultipartFile(file, abs); werr != nil {
			http.Error(w, werr.Error(), 500)
			return
		}
		rel, _ := s.Store.RelPath(abs)
		if p.QRLogoPath != "" && p.QRLogoPath != rel {
			_ = os.Remove(s.Store.AbsUpload(p.QRLogoPath))
		}
		p.QRLogoPath = rel
	}
	_ = s.Store.SaveProfile(p)
	s.flashRedirect(w, r, "/app/kurzinfos", "QR-Design gespeichert (gilt für neue Einzel-QRs).")
}

func (s *Server) handleMediaQRLogo(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if p == nil || p.QRLogoPath == "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, s.Store.AbsUpload(p.QRLogoPath))
}

func resolveCardDegree(careers []models.CareerEntry) string {
	degree := ""
	for _, c := range careers {
		if c.IsHighestDegree || (degree == "" && c.Kind == "education") {
			degree = strings.TrimSpace(c.Title)
			if c.IsHighestDegree {
				break
			}
		}
	}
	if degree == "" || strings.Contains(strings.ToLower(degree), "betriebswirt") {
		return "Dipl.Betriebswirt (FH)"
	}
	return degree
}

func (s *Server) handleKurzinfoPreview(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	parseRequestForm(r)
	size := r.FormValue("print_size")
	if size == "" {
		size = "a6"
	}
	layout := r.FormValue("print_layout")
	if layout == "" {
		layout = "single"
	}
	mode, templateID := pdf.ResolveTemplate(r.FormValue("print_mode"), r.FormValue("template_id"))
	showPhoto := r.FormValue("show_photo") == "1"
	careers, _ := s.Store.ListCareers(p.ID)
	skills := parseSkills(p.SkillsJSON)
	facts := pdf.BuildFacts(p, careers, skills)
	degree := resolveCardDegree(careers)
	mini := p.MiniBio
	if mini == "" {
		mini = p.ShortBio
	}
	tmpDir, err := os.MkdirTemp(s.Store.UploadDir, ".mw-preview-*")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer os.RemoveAll(tmpDir)
	qrPNG := filepath.Join(tmpDir, "qr.png")
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	card, _ := s.Store.ShortCardByID(id, p.ID)
	if card != nil {
		size, layout, showPhoto = card.PrintSize, card.PrintLayout, card.ShowPhoto
		mode, templateID = pdf.ResolveTemplate(card.PrintMode, card.TemplateID)
	}
	design, err := s.readSeriesDesign(r, p, s.loadSeriesDesign(p, card), tmpDir, true)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	st, logoAbs := design.render(p, mode == "bw", s.Store.AbsUpload)
	if r.FormValue("series_design") == "1" && !st.PrintableContrast() {
		http.Error(w, "QR-Farben haben zu wenig Kontrast.", 422)
		return
	}
	if err := qrstyle.WritePNGStyled(qrPNG, s.publicBase()+"/q/preview", 256, st, logoAbs); err != nil {
		http.Error(w, "QR-Vorschau konnte nicht erzeugt werden.", 422)
		return
	}
	photo := ""
	if showPhoto && p.PhotoPath != "" {
		photo = s.Store.AbsUpload(p.PhotoPath)
	}
	out := filepath.Join(tmpDir, "preview.pdf")
	err = pdf.GenerateSeries(pdf.SeriesInput{
		Title: "Vorschau", OutPath: out, PrintLayout: layout,
		Cards: []pdf.CardInput{{
			Name: p.FullName(), Headline: p.Headline, Degree: degree, MiniBio: mini,
			Facts: facts, Claim: p.ClaimQuote, City: p.City, Email: u.Email, Phone: p.Phone,
			QRPNGPath: qrPNG, PhotoPath: photo, CopyLabel: "Vorschau",
			PrintSize: size, ShowPhoto: showPhoto, Mode: mode, TemplateID: templateID,
		}},
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, out)
}

func (s *Server) handleKurzinfoCreate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	pub, _ := s.Store.ActivePublication(p.ID)
	if pub == nil {
		s.flashRedirect(w, r, "/app/kurzinfos", "Zuerst Mappe veröffentlichen.")
		return
	}
	parseRequestForm(r)
	qty, _ := strconv.Atoi(r.FormValue("quantity"))
	if qty < 1 {
		qty = 1
	}
	if qty > 50 {
		qty = 50
	}
	mode, templateID := pdf.ResolveTemplate(r.FormValue("print_mode"), r.FormValue("template_id"))
	c := &models.ShortCard{
		ProfileID: p.ID, PublicationID: pub.ID,
		Title:     strings.TrimSpace(r.FormValue("title")),
		PrintSize: r.FormValue("print_size"), PrintLayout: r.FormValue("print_layout"),
		PrintMode: mode, TemplateID: templateID,
		Quantity: qty, ShowPhoto: r.FormValue("show_photo") == "1", Status: "draft",
		ContentJSON: "{}",
	}
	if c.Title == "" {
		c.Title = "Druckkarten"
	}
	if c.PrintSize == "" {
		c.PrintSize = "a6"
	}
	if c.PrintLayout == "" {
		c.PrintLayout = "a4_sheet"
	}
	dir, err := os.MkdirTemp(s.Store.UploadDir, ".series-design-")
	if err != nil {
		http.Error(w, "Speicher nicht verfügbar.", 500)
		return
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(dir)
		}
	}()
	design, err := s.readSeriesDesign(r, p, s.loadSeriesDesign(p, nil), dir, false)
	if err != nil {
		s.flashRedirect(w, r, "/app/kurzinfos", err.Error())
		return
	}
	style, _ := design.render(p, mode == "bw", s.Store.AbsUpload)
	if !style.PrintableContrast() {
		s.flashRedirect(w, r, "/app/kurzinfos", "QR-Farben haben zu wenig Kontrast. Bitte einen helleren Hintergrund oder dunklere Module wählen.")
		return
	}
	raw, _ := json.Marshal(design)
	c.ContentJSON = string(raw)
	if err := s.Store.CreateShortCard(c); err != nil {
		http.Error(w, "Serie konnte nicht gespeichert werden.", 500)
		return
	}
	keep = design.LogoPath != ""
	s.flashRedirect(w, r, "/app/kurzinfos", "Serie angelegt.")
}

func (s *Server) handleKurzinfoDelete(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	s.seriesMu.Lock()
	defer s.seriesMu.Unlock()
	card, err := s.Store.ShortCardByID(id, p.ID)
	if err != nil || card == nil {
		http.NotFound(w, r)
		return
	}
	if err := s.Store.DeleteShortCard(id, p.ID); err != nil {
		http.Error(w, "Serie konnte nicht gelöscht werden.", 500)
		return
	}
	s.removeSeriesPrint(card.PDFPath, "")
	s.removeSeriesLogo(s.loadSeriesDesign(p, card).LogoPath)
	s.flashRedirect(w, r, "/app/kurzinfos", "Serie und zugehörige QR-Codes gelöscht.")
}

func (s *Server) handleKurzinfoGenerate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	pub, _ := s.Store.ActivePublication(p.ID)
	if pub == nil {
		s.flashRedirect(w, r, "/app/kurzinfos", "Zuerst Mappe veröffentlichen.")
		return
	}
	s.seriesMu.Lock()
	defer s.seriesMu.Unlock()
	parseRequestForm(r)
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	card, err := s.Store.ShortCardByID(id, p.ID)
	if err != nil || card == nil {
		s.flashRedirect(w, r, "/app/kurzinfos", "Serie nicht gefunden.")
		return
	}
	careers, _ := s.Store.ListCareers(p.ID)
	skills := parseSkills(p.SkillsJSON)
	facts := pdf.BuildFacts(p, careers, skills)
	degree := ""
	for _, c := range careers {
		if c.IsHighestDegree || c.Kind == "education" {
			degree = c.Title
			if c.IsHighestDegree {
				break
			}
		}
	}
	mini := p.MiniBio
	if mini == "" {
		mini = p.ShortBio
	}
	logoStage, err := os.MkdirTemp(s.Store.UploadDir, ".series-design-")
	if err != nil {
		http.Error(w, "Speicher nicht verfügbar.", 500)
		return
	}
	keepLogo := false
	defer func() {
		if !keepLogo {
			_ = os.RemoveAll(logoStage)
		}
	}()
	dir, err := os.MkdirTemp(s.Store.UploadDir, ".series-print-")
	if err != nil {
		http.Error(w, "Speicher nicht verfügbar.", 500)
		return
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(dir)
		}
	}()
	previous := s.loadSeriesDesign(p, card)
	design, err := s.readSeriesDesign(r, p, previous, logoStage, false)
	if err != nil {
		s.flashRedirect(w, r, fmt.Sprintf("/app/kurzinfos?edit=%d", card.ID), err.Error())
		return
	}
	if design.Logo == "upload" && design.LogoPath != "" && design.LogoPath == p.QRLogoPath {
		if err := copyFile(s.Store.AbsUpload(design.LogoPath), filepath.Join(logoStage, "logo"+filepath.Ext(design.LogoPath))); err != nil {
			http.Error(w, "Bisheriges Logo konnte nicht kopiert werden.", 422)
			return
		}
		design.LogoPath, _ = s.Store.RelPath(filepath.Join(logoStage, "logo"+filepath.Ext(design.LogoPath)))
	}
	qrSt, logoAbs := design.render(p, card.PrintMode == "bw", s.Store.AbsUpload)
	if r.FormValue("series_design") == "1" && !qrSt.PrintableContrast() {
		s.flashRedirect(w, r, fmt.Sprintf("/app/kurzinfos?edit=%d#qr-design", card.ID), "QR-Farben haben zu wenig Kontrast.")
		return
	}
	qrs, err := s.Store.ListQRs(p.ID)
	if err != nil {
		http.Error(w, "QR-Daten konnten nicht geladen werden.", 500)
		return
	}
	byIndex := make(map[int]models.QrCode)
	for _, q := range qrs {
		if q.ShortCardID == card.ID {
			byIndex[q.CopyIndex] = q
		}
	}
	var generated []models.QrCode
	var inputs []pdf.CardInput
	for i := 0; i < card.Quantity; i++ {
		q := byIndex[i+1]
		if q.PublicToken == "" {
			token, err := auth.NewToken()
			if err != nil {
				http.Error(w, "QR-Code konnte nicht erzeugt werden.", 500)
				return
			}
			q = models.QrCode{ProfileID: p.ID, ShortCardID: card.ID, PublicToken: token,
				TokenHash: auth.HashToken(s.Pepper, token), CopyIndex: i + 1,
				CopyCode: fmt.Sprintf("%s-%02d", strings.ToUpper(token[:6]), i+1),
				Label:    fmt.Sprintf("%s · Exemplar %d", card.Title, i+1), Status: "active"}
		}
		q.PublicationID = pub.ID
		token, label := q.PublicToken, q.Label
		pngPath := filepath.Join(dir, fmt.Sprintf("qr-%d.png", i+1))
		svgPath := filepath.Join(dir, fmt.Sprintf("qr-%d.svg", i+1))
		url := s.publicBase() + "/q/" + token
		if err := qrstyle.WritePNGStyled(pngPath, url, 512, qrSt, logoAbs); err != nil {
			http.Error(w, "QR-PNG konnte nicht erzeugt werden.", 422)
			return
		}
		if err := qrstyle.WriteSVGStyled(svgPath, url, qrSt, logoAbs); err != nil {
			http.Error(w, "QR-SVG konnte nicht erzeugt werden.", 422)
			return
		}
		q.SVGPath, _ = s.Store.RelPath(svgPath)
		generated = append(generated, q)
		photo := ""
		if card.ShowPhoto && p.PhotoPath != "" {
			photo = s.Store.AbsUpload(p.PhotoPath)
		}
		mode, templateID := pdf.ResolveTemplate(card.PrintMode, card.TemplateID)
		inputs = append(inputs, pdf.CardInput{
			Name: p.FullName(), Headline: p.Headline, Degree: degree, MiniBio: mini,
			Facts: facts, Claim: p.ClaimQuote, City: p.City, Email: u.Email, Phone: p.Phone,
			QRPNGPath: pngPath, PhotoPath: photo, CopyLabel: label,
			PrintSize: card.PrintSize, ShowPhoto: card.ShowPhoto, Mode: mode, TemplateID: templateID,
		})
	}
	pdfAbs := filepath.Join(dir, "serie.pdf")
	if err := pdf.GenerateSeries(pdf.SeriesInput{
		Cards: inputs, Title: card.Title, OutPath: pdfAbs, PrintLayout: card.PrintLayout,
	}); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	rel, _ := s.Store.RelPath(pdfAbs)
	now := time.Now().UTC()
	oldPDF := card.PDFPath
	card.PDFPath = rel
	card.GeneratedAt = &now
	card.PublicationID = pub.ID
	raw, _ := json.Marshal(design)
	card.ContentJSON = string(raw)
	if err := s.Store.CommitShortCardPrint(card, generated); err != nil {
		http.Error(w, "Druckserie konnte nicht gespeichert werden.", 500)
		return
	}
	keep = true
	keepLogo = filepath.Base(logoStage) == filepath.Dir(design.LogoPath)
	s.removeSeriesPrint(oldPDF, design.LogoPath)
	if previous.LogoPath != design.LogoPath {
		s.removeSeriesLogo(previous.LogoPath)
	}
	s.flashRedirect(w, r, "/app/kurzinfos", fmt.Sprintf("%d Druckkarten erzeugt.", card.Quantity))
}

func (s *Server) handleKurzinfoPDF(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	card, _ := s.Store.ShortCardByID(id, p.ID)
	if card == nil || card.PDFPath == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="druckkarten.pdf"`)
	http.ServeFile(w, r, s.Store.AbsUpload(card.PDFPath))
}

func groupQRs(qrs []models.QrCode) []models.QrGroup {
	order := make([]string, 0)
	byKey := map[string]*models.QrGroup{}
	for _, q := range qrs {
		key := "none"
		title := "Ohne Serie"
		if q.ShortCardID > 0 {
			key = strconv.FormatInt(q.ShortCardID, 10)
			title = q.ShortCardTitle
			if title == "" {
				title = "Serie"
			}
		}
		g, ok := byKey[key]
		if !ok {
			g = &models.QrGroup{Key: key, ID: q.ShortCardID, Title: title}
			byKey[key] = g
			order = append(order, key)
		}
		g.Rows = append(g.Rows, q)
	}
	out := make([]models.QrGroup, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	return out
}

func (s *Server) handleQRGet(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	pub, _ := s.Store.ActivePublication(p.ID)
	qrs, _ := s.Store.ListQRs(p.ID)
	apps, _ := s.Store.ListApplications(p.ID)
	appByQR := map[int64]models.Application{}
	for _, a := range apps {
		if a.QRCodeID > 0 {
			if _, exists := appByQR[a.QRCodeID]; !exists {
				appByQR[a.QRCodeID] = a
			}
		}
	}
	stale := pub != nil && p.UpdatedAt.After(pub.PublishedAt)
	serie := strings.TrimSpace(r.URL.Query().Get("serie"))
	s.page(w, r, "qr.html", map[string]any{
		"User": u, "Profile": p, "Pub": pub, "Stale": stale, "QRs": qrs,
		"AppByQR": appByQR, "QRStyle": qrstyle.Parse(p.QRStyleJSON),
		"Groups": groupQRs(qrs), "SerieFilter": serie, "QRCount": len(qrs),
	})
}

func (s *Server) handleQRCreate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	pub, _ := s.Store.ActivePublication(p.ID)
	if pub == nil {
		s.flashRedirect(w, r, "/app/qr", "Zuerst Mappe veröffentlichen.")
		return
	}
	_ = r.ParseForm()
	label := strings.TrimSpace(r.FormValue("label"))
	if label == "" {
		label = "Karte"
	}
	token, err := auth.NewToken()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	hash := auth.HashToken(s.Pepper, token)
	dir := filepath.Join(s.Store.UploadDir, fmt.Sprintf("p%d", p.ID), "qr")
	_ = os.MkdirAll(dir, 0o755)
	svgAbs := filepath.Join(dir, token[:8]+".svg")
	qrSt, logoAbs := s.qrStyleAndLogo(p)
	_ = qrstyle.WriteSVGStyled(svgAbs, s.publicBase()+"/q/"+token, qrSt, logoAbs)
	svgRel, _ := s.Store.RelPath(svgAbs)
	q := &models.QrCode{
		ProfileID: p.ID, PublicationID: pub.ID, TokenHash: hash, PublicToken: token,
		Label: label, Status: "active", SVGPath: svgRel,
	}
	if err := s.Store.CreateQR(q); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.flashRedirect(w, r, "/app/qr", "QR-Code angelegt.")
}

func (s *Server) handleQRUpdate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	q, _ := s.Store.QRByID(id, p.ID)
	if q == nil {
		s.flashRedirect(w, r, "/app/qr", "QR nicht gefunden.")
		return
	}
	redirect := "/app/qr"
	if serie := strings.TrimSpace(r.FormValue("serie")); serie != "" {
		redirect = "/app/qr?serie=" + serie
	}
	action := r.FormValue("action")
	if action == "status" {
		if st := r.FormValue("status"); st == "active" || st == "paused" || st == "lost" {
			q.Status = st
		}
		_ = s.Store.UpdateQR(q)
		msg := "QR-Code aktiviert."
		if q.Status == "paused" {
			msg = "QR-Code pausiert."
		} else if q.Status == "lost" {
			msg = "QR-Code als verloren markiert."
		}
		if q.CopyCode != "" {
			msg = fmt.Sprintf("QR-Code %s %s.", q.CopyCode, map[string]string{"paused": "pausiert", "active": "aktiviert", "lost": "als verloren markiert"}[q.Status])
		}
		s.flashRedirect(w, r, redirect, msg)
		return
	}
	if label := strings.TrimSpace(r.FormValue("label")); label != "" {
		if len(label) > 120 {
			label = label[:120]
		}
		q.Label = label
	}
	q.RecipientName = strings.TrimSpace(r.FormValue("recipient_name"))
	if len(q.RecipientName) > 140 {
		q.RecipientName = q.RecipientName[:140]
	}
	q.GivenAt = strings.TrimSpace(r.FormValue("given_at"))
	q.Note = strings.TrimSpace(r.FormValue("note"))
	if len(q.Note) > 1000 {
		q.Note = q.Note[:1000]
	}
	if st := r.FormValue("status"); st == "active" || st == "paused" || st == "lost" {
		q.Status = st
	}
	_ = s.Store.UpdateQR(q)
	msg := "Gespeichert."
	if q.CopyCode != "" {
		msg = fmt.Sprintf("Code %s gespeichert.", q.CopyCode)
	}
	s.flashRedirect(w, r, redirect, msg)
}

func (s *Server) handleQRDelete(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if id <= 0 {
		s.flashRedirect(w, r, "/app/qr", "QR nicht gefunden.")
		return
	}
	err := s.Store.DeleteQR(id, p.ID)
	if err != nil {
		s.flashRedirect(w, r, "/app/qr", "QR nicht gefunden oder konnte nicht gelöscht werden.")
		return
	}
	s.flashRedirect(w, r, "/app/qr", "QR-Code gelöscht.")
}

func (s *Server) handleQRSVG(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	q, _ := s.Store.QRByID(id, p.ID)
	if q == nil || q.SVGPath == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	http.ServeFile(w, r, s.Store.AbsUpload(q.SVGPath))
}

func (s *Server) handleQRRedirect(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	hash := auth.HashToken(s.Pepper, token)
	qr, err := s.Store.QRByTokenHash(hash)
	if err != nil || qr == nil {
		http.Error(w, "QR ungültig", 404)
		return
	}
	if qr.Status != "active" {
		if qr.Status == "lost" {
			http.Error(w, "Dieser QR-Code wurde als verloren markiert.", 410)
		} else {
			http.Error(w, "Dieser QR-Code ist pausiert.", 410)
		}
		return
	}
	pub, _ := s.Store.PublicationByID(qr.PublicationID)
	if pub == nil || pub.Status != "published" {
		// fallback: active publication for profile
		pub, _ = s.Store.ActivePublication(qr.ProfileID)
	}
	if pub == nil || pub.PublicToken == "" {
		http.Error(w, "Mappe fehlt", 404)
		return
	}
	if r.Method == http.MethodGet {
		if err := s.Store.RecordScan(qr.ID, r.UserAgent(), deviceType(r.UserAgent())); err != nil {
			log.Printf("QR analytics: %v", err)
		}
	}
	http.Redirect(w, r, "/m/"+pub.PublicToken+"?qr="+token, http.StatusFound)
}

type analyticsQRRow struct {
	models.QrCode
	AvgDwellFmt string
	LastScanFmt string
	DisplayName string
	Subtitle    string
	IsPaused    bool
}

type deviceBar struct {
	Label string
	Count int
	Pct   int
}

type dailyBar struct {
	models.DailyStat
	Label       string
	ScanPct     int
	SessionPct  int
	DocClickPct int
}

type activityRow struct {
	models.ActivityItem
	TimeFmt   string
	KindClass string
}

type qrFilterOpt struct {
	ID    int64
	Label string
}

func parseAnalyticsFilters(r *http.Request) (rangeKey string, qrID int64) {
	rangeKey = strings.TrimSpace(r.URL.Query().Get("range"))
	if rangeKey == "" {
		rangeKey = "30"
	}
	qrID, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("qr")), 10, 64)
	return rangeKey, qrID
}

func analyticsQuerySuffix(rangeKey string, qrID int64) string {
	q := "range=" + rangeKey
	if qrID > 0 {
		q += "&qr=" + strconv.FormatInt(qrID, 10)
	}
	return q
}

func (s *Server) handleAnalytics(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	rangeRaw, qrID := parseAnalyticsFilters(r)
	bundle, err := s.Store.AnalyticsBundleFiltered(p.ID, rangeRaw, qrID)
	if err != nil || bundle == nil {
		bundle = &models.AnalyticsBundle{Range: "30"}
	}
	allQRs, _ := s.Store.ListQRs(p.ID)
	filterOpts := make([]qrFilterOpt, 0, len(allQRs))
	for _, q := range allQRs {
		label := q.Label
		if q.RecipientName != "" {
			label = q.RecipientName
			if q.Label != "" {
				label += " · " + q.Label
			}
		}
		if q.CopyCode != "" {
			label += " (" + q.CopyCode + ")"
		}
		if strings.TrimSpace(label) == "" {
			label = fmt.Sprintf("QR #%d", q.ID)
		}
		filterOpts = append(filterOpts, qrFilterOpt{ID: q.ID, Label: label})
	}

	rows := make([]analyticsQRRow, 0, len(bundle.QRs))
	for _, q := range bundle.QRs {
		row := analyticsQRRow{
			QrCode:      q,
			AvgDwellFmt: fmtDuration(q.AvgDwellMs),
			IsPaused:    q.Status != "active",
		}
		if q.RecipientName != "" {
			row.DisplayName = q.RecipientName
			row.Subtitle = q.Label
		} else {
			row.DisplayName = q.Label
			row.Subtitle = "Noch kein Empfänger hinterlegt"
		}
		if q.LastScanAt != nil {
			row.LastScanFmt = q.LastScanAt.Local().Format("02.01.06, 15:04")
			row.Subtitle += " · Letzter Scan: " + row.LastScanFmt
		}
		rows = append(rows, row)
	}

	maxDay := 1
	for _, d := range bundle.Daily {
		if d.Scans > maxDay {
			maxDay = d.Scans
		}
		if d.Sessions > maxDay {
			maxDay = d.Sessions
		}
		if d.DocClicks > maxDay {
			maxDay = d.DocClicks
		}
	}
	daily := make([]dailyBar, 0, len(bundle.Daily))
	for _, d := range bundle.Daily {
		label := d.Date
		if t, err := time.Parse("2006-01-02", d.Date); err == nil {
			label = t.Format("02.01.")
		}
		daily = append(daily, dailyBar{
			DailyStat:   d,
			Label:       label,
			ScanPct:     int(float64(d.Scans) / float64(maxDay) * 100),
			SessionPct:  int(float64(d.Sessions) / float64(maxDay) * 100),
			DocClickPct: int(float64(d.DocClicks) / float64(maxDay) * 100),
		})
	}

	feed := make([]activityRow, 0, len(bundle.Recent))
	for _, a := range bundle.Recent {
		kindClass := "feed-scan"
		switch a.Kind {
		case "session":
			kindClass = "feed-session"
		case "doc":
			kindClass = "feed-doc"
		}
		feed = append(feed, activityRow{
			ActivityItem: a,
			TimeFmt:      a.OccurredAt.Local().Format("02.01. 15:04"),
			KindClass:    kindClass,
		})
	}

	total := bundle.TotalScans
	if total < 1 {
		total = 1
	}
	var devices []deviceBar
	for _, d := range []struct {
		label string
		n     int
	}{
		{"Mobil", bundle.Devices.Mobile},
		{"Desktop", bundle.Devices.Desktop},
		{"Tablet", bundle.Devices.Tablet},
		{"Unbekannt", bundle.Devices.Unknown},
	} {
		if d.n <= 0 {
			continue
		}
		devices = append(devices, deviceBar{
			Label: d.label, Count: d.n, Pct: int(float64(d.n)/float64(total)*100 + 0.5),
		})
	}
	type funnelStats struct {
		Scans, Sessions, Documents int
		ScanToSessionPct           int
		SessionToDocumentPct       int
	}
	funnel := funnelStats{Scans: bundle.TotalScans, Sessions: bundle.SessionCount, Documents: bundle.DocClicks}
	if funnel.Scans > 0 {
		funnel.ScanToSessionPct = funnel.Sessions * 100 / funnel.Scans
	}
	if funnel.Sessions > 0 {
		funnel.SessionToDocumentPct = funnel.Documents * 100 / funnel.Sessions
	}

	qs := analyticsQuerySuffix(bundle.Range, bundle.QRFilterID)
	s.page(w, r, "analytics.html", map[string]any{
		"User": u, "Bundle": bundle,
		"AvgDwell":    fmtDuration(bundle.AvgDwellMs),
		"MedianDwell": fmtDuration(bundle.MedianDwellMs),
		"QRRows":      rows, "Devices": devices, "DocClicks": bundle.DocClicks,
		"Daily": daily, "Feed": feed, "FilterQRs": filterOpts, "Funnel": funnel,
		"Range": bundle.Range, "QRFilter": bundle.QRFilterID,
		"QuerySuffix":    qs,
		"ExportQR":       "/app/analytics/export.csv?" + qs,
		"ExportSessions": "/app/analytics/export-sessions.csv?" + qs,
		"ExportEvents":   "/app/analytics/export-events.csv?" + qs,
	})
}

func (s *Server) handleAnalyticsCSV(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	rangeRaw, qrID := parseAnalyticsFilters(r)
	bundle, _ := s.Store.AnalyticsBundleFiltered(p.ID, rangeRaw, qrID)
	rows := [][]string{{"copy_code", "recipient_name", "label", "status", "scans", "sessions", "doc_clicks", "engagement", "avg_dwell_ms", "last_scan_at"}}
	if bundle == nil {
		writeAnalyticsCSV(w, "analytics-qr.csv", rows)
		return
	}
	for _, q := range bundle.QRs {
		last := ""
		if q.LastScanAt != nil {
			last = q.LastScanAt.UTC().Format(time.RFC3339)
		}
		rows = append(rows, []string{
			q.CopyCode, q.RecipientName, q.Label, q.Status,
			strconv.Itoa(q.ScanCount), strconv.Itoa(q.SessionCount), strconv.Itoa(q.DocClicks),
			strconv.Itoa(q.EngagementScore), strconv.Itoa(q.AvgDwellMs), last,
		})
	}
	writeAnalyticsCSV(w, "analytics-qr.csv", rows)
}

func (s *Server) handleAnalyticsSessionsCSV(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	rangeRaw, qrID := parseAnalyticsFilters(r)
	_, since := db.NormalizeAnalyticsRange(rangeRaw)
	rows, err := s.Store.AnalyticsSessionRows(p.ID, since, qrID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeAnalyticsCSV(w, "analytics-sessions.csv", rows)
}

func (s *Server) handleAnalyticsEventsCSV(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	rangeRaw, qrID := parseAnalyticsFilters(r)
	_, since := db.NormalizeAnalyticsRange(rangeRaw)
	rows, err := s.Store.AnalyticsEventRows(p.ID, since, qrID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeAnalyticsCSV(w, "analytics-events.csv", rows)
}

func writeAnalyticsCSV(w http.ResponseWriter, filename string, rows [][]string) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = w.Write([]byte("\xEF\xBB\xBF"))
	writer := csv.NewWriter(w)
	writer.Comma = ';'
	for _, row := range rows {
		clean := make([]string, len(row))
		for i, cell := range row {
			trimmed := strings.TrimLeftFunc(cell, unicode.IsSpace)
			if strings.HasPrefix(cell, "\t") || strings.HasPrefix(cell, "\r") || strings.HasPrefix(cell, "\n") ||
				(trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0]))) {
				cell = "'" + cell
			}
			clean[i] = cell
		}
		if err := writer.Write(clean); err != nil {
			log.Printf("CSV: %v", err)
			return
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		log.Printf("CSV: %v", err)
	}
}

func (s *Server) removeSeriesPrint(pdfPath, retainedLogo string) {
	dir := filepath.Dir(pdfPath)
	if strings.HasPrefix(dir, ".series-print-") && filepath.Base(dir) == dir && filepath.Dir(retainedLogo) != dir {
		_ = os.RemoveAll(s.Store.AbsUpload(dir))
	}
}

func (s *Server) removeSeriesLogo(path string) {
	dir := filepath.Dir(path)
	if filepath.Base(dir) == dir && strings.HasPrefix(dir, ".series-design-") {
		_ = os.RemoveAll(s.Store.AbsUpload(dir))
	}
}
