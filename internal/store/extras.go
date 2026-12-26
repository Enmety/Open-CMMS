package store

import (
	"database/sql"
	"strings"

	"open-cmms/internal/models"
)

// --- Work Requests ---

func (s *Store) ListWorkRequests() ([]models.WorkRequest, error) {
	rows, err := s.db().Query(`SELECT id, title, description, asset_id, location_id, priority, status, requester_id, requester_name, work_order_id, created_at, updated_at, decided_at, decided_by FROM work_requests ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.WorkRequest
	for rows.Next() {
		r, err := scanWorkRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if out == nil {
		out = []models.WorkRequest{}
	}
	return out, rows.Err()
}

func (s *Store) WorkRequestByID(id int64) (models.WorkRequest, error) {
	return scanWorkRequest(s.db().QueryRow(`SELECT id, title, description, asset_id, location_id, priority, status, requester_id, requester_name, work_order_id, created_at, updated_at, decided_at, decided_by FROM work_requests WHERE id=?`, id))
}

func (s *Store) CountPendingWorkRequests() (int, error) {
	var n int
	err := s.db().QueryRow(`SELECT COUNT(*) FROM work_requests WHERE status='pending'`).Scan(&n)
	return n, err
}

func (s *Store) CreateWorkRequest(r models.WorkRequest) (models.WorkRequest, error) {
	ts := now()
	if r.Priority == "" {
		r.Priority = "normal"
	}
	if r.Status == "" {
		r.Status = "pending"
	}
	res, err := s.db().Exec(`INSERT INTO work_requests(title, description, asset_id, location_id, priority, status, requester_id, requester_name, work_order_id, created_at, updated_at, decided_at, decided_by) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.Title, r.Description, nullInt(r.AssetID), nullInt(r.LocationID), r.Priority, r.Status, nullInt(r.RequesterID), r.RequesterName, nullInt(r.WorkOrderID), ts, ts, nullIfEmpty(r.DecidedAt), nullIfEmpty(r.DecidedBy))
	if err != nil {
		return r, err
	}
	id, _ := res.LastInsertId()
	return s.WorkRequestByID(id)
}

func (s *Store) UpdateWorkRequest(r models.WorkRequest) error {
	_, err := s.db().Exec(`UPDATE work_requests SET title=?, description=?, asset_id=?, location_id=?, priority=?, status=?, requester_id=?, requester_name=?, work_order_id=?, updated_at=?, decided_at=?, decided_by=? WHERE id=?`,
		r.Title, r.Description, nullInt(r.AssetID), nullInt(r.LocationID), r.Priority, r.Status, nullInt(r.RequesterID), r.RequesterName, nullInt(r.WorkOrderID), now(), nullIfEmpty(r.DecidedAt), nullIfEmpty(r.DecidedBy), r.ID)
	return err
}

func scanWorkRequest(scanner interface{ Scan(dest ...any) error }) (models.WorkRequest, error) {
	var r models.WorkRequest
	var asset, loc, requester, wo sql.NullInt64
	var desc, decidedAt, decidedBy sql.NullString
	err := scanner.Scan(&r.ID, &r.Title, &desc, &asset, &loc, &r.Priority, &r.Status, &requester, &r.RequesterName, &wo, &r.CreatedAt, &r.UpdatedAt, &decidedAt, &decidedBy)
	if err != nil {
		return r, err
	}
	r.Description = scanNullString(desc)
	r.AssetID = scanNullInt(asset)
	r.LocationID = scanNullInt(loc)
	r.RequesterID = scanNullInt(requester)
	r.WorkOrderID = scanNullInt(wo)
	r.DecidedAt = scanNullString(decidedAt)
	r.DecidedBy = scanNullString(decidedBy)
	return r, nil
}

// --- Meters ---

func (s *Store) ListMeters() ([]models.Meter, error) {
	rows, err := s.db().Query(`SELECT id, name, asset_id, meter_type, unit, threshold, last_value, created_at, updated_at FROM meters ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Meter
	for rows.Next() {
		m, err := scanMeter(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if out == nil {
		out = []models.Meter{}
	}
	return out, rows.Err()
}

func (s *Store) MeterByID(id int64) (models.Meter, error) {
	return scanMeter(s.db().QueryRow(`SELECT id, name, asset_id, meter_type, unit, threshold, last_value, created_at, updated_at FROM meters WHERE id=?`, id))
}

func (s *Store) CreateMeter(m models.Meter) (models.Meter, error) {
	ts := now()
	if m.MeterType == "" {
		m.MeterType = "runtime_hours"
	}
	if m.Unit == "" {
		m.Unit = defaultMeterUnit(m.MeterType)
	}
	res, err := s.db().Exec(`INSERT INTO meters(name, asset_id, meter_type, unit, threshold, last_value, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
		m.Name, nullInt(m.AssetID), m.MeterType, m.Unit, m.Threshold, m.LastValue, ts, ts)
	if err != nil {
		return m, err
	}
	id, _ := res.LastInsertId()
	return s.MeterByID(id)
}

func (s *Store) UpdateMeter(m models.Meter) error {
	_, err := s.db().Exec(`UPDATE meters SET name=?, asset_id=?, meter_type=?, unit=?, threshold=?, last_value=?, updated_at=? WHERE id=?`,
		m.Name, nullInt(m.AssetID), m.MeterType, m.Unit, m.Threshold, m.LastValue, now(), m.ID)
	return err
}

func (s *Store) DeleteMeter(id int64) error {
	_, err := s.db().Exec(`DELETE FROM meter_readings WHERE meter_id=?`, id)
	if err != nil {
		return err
	}
	_, err = s.db().Exec(`DELETE FROM meters WHERE id=?`, id)
	return err
}

func (s *Store) ListMeterReadings(meterID int64) ([]models.MeterReading, error) {
	rows, err := s.db().Query(`SELECT id, meter_id, value, notes, recorded_by, recorded_at FROM meter_readings WHERE meter_id=? ORDER BY id DESC`, meterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.MeterReading
	for rows.Next() {
		r, err := scanMeterReading(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if out == nil {
		out = []models.MeterReading{}
	}
	return out, rows.Err()
}

func (s *Store) CreateMeterReading(r models.MeterReading) (models.MeterReading, error) {
	ts := now()
	if r.RecordedAt == "" {
		r.RecordedAt = ts
	}
	res, err := s.db().Exec(`INSERT INTO meter_readings(meter_id, value, notes, recorded_by, recorded_at) VALUES (?,?,?,?,?)`,
		r.MeterID, r.Value, r.Notes, nullIfEmpty(r.RecordedBy), r.RecordedAt)
	if err != nil {
		return r, err
	}
	_, _ = s.db().Exec(`UPDATE meters SET last_value=?, updated_at=? WHERE id=?`, r.Value, ts, r.MeterID)
	id, _ := res.LastInsertId()
	r.ID = id
	return r, nil
}

func scanMeter(scanner interface{ Scan(dest ...any) error }) (models.Meter, error) {
	var m models.Meter
	var asset sql.NullInt64
	var unit sql.NullString
	err := scanner.Scan(&m.ID, &m.Name, &asset, &m.MeterType, &unit, &m.Threshold, &m.LastValue, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return m, err
	}
	m.AssetID = scanNullInt(asset)
	m.Unit = scanNullString(unit)
	return m, nil
}

func scanMeterReading(scanner interface{ Scan(dest ...any) error }) (models.MeterReading, error) {
	var r models.MeterReading
	var notes, recordedBy sql.NullString
	err := scanner.Scan(&r.ID, &r.MeterID, &r.Value, &notes, &recordedBy, &r.RecordedAt)
	if err != nil {
		return r, err
	}
	r.Notes = scanNullString(notes)
	r.RecordedBy = scanNullString(recordedBy)
	return r, nil
}

func defaultMeterUnit(t string) string {
	switch strings.ToLower(t) {
	case "mileage":
		return "mi"
	case "cycles":
		return "cycles"
	case "kwh":
		return "kWh"
	default:
		return "hours"
	}
}

// --- Categories ---

func (s *Store) ListCategories() ([]models.Category, error) {
	rows, err := s.db().Query(`SELECT id, name, kind, color, created_at, updated_at FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Category
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if out == nil {
		out = []models.Category{}
	}
	return out, rows.Err()
}

func (s *Store) CategoryByID(id int64) (models.Category, error) {
	return scanCategory(s.db().QueryRow(`SELECT id, name, kind, color, created_at, updated_at FROM categories WHERE id=?`, id))
}

func (s *Store) CreateCategory(c models.Category) (models.Category, error) {
	ts := now()
	if c.Kind == "" {
		c.Kind = "both"
	}
	if c.Color == "" {
		c.Color = "#6366f1"
	}
	res, err := s.db().Exec(`INSERT INTO categories(name, kind, color, created_at, updated_at) VALUES (?,?,?,?,?)`,
		c.Name, c.Kind, c.Color, ts, ts)
	if err != nil {
		return c, err
	}
	id, _ := res.LastInsertId()
	return s.CategoryByID(id)
}

func (s *Store) UpdateCategory(c models.Category) error {
	_, err := s.db().Exec(`UPDATE categories SET name=?, kind=?, color=?, updated_at=? WHERE id=?`,
		c.Name, c.Kind, c.Color, now(), c.ID)
	return err
}

func (s *Store) DeleteCategory(id int64) error {
	_, err := s.db().Exec(`DELETE FROM categories WHERE id=?`, id)
	return err
}

func scanCategory(scanner interface{ Scan(dest ...any) error }) (models.Category, error) {
	var c models.Category
	err := scanner.Scan(&c.ID, &c.Name, &c.Kind, &c.Color, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// --- Files library ---

func (s *Store) ListFiles() ([]models.FileRecord, error) {
	rows, err := s.db().Query(`SELECT id, title, filename, original_name, content_type, kind, size_bytes, notes, uploaded_by, created_at, updated_at FROM files ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.FileRecord
	for rows.Next() {
		f, err := scanFile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	if out == nil {
		out = []models.FileRecord{}
	}
	return out, rows.Err()
}

func (s *Store) FileByID(id int64) (models.FileRecord, error) {
	return scanFile(s.db().QueryRow(`SELECT id, title, filename, original_name, content_type, kind, size_bytes, notes, uploaded_by, created_at, updated_at FROM files WHERE id=?`, id))
}

func (s *Store) CreateFile(f models.FileRecord) (models.FileRecord, error) {
	ts := now()
	if f.Kind == "" {
		f.Kind = "document"
	}
	res, err := s.db().Exec(`INSERT INTO files(title, filename, original_name, content_type, kind, size_bytes, notes, uploaded_by, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		f.Title, f.Filename, f.OriginalName, f.ContentType, f.Kind, f.SizeBytes, f.Notes, nullIfEmpty(f.UploadedBy), ts, ts)
	if err != nil {
		return f, err
	}
	id, _ := res.LastInsertId()
	return s.FileByID(id)
}

func (s *Store) DeleteFile(id int64) error {
	_, err := s.db().Exec(`DELETE FROM files WHERE id=?`, id)
	return err
}

func scanFile(scanner interface{ Scan(dest ...any) error }) (models.FileRecord, error) {
	var f models.FileRecord
	var notes, uploadedBy sql.NullString
	err := scanner.Scan(&f.ID, &f.Title, &f.Filename, &f.OriginalName, &f.ContentType, &f.Kind, &f.SizeBytes, &notes, &uploadedBy, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return f, err
	}
	f.Notes = scanNullString(notes)
	f.UploadedBy = scanNullString(uploadedBy)
	f.URL = "/api/files/" + itoa64(f.ID) + "/file"
	return f, nil
}

// --- Avatars ---

func (s *Store) SetUserAvatar(id int64, avatarURL, avatarIcon string) error {
	_, err := s.db().Exec(`UPDATE users SET avatar_url=?, avatar_icon=?, updated_at=? WHERE id=?`,
		strings.TrimSpace(avatarURL), strings.TrimSpace(avatarIcon), now(), id)
	return err
}

func (s *Store) DeleteVendor(id int64) error {
	_, err := s.db().Exec(`DELETE FROM vendors WHERE id=?`, id)
	return err
}
