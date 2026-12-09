package db

import (
	"database/sql"
	"os"
	"strings"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func (s *Store) ListApplications(profileID int64) ([]models.Application, error) {
	rows, err := s.DB.Query(
		`SELECT a.id, a.profile_id, a.company, a.position, a.status, a.applied_at, a.follow_up_at,
		        a.source_type, a.source_detail, a.qr_code_id, COALESCE(q.label, ''), COALESCE(q.copy_code, ''),
		        a.job_url, a.cover_letter, a.job_description,
		        a.contact_name, a.contact_email, a.contact_phone, a.contact_address,
		        a.is_amt_required, a.amt_status, a.amt_note, a.notes, a.employer_rating, a.employer_notes, a.created_at, a.updated_at
		 FROM applications a
		 LEFT JOIN qr_codes q ON q.id = a.qr_code_id AND q.profile_id = a.profile_id
		 WHERE a.profile_id = ?
		 ORDER BY COALESCE(NULLIF(a.applied_at,''), a.created_at) DESC, a.id DESC`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []models.Application
	byID := map[int64]int{}
	for rows.Next() {
		a, err := scanApplication(rows)
		if err != nil {
			return nil, err
		}
		byID[a.ID] = len(apps)
		apps = append(apps, *a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(apps) == 0 {
		return apps, nil
	}

	pRows, err := s.DB.Query(
		`SELECT id, application_id, profile_id, title, file_path, mime_type, size_bytes, created_at
		 FROM application_proofs WHERE profile_id = ? ORDER BY created_at ASC, id ASC`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer pRows.Close()
	for pRows.Next() {
		p, err := scanApplicationProof(pRows)
		if err != nil {
			return nil, err
		}
		if idx, ok := byID[p.ApplicationID]; ok {
			apps[idx].Proofs = append(apps[idx].Proofs, *p)
		}
	}
	return apps, pRows.Err()
}

func (s *Store) AddApplicationEvent(applicationID, profileID int64, kind, detail string) error {
	_, err := s.DB.Exec(`INSERT INTO application_events(application_id, profile_id, kind, detail, created_at) VALUES(?,?,?,?,?)`, applicationID, profileID, kind, detail, now())
	return err
}

func (s *Store) ListApplicationEvents(applicationID, profileID int64) ([]models.ApplicationEvent, error) {
	rows, err := s.DB.Query(`SELECT id, application_id, profile_id, kind, detail, created_at FROM application_events WHERE application_id=? AND profile_id=? ORDER BY created_at DESC, id DESC`, applicationID, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []models.ApplicationEvent
	for rows.Next() {
		var e models.ApplicationEvent
		var created string
		if err := rows.Scan(&e.ID, &e.ApplicationID, &e.ProfileID, &e.Kind, &e.Detail, &created); err != nil {
			return nil, err
		}
		e.CreatedAt = parseTime(created)
		events = append(events, e)
	}
	return events, rows.Err()
}

func (s *Store) ApplicationByID(id, profileID int64) (*models.Application, error) {
	row := s.DB.QueryRow(
		`SELECT a.id, a.profile_id, a.company, a.position, a.status, a.applied_at, a.follow_up_at,
		        a.source_type, a.source_detail, a.qr_code_id, COALESCE(q.label, ''), COALESCE(q.copy_code, ''),
		        a.job_url, a.cover_letter, a.job_description,
		        a.contact_name, a.contact_email, a.contact_phone, a.contact_address,
		        a.is_amt_required, a.amt_status, a.amt_note, a.notes, a.employer_rating, a.employer_notes, a.created_at, a.updated_at
		 FROM applications a
		 LEFT JOIN qr_codes q ON q.id = a.qr_code_id AND q.profile_id = a.profile_id
		 WHERE a.id = ? AND a.profile_id = ?`, id, profileID,
	)
	a, err := scanApplication(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	proofs, err := s.ListApplicationProofs(a.ID, profileID)
	if err == nil {
		a.Proofs = proofs
	}
	return a, nil
}

func scanApplication(row scanner) (*models.Application, error) {
	var a models.Application
	var isAmt int
	var created, updated string
	err := row.Scan(
		&a.ID, &a.ProfileID, &a.Company, &a.Position, &a.Status, &a.AppliedAt, &a.FollowUpAt,
		&a.SourceType, &a.SourceDetail, &a.QRCodeID, &a.QRCodeLabel, &a.QRCopyCode,
		&a.JobURL, &a.CoverLetter, &a.JobDescription,
		&a.ContactName, &a.ContactEmail, &a.ContactPhone, &a.ContactAddress,
		&isAmt, &a.AmtStatus, &a.AmtNote, &a.Notes, &a.EmployerRating, &a.EmployerNotes, &created, &updated,
	)
	if err != nil {
		return nil, err
	}
	a.IsAmtRequired = isAmt == 1
	a.CreatedAt = parseTime(created)
	a.UpdatedAt = parseTime(updated)
	return &a, nil
}

func scanApplicationProof(row scanner) (*models.ApplicationProof, error) {
	var p models.ApplicationProof
	var created string
	err := row.Scan(&p.ID, &p.ApplicationID, &p.ProfileID, &p.Title, &p.FilePath, &p.MimeType, &p.SizeBytes, &created)
	if err != nil {
		return nil, err
	}
	p.IsImage = strings.HasPrefix(p.MimeType, "image/")
	p.CreatedAt = parseTime(created)
	return &p, nil
}

func (s *Store) CreateApplication(a *models.Application) error {
	ts := now()
	res, err := s.DB.Exec(
		`INSERT INTO applications(
			profile_id, company, position, status, applied_at, follow_up_at,
			source_type, source_detail, qr_code_id, job_url, cover_letter, job_description,
			contact_name, contact_email, contact_phone, contact_address,
			is_amt_required, amt_status, amt_note, notes, employer_rating, employer_notes, created_at, updated_at
		) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.ProfileID, a.Company, a.Position, a.Status, a.AppliedAt, a.FollowUpAt,
		a.SourceType, a.SourceDetail, a.QRCodeID, a.JobURL, a.CoverLetter, a.JobDescription,
		a.ContactName, a.ContactEmail, a.ContactPhone, a.ContactAddress,
		boolInt(a.IsAmtRequired), a.AmtStatus, a.AmtNote, a.Notes, a.EmployerRating, a.EmployerNotes, ts, ts,
	)
	if err != nil {
		return err
	}
	a.ID, _ = res.LastInsertId()
	a.CreatedAt = time.Now().UTC()
	a.UpdatedAt = a.CreatedAt
	return nil
}

func (s *Store) UpdateApplication(a *models.Application) error {
	_, err := s.DB.Exec(
		`UPDATE applications SET
			company=?, position=?, status=?, applied_at=?, follow_up_at=?,
			source_type=?, source_detail=?, qr_code_id=?, job_url=?, cover_letter=?, job_description=?,
			contact_name=?, contact_email=?, contact_phone=?, contact_address=?,
			is_amt_required=?, amt_status=?, amt_note=?, notes=?, employer_rating=?, employer_notes=?, updated_at=?
		 WHERE id=? AND profile_id=?`,
		a.Company, a.Position, a.Status, a.AppliedAt, a.FollowUpAt,
		a.SourceType, a.SourceDetail, a.QRCodeID, a.JobURL, a.CoverLetter, a.JobDescription,
		a.ContactName, a.ContactEmail, a.ContactPhone, a.ContactAddress,
		boolInt(a.IsAmtRequired), a.AmtStatus, a.AmtNote, a.Notes, a.EmployerRating, a.EmployerNotes, now(), a.ID, a.ProfileID,
	)
	return err
}

func (s *Store) DeleteApplication(id, profileID int64) error {
	proofs, _ := s.ListApplicationProofs(id, profileID)
	res, err := s.DB.Exec(`DELETE FROM applications WHERE id=? AND profile_id=?`, id, profileID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	for _, p := range proofs {
		if strings.TrimSpace(p.FilePath) != "" {
			_ = os.Remove(s.AbsUpload(p.FilePath))
		}
	}
	return nil
}

func (s *Store) ListApplicationProofs(appID, profileID int64) ([]models.ApplicationProof, error) {
	rows, err := s.DB.Query(
		`SELECT id, application_id, profile_id, title, file_path, mime_type, size_bytes, created_at
		 FROM application_proofs WHERE application_id=? AND profile_id=? ORDER BY created_at ASC, id ASC`,
		appID, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.ApplicationProof
	for rows.Next() {
		p, err := scanApplicationProof(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *Store) AddApplicationProof(p *models.ApplicationProof) error {
	res, err := s.DB.Exec(
		`INSERT INTO application_proofs(application_id, profile_id, title, file_path, mime_type, size_bytes, created_at)
		 VALUES(?,?,?,?,?,?,?)`,
		p.ApplicationID, p.ProfileID, p.Title, p.FilePath, p.MimeType, p.SizeBytes, now(),
	)
	if err != nil {
		return err
	}
	p.ID, _ = res.LastInsertId()
	p.IsImage = strings.HasPrefix(p.MimeType, "image/")
	p.CreatedAt = time.Now().UTC()
	return nil
}

func (s *Store) ApplicationProofByID(id, profileID int64) (*models.ApplicationProof, error) {
	row := s.DB.QueryRow(
		`SELECT id, application_id, profile_id, title, file_path, mime_type, size_bytes, created_at
		 FROM application_proofs WHERE id=? AND profile_id=?`, id, profileID,
	)
	p, err := scanApplicationProof(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Store) DeleteApplicationProof(id, profileID int64) error {
	var path string
	err := s.DB.QueryRow(`SELECT file_path FROM application_proofs WHERE id=? AND profile_id=?`, id, profileID).Scan(&path)
	if err == sql.ErrNoRows {
		return sql.ErrNoRows
	}
	if err != nil {
		return err
	}
	if _, err := s.DB.Exec(`DELETE FROM application_proofs WHERE id=? AND profile_id=?`, id, profileID); err != nil {
		return err
	}
	if strings.TrimSpace(path) != "" {
		_ = os.Remove(s.AbsUpload(path))
	}
	return nil
}

// ——— Cover Letter Templates & Snippets ———

func (s *Store) ListCoverTemplates(profileID int64) ([]models.CoverTemplate, error) {
	rows, err := s.DB.Query(
		`SELECT id, profile_id, title, kind, subject, body, sort_order, created_at, updated_at
		 FROM cover_templates WHERE profile_id=? ORDER BY sort_order ASC, updated_at DESC, id DESC`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.CoverTemplate
	for rows.Next() {
		var t models.CoverTemplate
		var created, updated string
		if err := rows.Scan(&t.ID, &t.ProfileID, &t.Title, &t.Kind, &t.Subject, &t.Body, &t.SortOrder, &created, &updated); err != nil {
			return nil, err
		}
		t.CreatedAt = parseTime(created)
		t.UpdatedAt = parseTime(updated)
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) CoverTemplateByID(id, profileID int64) (*models.CoverTemplate, error) {
	var t models.CoverTemplate
	var created, updated string
	err := s.DB.QueryRow(
		`SELECT id, profile_id, title, kind, subject, body, sort_order, created_at, updated_at
		 FROM cover_templates WHERE id=? AND profile_id=?`, id, profileID,
	).Scan(&t.ID, &t.ProfileID, &t.Title, &t.Kind, &t.Subject, &t.Body, &t.SortOrder, &created, &updated)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t.CreatedAt = parseTime(created)
	t.UpdatedAt = parseTime(updated)
	return &t, nil
}

func (s *Store) CreateCoverTemplate(t *models.CoverTemplate) error {
	ts := now()
	res, err := s.DB.Exec(
		`INSERT INTO cover_templates(profile_id, title, kind, subject, body, sort_order, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,?,?)`,
		t.ProfileID, t.Title, t.Kind, t.Subject, t.Body, t.SortOrder, ts, ts,
	)
	if err != nil {
		return err
	}
	t.ID, _ = res.LastInsertId()
	t.CreatedAt = time.Now().UTC()
	t.UpdatedAt = t.CreatedAt
	return nil
}

func (s *Store) UpdateCoverTemplate(t *models.CoverTemplate) error {
	_, err := s.DB.Exec(
		`UPDATE cover_templates SET title=?, kind=?, subject=?, body=?, sort_order=?, updated_at=? WHERE id=? AND profile_id=?`,
		t.Title, t.Kind, t.Subject, t.Body, t.SortOrder, now(), t.ID, t.ProfileID,
	)
	return err
}

func (s *Store) DeleteCoverTemplate(id, profileID int64) error {
	_, err := s.DB.Exec(`DELETE FROM cover_templates WHERE id=? AND profile_id=?`, id, profileID)
	return err
}
