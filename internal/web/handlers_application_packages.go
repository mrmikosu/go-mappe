package web

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/pdf"
)

const applicationPackageDocumentLimit = 32 << 20

func packagePath(appID int64) string {
	return fmt.Sprintf("/app/bewerbungen/pakete/%d", appID)
}

func (s *Server) applicationPackageContext(w http.ResponseWriter, r *http.Request) (*models.Profile, *models.Application) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return nil, nil
	}
	p, err := s.Store.ProfileByUserID(s.currentUser(r).ID)
	if err != nil || p == nil {
		http.Error(w, "Profil konnte nicht geladen werden.", http.StatusInternalServerError)
		return nil, nil
	}
	app, err := s.Store.ApplicationByID(id, p.ID)
	if err != nil {
		http.Error(w, "Bewerbung konnte nicht geladen werden.", http.StatusInternalServerError)
		return nil, nil
	}
	if app == nil {
		http.NotFound(w, r)
		return nil, nil
	}
	w.Header().Set("Cache-Control", "private, no-store")
	return p, app
}

func (s *Server) handleApplicationPackageGet(w http.ResponseWriter, r *http.Request) {
	p, app := s.applicationPackageContext(w, r)
	if app == nil {
		return
	}
	docs, err := s.Store.ListDocuments(p.ID)
	if err != nil {
		http.Error(w, "Profilunterlagen konnten nicht geladen werden.", http.StatusInternalServerError)
		return
	}
	packages, err := s.Store.ListApplicationPackages(app.ID, p.ID)
	if err != nil {
		http.Error(w, "Pakete konnten nicht geladen werden.", http.StatusInternalServerError)
		return
	}
	selected, _ := strconv.ParseInt(r.URL.Query().Get("paket"), 10, 64)
	s.page(w, r, "application_package.html", map[string]any{
		"Application": app, "Documents": docs, "Packages": packages, "Selected": selected,
	})
}

type packageFile struct {
	name string
	data []byte
}

func (s *Server) handleApplicationPackageCreate(w http.ResponseWriter, r *http.Request) {
	p, app := s.applicationPackageContext(w, r)
	if app == nil {
		return
	}
	fail := func(message string) { s.flashRedirect(w, r, packagePath(app.ID), message) }
	if err := r.ParseForm(); err != nil {
		fail("Die Auswahl konnte nicht gelesen werden.")
		return
	}

	selected := make(map[int64]bool)
	for _, raw := range r.PostForm["document_id"] {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id < 1 {
			fail("Die Auswahl enthält eine ungültige Profilunterlage.")
			return
		}
		selected[id] = true
	}

	var files []packageFile
	includeCover := r.PostForm.Get("include_cover") == "1"
	if includeCover {
		if strings.TrimSpace(app.CoverLetter) == "" {
			fail("Speichern Sie zuerst ein Anschreiben in der Bewerbung.")
			return
		}
		cover, err := pdf.RenderCoverLetter(applicationCoverLetter(p, app, s.currentUser(r).Email))
		if err != nil {
			fail("Das Anschreiben konnte nicht als PDF erstellt werden.")
			return
		}
		files = append(files, packageFile{"01-Anschreiben.pdf", cover})
	}
	docs, err := s.Store.ListDocuments(p.ID)
	if err != nil {
		fail("Profilunterlagen konnten nicht geladen werden.")
		return
	}
	remaining := int64(applicationPackageDocumentLimit)
	for _, doc := range docs {
		if !selected[doc.ID] {
			continue
		}
		delete(selected, doc.ID)
		if doc.MimeType != "application/pdf" {
			fail("Als Anlagen können nur PDF-Unterlagen ausgewählt werden.")
			return
		}
		file, err := os.Open(s.Store.AbsUpload(doc.FilePath))
		if err != nil {
			fail("Eine ausgewählte Profilunterlage konnte nicht geöffnet werden.")
			return
		}
		data, err := io.ReadAll(io.LimitReader(file, remaining+1))
		_ = file.Close()
		if err != nil {
			fail("Eine ausgewählte Profilunterlage konnte nicht gelesen werden.")
			return
		}
		remaining -= int64(len(data))
		if remaining < 0 {
			fail("Die ausgewählten Unterlagen dürfen zusammen höchstens 32 MB groß sein.")
			return
		}
		files = append(files, packageFile{fmt.Sprintf("%02d-%s.pdf", len(files)+1, packageFileName(doc.Title)), data})
	}
	if len(selected) != 0 {
		fail("Eine ausgewählte Profilunterlage ist nicht verfügbar.")
		return
	}
	if len(files) == 0 {
		fail("Wählen Sie das Anschreiben oder mindestens eine Profilunterlage aus.")
		return
	}

	var combined bytes.Buffer
	if includeCover && len(files) == 1 {
		combined.Write(files[0].data)
	} else {
		readers := make([]io.ReadSeeker, 0, len(files))
		for _, file := range files {
			readers = append(readers, bytes.NewReader(file.data))
		}
		if err := pdf.MergeApplicationPDFs(readers, &combined); err != nil {
			log.Printf("merge application package: %v", err)
			fail("Die PDFs konnten nicht zusammengeführt werden. Prüfen Sie, ob alle Unterlagen lesbar und ungeschützt sind.")
			return
		}
	}
	archive, err := applicationPackageZIP(files)
	if err != nil {
		fail("Die Einzeldateien konnten nicht gepackt werden.")
		return
	}
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, file.name)
	}
	id, err := s.Store.AddApplicationPackage(app.ID, p.ID, names, combined.Bytes(), archive)
	if err != nil {
		fail("Das Bewerbungspaket konnte nicht gespeichert werden.")
		return
	}
	s.flashRedirect(w, r, fmt.Sprintf("%s?paket=%d#paket-%d", packagePath(app.ID), id, id), "Bewerbungspaket erstellt.")
}

func applicationCoverLetter(p *models.Profile, app *models.Application, email string) pdf.CoverLetter {
	date, err := time.Parse("2006-01-02", app.AppliedAt)
	if err != nil {
		date = time.Now()
	}
	lines := func(parts ...string) string {
		var values []string
		for _, part := range parts {
			if value := strings.TrimSpace(part); value != "" {
				values = append(values, value)
			}
		}
		return strings.Join(values, "\n")
	}
	return pdf.CoverLetter{
		SenderName:    p.FullName(),
		SenderAddress: lines(p.Street, p.PostalCode+" "+p.City, p.Country),
		SenderContact: lines(email, p.Phone),
		Recipient:     lines(app.Company, app.ContactName, app.ContactAddress),
		Date:          date.Format("02.01.2006"),
		Subject:       "Bewerbung als " + app.Position,
		Body:          app.CoverLetter,
	}
}

func packageFileName(title string) string {
	title = strings.TrimSpace(strings.TrimSuffix(title, ".pdf"))
	name := []rune(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, title))
	if len(name) > 60 {
		name = name[:60]
	}
	if value := strings.Trim(string(name), " -_"); value != "" {
		return value
	}
	return "Unterlage"
}

func applicationPackageZIP(files []packageFile) ([]byte, error) {
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	for _, file := range files {
		entry, err := archive.CreateHeader(&zip.FileHeader{Name: file.name, Method: zip.Store})
		if err != nil {
			return nil, err
		}
		if _, err := entry.Write(file.data); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func (s *Server) handleApplicationPackageDownload(w http.ResponseWriter, r *http.Request) {
	p, app := s.applicationPackageContext(w, r)
	if app == nil {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("package"), 10, 64)
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	format := r.PathValue("format")
	fileIndex := -1
	if raw := r.PathValue("file"); raw != "" {
		fileIndex, err = strconv.Atoi(raw)
		if err != nil || fileIndex < 0 {
			http.NotFound(w, r)
			return
		}
		format = "zip"
	}
	if format != "pdf" && format != "zip" {
		http.NotFound(w, r)
		return
	}
	data, err := s.Store.ApplicationPackageDownload(app.ID, p.ID, id, format == "zip")
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Das Paket konnte nicht geladen werden.", http.StatusInternalServerError)
		return
	}
	contentType := "application/" + format
	name := fmt.Sprintf("Bewerbung-%d-%d.%s", app.ID, id, format)
	if fileIndex >= 0 {
		archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			http.Error(w, "Das Paket konnte nicht gelesen werden.", http.StatusInternalServerError)
			return
		}
		if fileIndex >= len(archive.File) {
			http.NotFound(w, r)
			return
		}
		file := archive.File[fileIndex]
		data, err = fs.ReadFile(archive, file.Name)
		if err != nil {
			http.Error(w, "Die Datei konnte nicht gelesen werden.", http.StatusInternalServerError)
			return
		}
		name, contentType = file.Name, "application/pdf"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}

func (s *Server) handleApplicationPackageSent(w http.ResponseWriter, r *http.Request) {
	p, app := s.applicationPackageContext(w, r)
	if app == nil {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("package"), 10, 64)
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	err = s.Store.MarkApplicationPackageSent(app.ID, p.ID, id)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Das Paket konnte nicht als versendet markiert werden.", http.StatusInternalServerError)
		return
	}
	s.flashRedirect(w, r, fmt.Sprintf("%s?paket=%d#paket-%d", packagePath(app.ID), id, id), "Versendete Fassung abgelegt.")
}
