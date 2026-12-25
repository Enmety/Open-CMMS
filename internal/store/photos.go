package store

import (
	"database/sql"

	"open-cmms/internal/models"
)

func (s *Store) ListPhotos() ([]models.SitePhoto, error) {
	rows, err := s.db().Query(`SELECT id, filename, original_name, content_type, building, floor, room, asset_name, asset_id, pin_id, notes, created_at, updated_at FROM site_photos ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.SitePhoto
	for rows.Next() {
		p, err := scanPhoto(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if out == nil {
		out = []models.SitePhoto{}
	}
	return out, rows.Err()
}

func (s *Store) PhotoByID(id int64) (models.SitePhoto, error) {
	return scanPhoto(s.db().QueryRow(`SELECT id, filename, original_name, content_type, building, floor, room, asset_name, asset_id, pin_id, notes, created_at, updated_at FROM site_photos WHERE id=?`, id))
}

func (s *Store) CreatePhoto(p models.SitePhoto) (models.SitePhoto, error) {
	ts := now()
	res, err := s.db().Exec(`INSERT INTO site_photos(filename, original_name, content_type, building, floor, room, asset_name, asset_id, pin_id, notes, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.Filename, p.OriginalName, p.ContentType, p.Building, p.Floor, p.Room, p.AssetName, nullInt(p.AssetID), p.PinID, p.Notes, ts, ts)
	if err != nil {
		return p, err
	}
	id, _ := res.LastInsertId()
	return s.PhotoByID(id)
}

func (s *Store) UpdatePhoto(p models.SitePhoto) error {
	_, err := s.db().Exec(`UPDATE site_photos SET building=?, floor=?, room=?, asset_name=?, asset_id=?, pin_id=?, notes=?, updated_at=? WHERE id=?`,
		p.Building, p.Floor, p.Room, p.AssetName, nullInt(p.AssetID), p.PinID, p.Notes, now(), p.ID)
	return err
}

func scanPhoto(scanner interface{ Scan(dest ...any) error }) (models.SitePhoto, error) {
	var p models.SitePhoto
	var building, floor, room, assetName, pin, notes sql.NullString
	var asset sql.NullInt64
	err := scanner.Scan(&p.ID, &p.Filename, &p.OriginalName, &p.ContentType, &building, &floor, &room, &assetName, &asset, &pin, &notes, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return p, err
	}
	p.Building = scanNullString(building)
	p.Floor = scanNullString(floor)
	p.Room = scanNullString(room)
	p.AssetName = scanNullString(assetName)
	p.AssetID = scanNullInt(asset)
	p.PinID = scanNullString(pin)
	p.Notes = scanNullString(notes)
	p.URL = "/api/photos/" + itoa64(p.ID) + "/file"
	return p, nil
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
