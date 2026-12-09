package web

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/pdf"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/qrstyle"
)

func (s *Server) handleKurzinfosGet(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	pub, _ := s.Store.ActivePublication(p.ID)
	cards, _ := s.Store.ListShortCards(p.ID)
	careers, _ := s.Store.ListCareers(p.ID)
	facts := pdf.BuildFacts(p, careers, parseSkills(p.SkillsJSON))
	s.page(w, r, "kurzinfos.html", map[string]any{
		"User": u, "Profile": p, "Pub": pub, "Cards": cards, "Facts": facts,
		"ColorTemplates": pdf.TemplatesForMode("color"),
		"BWTemplates":    pdf.TemplatesForMode("bw"),
	})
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
	degree := ""
	for _, c := range careers {
		if c.IsHighestDegree || (degree == "" && c.Kind == "education") {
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
	tmpDir, err := os.MkdirTemp("", "mw-preview-*")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer os.RemoveAll(tmpDir)
	qrPNG := filepath.Join(tmpDir, "qr.png")
	_ = qrstyle.WritePNG(qrPNG, s.publicBase()+"/q/preview", 256)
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
	_ = s.Store.CreateShortCard(c)
	s.flashRedirect(w, r, "/app/kurzinfos", "Serie angelegt.")
}

func (s *Server) handleKurzinfoDelete(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	_ = s.Store.DeleteShortCard(id, p.ID)
	s.flashRedirect(w, r, "/app/kurzinfos", "Serie gelöscht.")
}

func (s *Server) handleKurzinfoGenerate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	pub, _ := s.Store.ActivePublication(p.ID)
	if pub == nil {
		s.flashRedirect(w, r, "/app/kurzinfos", "Zuerst Mappe veröffentlichen.")
		return
	}
	_ = r.ParseForm()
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
	dir := filepath.Join(s.Store.UploadDir, fmt.Sprintf("p%d", p.ID), "kurzinfos", fmt.Sprintf("%d", card.ID))
	_ = os.MkdirAll(dir, 0o755)

	var inputs []pdf.CardInput
	for i := 0; i < card.Quantity; i++ {
		token, err := auth.NewToken()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		hash := auth.HashToken(s.Pepper, token)
		label := fmt.Sprintf("%s · Exemplar %d", card.Title, i+1)
		copyCode := fmt.Sprintf("%s-%02d", strings.ToUpper(token[:6]), i+1)
		pngPath := filepath.Join(dir, fmt.Sprintf("qr-%d.png", i+1))
		svgPath := filepath.Join(dir, fmt.Sprintf("qr-%d.svg", i+1))
		url := s.publicBase() + "/q/" + token
		_ = qrstyle.WritePNG(pngPath, url, 512)
		_ = qrstyle.WriteSVG(svgPath, url)
		svgRel, _ := s.Store.RelPath(svgPath)
		q := &models.QrCode{
			ProfileID: p.ID, PublicationID: pub.ID, ShortCardID: card.ID,
			TokenHash: hash, PublicToken: token, CopyCode: copyCode, CopyIndex: i + 1,
			Label: label, Status: "active", SVGPath: svgRel,
		}
		if err := s.Store.CreateQR(q); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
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
	card.PDFPath = rel
	card.Status = "generated"
	card.GeneratedAt = &now
	card.PublicationID = pub.ID
	_ = s.Store.UpdateShortCard(card)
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
	serie := strings.TrimSpace(r.URL.Query().Get("serie"))
	s.page(w, r, "qr.html", map[string]any{
		"User": u, "Profile": p, "Pub": pub, "QRs": qrs,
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
	_ = qrstyle.WriteSVG(svgAbs, s.publicBase()+"/q/"+token)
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
		if st := r.FormValue("status"); st == "active" || st == "paused" {
			q.Status = st
		}
		_ = s.Store.UpdateQR(q)
		msg := "QR-Code aktiviert."
		if q.Status == "paused" {
			msg = "QR-Code pausiert."
		}
		if q.CopyCode != "" {
			msg = fmt.Sprintf("QR-Code %s %s.", q.CopyCode, map[string]string{"paused": "pausiert", "active": "aktiviert"}[q.Status])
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
	if st := r.FormValue("status"); st == "active" || st == "paused" {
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
		http.Error(w, "Dieser QR-Code ist pausiert.", 410)
		return
	}
	_ = s.Store.RecordScan(qr.ID, r.UserAgent(), deviceType(r.UserAgent()))
	pub, _ := s.Store.PublicationByID(qr.PublicationID)
	if pub == nil || pub.Status != "published" {
		// fallback: active publication for profile
		pub, _ = s.Store.ActivePublication(qr.ProfileID)
	}
	if pub == nil || pub.PublicToken == "" {
		http.Error(w, "Mappe fehlt", 404)
		return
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

	qs := analyticsQuerySuffix(bundle.Range, bundle.QRFilterID)
	s.page(w, r, "analytics.html", map[string]any{
		"User": u, "Bundle": bundle,
		"AvgDwell":    fmtDuration(bundle.AvgDwellMs),
		"MedianDwell": fmtDuration(bundle.MedianDwellMs),
		"QRRows":      rows, "Devices": devices, "DocClicks": bundle.DocClicks,
		"Daily": daily, "Feed": feed, "FilterQRs": filterOpts,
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
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="analytics-qr.csv"`)
	_, _ = w.Write([]byte("\xEF\xBB\xBF"))
	_, _ = w.Write([]byte("copy_code;recipient_name;label;status;scans;sessions;doc_clicks;engagement;avg_dwell_ms;last_scan_at\n"))
	if bundle == nil {
		return
	}
	for _, q := range bundle.QRs {
		last := ""
		if q.LastScanAt != nil {
			last = q.LastScanAt.UTC().Format(time.RFC3339)
		}
		line := fmt.Sprintf("%q;%q;%q;%q;%d;%d;%d;%d;%d;%q\n",
			q.CopyCode, q.RecipientName, q.Label, q.Status,
			q.ScanCount, q.SessionCount, q.DocClicks, q.EngagementScore, q.AvgDwellMs, last)
		_, _ = w.Write([]byte(line))
	}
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
	for _, row := range rows {
		parts := make([]string, len(row))
		for i, cell := range row {
			parts[i] = strconv.Quote(cell)
		}
		_, _ = w.Write([]byte(strings.Join(parts, ";") + "\n"))
	}
}
