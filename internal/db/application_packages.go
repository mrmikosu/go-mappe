package db

import (
	"encoding/json"
	"time"
)

type ApplicationPackage struct {
	ID        int64
	CreatedAt time.Time
	SentAt    time.Time
	FileNames []string
}

func (s *Store) ListApplicationPackages(appID, profileID int64) ([]ApplicationPackage, error) {
	rows, err := s.DB.Query(`SELECT p.id, p.created_at, p.sent_at, p.file_names
		FROM application_packages p JOIN applications a ON a.id=p.application_id
		WHERE a.id=? AND a.profile_id=? ORDER BY p.id DESC`, appID, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var packages []ApplicationPackage
	for rows.Next() {
		var p ApplicationPackage
		var created, sent, names string
		if err := rows.Scan(&p.ID, &created, &sent, &names); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(names), &p.FileNames); err != nil {
			return nil, err
		}
		p.CreatedAt, p.SentAt = parseTime(created), parseTime(sent)
		packages = append(packages, p)
	}
	return packages, rows.Err()
}

func (s *Store) AddApplicationPackage(appID, profileID int64, names []string, pdf, zip []byte) (int64, error) {
	encoded, err := json.Marshal(names)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.DB.QueryRow(`INSERT INTO application_packages(application_id, created_at, file_names, pdf, zip)
		SELECT id, ?, ?, ?, ? FROM applications WHERE id=? AND profile_id=? RETURNING id`,
		now(), string(encoded), pdf, zip, appID, profileID).Scan(&id)
	return id, err
}

func (s *Store) ApplicationPackageDownload(appID, profileID, packageID int64, zip bool) ([]byte, error) {
	var data []byte
	err := s.DB.QueryRow(`SELECT CASE WHEN ? THEN p.zip ELSE p.pdf END
		FROM application_packages p JOIN applications a ON a.id=p.application_id
		WHERE p.id=? AND a.id=? AND a.profile_id=?`, zip, packageID, appID, profileID).Scan(&data)
	return data, err
}

func (s *Store) MarkApplicationPackageSent(appID, profileID, packageID int64) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var sentAt string
	err = tx.QueryRow(`SELECT p.sent_at FROM application_packages p
		JOIN applications a ON a.id=p.application_id
		WHERE p.id=? AND a.id=? AND a.profile_id=?`, packageID, appID, profileID).Scan(&sentAt)
	if err != nil {
		return err
	}
	if sentAt != "" {
		return nil
	}

	stamp := now()
	if _, err := tx.Exec(`UPDATE application_packages SET sent_at=? WHERE id=?`, stamp, packageID); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE applications SET
		status=CASE WHEN status='entwurf' THEN 'beworben' ELSE status END,
		applied_at=COALESCE(NULLIF(applied_at,''), ?), updated_at=? WHERE id=?`,
		time.Now().Format("2006-01-02"), stamp, appID); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO application_events(application_id,profile_id,kind,detail,created_at)
		VALUES(?,?,'package_sent','Bewerbungspaket als versendet markiert',?)`, appID, profileID, stamp); err != nil {
		return err
	}
	return tx.Commit()
}
