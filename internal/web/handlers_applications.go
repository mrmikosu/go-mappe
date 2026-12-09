package web

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

var appStatusLabels = map[string]string{
	"entwurf":        "Entwurf",
	"beworben":       "Beworben",
	"gespraech":      "Gespräch",
	"angebot":        "Angebot",
	"absage":         "Absage",
	"zurueckgezogen": "Zurückgezogen",
}

var appSourceLabels = map[string]string{
	"qr":      "QR-Code / Karte",
	"portal":  "Jobportal",
	"direct":  "Direkt / Initiativ",
	"agency":  "Amt / Vermittlung",
	"network": "Netzwerk / Empfehlung",
	"other":   "Sonstiges",
}

var appAmtLabels = map[string]string{
	"offen":        "Offen",
	"nachgewiesen": "Nachgewiesen",
	"nicht_noetig": "Nicht nötig",
}

func normalizeAppStatus(v string) string {
	v = strings.TrimSpace(strings.ToLower(v))
	if _, ok := appStatusLabels[v]; ok {
		return v
	}
	return "beworben"
}

func normalizeAppSource(v string) string {
	v = strings.TrimSpace(strings.ToLower(v))
	if _, ok := appSourceLabels[v]; ok {
		return v
	}
	return "portal"
}

func normalizeAmtStatus(v string, isReq bool) string {
	v = strings.TrimSpace(strings.ToLower(v))
	if _, ok := appAmtLabels[v]; ok {
		return v
	}
	if isReq {
		return "offen"
	}
	return "nicht_noetig"
}

func (s *Server) populateApplicationFromRequest(r *http.Request, profileID int64, a *models.Application) {
	a.ProfileID = profileID
	a.Company = strings.TrimSpace(r.FormValue("company"))
	a.Position = strings.TrimSpace(r.FormValue("position"))
	a.Status = normalizeAppStatus(r.FormValue("status"))
	a.AppliedAt = strings.TrimSpace(r.FormValue("applied_at"))
	a.FollowUpAt = strings.TrimSpace(r.FormValue("follow_up_at"))
	a.SourceType = normalizeAppSource(r.FormValue("source_type"))
	a.SourceDetail = strings.TrimSpace(r.FormValue("source_detail"))

	qrID, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("qr_code_id")), 10, 64)
	if qrID > 0 {
		if qr, _ := s.Store.QRByID(qrID, profileID); qr != nil {
			a.QRCodeID = qr.ID
		} else {
			a.QRCodeID = 0
		}
	} else {
		a.QRCodeID = 0
	}
	if a.QRCodeID > 0 && r.FormValue("source_type") == "" {
		a.SourceType = "qr"
	}

	a.JobURL = sanitizeHTTPURL(r.FormValue("job_url"))
	a.CoverLetter = strings.TrimSpace(r.FormValue("cover_letter"))
	a.JobDescription = strings.TrimSpace(r.FormValue("job_description"))
	a.ContactName = strings.TrimSpace(r.FormValue("contact_name"))
	a.ContactEmail = strings.TrimSpace(r.FormValue("contact_email"))
	a.ContactPhone = strings.TrimSpace(r.FormValue("contact_phone"))
	a.ContactAddress = strings.TrimSpace(r.FormValue("contact_address"))
	a.IsAmtRequired = r.FormValue("is_amt_required") == "1"
	a.AmtStatus = normalizeAmtStatus(r.FormValue("amt_status"), a.IsAmtRequired)
	a.AmtNote = strings.TrimSpace(r.FormValue("amt_note"))
	a.Notes = strings.TrimSpace(r.FormValue("notes"))
	a.EmployerNotes = strings.TrimSpace(r.FormValue("employer_notes"))
	a.EmployerRating, _ = strconv.Atoi(strings.TrimSpace(r.FormValue("employer_rating")))
	if a.EmployerRating < 0 {
		a.EmployerRating = 0
	}
	if a.EmployerRating > 5 {
		a.EmployerRating = 5
	}
}

func (s *Server) saveProofFromForm(r *http.Request, profileID, appID int64, fieldName, titleOverride string) (bool, string) {
	file, hdr, err := r.FormFile(fieldName)
	if err != nil {
		return false, ""
	}
	defer file.Close()

	head, err := sniffFileHead(file)
	if err != nil {
		return false, "Beleg konnte nicht gelesen werden."
	}
	var ext, mime string
	if bytes.HasPrefix(head, []byte("%PDF-")) {
		ext = ".pdf"
		mime = "application/pdf"
	} else if imgExt, ok := detectImageExt(head); ok {
		ext = imgExt
		switch imgExt {
		case ".jpg":
			mime = "image/jpeg"
		case ".png":
			mime = "image/png"
		case ".webp":
			mime = "image/webp"
		}
	} else {
		return false, "Beleg muss ein Bild (JPG/PNG/WebP) oder ein PDF sein."
	}

	title := strings.TrimSpace(titleOverride)
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(hdr.Filename), filepath.Ext(hdr.Filename))
	}
	if title == "" {
		title = "Beleg"
	}

	abs := filepath.Join(s.Store.UploadDir, fmt.Sprintf("p%d", profileID), "applications", fmt.Sprintf("app-%d-%d%s", appID, time.Now().UnixNano(), ext))
	n, err := writeMultipartFile(file, abs)
	if err != nil {
		return false, "Beleg konnte nicht gespeichert werden."
	}
	rel, _ := s.Store.RelPath(abs)
	if err := s.Store.AddApplicationProof(&models.ApplicationProof{
		ApplicationID: appID,
		ProfileID:     profileID,
		Title:         title,
		FilePath:      rel,
		MimeType:      mime,
		SizeBytes:     n,
	}); err != nil {
		_ = os.Remove(abs)
		return false, "Beleg konnte nicht in der Datenbank gespeichert werden."
	}
	return true, ""
}

func (s *Server) handleApplicationsGet(w http.ResponseWriter, r *http.Request) {
	// The page intentionally loads all application aggregates once so filtering,
	// cards, pipeline and the edit view remain instant client-side operations.
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	apps, _ := s.Store.ListApplications(p.ID)
	careers, _ := s.Store.ListCareers(p.ID)
	qrs, _ := s.Store.ListQRs(p.ID)
	tpls, _ := s.Store.ListCoverTemplates(p.ID)
	editID, _ := strconv.ParseInt(r.URL.Query().Get("edit"), 10, 64)
	copyID, _ := strconv.ParseInt(r.URL.Query().Get("copy"), 10, 64)
	tplID, _ := strconv.ParseInt(r.URL.Query().Get("tpl"), 10, 64)
	preQRID, _ := strconv.ParseInt(r.URL.Query().Get("qr_id"), 10, 64)
	var copyApp *models.Application
	if copyID > 0 {
		copyApp, _ = s.Store.ApplicationByID(copyID, p.ID)
	}
	var selectedTpl *models.CoverTemplate
	if tplID > 0 {
		selectedTpl, _ = s.Store.CoverTemplateByID(tplID, p.ID)
	}
	var preQR *models.QrCode
	if preQRID > 0 {
		preQR, _ = s.Store.QRByID(preQRID, p.ID)
	}
	var editEvents []models.ApplicationEvent
	if editID > 0 {
		editEvents, _ = s.Store.ListApplicationEvents(editID, p.ID)
	}
	matches := make(map[int64]models.JobMatch, len(apps))
	for _, app := range apps {
		matches[app.ID] = MatchProfileToJob(p, careers, app.Position+"\n"+app.JobDescription)
	}

	today := time.Now().Format("2006-01-02")
	total := len(apps)
	draftCount, appliedCount, interviewCount, offerCount, rejectedCount := 0, 0, 0, 0, 0
	qrCount, amtOpenCount, dueCount := 0, 0, 0
	for _, a := range apps {
		switch a.Status {
		case "entwurf":
			draftCount++
		case "beworben":
			appliedCount++
		case "gespraech":
			interviewCount++
		case "angebot":
			offerCount++
		case "absage", "zurueckgezogen":
			rejectedCount++
		}
		if a.SourceType == "qr" || a.QRCodeID > 0 {
			qrCount++
		}
		if a.IsAmtRequired && a.AmtStatus == "offen" {
			amtOpenCount++
		}
		if isFollowUpDue(a, today) {
			dueCount++
		}
	}

	s.page(w, r, "applications.html", map[string]any{
		"User":           u,
		"Profile":        p,
		"Apps":           apps,
		"QRs":            qrs,
		"Templates":      tpls,
		"EditAppID":      editID,
		"CopyApp":        copyApp,
		"SelectedTpl":    selectedTpl,
		"PreQR":          preQR,
		"EditEvents":     editEvents,
		"Matches":        matches,
		"Today":          today,
		"TotalCount":     total,
		"DraftCount":     draftCount,
		"AppliedCount":   appliedCount,
		"ActiveCount":    draftCount + appliedCount,
		"InterviewCount": interviewCount,
		"OfferCount":     offerCount,
		"RejectedCount":  rejectedCount,
		"QRSourceCount":  qrCount,
		"AmtOpenCount":   amtOpenCount,
		"DueCount":       dueCount,
		"StatusLabels":   appStatusLabels,
		"SourceLabels":   appSourceLabels,
		"AmtLabels":      appAmtLabels,
	})
}

func (s *Server) handleJobImportGet(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	s.page(w, r, "job_import.html", map[string]any{"User": u, "Profile": p, "Job": ImportedJob{}})
}

func (s *Server) handleJobImportPost(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	if r.FormValue("action") == "save" {
		company := strings.TrimSpace(r.FormValue("company"))
		position := strings.TrimSpace(r.FormValue("position"))
		if company == "" || position == "" {
			http.Error(w, "Arbeitgeber und Position sind erforderlich.", http.StatusBadRequest)
			return
		}
		detail := "Importierte Stellenanzeige"
		if location := strings.TrimSpace(r.FormValue("location")); location != "" {
			detail += "\nOrt: " + location
		}
		if salary := strings.TrimSpace(r.FormValue("salary")); salary != "" {
			detail += "\nGehalt: " + salary
		}
		if deadline := strings.TrimSpace(r.FormValue("deadline")); deadline != "" {
			detail += "\nFrist: " + deadline
		}
		app := models.Application{
			ProfileID: p.ID, Company: company, Position: position, Status: "entwurf",
			AppliedAt: time.Now().Format("2006-01-02"), SourceType: "other",
			SourceDetail: "Stellenanzeigen-Import", JobURL: strings.TrimSpace(r.FormValue("url")),
			JobDescription: strings.TrimSpace(r.FormValue("text")), Notes: detail,
		}
		if err := s.Store.CreateApplication(&app); err != nil {
			http.Error(w, "Bewerbung konnte nicht angelegt werden.", http.StatusInternalServerError)
			return
		}
		_ = s.Store.AddApplicationEvent(app.ID, p.ID, "created", "Aus Stellenanzeige importiert")
		s.flashRedirect(w, r, "/app/bewerbungen?edit="+strconv.FormatInt(app.ID, 10), "Stellenanzeige importiert. Bitte Daten prüfen.")
		return
	}
	job := ParseJobText(r.FormValue("text"), r.FormValue("url"))
	if job.Company == "" || job.Position == "" {
		s.page(w, r, "job_import.html", map[string]any{"User": u, "Profile": p, "Error": "Arbeitgeber oder Position konnten nicht erkannt werden. Bitte ergänzen Sie die Felder.", "Job": job})
		return
	}
	s.page(w, r, "job_import.html", map[string]any{"User": u, "Profile": p, "Job": job})
}

func isFollowUpDue(a models.Application, today string) bool {
	if a.FollowUpAt == "" || a.FollowUpAt > today {
		return false
	}
	return a.Status == "entwurf" || a.Status == "beworben" || a.Status == "gespraech"
}

func (s *Server) handleApplicationCreate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		// Fallback for plain urlencoded posts (e.g. simple form submissions / tests)
		_ = r.ParseForm()
	}
	var a models.Application
	s.populateApplicationFromRequest(r, p.ID, &a)
	if a.Company == "" || a.Position == "" {
		s.flashRedirect(w, r, "/app/bewerbungen", "Firma und Position sind erforderlich.")
		return
	}
	if a.AppliedAt == "" {
		a.AppliedAt = time.Now().Format("2006-01-02")
	}
	if err := s.Store.CreateApplication(&a); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	_ = s.Store.AddApplicationEvent(a.ID, p.ID, "created", "Bewerbung angelegt")
	msg := "Bewerbung erfasst."
	if r.MultipartForm != nil {
		if ok, errMsg := s.saveProofFromForm(r, p.ID, a.ID, "proof", r.FormValue("proof_title")); errMsg != "" {
			msg = "Bewerbung erfasst (" + errMsg + ")"
		} else if ok {
			msg = "Bewerbung inkl. Beleg erfasst."
		}
	}
	s.flashRedirect(w, r, "/app/bewerbungen", msg)
}

func (s *Server) handleApplicationUpdate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	redirect := "/app/bewerbungen"
	if back := strings.TrimSpace(r.FormValue("redirect")); strings.HasPrefix(back, "/app") {
		redirect = back
	}
	existing, _ := s.Store.ApplicationByID(id, p.ID)
	if existing == nil {
		s.flashRedirect(w, r, redirect, "Bewerbung nicht gefunden.")
		return
	}
	switch r.FormValue("action") {
	case "set_status":
		oldStatus := existing.Status
		existing.Status = normalizeAppStatus(r.FormValue("status"))
		_ = s.Store.UpdateApplication(existing)
		if oldStatus != existing.Status {
			_ = s.Store.AddApplicationEvent(existing.ID, p.ID, "status", "Status: "+appStatusLabels[oldStatus]+" → "+appStatusLabels[existing.Status])
		}
		s.flashRedirect(w, r, redirect, "Status auf „"+appStatusLabels[existing.Status]+"“ gesetzt.")
		return
	case "set_amt_status":
		existing.IsAmtRequired = true
		existing.AmtStatus = normalizeAmtStatus(r.FormValue("amt_status"), true)
		_ = s.Store.UpdateApplication(existing)
		s.flashRedirect(w, r, redirect, "Amt-Status aktualisiert.")
		return
	case "set_followup":
		mode := r.FormValue("followup_mode")
		switch mode {
		case "clear":
			existing.FollowUpAt = ""
			_ = s.Store.UpdateApplication(existing)
			_ = s.Store.AddApplicationEvent(existing.ID, p.ID, "followup", "Nachfass-Termin abgeschlossen")
			s.flashRedirect(w, r, redirect, "Nachhak-Termin abgeschlossen.")
		case "plus7":
			base := time.Now()
			if existing.FollowUpAt != "" {
				if parsed, err := time.Parse("2006-01-02", existing.FollowUpAt); err == nil && parsed.After(base) {
					base = parsed
				}
			}
			existing.FollowUpAt = base.AddDate(0, 0, 7).Format("2006-01-02")
			_ = s.Store.UpdateApplication(existing)
			_ = s.Store.AddApplicationEvent(existing.ID, p.ID, "followup", "Nachfass-Termin auf "+existing.FollowUpAt+" gesetzt")
			s.flashRedirect(w, r, redirect, "Nachhak-Termin auf "+existing.FollowUpAt+" verschoben.")
		default:
			existing.FollowUpAt = strings.TrimSpace(r.FormValue("follow_up_at"))
			_ = s.Store.UpdateApplication(existing)
			_ = s.Store.AddApplicationEvent(existing.ID, p.ID, "followup", "Nachfass-Termin aktualisiert")
			s.flashRedirect(w, r, redirect, "Nachhak-Termin gespeichert.")
		}
		return
	}

	s.populateApplicationFromRequest(r, p.ID, existing)
	if existing.Company == "" || existing.Position == "" {
		s.flashRedirect(w, r, "/app/bewerbungen?edit="+strconv.FormatInt(id, 10), "Firma und Position sind erforderlich.")
		return
	}
	if err := s.Store.UpdateApplication(existing); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	_ = s.Store.AddApplicationEvent(existing.ID, p.ID, "updated", "Bewerbungsdaten aktualisiert")
	s.flashRedirect(w, r, redirect, "Bewerbung gespeichert.")
}

func (s *Server) handleApplicationDelete(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err := s.Store.DeleteApplication(id, p.ID); err != nil {
		s.flashRedirect(w, r, "/app/bewerbungen", "Bewerbung nicht gefunden.")
		return
	}
	s.flashRedirect(w, r, "/app/bewerbungen", "Bewerbung und zugehörige Belege gelöscht.")
}

func (s *Server) handleApplicationProofUpload(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		http.Error(w, "Upload zu groß (max. 16 MB)", 400)
		return
	}
	appID, _ := strconv.ParseInt(r.FormValue("application_id"), 10, 64)
	app, _ := s.Store.ApplicationByID(appID, p.ID)
	if app == nil {
		s.flashRedirect(w, r, "/app/bewerbungen", "Bewerbung nicht gefunden.")
		return
	}
	ok, errMsg := s.saveProofFromForm(r, p.ID, app.ID, "proof", r.FormValue("title"))
	if errMsg != "" {
		s.flashRedirect(w, r, "/app/bewerbungen", errMsg)
		return
	}
	if !ok {
		s.flashRedirect(w, r, "/app/bewerbungen", "Keine Datei gewählt.")
		return
	}
	if app.IsAmtRequired && app.AmtStatus == "offen" {
		app.AmtStatus = "nachgewiesen"
		_ = s.Store.UpdateApplication(app)
	}
	_ = s.Store.AddApplicationEvent(app.ID, p.ID, "proof", "Beleg hochgeladen: "+app.Position)
	s.flashRedirect(w, r, "/app/bewerbungen", "Beleg hochgeladen.")
}

func (s *Server) handleApplicationProofView(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	proof, _ := s.Store.ApplicationProofByID(id, p.ID)
	if proof == nil || proof.FilePath == "" {
		http.NotFound(w, r)
		return
	}
	if proof.MimeType != "" {
		w.Header().Set("Content-Type", proof.MimeType)
	}
	if r.URL.Query().Get("download") == "1" {
		ext := filepath.Ext(proof.FilePath)
		safeTitle := strings.ReplaceAll(proof.Title, `"`, "")
		if safeTitle == "" {
			safeTitle = "beleg"
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s%s"`, safeTitle, ext))
	}
	http.ServeFile(w, r, s.Store.AbsUpload(proof.FilePath))
}

func (s *Server) handleApplicationProofDelete(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err := s.Store.DeleteApplicationProof(id, p.ID); err != nil {
		s.flashRedirect(w, r, "/app/bewerbungen", "Beleg nicht gefunden.")
		return
	}
	s.flashRedirect(w, r, "/app/bewerbungen", "Beleg gelöscht.")
}

func (s *Server) handleApplicationsCSV(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	apps, _ := s.Store.ListApplications(p.ID)
	rows := [][]string{{
		"datum", "firma", "position", "status", "quelle", "fundort", "qr_code", "stellen_url",
		"ansprechpartner", "kontakt_email", "kontakt_telefon", "kontakt_adresse",
		"amt_relevant", "amt_status", "amt_notiz", "belege_anzahl",
	}}
	for _, a := range apps {
		qrText := a.QRCopyCode
		if qrText == "" {
			qrText = a.QRCodeLabel
		}
		amtReq := "nein"
		if a.IsAmtRequired {
			amtReq = "ja"
		}
		rows = append(rows, []string{
			a.AppliedAt,
			a.Company,
			a.Position,
			appStatusLabels[a.Status],
			appSourceLabels[a.SourceType],
			a.SourceDetail,
			qrText,
			a.JobURL,
			a.ContactName,
			a.ContactEmail,
			a.ContactPhone,
			a.ContactAddress,
			amtReq,
			appAmtLabels[a.AmtStatus],
			a.AmtNote,
			strconv.Itoa(len(a.Proofs)),
		})
	}
	writeAnalyticsCSV(w, "bewerbungen-amt-nachweis.csv", rows)
}

func (s *Server) handleApplicationsAllCSV(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	apps, err := s.Store.ListApplications(p.ID)
	if err != nil {
		http.Error(w, "Bewerbungen konnten nicht exportiert werden.", http.StatusInternalServerError)
		return
	}
	rows := [][]string{{"datum", "firma", "position", "status", "quelle", "fundort", "qr_code", "stellen_url", "ansprechpartner", "kontakt_email", "kontakt_telefon", "nachfassen_am", "amt_relevant", "amt_status", "notizen", "belege"}}
	for _, a := range apps {
		qrText := a.QRCopyCode
		if qrText == "" {
			qrText = a.QRCodeLabel
		}
		amtReq := "nein"
		if a.IsAmtRequired {
			amtReq = "ja"
		}
		rows = append(rows, []string{a.AppliedAt, a.Company, a.Position, appStatusLabels[a.Status], appSourceLabels[a.SourceType], a.SourceDetail, qrText, a.JobURL, a.ContactName, a.ContactEmail, a.ContactPhone, a.FollowUpAt, amtReq, appAmtLabels[a.AmtStatus], a.Notes, strconv.Itoa(len(a.Proofs))})
	}
	writeAnalyticsCSV(w, "bewerbungen.csv", rows)
}

type profileSnippet struct {
	Key   string
	Label string
	Hint  string
	Text  string
}

func buildProfileSnippets(u *models.User, p *models.Profile, careers []models.CareerEntry, skills []string) []profileSnippet {
	var out []profileSnippet
	addrParts := []string{}
	if p.Street != "" {
		addrParts = append(addrParts, p.Street)
	}
	zipCity := strings.TrimSpace(p.PostalCode + " " + p.City)
	if zipCity != "" {
		addrParts = append(addrParts, zipCity)
	}
	senderLines := []string{p.FullName() + " · Dipl.Betriebswirt (FH)"}
	if len(addrParts) > 0 {
		senderLines = append(senderLines, strings.Join(addrParts, ", "))
	}
	contactLine := []string{}
	if u.Email != "" {
		contactLine = append(contactLine, u.Email)
	}
	if p.Phone != "" {
		contactLine = append(contactLine, p.Phone)
	}
	if len(contactLine) > 0 {
		senderLines = append(senderLines, strings.Join(contactLine, " · "))
	}
	out = append(out, profileSnippet{
		Key: "sender", Label: "Absender & Kontaktdaten", Hint: "Kopfzeile oder Signatur aus Ihrem Profil",
		Text: strings.Join(senderLines, "\n"),
	})
	if strings.TrimSpace(p.Headline) != "" {
		out = append(out, profileSnippet{
			Key: "headline", Label: "Positionierung / Slogan", Hint: "Aus Profil-Headline",
			Text: p.Headline,
		})
	}
	if strings.TrimSpace(p.MiniBio) != "" {
		out = append(out, profileSnippet{
			Key: "minibio", Label: "Kurzprofil (Mini-Bio)", Hint: "Kompakter Einstiegssatz für Anschreiben",
			Text: p.MiniBio,
		})
	}
	if strings.TrimSpace(p.ShortBio) != "" {
		out = append(out, profileSnippet{
			Key: "shortbio", Label: "Über mich (Kurzbio)", Hint: "Ausführlicher Text aus dem Profil",
			Text: p.ShortBio,
		})
	}
	if strings.TrimSpace(p.ClaimQuote) != "" {
		out = append(out, profileSnippet{
			Key: "claim", Label: "Leitmotiv", Hint: "Persönlicher Schlusssatz / Haltung",
			Text: p.ClaimQuote,
		})
	}
	if len(skills) > 0 {
		out = append(out, profileSnippet{
			Key: "skills", Label: "Kernkompetenzen", Hint: "Alle Profil-Skills als Liste",
			Text: "Meine Schwerpunkte: " + strings.Join(skills, ", ") + ".",
		})
	}
	var highlights []string
	for _, c := range careers {
		if c.Featured || c.IsHighestDegree {
			line := c.Title
			if c.Org != "" {
				line += " (" + c.Org + ")"
			}
			highlights = append(highlights, "• "+line)
		}
	}
	if len(highlights) > 0 {
		out = append(out, profileSnippet{
			Key: "career", Label: "Werdegang-Highlights", Hint: "Schwerpunkte & höchster Abschluss aus dem Profil",
			Text: strings.Join(highlights, "\n"),
		})
	}
	return out
}

func starterCoverLetter(p *models.Profile) string {
	intro := strings.TrimSpace(p.MiniBio)
	if intro == "" {
		intro = strings.TrimSpace(p.ShortBio)
	}
	if intro == "" {
		intro = "Gerne bringe ich meine Erfahrung und strukturierte Arbeitsweise bei Ihnen ein."
	}
	return fmt.Sprintf("Sehr geehrte(r) {{ANSPRECHPARTNER}},\n\nmit großem Interesse habe ich Ihre Ausschreibung als {{POSITION}} bei {{FIRMA}} gelesen.\n\n%s\n\nÜber die Gelegenheit zu einem persönlichen Gespräch freue ich mich sehr.\n\nMit freundlichen Grüßen\n%s", intro, p.FullName())
}

func (s *Server) handleApplicationTemplatesGet(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	careers, _ := s.Store.ListCareers(p.ID)
	skills := parseSkills(p.SkillsJSON)
	tpls, _ := s.Store.ListCoverTemplates(p.ID)
	editID, _ := strconv.ParseInt(r.URL.Query().Get("edit"), 10, 64)

	s.page(w, r, "applications_templates.html", map[string]any{
		"User":         u,
		"Profile":      p,
		"Templates":    tpls,
		"EditTplID":    editID,
		"Snippets":     buildProfileSnippets(u, p, careers, skills),
		"StarterBody":  starterCoverLetter(p),
		"StarterTitle": "Standard-Anschreiben",
		"Today":        time.Now().Format("2006-01-02"),
	})
}

func normalizeTplKind(v string) string {
	if strings.TrimSpace(strings.ToLower(v)) == "baustein" {
		return "baustein"
	}
	return "vorlage"
}

func (s *Server) handleApplicationTemplateCreate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	title := strings.TrimSpace(r.FormValue("title"))
	body := strings.TrimSpace(r.FormValue("body"))
	if title == "" || body == "" {
		s.flashRedirect(w, r, "/app/bewerbungen/vorlagen", "Titel und Text sind erforderlich.")
		return
	}
	existing, _ := s.Store.ListCoverTemplates(p.ID)
	_ = s.Store.CreateCoverTemplate(&models.CoverTemplate{
		ProfileID: p.ID,
		Title:     title,
		Kind:      normalizeTplKind(r.FormValue("kind")),
		Subject:   strings.TrimSpace(r.FormValue("subject")),
		Body:      body,
		SortOrder: len(existing),
	})
	s.flashRedirect(w, r, "/app/bewerbungen/vorlagen", "Vorlage gespeichert.")
}

func (s *Server) handleApplicationTemplateUpdate(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	t, _ := s.Store.CoverTemplateByID(id, p.ID)
	if t == nil {
		s.flashRedirect(w, r, "/app/bewerbungen/vorlagen", "Vorlage nicht gefunden.")
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	body := strings.TrimSpace(r.FormValue("body"))
	if title == "" || body == "" {
		s.flashRedirect(w, r, "/app/bewerbungen/vorlagen?edit="+strconv.FormatInt(id, 10), "Titel und Text sind erforderlich.")
		return
	}
	t.Title = title
	t.Kind = normalizeTplKind(r.FormValue("kind"))
	t.Subject = strings.TrimSpace(r.FormValue("subject"))
	t.Body = body
	_ = s.Store.UpdateCoverTemplate(t)
	s.flashRedirect(w, r, "/app/bewerbungen/vorlagen", "Vorlage aktualisiert.")
}

func (s *Server) handleApplicationTemplateDelete(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	_ = r.ParseForm()
	id, _ := strconv.ParseInt(r.FormValue("id"), 10, 64)
	_ = s.Store.DeleteCoverTemplate(id, p.ID)
	s.flashRedirect(w, r, "/app/bewerbungen/vorlagen", "Vorlage gelöscht.")
}

type calEvent struct {
	AppID    int64
	Kind     string // applied | followup
	Company  string
	Position string
	IsDue    bool
}

type calDay struct {
	DayNum  int
	DateISO string
	InMonth bool
	IsToday bool
	Events  []calEvent
}

var germanMonths = []string{
	"", "Januar", "Februar", "März", "April", "Mai", "Juni",
	"Juli", "August", "September", "Oktober", "November", "Dezember",
}

func (s *Server) handleApplicationCalendarGet(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	apps, _ := s.Store.ListApplications(p.ID)

	nowTime := time.Now()
	today := nowTime.Format("2006-01-02")
	monthStart := time.Date(nowTime.Year(), nowTime.Month(), 1, 0, 0, 0, 0, time.Local)
	if rawMonth := strings.TrimSpace(r.URL.Query().Get("month")); rawMonth != "" {
		if parsed, err := time.Parse("2006-01", rawMonth); err == nil {
			monthStart = time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, time.Local)
		}
	}
	prevMonth := monthStart.AddDate(0, -1, 0).Format("2006-01")
	nextMonth := monthStart.AddDate(0, 1, 0).Format("2006-01")
	curMonthKey := monthStart.Format("2006-01")
	monthLabel := fmt.Sprintf("%s %d", germanMonths[int(monthStart.Month())], monthStart.Year())

	eventsByDate := map[string][]calEvent{}
	var overdueApps, upcomingApps []models.Application
	soonLimit := nowTime.AddDate(0, 0, 14).Format("2006-01-02")
	for _, a := range apps {
		if a.AppliedAt != "" {
			eventsByDate[a.AppliedAt] = append(eventsByDate[a.AppliedAt], calEvent{
				AppID: a.ID, Kind: "applied", Company: a.Company, Position: a.Position,
			})
		}
		if a.FollowUpAt != "" {
			due := isFollowUpDue(a, today)
			eventsByDate[a.FollowUpAt] = append(eventsByDate[a.FollowUpAt], calEvent{
				AppID: a.ID, Kind: "followup", Company: a.Company, Position: a.Position, IsDue: due,
			})
			if due {
				overdueApps = append(overdueApps, a)
			} else if a.FollowUpAt > today && a.FollowUpAt <= soonLimit && (a.Status == "entwurf" || a.Status == "beworben" || a.Status == "gespraech") {
				upcomingApps = append(upcomingApps, a)
			}
		}
	}

	// Build Monday-first 6-week (or 5-week) calendar grid.
	wd := int(monthStart.Weekday())
	if wd == 0 {
		wd = 7 // Sunday = 7
	}
	gridStart := monthStart.AddDate(0, 0, -(wd - 1))
	monthEnd := monthStart.AddDate(0, 1, -1)
	totalCells := ((wd - 1) + monthEnd.Day() + 6) / 7 * 7
	days := make([]calDay, 0, totalCells)
	for i := 0; i < totalCells; i++ {
		d := gridStart.AddDate(0, 0, i)
		iso := d.Format("2006-01-02")
		days = append(days, calDay{
			DayNum:  d.Day(),
			DateISO: iso,
			InMonth: d.Month() == monthStart.Month(),
			IsToday: iso == today,
			Events:  eventsByDate[iso],
		})
	}

	s.page(w, r, "applications_calendar.html", map[string]any{
		"User":         u,
		"Profile":      p,
		"Days":         days,
		"MonthLabel":   monthLabel,
		"MonthKey":     curMonthKey,
		"PrevMonth":    prevMonth,
		"NextMonth":    nextMonth,
		"Today":        today,
		"OverdueApps":  overdueApps,
		"UpcomingApps": upcomingApps,
		"StatusLabels": appStatusLabels,
	})
}

func icsText(value string) string {
	return strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`).Replace(strings.TrimSpace(value))
}

func (s *Server) handleApplicationCalendarICS(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	apps, err := s.Store.ListApplications(p.ID)
	if err != nil {
		http.Error(w, "Kalender konnte nicht geladen werden.", http.StatusInternalServerError)
		return
	}
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Mappenwerk//Bewerbungen//DE\r\nCALSCALE:GREGORIAN\r\nMETHOD:PUBLISH\r\n")
	for _, a := range apps {
		add := func(date, kind, summary string) {
			if len(date) != 10 {
				return
			}
			next := date
			if parsed, err := time.Parse("2006-01-02", date); err == nil {
				next = parsed.AddDate(0, 0, 1).Format("2006-01-02")
			}
			b.WriteString("BEGIN:VEVENT\r\n")
			fmt.Fprintf(&b, "UID:mappenwerk-app-%d-%s@local\r\n", a.ID, kind)
			fmt.Fprintf(&b, "DTSTAMP:%s\r\n", time.Now().UTC().Format("20060102T150405Z"))
			fmt.Fprintf(&b, "DTSTART;VALUE=DATE:%s\r\nDTEND;VALUE=DATE:%s\r\n", strings.ReplaceAll(date, "-", ""), strings.ReplaceAll(next, "-", ""))
			fmt.Fprintf(&b, "SUMMARY:%s\r\n", icsText(summary))
			fmt.Fprintf(&b, "DESCRIPTION:%s\r\n", icsText("Status: "+appStatusLabels[a.Status]+" | Bewerbung in Mappenwerk öffnen"))
			b.WriteString("END:VEVENT\r\n")
		}
		add(a.AppliedAt, "applied", "Bewerbung: "+a.Company+" – "+a.Position)
		if a.FollowUpAt != "" && (a.Status == "entwurf" || a.Status == "beworben" || a.Status == "gespraech") {
			add(a.FollowUpAt, "followup", "Nachfassen: "+a.Company+" – "+a.Position)
		}
	}
	b.WriteString("END:VCALENDAR\r\n")
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="mappenwerk-bewerbungen.ics"`)
	_, _ = w.Write([]byte(b.String()))
}

type linkedProof struct {
	Proof    models.ApplicationProof
	AppID    int64
	Company  string
	Position string
	Date     string
}

func (s *Server) handleApplicationMediaGet(w http.ResponseWriter, r *http.Request) {
	u := s.currentUser(r)
	p, _ := s.Store.ProfileByUserID(u.ID)
	pub, _ := s.Store.ActivePublication(p.ID)
	docs, _ := s.Store.ListDocuments(p.ID)
	refs, _ := s.Store.ListReferences(p.ID)
	cards, _ := s.Store.ListShortCards(p.ID)
	qrs, _ := s.Store.ListQRs(p.ID)
	apps, _ := s.Store.ListApplications(p.ID)

	var proofs []linkedProof
	for _, a := range apps {
		for _, pr := range a.Proofs {
			proofs = append(proofs, linkedProof{
				Proof: pr, AppID: a.ID, Company: a.Company, Position: a.Position, Date: a.AppliedAt,
			})
		}
	}
	var publicURL string
	if pub != nil {
		publicURL = s.publicBase() + "/m/" + pub.PublicToken
	}

	s.page(w, r, "applications_media.html", map[string]any{
		"User":       u,
		"Profile":    p,
		"Pub":        pub,
		"PublicURL":  publicURL,
		"Docs":       docs,
		"Refs":       refs,
		"Cards":      cards,
		"QRs":        qrs,
		"Proofs":     proofs,
		"ProofCount": len(proofs),
	})
}
