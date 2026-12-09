package db

import (
	"database/sql"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

func (s *Store) CreateQR(q *models.QrCode) error {
	res, err := s.DB.Exec(
		`INSERT INTO qr_codes(profile_id, publication_id, short_card_id, token_hash, public_token, copy_code, copy_index, label, status, svg_path, recipient_name, given_at, note, created_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		q.ProfileID, q.PublicationID, q.ShortCardID, q.TokenHash, q.PublicToken, q.CopyCode, q.CopyIndex,
		q.Label, q.Status, q.SVGPath, q.RecipientName, q.GivenAt, q.Note, now(),
	)
	if err != nil {
		return err
	}
	q.ID, _ = res.LastInsertId()
	q.CreatedAt = time.Now().UTC()
	if q.Status == "" {
		q.Status = "active"
	}
	return nil
}

func (s *Store) QRByTokenHash(hash string) (*models.QrCode, error) {
	return s.scanQR(s.DB.QueryRow(
		`SELECT id, profile_id, publication_id, short_card_id, token_hash, public_token, copy_code, copy_index,
		        label, status, svg_path, recipient_name, given_at, note, created_at
		 FROM qr_codes WHERE token_hash = ?`, hash,
	))
}

func (s *Store) QRByID(id, profileID int64) (*models.QrCode, error) {
	return s.scanQR(s.DB.QueryRow(
		`SELECT id, profile_id, publication_id, short_card_id, token_hash, public_token, copy_code, copy_index,
		        label, status, svg_path, recipient_name, given_at, note, created_at
		 FROM qr_codes WHERE id=? AND profile_id=?`, id, profileID,
	))
}

func (s *Store) scanQR(row *sql.Row) (*models.QrCode, error) {
	var q models.QrCode
	var created string
	err := row.Scan(
		&q.ID, &q.ProfileID, &q.PublicationID, &q.ShortCardID, &q.TokenHash, &q.PublicToken, &q.CopyCode, &q.CopyIndex,
		&q.Label, &q.Status, &q.SVGPath, &q.RecipientName, &q.GivenAt, &q.Note, &created,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	q.CreatedAt = parseTime(created)
	return &q, nil
}

func (s *Store) UpdateQR(q *models.QrCode) error {
	_, err := s.DB.Exec(
		`UPDATE qr_codes SET label=?, status=?, recipient_name=?, given_at=?, note=?, svg_path=? WHERE id=? AND profile_id=?`,
		q.Label, q.Status, q.RecipientName, q.GivenAt, q.Note, q.SVGPath, q.ID, q.ProfileID,
	)
	return err
}

// DeleteQR removes a QR owned by profileID, its scan_events (CASCADE),
// clears qr_code_id on related sessions/docs, and deletes the SVG file.
func (s *Store) DeleteQR(id, profileID int64) error {
	var svg string
	err := s.DB.QueryRow(
		`SELECT svg_path FROM qr_codes WHERE id=? AND profile_id=?`, id, profileID,
	).Scan(&svg)
	if err == sql.ErrNoRows {
		return sql.ErrNoRows
	}
	if err != nil {
		return err
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`UPDATE page_sessions SET qr_code_id=0 WHERE qr_code_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE document_events SET qr_code_id=0 WHERE qr_code_id=?`, id); err != nil {
		return err
	}
	// scan_events cascade via FK; delete explicitly for safety on older DBs
	if _, err := tx.Exec(`DELETE FROM scan_events WHERE qr_code_id=?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM qr_codes WHERE id=? AND profile_id=?`, id, profileID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if strings.TrimSpace(svg) != "" {
		_ = os.Remove(s.AbsUpload(svg))
	}
	return nil
}

func (s *Store) ListQRs(profileID int64) ([]models.QrCode, error) {
	return s.listQRsFiltered(profileID, "", 0)
}

func (s *Store) listQRsFiltered(profileID int64, since string, qrID int64) ([]models.QrCode, error) {
	scanWhere := "se.qr_code_id = q.id"
	sessWhere := "ps.qr_code_id = q.id"
	docWhere := "de.qr_code_id = q.id"
	args := []any{profileID}
	qrFilter := ""
	if qrID > 0 {
		qrFilter = " AND q.id = ?"
		args = append(args, qrID)
	}
	if since != "" {
		scanWhere += " AND datetime(se.occurred_at) >= datetime(?)"
		sessWhere += " AND datetime(ps.started_at) >= datetime(?)"
		docWhere += " AND datetime(de.occurred_at) >= datetime(?)"
	}
	query := `SELECT q.id, q.profile_id, q.publication_id, q.short_card_id, q.token_hash, q.public_token, q.copy_code, q.copy_index,
		        q.label, q.status, q.svg_path, q.recipient_name, q.given_at, q.note, q.created_at,
		        (SELECT COUNT(*) FROM scan_events se WHERE ` + scanWhere + `) AS scans,
		        (SELECT COUNT(*) FROM page_sessions ps WHERE ` + sessWhere + `) AS sessions,
		        COALESCE((SELECT AVG(active_ms) FROM page_sessions ps WHERE ` + sessWhere + ` AND ps.active_ms > 0), 0) AS avg_dwell,
		        (SELECT COUNT(*) FROM document_events de WHERE ` + docWhere + `) AS doc_clicks,
		        (SELECT MAX(occurred_at) FROM scan_events se WHERE ` + scanWhere + `) AS last_scan,
		        COALESCE(sc.title, '') AS short_card_title
		 FROM qr_codes q
		 LEFT JOIN short_cards sc ON sc.id = q.short_card_id AND sc.profile_id = q.profile_id
		 WHERE q.profile_id = ?` + qrFilter + `
		 ORDER BY CASE WHEN q.short_card_id = 0 OR q.short_card_id IS NULL THEN 1 ELSE 0 END,
		          q.short_card_id DESC, q.copy_index ASC, q.created_at DESC`
	// Bind since once per subquery that needs it (5 places when since set).
	bind := []any{}
	if since != "" {
		for i := 0; i < 5; i++ {
			bind = append(bind, since)
		}
	}
	bind = append(bind, args...)
	rows, err := s.DB.Query(query, bind...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.QrCode
	for rows.Next() {
		var q models.QrCode
		var created string
		var avg float64
		var last sql.NullString
		if err := rows.Scan(
			&q.ID, &q.ProfileID, &q.PublicationID, &q.ShortCardID, &q.TokenHash, &q.PublicToken, &q.CopyCode, &q.CopyIndex,
			&q.Label, &q.Status, &q.SVGPath, &q.RecipientName, &q.GivenAt, &q.Note, &created,
			&q.ScanCount, &q.SessionCount, &avg, &q.DocClicks, &last, &q.ShortCardTitle,
		); err != nil {
			return nil, err
		}
		q.CreatedAt = parseTime(created)
		q.AvgDwellMs = int(avg)
		q.EngagementScore = q.ScanCount*1 + q.SessionCount*2 + q.DocClicks*3
		if last.Valid && strings.TrimSpace(last.String) != "" {
			t := parseTime(last.String)
			q.LastScanAt = &t
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

// NormalizeAnalyticsRange returns a canonical range key and optional since RFC3339 cutoff (UTC day start).
func NormalizeAnalyticsRange(raw string) (rangeKey string, since string) {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "7":
		rangeKey = "7"
	case "90":
		rangeKey = "90"
	case "all":
		return "all", ""
	default:
		rangeKey = "30"
	}
	days := 30
	switch rangeKey {
	case "7":
		days = 7
	case "90":
		days = 90
	}
	t := time.Now().UTC().AddDate(0, 0, -days)
	since = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
	return rangeKey, since
}

func (s *Store) RecordScan(qrID int64, ua, device string) error {
	_, err := s.DB.Exec(
		`INSERT INTO scan_events(qr_code_id, occurred_at, user_agent, device_type) VALUES(?,?,?,?)`,
		qrID, now(), ua, device,
	)
	return err
}

func (s *Store) UpsertPageSession(pubID, qrID int64, visitor, eventID string, deltaMs int, ended bool) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if eventID != "" {
		if _, err := tx.Exec(`DELETE FROM dwell_beacons WHERE received_at<?`, time.Now().UTC().Add(-24*time.Hour).Format(time.RFC3339)); err != nil {
			return err
		}
		result, err := tx.Exec(`INSERT OR IGNORE INTO dwell_beacons(publication_id,event_id,received_at) VALUES(?,?,?)`, pubID, eventID, now())
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return tx.Commit()
		}
	}
	var id int64
	var active int
	err = tx.QueryRow(
		`SELECT id, active_ms FROM page_sessions WHERE publication_id=? AND visitor_hash=? AND ended_at IS NULL AND last_seen_at>=?
		 ORDER BY started_at DESC LIMIT 1`, pubID, visitor, time.Now().UTC().Add(-30*time.Minute).Format(time.RFC3339),
	).Scan(&id, &active)
	if err == sql.ErrNoRows {
		var endedAt any
		if ended {
			endedAt = now()
		}
		_, err = tx.Exec(
			`INSERT INTO page_sessions(publication_id, qr_code_id, visitor_hash, active_ms, started_at, last_seen_at, ended_at)
			 VALUES(?,?,?,?,?,?,?)`,
			pubID, qrID, visitor, deltaMs, now(), now(), endedAt,
		)
		if err != nil {
			return err
		}
		return tx.Commit()
	}
	if err != nil {
		return err
	}
	newActive := active + deltaMs
	if newActive > 60*60*1000 {
		newActive = 60 * 60 * 1000
	}
	if ended {
		_, err = tx.Exec(`UPDATE page_sessions SET active_ms=?, last_seen_at=?, ended_at=?, qr_code_id=CASE WHEN ?>0 THEN ? ELSE qr_code_id END WHERE id=?`,
			newActive, now(), now(), qrID, qrID, id)
		if err != nil {
			return err
		}
		return tx.Commit()
	}
	_, err = tx.Exec(`UPDATE page_sessions SET active_ms=?, last_seen_at=?, qr_code_id=CASE WHEN ?>0 THEN ? ELSE qr_code_id END WHERE id=?`,
		newActive, now(), qrID, qrID, id)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) RecordDocEvent(pubID, qrID int64, docID, title, disposition string) error {
	_, err := s.DB.Exec(
		`INSERT INTO document_events(publication_id, qr_code_id, doc_id, doc_title, disposition, occurred_at)
		 VALUES(?,?,?,?,?,?)`,
		pubID, qrID, docID, title, disposition, now(),
	)
	return err
}

func (s *Store) AnalyticsSummary(profileID int64) (totalScans int, qrCount int, err error) {
	err = s.DB.QueryRow(`SELECT COUNT(*) FROM qr_codes WHERE profile_id = ?`, profileID).Scan(&qrCount)
	if err != nil {
		return
	}
	err = s.DB.QueryRow(
		`SELECT COUNT(*) FROM scan_events se JOIN qr_codes q ON q.id = se.qr_code_id WHERE q.profile_id = ?`, profileID,
	).Scan(&totalScans)
	return
}

func (s *Store) AnalyticsBundle(profileID int64) (*models.AnalyticsBundle, error) {
	return s.AnalyticsBundleFiltered(profileID, "all", 0)
}

func (s *Store) AnalyticsBundleFiltered(profileID int64, rangeRaw string, qrID int64) (*models.AnalyticsBundle, error) {
	rangeKey, since := NormalizeAnalyticsRange(rangeRaw)
	qrs, err := s.listQRsFiltered(profileID, since, qrID)
	if err != nil {
		return nil, err
	}
	var qrCount int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM qr_codes WHERE profile_id = ?`, profileID).Scan(&qrCount)

	b := &models.AnalyticsBundle{
		Range:      rangeKey,
		QRFilterID: qrID,
		QRCount:    qrCount,
		QRs:        qrs,
	}

	scanArgs, scanSQL := analyticsScanFilter(profileID, since, qrID)
	_ = s.DB.QueryRow(
		`SELECT COUNT(*) FROM scan_events se JOIN qr_codes q ON q.id = se.qr_code_id WHERE `+scanSQL, scanArgs...,
	).Scan(&b.TotalScans)

	sessArgs, sessSQL := analyticsSessionFilter(profileID, since, qrID)
	_ = s.DB.QueryRow(
		`SELECT COUNT(*) FROM page_sessions ps JOIN publications p ON p.id = ps.publication_id WHERE `+sessSQL, sessArgs...,
	).Scan(&b.SessionCount)
	_ = s.DB.QueryRow(
		`SELECT COUNT(DISTINCT ps.visitor_hash) FROM page_sessions ps
		 JOIN publications p ON p.id = ps.publication_id WHERE `+sessSQL, sessArgs...,
	).Scan(&b.UniqueVisitors)

	var avg float64
	avgArgs := append([]any{}, sessArgs...)
	_ = s.DB.QueryRow(
		`SELECT COALESCE(AVG(active_ms),0) FROM page_sessions ps
		 JOIN publications p ON p.id = ps.publication_id WHERE `+sessSQL+` AND ps.active_ms>0`, avgArgs...,
	).Scan(&avg)
	b.AvgDwellMs = int(avg)
	b.MedianDwellMs = s.medianDwellMs(sessSQL, sessArgs)

	docArgs, docSQL := analyticsDocFilter(profileID, since, qrID)
	_ = s.DB.QueryRow(
		`SELECT COUNT(*) FROM document_events de JOIN publications p ON p.id=de.publication_id
		 WHERE `+docSQL+` AND de.disposition='inline'`, docArgs...,
	).Scan(&b.DocViews)
	_ = s.DB.QueryRow(
		`SELECT COUNT(*) FROM document_events de JOIN publications p ON p.id=de.publication_id
		 WHERE `+docSQL+` AND de.disposition='download'`, docArgs...,
	).Scan(&b.DocDownloads)
	b.DocClicks = b.DocViews + b.DocDownloads

	devRows, err := s.DB.Query(
		`SELECT COALESCE(NULLIF(TRIM(se.device_type), ''), 'unknown') AS dt, COUNT(*)
		 FROM scan_events se JOIN qr_codes q ON q.id = se.qr_code_id
		 WHERE `+scanSQL+` GROUP BY dt`, scanArgs...,
	)
	if err == nil {
		defer devRows.Close()
		for devRows.Next() {
			var dt string
			var n int
			if err := devRows.Scan(&dt, &n); err != nil {
				continue
			}
			switch dt {
			case "mobile":
				b.Devices.Mobile += n
			case "tablet":
				b.Devices.Tablet += n
			case "desktop":
				b.Devices.Desktop += n
			default:
				b.Devices.Unknown += n
			}
		}
	}

	rows, err := s.DB.Query(
		`SELECT de.doc_id, de.doc_title,
		        SUM(CASE WHEN de.disposition='inline' THEN 1 ELSE 0 END),
		        SUM(CASE WHEN de.disposition='download' THEN 1 ELSE 0 END),
		        COUNT(*)
		 FROM document_events de JOIN publications p ON p.id=de.publication_id
		 WHERE `+docSQL+` GROUP BY de.doc_id, de.doc_title ORDER BY 5 DESC`, docArgs...,
	)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var st models.DocEventStat
			if err := rows.Scan(&st.DocID, &st.DocTitle, &st.Views, &st.Downloads, &st.Total); err == nil {
				b.DocStats = append(b.DocStats, st)
			}
		}
	}

	b.Daily = s.analyticsDaily(profileID, since, qrID, rangeKey)
	b.Recent = s.analyticsRecent(profileID, since, qrID, 25)
	return b, nil
}

func analyticsScanFilter(profileID int64, since string, qrID int64) ([]any, string) {
	sql := `q.profile_id=?`
	args := []any{profileID}
	if qrID > 0 {
		sql += ` AND se.qr_code_id=?`
		args = append(args, qrID)
	}
	if since != "" {
		sql += ` AND datetime(se.occurred_at) >= datetime(?)`
		args = append(args, since)
	}
	return args, sql
}

func analyticsSessionFilter(profileID int64, since string, qrID int64) ([]any, string) {
	sql := `p.profile_id=?`
	args := []any{profileID}
	if qrID > 0 {
		sql += ` AND ps.qr_code_id=?`
		args = append(args, qrID)
	}
	if since != "" {
		sql += ` AND datetime(ps.started_at) >= datetime(?)`
		args = append(args, since)
	}
	return args, sql
}

func analyticsDocFilter(profileID int64, since string, qrID int64) ([]any, string) {
	sql := `p.profile_id=?`
	args := []any{profileID}
	if qrID > 0 {
		sql += ` AND de.qr_code_id=?`
		args = append(args, qrID)
	}
	if since != "" {
		sql += ` AND datetime(de.occurred_at) >= datetime(?)`
		args = append(args, since)
	}
	return args, sql
}

func (s *Store) medianDwellMs(sessSQL string, sessArgs []any) int {
	rows, err := s.DB.Query(
		`SELECT ps.active_ms FROM page_sessions ps
		 JOIN publications p ON p.id = ps.publication_id
		 WHERE `+sessSQL+` AND ps.active_ms > 0 ORDER BY ps.active_ms ASC`, sessArgs...,
	)
	if err != nil {
		return 0
	}
	defer rows.Close()
	var vals []int
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err == nil {
			vals = append(vals, v)
		}
	}
	n := len(vals)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return vals[n/2]
	}
	return (vals[n/2-1] + vals[n/2]) / 2
}

func (s *Store) analyticsDaily(profileID int64, since string, qrID int64, rangeKey string) []models.DailyStat {
	days := 30
	switch rangeKey {
	case "7":
		days = 7
	case "90":
		days = 90
	case "all":
		days = 90 // cap chart window for "all"
		if since == "" {
			t := time.Now().UTC().AddDate(0, 0, -days)
			since = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
		}
	}

	byDay := map[string]*models.DailyStat{}
	ensure := func(d string) *models.DailyStat {
		if st, ok := byDay[d]; ok {
			return st
		}
		st := &models.DailyStat{Date: d}
		byDay[d] = st
		return st
	}

	scanArgs, scanSQL := analyticsScanFilter(profileID, since, qrID)
	if rows, err := s.DB.Query(
		`SELECT date(se.occurred_at), COUNT(*) FROM scan_events se
		 JOIN qr_codes q ON q.id = se.qr_code_id WHERE `+scanSQL+` GROUP BY 1`, scanArgs...,
	); err == nil {
		defer rows.Close()
		for rows.Next() {
			var d string
			var n int
			if err := rows.Scan(&d, &n); err == nil {
				ensure(d).Scans = n
			}
		}
	}

	sessArgs, sessSQL := analyticsSessionFilter(profileID, since, qrID)
	if rows, err := s.DB.Query(
		`SELECT date(ps.started_at), COUNT(*) FROM page_sessions ps
		 JOIN publications p ON p.id = ps.publication_id WHERE `+sessSQL+` GROUP BY 1`, sessArgs...,
	); err == nil {
		defer rows.Close()
		for rows.Next() {
			var d string
			var n int
			if err := rows.Scan(&d, &n); err == nil {
				ensure(d).Sessions = n
			}
		}
	}

	docArgs, docSQL := analyticsDocFilter(profileID, since, qrID)
	if rows, err := s.DB.Query(
		`SELECT date(de.occurred_at), COUNT(*) FROM document_events de
		 JOIN publications p ON p.id = de.publication_id WHERE `+docSQL+` GROUP BY 1`, docArgs...,
	); err == nil {
		defer rows.Close()
		for rows.Next() {
			var d string
			var n int
			if err := rows.Scan(&d, &n); err == nil {
				ensure(d).DocClicks = n
			}
		}
	}

	out := make([]models.DailyStat, 0, days)
	start := time.Now().UTC().AddDate(0, 0, -(days - 1))
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	for i := 0; i < days; i++ {
		d := start.AddDate(0, 0, i).Format("2006-01-02")
		if st, ok := byDay[d]; ok {
			out = append(out, *st)
		} else {
			out = append(out, models.DailyStat{Date: d})
		}
	}
	return out
}

func (s *Store) analyticsRecent(profileID int64, since string, qrID int64, limit int) []models.ActivityItem {
	type raw struct {
		kind, label, detail, at string
		qrID                    int64
		qrLabel                 string
	}
	var items []raw

	scanArgs, scanSQL := analyticsScanFilter(profileID, since, qrID)
	if rows, err := s.DB.Query(
		`SELECT se.occurred_at, se.qr_code_id, COALESCE(NULLIF(TRIM(q.label),''), q.copy_code, 'QR'),
		        COALESCE(NULLIF(TRIM(se.device_type),''), 'unbekannt')
		 FROM scan_events se JOIN qr_codes q ON q.id = se.qr_code_id
		 WHERE `+scanSQL+` ORDER BY se.occurred_at DESC LIMIT ?`, append(append([]any{}, scanArgs...), limit)...,
	); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r raw
			r.kind = "scan"
			r.label = "Scan"
			if err := rows.Scan(&r.at, &r.qrID, &r.qrLabel, &r.detail); err == nil {
				r.detail = "Gerät: " + r.detail
				items = append(items, r)
			}
		}
	}

	sessArgs, sessSQL := analyticsSessionFilter(profileID, since, qrID)
	if rows, err := s.DB.Query(
		`SELECT ps.started_at, COALESCE(ps.qr_code_id,0),
		        COALESCE((SELECT COALESCE(NULLIF(TRIM(q.label),''), q.copy_code, 'QR') FROM qr_codes q WHERE q.id=ps.qr_code_id), '—'),
		        ps.active_ms
		 FROM page_sessions ps JOIN publications p ON p.id = ps.publication_id
		 WHERE `+sessSQL+` ORDER BY ps.started_at DESC LIMIT ?`, append(append([]any{}, sessArgs...), limit)...,
	); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r raw
			var active int
			r.kind = "session"
			r.label = "Besuch"
			if err := rows.Scan(&r.at, &r.qrID, &r.qrLabel, &active); err == nil {
				r.detail = formatDwellDetail(active)
				items = append(items, r)
			}
		}
	}

	docArgs, docSQL := analyticsDocFilter(profileID, since, qrID)
	if rows, err := s.DB.Query(
		`SELECT de.occurred_at, COALESCE(de.qr_code_id,0),
		        COALESCE((SELECT COALESCE(NULLIF(TRIM(q.label),''), q.copy_code, 'QR') FROM qr_codes q WHERE q.id=de.qr_code_id), '—'),
		        de.doc_title, de.disposition
		 FROM document_events de JOIN publications p ON p.id = de.publication_id
		 WHERE `+docSQL+` ORDER BY de.occurred_at DESC LIMIT ?`, append(append([]any{}, docArgs...), limit)...,
	); err == nil {
		defer rows.Close()
		for rows.Next() {
			var r raw
			var title, disp string
			r.kind = "doc"
			r.label = "PDF"
			if err := rows.Scan(&r.at, &r.qrID, &r.qrLabel, &title, &disp); err == nil {
				action := "Ansicht"
				if disp == "download" {
					action = "Download"
				}
				if strings.TrimSpace(title) == "" {
					title = "Dokument"
				}
				r.detail = action + " · " + title
				items = append(items, r)
			}
		}
	}

	sort.Slice(items, func(i, j int) bool { return items[i].at > items[j].at })
	if len(items) > limit {
		items = items[:limit]
	}
	out := make([]models.ActivityItem, 0, len(items))
	for _, r := range items {
		out = append(out, models.ActivityItem{
			Kind:       r.kind,
			Label:      r.label,
			Detail:     r.detail,
			QRID:       r.qrID,
			QRLabel:    r.qrLabel,
			OccurredAt: parseTime(r.at),
		})
	}
	return out
}

func formatDwellDetail(ms int) string {
	if ms <= 0 {
		return "Verweildauer offen"
	}
	sec := ms / 1000
	if sec < 60 {
		return strconv.Itoa(sec) + " s aktiv"
	}
	return strconv.Itoa(sec/60) + " min aktiv"
}

// AnalyticsSessionRows returns session rows for CSV export (filtered).
func (s *Store) AnalyticsSessionRows(profileID int64, since string, qrID int64) ([][]string, error) {
	args, sqlFilter := analyticsSessionFilter(profileID, since, qrID)
	rows, err := s.DB.Query(
		`SELECT ps.started_at, COALESCE(ps.last_seen_at,''), ps.active_ms, COALESCE(ps.qr_code_id,0),
		        COALESCE((SELECT COALESCE(NULLIF(TRIM(q.label),''), q.copy_code, '') FROM qr_codes q WHERE q.id=ps.qr_code_id), ''),
		        ps.visitor_hash
		 FROM page_sessions ps JOIN publications p ON p.id = ps.publication_id
		 WHERE `+sqlFilter+` ORDER BY ps.started_at DESC LIMIT 5000`, args...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := [][]string{{"started_at", "last_seen_at", "active_ms", "qr_id", "qr_label", "visitor_hash"}}
	for rows.Next() {
		var started, last, label, visitor string
		var active, qid int64
		if err := rows.Scan(&started, &last, &active, &qid, &label, &visitor); err != nil {
			continue
		}
		out = append(out, []string{started, last, strconv.FormatInt(active, 10), strconv.FormatInt(qid, 10), label, visitor})
	}
	return out, rows.Err()
}

// AnalyticsEventRows returns merged scan + document events for CSV export.
func (s *Store) AnalyticsEventRows(profileID int64, since string, qrID int64) ([][]string, error) {
	out := [][]string{{"occurred_at", "type", "qr_id", "qr_label", "detail", "extra"}}

	scanArgs, scanSQL := analyticsScanFilter(profileID, since, qrID)
	if rows, err := s.DB.Query(
		`SELECT se.occurred_at, se.qr_code_id,
		        COALESCE(NULLIF(TRIM(q.label),''), q.copy_code, ''),
		        COALESCE(NULLIF(TRIM(se.device_type),''), ''),
		        COALESCE(se.user_agent,'')
		 FROM scan_events se JOIN qr_codes q ON q.id = se.qr_code_id
		 WHERE `+scanSQL+` ORDER BY se.occurred_at DESC LIMIT 5000`, scanArgs...,
	); err == nil {
		defer rows.Close()
		for rows.Next() {
			var at, label, device, ua string
			var qid int64
			if err := rows.Scan(&at, &qid, &label, &device, &ua); err == nil {
				out = append(out, []string{at, "scan", strconv.FormatInt(qid, 10), label, device, ua})
			}
		}
	}

	docArgs, docSQL := analyticsDocFilter(profileID, since, qrID)
	if rows, err := s.DB.Query(
		`SELECT de.occurred_at, COALESCE(de.qr_code_id,0),
		        COALESCE((SELECT COALESCE(NULLIF(TRIM(q.label),''), q.copy_code, '') FROM qr_codes q WHERE q.id=de.qr_code_id), ''),
		        de.doc_title, de.disposition
		 FROM document_events de JOIN publications p ON p.id = de.publication_id
		 WHERE `+docSQL+` ORDER BY de.occurred_at DESC LIMIT 5000`, docArgs...,
	); err == nil {
		defer rows.Close()
		for rows.Next() {
			var at, label, title, disp string
			var qid int64
			if err := rows.Scan(&at, &qid, &label, &title, &disp); err == nil {
				out = append(out, []string{at, "document", strconv.FormatInt(qid, 10), label, title, disp})
			}
		}
	}

	// Sort data rows (skip header) by occurred_at desc
	if len(out) > 2 {
		body := out[1:]
		sort.Slice(body, func(i, j int) bool { return body[i][0] > body[j][0] })
		out = append([][]string{out[0]}, body...)
	}
	return out, nil
}

// ——— Short cards ———

func (s *Store) ListShortCards(profileID int64) ([]models.ShortCard, error) {
	rows, err := s.DB.Query(
		`SELECT id, profile_id, publication_id, title, content_json, print_size, print_layout, print_mode,
		        template_id, quantity, show_photo, status, pdf_path, generated_at, created_at
		 FROM short_cards WHERE profile_id=? ORDER BY created_at DESC`, profileID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.ShortCard
	for rows.Next() {
		c, err := scanShortCard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (s *Store) ShortCardByID(id, profileID int64) (*models.ShortCard, error) {
	row := s.DB.QueryRow(
		`SELECT id, profile_id, publication_id, title, content_json, print_size, print_layout, print_mode,
		        template_id, quantity, show_photo, status, pdf_path, generated_at, created_at
		 FROM short_cards WHERE id=? AND profile_id=?`, id, profileID,
	)
	return scanShortCard(row)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanShortCard(row scanner) (*models.ShortCard, error) {
	var c models.ShortCard
	var gen, created sql.NullString
	var show int
	err := row.Scan(
		&c.ID, &c.ProfileID, &c.PublicationID, &c.Title, &c.ContentJSON, &c.PrintSize, &c.PrintLayout, &c.PrintMode,
		&c.TemplateID, &c.Quantity, &show, &c.Status, &c.PDFPath, &gen, &created,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.ShowPhoto = show == 1
	if gen.Valid && gen.String != "" {
		t := parseTime(gen.String)
		c.GeneratedAt = &t
	}
	c.CreatedAt = parseTime(created.String)
	return &c, nil
}

func (s *Store) CreateShortCard(c *models.ShortCard) error {
	res, err := s.DB.Exec(
		`INSERT INTO short_cards(profile_id, publication_id, title, content_json, print_size, print_layout, print_mode,
		 template_id, quantity, show_photo, status, pdf_path, created_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		c.ProfileID, c.PublicationID, c.Title, c.ContentJSON, c.PrintSize, c.PrintLayout, c.PrintMode,
		c.TemplateID, c.Quantity, boolInt(c.ShowPhoto), c.Status, c.PDFPath, now(),
	)
	if err != nil {
		return err
	}
	c.ID, _ = res.LastInsertId()
	c.CreatedAt = time.Now().UTC()
	return nil
}

func (s *Store) UpdateShortCard(c *models.ShortCard) error {
	var gen any
	if c.GeneratedAt != nil {
		gen = c.GeneratedAt.UTC().Format(time.RFC3339)
	}
	_, err := s.DB.Exec(
		`UPDATE short_cards SET publication_id=?, title=?, content_json=?, print_size=?, print_layout=?, print_mode=?,
		 template_id=?, quantity=?, show_photo=?, status=?, pdf_path=?, generated_at=? WHERE id=? AND profile_id=?`,
		c.PublicationID, c.Title, c.ContentJSON, c.PrintSize, c.PrintLayout, c.PrintMode,
		c.TemplateID, c.Quantity, boolInt(c.ShowPhoto), c.Status, c.PDFPath, gen, c.ID, c.ProfileID,
	)
	return err
}

func (s *Store) DeleteShortCard(id, profileID int64) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var pdf string
	if err := tx.QueryRow(`SELECT pdf_path FROM short_cards WHERE id=? AND profile_id=?`, id, profileID).Scan(&pdf); err != nil {
		return err
	}
	rows, err := tx.Query(`SELECT id,svg_path FROM qr_codes WHERE short_card_id=? AND profile_id=?`, id, profileID)
	if err != nil {
		return err
	}
	type qrRef struct {
		id  int64
		svg string
	}
	var refs []qrRef
	for rows.Next() {
		var item qrRef
		if err := rows.Scan(&item.id, &item.svg); err != nil {
			rows.Close()
			return err
		}
		refs = append(refs, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, item := range refs {
		for _, statement := range []string{
			`UPDATE page_sessions SET qr_code_id=0 WHERE qr_code_id=?`,
			`UPDATE document_events SET qr_code_id=0 WHERE qr_code_id=?`,
			`DELETE FROM scan_events WHERE qr_code_id=?`,
		} {
			if _, err := tx.Exec(statement, item.id); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(`DELETE FROM qr_codes WHERE short_card_id=? AND profile_id=?`, id, profileID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM short_cards WHERE id=? AND profile_id=?`, id, profileID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	for _, item := range refs {
		if item.svg != "" {
			_ = os.Remove(s.AbsUpload(item.svg))
		}
	}
	if pdf != "" {
		_ = os.Remove(s.AbsUpload(pdf))
	}
	return nil
}

func (s *Store) CommitShortCardPrint(c *models.ShortCard, qrs []models.QrCode) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec(`UPDATE short_cards SET publication_id=?,content_json=?,status='generated',pdf_path=?,generated_at=? WHERE id=? AND profile_id=?`,
		c.PublicationID, c.ContentJSON, c.PDFPath, c.GeneratedAt.UTC().Format(time.RFC3339), c.ID, c.ProfileID)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return sql.ErrNoRows
	}
	for _, q := range qrs {
		if q.ID == 0 {
			_, err = tx.Exec(`INSERT INTO qr_codes(profile_id,publication_id,short_card_id,token_hash,public_token,copy_code,copy_index,label,status,svg_path,created_at)
    VALUES(?,?,?,?,?,?,?,?,?,?,?)`, q.ProfileID, q.PublicationID, q.ShortCardID, q.TokenHash, q.PublicToken, q.CopyCode, q.CopyIndex, q.Label, q.Status, q.SVGPath, now())
		} else {
			result, err = tx.Exec(`UPDATE qr_codes SET publication_id=?,svg_path=? WHERE id=? AND profile_id=? AND short_card_id=?`, q.PublicationID, q.SVGPath, q.ID, c.ProfileID, c.ID)
			if err == nil {
				if n, e := result.RowsAffected(); e != nil || n != 1 {
					return sql.ErrNoRows
				}
			}
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// PurgeAnalytics removes only analytics rows older than the chosen cutoff.
func (s *Store) PurgeAnalytics(cutoff time.Time) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, stmt := range []string{
		`DELETE FROM scan_events WHERE occurred_at<?`,
		`DELETE FROM page_sessions WHERE last_seen_at<?`,
		`DELETE FROM document_events WHERE occurred_at<?`,
	} {
		if _, err := tx.Exec(stmt, cutoff.UTC().Format(time.RFC3339)); err != nil {
			return err
		}
	}
	return tx.Commit()
}
