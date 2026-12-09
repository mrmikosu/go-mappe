package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"

	_ "modernc.org/sqlite"
)

type Store struct {
	DB        *sql.DB
	DataDir   string
	UploadDir string
}

func Open(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	upload := filepath.Join(dataDir, "uploads")
	if err := os.MkdirAll(upload, 0o700); err != nil {
		return nil, err
	}
	dsn := "file:" + filepath.Join(dataDir, "mappenwerk.db") + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	s := &Store{DB: sqlDB, DataDir: dataDir, UploadDir: upload}
	if err := s.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.DB.Close() }

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func parseTime(v string) time.Time {
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}
	}
	return t
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (s *Store) RelPath(abs string) (string, error) {
	rel, err := filepath.Rel(s.UploadDir, abs)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path outside uploads")
	}
	return filepath.ToSlash(rel), nil
}

func (s *Store) AbsUpload(rel string) string {
	return filepath.Join(s.UploadDir, filepath.FromSlash(rel))
}

// ——— Users ———

func (s *Store) CreateUser(email, hash, displayName string) (*models.User, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(
		`INSERT INTO users(email, password_hash, display_name, session_version, is_admin, email_verified_at, created_at)
		 VALUES(?,?,?,0,1,?,?)`,
		strings.ToLower(email), hash, displayName, now(), now(),
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	_, err = tx.Exec(
		`INSERT INTO profiles(user_id, first_name, last_name, publish_sections_json, updated_at) VALUES(?,?,?,?,?)`,
		id, displayName, "", models.DefaultSectionsJSON, now(),
	)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return s.UserByID(id)
}

func (s *Store) UserByEmail(email string) (*models.User, error) {
	return s.scanUser(s.DB.QueryRow(
		`SELECT id, email, password_hash, display_name, session_version, is_admin, email_verified_at, onboarding_completed_at, created_at
		 FROM users WHERE email = ?`, strings.ToLower(email),
	))
}

func (s *Store) UserByID(id int64) (*models.User, error) {
	return s.scanUser(s.DB.QueryRow(
		`SELECT id, email, password_hash, display_name, session_version, is_admin, email_verified_at, onboarding_completed_at, created_at
		 FROM users WHERE id = ?`, id,
	))
}

func (s *Store) scanUser(row *sql.Row) (*models.User, error) {
	var u models.User
	var verified, onboard, created sql.NullString
	var isAdmin int
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.SessionVersion, &isAdmin, &verified, &onboard, &created)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.IsAdmin = isAdmin == 1
	if verified.Valid {
		t := parseTime(verified.String)
		u.EmailVerifiedAt = &t
	}
	if onboard.Valid && onboard.String != "" {
		t := parseTime(onboard.String)
		u.OnboardingCompletedAt = &t
	}
	u.CreatedAt = parseTime(created.String)
	return &u, nil
}

func (s *Store) UpdatePassword(userID int64, hash string) error {
	_, err := s.DB.Exec(`UPDATE users SET password_hash = ?, session_version = session_version + 1 WHERE id = ?`, hash, userID)
	return err
}

func (s *Store) BumpSession(userID int64) error {
	_, err := s.DB.Exec(`UPDATE users SET session_version = session_version + 1 WHERE id = ?`, userID)
	return err
}

func (s *Store) UpdateDisplayName(userID int64, name string) error {
	_, err := s.DB.Exec(`UPDATE users SET display_name = ? WHERE id = ?`, name, userID)
	return err
}

func (s *Store) CompleteOnboarding(userID int64) error {
	_, err := s.DB.Exec(`UPDATE users SET onboarding_completed_at = ? WHERE id = ?`, now(), userID)
	return err
}

func (s *Store) ResetOnboarding(userID int64) error {
	_, err := s.DB.Exec(`UPDATE users SET onboarding_completed_at = NULL WHERE id = ?`, userID)
	return err
}

// ——— App settings ———

func (s *Store) GetAppSettings() (*models.AppSettings, error) {
	var a models.AppSettings
	var updated string
	err := s.DB.QueryRow(`SELECT id, base_url, updated_at, updated_by_user_id FROM app_settings WHERE id='default'`).
		Scan(&a.ID, &a.BaseURL, &updated, &a.UpdatedByUserID)
	if err != nil {
		return nil, err
	}
	a.UpdatedAt = parseTime(updated)
	return &a, nil
}

func (s *Store) SetAppBaseURL(url string, userID int64) error {
	_, err := s.DB.Exec(`UPDATE app_settings SET base_url=?, updated_at=?, updated_by_user_id=? WHERE id='default'`, url, now(), userID)
	return err
}

// ——— Profile ———

func (s *Store) ProfileByUserID(userID int64) (*models.Profile, error) {
	var p models.Profile
	var updated string
	var crt int
	err := s.DB.QueryRow(
		`SELECT id, user_id, first_name, last_name, headline, claim_quote, short_bio, mini_bio,
		        phone, city, street, postal_code, country, linkedin_url, website_url,
		        skills_json, photo_path, video_path, video_mime, qr_style_json, qr_logo_path,
		        publish_template, publish_video_crt, publish_sections_json, updated_at
		 FROM profiles WHERE user_id = ?`, userID,
	).Scan(
		&p.ID, &p.UserID, &p.FirstName, &p.LastName, &p.Headline, &p.ClaimQuote, &p.ShortBio, &p.MiniBio,
		&p.Phone, &p.City, &p.Street, &p.PostalCode, &p.Country, &p.LinkedInURL, &p.WebsiteURL,
		&p.SkillsJSON, &p.PhotoPath, &p.VideoPath, &p.VideoMime, &p.QRStyleJSON, &p.QRLogoPath,
		&p.PublishTemplate, &crt, &p.PublishSectionsJSON, &updated,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.PublishVideoCRT = crt == 1
	if p.PublishSectionsJSON == "" {
		p.PublishSectionsJSON = models.DefaultSectionsJSON
	}
	if p.PublishTemplate == "" {
		p.PublishTemplate = "dark"
	}
	p.UpdatedAt = parseTime(updated)
	return &p, nil
}

func (s *Store) ProfileByID(id int64) (*models.Profile, error) {
	var userID int64
	if err := s.DB.QueryRow(`SELECT user_id FROM profiles WHERE id=?`, id).Scan(&userID); err != nil {
		return nil, err
	}
	return s.ProfileByUserID(userID)
}

func (s *Store) SaveProfile(p *models.Profile) error {
	return saveProfile(s.DB, p)
}

func saveProfile(exec sqlExecutor, p *models.Profile) error {
	if p.PublishSectionsJSON == "" {
		p.PublishSectionsJSON = models.DefaultSectionsJSON
	}
	if p.PublishTemplate == "" {
		p.PublishTemplate = "dark"
	}
	if p.QRStyleJSON == "" {
		p.QRStyleJSON = "{}"
	}
	_, err := exec.Exec(
		`UPDATE profiles SET first_name=?, last_name=?, headline=?, claim_quote=?, short_bio=?, mini_bio=?,
		 phone=?, city=?, street=?, postal_code=?, country=?, linkedin_url=?, website_url=?,
		 skills_json=?, photo_path=?, video_path=?, video_mime=?, qr_style_json=?, qr_logo_path=?,
		 publish_template=?, publish_video_crt=?, publish_sections_json=?, updated_at=? WHERE id=?`,
		p.FirstName, p.LastName, p.Headline, p.ClaimQuote, p.ShortBio, p.MiniBio,
		p.Phone, p.City, p.Street, p.PostalCode, p.Country, p.LinkedInURL, p.WebsiteURL,
		p.SkillsJSON, p.PhotoPath, p.VideoPath, p.VideoMime, p.QRStyleJSON, p.QRLogoPath,
		p.PublishTemplate, boolInt(p.PublishVideoCRT), p.PublishSectionsJSON, now(), p.ID,
	)
	return err
}

// ——— Careers ———

func (s *Store) ListCareers(profileID int64) ([]models.CareerEntry, error) {
	rows, err := s.DB.Query(
		`SELECT id, profile_id, kind, title, org, start_date, end_date, description, featured, is_highest_degree, sort_order
		 FROM career_entries WHERE profile_id = ? ORDER BY sort_order ASC, start_date DESC`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.CareerEntry
	for rows.Next() {
		var c models.CareerEntry
		var feat, degree int
		if err := rows.Scan(&c.ID, &c.ProfileID, &c.Kind, &c.Title, &c.Org, &c.StartDate, &c.EndDate, &c.Description, &feat, &degree, &c.SortOrder); err != nil {
			return nil, err
		}
		c.Featured = feat == 1
		c.IsHighestDegree = degree == 1
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) AddCareer(c *models.CareerEntry) error {
	return addCareer(s.DB, c)
}

func addCareer(exec sqlExecutor, c *models.CareerEntry) error {
	res, err := exec.Exec(
		`INSERT INTO career_entries(profile_id, kind, title, org, start_date, end_date, description, featured, is_highest_degree, sort_order)
		 VALUES(?,?,?,?,?,?,?,?,?,?)`,
		c.ProfileID, c.Kind, c.Title, c.Org, c.StartDate, c.EndDate, c.Description, boolInt(c.Featured), boolInt(c.IsHighestDegree), c.SortOrder,
	)
	if err != nil {
		return err
	}
	c.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) CareerByID(id, profileID int64) (*models.CareerEntry, error) {
	var c models.CareerEntry
	var feat, degree int
	err := s.DB.QueryRow(
		`SELECT id, profile_id, kind, title, org, start_date, end_date, description, featured, is_highest_degree, sort_order
		 FROM career_entries WHERE id=? AND profile_id=?`, id, profileID,
	).Scan(&c.ID, &c.ProfileID, &c.Kind, &c.Title, &c.Org, &c.StartDate, &c.EndDate, &c.Description, &feat, &degree, &c.SortOrder)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.Featured = feat == 1
	c.IsHighestDegree = degree == 1
	return &c, nil
}

func (s *Store) UpdateCareer(c *models.CareerEntry) error {
	_, err := s.DB.Exec(
		`UPDATE career_entries SET kind=?, title=?, org=?, start_date=?, end_date=?, description=?, featured=?, is_highest_degree=?, sort_order=?
		 WHERE id=? AND profile_id=?`,
		c.Kind, c.Title, c.Org, c.StartDate, c.EndDate, c.Description, boolInt(c.Featured), boolInt(c.IsHighestDegree), c.SortOrder, c.ID, c.ProfileID,
	)
	return err
}

func (s *Store) DeleteCareer(id, profileID int64) error {
	_, err := s.DB.Exec(`DELETE FROM career_entries WHERE id = ? AND profile_id = ?`, id, profileID)
	return err
}

func (s *Store) ReorderCareers(profileID int64, ids []int64) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err := tx.Exec(`UPDATE career_entries SET sort_order=? WHERE id=? AND profile_id=?`, i, id, profileID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ——— References ———

func (s *Store) ListReferences(profileID int64) ([]models.Reference, error) {
	rows, err := s.DB.Query(
		`SELECT id, profile_id, name, role, url, logo_path, sort_order FROM references_entries
		 WHERE profile_id=? ORDER BY sort_order ASC, id ASC`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Reference
	for rows.Next() {
		var r models.Reference
		if err := rows.Scan(&r.ID, &r.ProfileID, &r.Name, &r.Role, &r.URL, &r.LogoPath, &r.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) AddReference(r *models.Reference) error {
	return addReference(s.DB, r)
}

func addReference(exec sqlExecutor, r *models.Reference) error {
	res, err := exec.Exec(
		`INSERT INTO references_entries(profile_id, name, role, url, logo_path, sort_order) VALUES(?,?,?,?,?,?)`,
		r.ProfileID, r.Name, r.Role, r.URL, r.LogoPath, r.SortOrder,
	)
	if err != nil {
		return err
	}
	r.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) UpdateReference(r *models.Reference) error {
	_, err := s.DB.Exec(
		`UPDATE references_entries SET name=?, role=?, url=?, logo_path=?, sort_order=? WHERE id=? AND profile_id=?`,
		r.Name, r.Role, r.URL, r.LogoPath, r.SortOrder, r.ID, r.ProfileID,
	)
	return err
}

func (s *Store) ReorderReferences(profileID int64, ids []int64) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err := tx.Exec(`UPDATE references_entries SET sort_order=? WHERE id=? AND profile_id=?`, i, id, profileID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) DeleteReference(id, profileID int64) error {
	var logo string
	_ = s.DB.QueryRow(`SELECT logo_path FROM references_entries WHERE id=? AND profile_id=?`, id, profileID).Scan(&logo)
	_, err := s.DB.Exec(`DELETE FROM references_entries WHERE id=? AND profile_id=?`, id, profileID)
	if logo != "" {
		_ = os.Remove(s.AbsUpload(logo))
	}
	return err
}

func (s *Store) ReferenceByID(id, profileID int64) (*models.Reference, error) {
	var r models.Reference
	err := s.DB.QueryRow(
		`SELECT id, profile_id, name, role, url, logo_path, sort_order FROM references_entries WHERE id=? AND profile_id=?`,
		id, profileID,
	).Scan(&r.ID, &r.ProfileID, &r.Name, &r.Role, &r.URL, &r.LogoPath, &r.SortOrder)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// ——— Documents ———

func (s *Store) ListDocuments(profileID int64) ([]models.Document, error) {
	rows, err := s.DB.Query(
		`SELECT id, profile_id, title, file_path, mime_type, size_bytes, sort_order FROM documents
		 WHERE profile_id = ? ORDER BY sort_order ASC, id ASC`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Document
	for rows.Next() {
		var d models.Document
		if err := rows.Scan(&d.ID, &d.ProfileID, &d.Title, &d.FilePath, &d.MimeType, &d.SizeBytes, &d.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) AddDocument(d *models.Document) error {
	return addDocument(s.DB, d)
}

func addDocument(exec sqlExecutor, d *models.Document) error {
	if d.MimeType == "" {
		d.MimeType = "application/pdf"
	}
	res, err := exec.Exec(
		`INSERT INTO documents(profile_id, title, file_path, mime_type, size_bytes, sort_order) VALUES(?,?,?,?,?,?)`,
		d.ProfileID, d.Title, d.FilePath, d.MimeType, d.SizeBytes, d.SortOrder,
	)
	if err != nil {
		return err
	}
	d.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) UpdateDocument(d *models.Document) error {
	_, err := s.DB.Exec(`UPDATE documents SET title=?, sort_order=? WHERE id=? AND profile_id=?`, d.Title, d.SortOrder, d.ID, d.ProfileID)
	return err
}

func (s *Store) DeleteDocument(id, profileID int64) error {
	var path string
	_ = s.DB.QueryRow(`SELECT file_path FROM documents WHERE id=? AND profile_id=?`, id, profileID).Scan(&path)
	_, err := s.DB.Exec(`DELETE FROM documents WHERE id = ? AND profile_id = ?`, id, profileID)
	if path != "" {
		_ = os.Remove(s.AbsUpload(path))
	}
	return err
}

func (s *Store) ReorderDocuments(profileID int64, ids []int64) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err := tx.Exec(`UPDATE documents SET sort_order=? WHERE id=? AND profile_id=?`, i, id, profileID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ——— Publications ———

func (s *Store) ActivePublication(profileID int64) (*models.Publication, error) {
	return s.scanPub(s.DB.QueryRow(
		`SELECT id, profile_id, token_hash, public_token, status, snapshot_json, html_path, published_at
		 FROM publications WHERE profile_id = ? AND status = 'published' ORDER BY published_at DESC LIMIT 1`, profileID,
	))
}

func (s *Store) PublicationByTokenHash(hash string) (*models.Publication, error) {
	return s.scanPub(s.DB.QueryRow(
		`SELECT id, profile_id, token_hash, public_token, status, snapshot_json, html_path, published_at
		 FROM publications WHERE token_hash = ?`, hash,
	))
}

func (s *Store) PublicationByID(id int64) (*models.Publication, error) {
	return s.scanPub(s.DB.QueryRow(
		`SELECT id, profile_id, token_hash, public_token, status, snapshot_json, html_path, published_at
		 FROM publications WHERE id = ?`, id,
	))
}

func (s *Store) PublicationsByProfile(profileID int64) ([]models.Publication, error) {
	rows, err := s.DB.Query(`SELECT id, profile_id, token_hash, public_token, status, snapshot_json, html_path, published_at
		FROM publications WHERE profile_id=? ORDER BY published_at DESC`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Publication
	for rows.Next() {
		var p models.Publication
		var published string
		if err := rows.Scan(&p.ID, &p.ProfileID, &p.TokenHash, &p.PublicToken, &p.Status, &p.SnapshotJSON, &p.HTMLPath, &published); err != nil {
			return nil, err
		}
		p.PublishedAt = parseTime(published)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) scanPub(row *sql.Row) (*models.Publication, error) {
	var p models.Publication
	var published string
	err := row.Scan(&p.ID, &p.ProfileID, &p.TokenHash, &p.PublicToken, &p.Status, &p.SnapshotJSON, &p.HTMLPath, &published)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.PublishedAt = parseTime(published)
	return &p, nil
}

func (s *Store) UpsertPublication(profileID int64, token, tokenHash string, snap models.MappeSnapshot, htmlPath string) (*models.Publication, error) {
	raw, err := json.Marshal(snap)
	if err != nil {
		return nil, err
	}
	existing, err := s.ActivePublication(profileID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		_, err = s.DB.Exec(
			`UPDATE publications SET snapshot_json=?, html_path=?, published_at=?, public_token=COALESCE(NULLIF(public_token,''), ?) WHERE id=?`,
			string(raw), htmlPath, now(), token, existing.ID,
		)
		if err != nil {
			return nil, err
		}
		return s.ActivePublication(profileID)
	}
	_, _ = s.DB.Exec(`UPDATE publications SET status='retired' WHERE profile_id=? AND status='published'`, profileID)
	res, err := s.DB.Exec(
		`INSERT INTO publications(profile_id, token_hash, public_token, status, snapshot_json, html_path, published_at)
		 VALUES(?,?,?,'published',?,?,?)`,
		profileID, tokenHash, token, string(raw), htmlPath, now(),
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &models.Publication{
		ID: id, ProfileID: profileID, TokenHash: tokenHash, PublicToken: token,
		Status: "published", SnapshotJSON: string(raw), HTMLPath: htmlPath, PublishedAt: time.Now().UTC(),
	}, nil
}

func (s *Store) RetirePublications(profileID int64) error {
	_, err := s.DB.Exec(`UPDATE publications SET status='retired' WHERE profile_id=? AND status='published'`, profileID)
	return err
}

func (s *Store) RotatePublication(profileID int64, token, tokenHash string, snap models.MappeSnapshot, htmlPath string) (*models.Publication, error) {
	raw, err := json.Marshal(snap)
	if err != nil {
		return nil, err
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`UPDATE publications SET status='retired' WHERE profile_id=? AND status='published'`, profileID)
	if err != nil {
		return nil, err
	}
	res, err := tx.Exec(
		`INSERT INTO publications(profile_id, token_hash, public_token, status, snapshot_json, html_path, published_at)
		 VALUES(?,?,?,'published',?,?,?)`,
		profileID, tokenHash, token, string(raw), htmlPath, now(),
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	// Re-link active QRs to new publication so printed cards keep working until status paused
	if _, err = tx.Exec(`UPDATE qr_codes SET publication_id=? WHERE profile_id=? AND status='active'`, id, profileID); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &models.Publication{
		ID: id, ProfileID: profileID, TokenHash: tokenHash, PublicToken: token,
		Status: "published", SnapshotJSON: string(raw), HTMLPath: htmlPath, PublishedAt: time.Now().UTC(),
	}, nil
}

type sqlExecutor interface {
	Exec(string, ...any) (sql.Result, error)
}

func (s *Store) RestoreProfile(p *models.Profile, careers []models.CareerEntry, refs []models.Reference, docs []models.Document) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, statement := range []string{
		`DELETE FROM career_entries WHERE profile_id=?`,
		`DELETE FROM references_entries WHERE profile_id=?`,
		`DELETE FROM documents WHERE profile_id=?`,
	} {
		if _, err := tx.Exec(statement, p.ID); err != nil {
			return err
		}
	}
	if err := saveProfile(tx, p); err != nil {
		return err
	}
	for _, c := range careers {
		if err := addCareer(tx, &c); err != nil {
			return err
		}
	}
	for _, r := range refs {
		if err := addReference(tx, &r); err != nil {
			return err
		}
	}
	for _, d := range docs {
		if err := addDocument(tx, &d); err != nil {
			return err
		}
	}
	return tx.Commit()
}
