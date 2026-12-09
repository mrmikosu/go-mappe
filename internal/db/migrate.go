package db

import (
	"fmt"
	"strings"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func (s *Store) migrate() error {
	var schemaVersion int
	if err := s.DB.QueryRow("PRAGMA user_version").Scan(&schemaVersion); err != nil {
		return err
	}
	if schemaVersion > 2 {
		return fmt.Errorf("SQLite-Schemaversion %d ist neuer als diese Anwendung", schemaVersion)
	}
	_, err := s.DB.Exec(`
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  email TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  display_name TEXT NOT NULL,
  session_version INTEGER NOT NULL DEFAULT 0,
  is_admin INTEGER NOT NULL DEFAULT 0,
  email_verified_at TEXT,
  onboarding_completed_at TEXT,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS app_settings (
  id TEXT PRIMARY KEY,
  base_url TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL,
  updated_by_user_id INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS profiles (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
  first_name TEXT NOT NULL DEFAULT '',
  last_name TEXT NOT NULL DEFAULT '',
  headline TEXT NOT NULL DEFAULT '',
  claim_quote TEXT NOT NULL DEFAULT '',
  short_bio TEXT NOT NULL DEFAULT '',
  mini_bio TEXT NOT NULL DEFAULT '',
  phone TEXT NOT NULL DEFAULT '',
  city TEXT NOT NULL DEFAULT '',
  street TEXT NOT NULL DEFAULT '',
  postal_code TEXT NOT NULL DEFAULT '',
  country TEXT NOT NULL DEFAULT 'Deutschland',
  linkedin_url TEXT NOT NULL DEFAULT '',
  website_url TEXT NOT NULL DEFAULT '',
  skills_json TEXT NOT NULL DEFAULT '[]',
  photo_path TEXT NOT NULL DEFAULT '',
  video_path TEXT NOT NULL DEFAULT '',
  video_mime TEXT NOT NULL DEFAULT '',
  qr_style_json TEXT NOT NULL DEFAULT '{}',
  qr_logo_path TEXT NOT NULL DEFAULT '',
  publish_template TEXT NOT NULL DEFAULT 'dark',
  publish_video_crt INTEGER NOT NULL DEFAULT 1,
  publish_sections_json TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS career_entries (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  kind TEXT NOT NULL DEFAULT 'job',
  title TEXT NOT NULL,
  org TEXT NOT NULL DEFAULT '',
  start_date TEXT NOT NULL DEFAULT '',
  end_date TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  featured INTEGER NOT NULL DEFAULT 0,
  is_highest_degree INTEGER NOT NULL DEFAULT 0,
  sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS references_entries (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT '',
  url TEXT NOT NULL DEFAULT '',
  logo_path TEXT NOT NULL DEFAULT '',
  sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS documents (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  file_path TEXT NOT NULL,
  mime_type TEXT NOT NULL DEFAULT 'application/pdf',
  size_bytes INTEGER NOT NULL DEFAULT 0,
  sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS publications (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  token_hash TEXT NOT NULL UNIQUE,
  public_token TEXT NOT NULL UNIQUE,
  status TEXT NOT NULL DEFAULT 'published',
  snapshot_json TEXT NOT NULL,
  html_path TEXT NOT NULL DEFAULT '',
  published_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS short_cards (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  publication_id INTEGER NOT NULL DEFAULT 0,
  title TEXT NOT NULL,
  content_json TEXT NOT NULL DEFAULT '{}',
  print_size TEXT NOT NULL DEFAULT 'a6',
  print_layout TEXT NOT NULL DEFAULT 'a4_sheet',
  print_mode TEXT NOT NULL DEFAULT 'color',
  template_id TEXT NOT NULL DEFAULT 'editorial',
  quantity INTEGER NOT NULL DEFAULT 1,
  show_photo INTEGER NOT NULL DEFAULT 1,
  status TEXT NOT NULL DEFAULT 'draft',
  pdf_path TEXT NOT NULL DEFAULT '',
  generated_at TEXT,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS qr_codes (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  publication_id INTEGER NOT NULL REFERENCES publications(id) ON DELETE CASCADE,
  short_card_id INTEGER NOT NULL DEFAULT 0,
  token_hash TEXT NOT NULL UNIQUE,
  public_token TEXT NOT NULL UNIQUE,
  copy_code TEXT NOT NULL DEFAULT '',
  copy_index INTEGER NOT NULL DEFAULT 0,
  label TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'active',
  svg_path TEXT NOT NULL DEFAULT '',
  recipient_name TEXT NOT NULL DEFAULT '',
  given_at TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS scan_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  qr_code_id INTEGER NOT NULL REFERENCES qr_codes(id) ON DELETE CASCADE,
  occurred_at TEXT NOT NULL,
  user_agent TEXT NOT NULL DEFAULT '',
  device_type TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS page_sessions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  publication_id INTEGER NOT NULL REFERENCES publications(id) ON DELETE CASCADE,
  qr_code_id INTEGER NOT NULL DEFAULT 0,
  visitor_hash TEXT NOT NULL,
  active_ms INTEGER NOT NULL DEFAULT 0,
  started_at TEXT NOT NULL,
  last_seen_at TEXT NOT NULL,
  ended_at TEXT
);
CREATE TABLE IF NOT EXISTS dwell_beacons (
  publication_id INTEGER NOT NULL REFERENCES publications(id) ON DELETE CASCADE,
  event_id TEXT NOT NULL,
  received_at TEXT NOT NULL,
  PRIMARY KEY(publication_id, event_id)
);
CREATE INDEX IF NOT EXISTS idx_dwell_beacons_received ON dwell_beacons(received_at);
CREATE TABLE IF NOT EXISTS document_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  publication_id INTEGER NOT NULL REFERENCES publications(id) ON DELETE CASCADE,
  qr_code_id INTEGER NOT NULL DEFAULT 0,
  doc_id TEXT NOT NULL,
  doc_title TEXT NOT NULL,
  disposition TEXT NOT NULL DEFAULT 'inline',
  occurred_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS applications (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  company TEXT NOT NULL,
  position TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'beworben',
  applied_at TEXT NOT NULL DEFAULT '',
  follow_up_at TEXT NOT NULL DEFAULT '',
  source_type TEXT NOT NULL DEFAULT 'portal',
  source_detail TEXT NOT NULL DEFAULT '',
  qr_code_id INTEGER NOT NULL DEFAULT 0,
  job_url TEXT NOT NULL DEFAULT '',
  cover_letter TEXT NOT NULL DEFAULT '',
  job_description TEXT NOT NULL DEFAULT '',
  contact_name TEXT NOT NULL DEFAULT '',
  contact_email TEXT NOT NULL DEFAULT '',
  contact_phone TEXT NOT NULL DEFAULT '',
  contact_address TEXT NOT NULL DEFAULT '',
  is_amt_required INTEGER NOT NULL DEFAULT 0,
  amt_status TEXT NOT NULL DEFAULT 'offen',
  amt_note TEXT NOT NULL DEFAULT '',
  notes TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS application_packages (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  application_id INTEGER NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
  created_at TEXT NOT NULL,
  sent_at TEXT NOT NULL DEFAULT '',
  file_names TEXT NOT NULL,
  pdf BLOB NOT NULL,
  zip BLOB NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_application_packages_app ON application_packages(application_id, id);
CREATE TABLE IF NOT EXISTS application_proofs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  application_id INTEGER NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
  profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  file_path TEXT NOT NULL,
  mime_type TEXT NOT NULL DEFAULT 'application/octet-stream',
  size_bytes INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS application_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  application_id INTEGER NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
  profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  detail TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS cover_templates (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  kind TEXT NOT NULL DEFAULT 'vorlage',
  subject TEXT NOT NULL DEFAULT '',
  body TEXT NOT NULL DEFAULT '',
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_publications_profile ON publications(profile_id);
CREATE INDEX IF NOT EXISTS idx_qr_profile ON qr_codes(profile_id);
CREATE INDEX IF NOT EXISTS idx_refs_profile ON references_entries(profile_id);
CREATE INDEX IF NOT EXISTS idx_short_profile ON short_cards(profile_id);
CREATE INDEX IF NOT EXISTS idx_sessions_pub ON page_sessions(publication_id);
CREATE INDEX IF NOT EXISTS idx_docevents_pub ON document_events(publication_id);
CREATE INDEX IF NOT EXISTS idx_scan_events_occurred ON scan_events(occurred_at);
CREATE INDEX IF NOT EXISTS idx_page_sessions_started ON page_sessions(started_at);
CREATE INDEX IF NOT EXISTS idx_document_events_occurred ON document_events(occurred_at);
CREATE INDEX IF NOT EXISTS idx_applications_profile ON applications(profile_id);
CREATE INDEX IF NOT EXISTS idx_app_proofs_app ON application_proofs(application_id);
CREATE INDEX IF NOT EXISTS idx_cover_templates_profile ON cover_templates(profile_id);
`)
	if err != nil {
		return err
	}
	alters := [][3]string{
		{"users", "is_admin", "INTEGER NOT NULL DEFAULT 0"},
		{"users", "onboarding_completed_at", "TEXT"},
		{"profiles", "video_path", "TEXT NOT NULL DEFAULT ''"},
		{"profiles", "video_mime", "TEXT NOT NULL DEFAULT ''"},
		{"profiles", "qr_style_json", "TEXT NOT NULL DEFAULT '{}'"},
		{"profiles", "qr_logo_path", "TEXT NOT NULL DEFAULT ''"},
		{"profiles", "publish_template", "TEXT NOT NULL DEFAULT 'dark'"},
		{"profiles", "publish_video_crt", "INTEGER NOT NULL DEFAULT 1"},
		{"profiles", "publish_sections_json", "TEXT NOT NULL DEFAULT ''"},
		{"career_entries", "featured", "INTEGER NOT NULL DEFAULT 0"},
		{"career_entries", "is_highest_degree", "INTEGER NOT NULL DEFAULT 0"},
		{"documents", "mime_type", "TEXT NOT NULL DEFAULT 'application/pdf'"},
		{"documents", "size_bytes", "INTEGER NOT NULL DEFAULT 0"},
		{"publications", "html_path", "TEXT NOT NULL DEFAULT ''"},
		{"qr_codes", "short_card_id", "INTEGER NOT NULL DEFAULT 0"},
		{"qr_codes", "copy_code", "TEXT NOT NULL DEFAULT ''"},
		{"qr_codes", "copy_index", "INTEGER NOT NULL DEFAULT 0"},
		{"qr_codes", "svg_path", "TEXT NOT NULL DEFAULT ''"},
		{"qr_codes", "recipient_name", "TEXT NOT NULL DEFAULT ''"},
		{"qr_codes", "given_at", "TEXT NOT NULL DEFAULT ''"},
		{"qr_codes", "note", "TEXT NOT NULL DEFAULT ''"},
		{"scan_events", "device_type", "TEXT NOT NULL DEFAULT ''"},
		{"applications", "employer_rating", "INTEGER NOT NULL DEFAULT 0"},
		{"applications", "employer_notes", "TEXT NOT NULL DEFAULT ''"},
	}
	for _, a := range alters {
		if err := s.ensureColumn(a[0], a[1], a[2]); err != nil {
			return err
		}
	}
	if _, err := s.DB.Exec(`UPDATE profiles SET publish_sections_json=? WHERE publish_sections_json IS NULL OR publish_sections_json=''`, models.DefaultSectionsJSON); err != nil {
		return err
	}
	if _, err := s.DB.Exec(`INSERT OR IGNORE INTO app_settings(id,base_url,updated_at,updated_by_user_id) VALUES('default','',?,0)`, now()); err != nil {
		return err
	}
	_, err = s.DB.Exec(`PRAGMA user_version=2`)
	return err
}

func (s *Store) ensureColumn(table, col, decl string) error {
	rows, err := s.DB.Query(fmt.Sprintf(`PRAGMA table_info(%s)`, table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if strings.EqualFold(name, col) {
			return nil
		}
	}
	_, err = s.DB.Exec(fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, table, col, decl))
	return err
}
