package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"open-cmms/internal/models"
)

// ErrDuplicatePIDTag is returned when a tag is already used by another component on the same diagram.
var ErrDuplicatePIDTag = errors.New("duplicate pid tag")

// DuplicatePIDTagError carries the conflicting tag for a friendly API message.
type DuplicatePIDTagError struct {
	Tag string
}

func (e *DuplicatePIDTagError) Error() string {
	return fmt.Sprintf("tag %q is already used on this diagram; each tag must be unique per diagram", e.Tag)
}

func (e *DuplicatePIDTagError) Unwrap() error { return ErrDuplicatePIDTag }

func (s *Store) pidTagInUse(diagramID int64, tag string, excludeID int64) (bool, error) {
	var n int
	err := s.db().QueryRow(`SELECT COUNT(*) FROM pid_components WHERE diagram_id=? AND tag=? COLLATE NOCASE AND id<>?`, diagramID, tag, excludeID).Scan(&n)
	return n > 0, err
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(strings.ToUpper(err.Error()), "UNIQUE CONSTRAINT FAILED")
}

func (s *Store) ListPIDDiagrams() ([]models.PIDDiagram, error) {
	rows, err := s.db().Query(`
SELECT d.id, d.name, d.system_area, d.location_id, d.description, d.source_kind,
       d.image_filename, d.image_original_name, d.image_content_type,
       d.svg_markup, d.canvas_json, d.width, d.height, d.created_by, d.created_at, d.updated_at,
       (SELECT COUNT(*) FROM pid_components c WHERE c.diagram_id = d.id)
FROM pid_diagrams d
ORDER BY d.name COLLATE NOCASE ASC, d.id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.PIDDiagram{}
	for rows.Next() {
		d, err := scanPIDDiagram(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) PIDDiagramByID(id int64) (models.PIDDiagram, error) {
	return scanPIDDiagram(s.db().QueryRow(`
SELECT d.id, d.name, d.system_area, d.location_id, d.description, d.source_kind,
       d.image_filename, d.image_original_name, d.image_content_type,
       d.svg_markup, d.canvas_json, d.width, d.height, d.created_by, d.created_at, d.updated_at,
       (SELECT COUNT(*) FROM pid_components c WHERE c.diagram_id = d.id)
FROM pid_diagrams d
WHERE d.id = ?`, id))
}

func (s *Store) CreatePIDDiagram(d models.PIDDiagram) (models.PIDDiagram, error) {
	name := strings.TrimSpace(d.Name)
	if name == "" {
		return d, fmt.Errorf("diagram name is required")
	}
	kind := strings.TrimSpace(d.SourceKind)
	if kind == "" {
		kind = "canvas"
	}
	if d.Width <= 0 {
		d.Width = 1200
	}
	if d.Height <= 0 {
		d.Height = 720
	}
	ts := now()
	res, err := s.db().Exec(`
INSERT INTO pid_diagrams(
  name, system_area, location_id, description, source_kind,
  image_filename, image_original_name, image_content_type,
  svg_markup, canvas_json, width, height, created_by, created_at, updated_at
) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		name, strings.TrimSpace(d.SystemArea), nullInt(d.LocationID), d.Description, kind,
		d.ImageFilename, d.ImageOriginalName, d.ImageContentType,
		d.SVGMarkup, d.CanvasJSON, d.Width, d.Height, d.CreatedBy, ts, ts,
	)
	if err != nil {
		return d, err
	}
	id, _ := res.LastInsertId()
	return s.PIDDiagramByID(id)
}

func (s *Store) UpdatePIDDiagram(d models.PIDDiagram) error {
	name := strings.TrimSpace(d.Name)
	if name == "" {
		return fmt.Errorf("diagram name is required")
	}
	if d.Width <= 0 {
		d.Width = 1200
	}
	if d.Height <= 0 {
		d.Height = 720
	}
	_, err := s.db().Exec(`
UPDATE pid_diagrams
SET name=?, system_area=?, location_id=?, description=?, source_kind=?,
    svg_markup=?, canvas_json=?, width=?, height=?, updated_at=?
WHERE id=?`,
		name, strings.TrimSpace(d.SystemArea), nullInt(d.LocationID), d.Description, d.SourceKind,
		d.SVGMarkup, d.CanvasJSON, d.Width, d.Height, now(), d.ID,
	)
	return err
}

func (s *Store) UpdatePIDDiagramImage(id int64, filename, origName, contentType, sourceKind string) error {
	if sourceKind == "" {
		sourceKind = "image"
	}
	_, err := s.db().Exec(`
UPDATE pid_diagrams
SET source_kind=?, image_filename=?, image_original_name=?, image_content_type=?, updated_at=?
WHERE id=?`,
		sourceKind, filename, origName, contentType, now(), id,
	)
	return err
}

func (s *Store) DeletePIDDiagram(id int64) error {
	_, err := s.db().Exec(`DELETE FROM pid_diagrams WHERE id=?`, id)
	return err
}

func scanPIDDiagram(scanner interface{ Scan(dest ...any) error }) (models.PIDDiagram, error) {
	var d models.PIDDiagram
	var locID sql.NullInt64
	err := scanner.Scan(
		&d.ID, &d.Name, &d.SystemArea, &locID, &d.Description, &d.SourceKind,
		&d.ImageFilename, &d.ImageOriginalName, &d.ImageContentType,
		&d.SVGMarkup, &d.CanvasJSON, &d.Width, &d.Height, &d.CreatedBy, &d.CreatedAt, &d.UpdatedAt,
		&d.ComponentCount,
	)
	if err != nil {
		return d, err
	}
	d.LocationID = scanNullInt(locID)
	if d.ImageFilename != "" {
		d.ImageURL = "/api/pid/diagrams/" + itoa64(d.ID) + "/image"
	}
	return d, nil
}

func (s *Store) ListPIDComponents(diagramID int64) ([]models.PIDComponent, error) {
	rows, err := s.db().Query(`
SELECT c.id, c.diagram_id, c.asset_id, COALESCE(a.name, ''), c.tag, c.name, c.kind,
       c.x, c.y, c.recorded_state, c.notes,
       (SELECT COUNT(*) FROM pid_component_work_orders w WHERE w.component_id = c.id),
       c.created_at, c.updated_at
FROM pid_components c
LEFT JOIN assets a ON a.id = c.asset_id
WHERE c.diagram_id = ?
ORDER BY c.tag COLLATE NOCASE ASC, c.id ASC`, diagramID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.PIDComponent{}
	for rows.Next() {
		c, err := scanPIDComponent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) PIDComponentByID(id int64) (models.PIDComponent, error) {
	return scanPIDComponent(s.db().QueryRow(`
SELECT c.id, c.diagram_id, c.asset_id, COALESCE(a.name, ''), c.tag, c.name, c.kind,
       c.x, c.y, c.recorded_state, c.notes,
       (SELECT COUNT(*) FROM pid_component_work_orders w WHERE w.component_id = c.id),
       c.created_at, c.updated_at
FROM pid_components c
LEFT JOIN assets a ON a.id = c.asset_id
WHERE c.id = ?`, id))
}

func (s *Store) CreatePIDComponent(c models.PIDComponent) (models.PIDComponent, error) {
	tag := strings.TrimSpace(c.Tag)
	if tag == "" {
		return c, fmt.Errorf("component tag is required")
	}
	name := strings.TrimSpace(c.Name)
	if name == "" {
		name = tag
	}
	kind := strings.TrimSpace(c.Kind)
	if kind == "" {
		kind = "valve"
	}
	if used, err := s.pidTagInUse(c.DiagramID, tag, 0); err != nil {
		return c, err
	} else if used {
		return c, &DuplicatePIDTagError{Tag: tag}
	}
	state := strings.TrimSpace(c.RecordedState)
	if state == "" {
		state = models.PIDStateOpen
	}
	if !models.ValidPIDRecordedState(state) {
		return c, fmt.Errorf("invalid recorded_state: %s", state)
	}
	if c.X < 0 {
		c.X = 0
	}
	if c.X > 100 {
		c.X = 100
	}
	if c.Y < 0 {
		c.Y = 0
	}
	if c.Y > 100 {
		c.Y = 100
	}
	ts := now()
	res, err := s.db().Exec(`
INSERT INTO pid_components(
  diagram_id, asset_id, tag, name, kind, x, y, recorded_state, notes, created_at, updated_at
) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		c.DiagramID, nullInt(c.AssetID), tag, name, kind, c.X, c.Y, state, c.Notes, ts, ts,
	)
	if isUniqueViolation(err) {
		return c, &DuplicatePIDTagError{Tag: tag}
	}
	if err != nil {
		return c, err
	}
	id, _ := res.LastInsertId()
	return s.PIDComponentByID(id)
}

func (s *Store) UpdatePIDComponent(c models.PIDComponent) error {
	tag := strings.TrimSpace(c.Tag)
	if tag == "" {
		return fmt.Errorf("component tag is required")
	}
	name := strings.TrimSpace(c.Name)
	if name == "" {
		name = tag
	}
	kind := strings.TrimSpace(c.Kind)
	if kind == "" {
		kind = "valve"
	}
	if c.X < 0 {
		c.X = 0
	}
	if c.X > 100 {
		c.X = 100
	}
	if c.Y < 0 {
		c.Y = 0
	}
	if c.Y > 100 {
		c.Y = 100
	}
	if used, err := s.pidTagInUse(c.DiagramID, tag, c.ID); err != nil {
		return err
	} else if used {
		return &DuplicatePIDTagError{Tag: tag}
	}
	_, err := s.db().Exec(`
UPDATE pid_components
SET asset_id=?, tag=?, name=?, kind=?, x=?, y=?, notes=?, updated_at=?
WHERE id=?`,
		nullInt(c.AssetID), tag, name, kind, c.X, c.Y, c.Notes, now(), c.ID,
	)
	if isUniqueViolation(err) {
		return &DuplicatePIDTagError{Tag: tag}
	}
	return err
}

func (s *Store) DeletePIDComponent(id int64) error {
	_, err := s.db().Exec(`DELETE FROM pid_components WHERE id=?`, id)
	return err
}

func scanPIDComponent(scanner interface{ Scan(dest ...any) error }) (models.PIDComponent, error) {
	var c models.PIDComponent
	var assetID sql.NullInt64
	err := scanner.Scan(
		&c.ID, &c.DiagramID, &assetID, &c.AssetName, &c.Tag, &c.Name, &c.Kind,
		&c.X, &c.Y, &c.RecordedState, &c.Notes, &c.WorkOrderCount,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return c, err
	}
	c.AssetID = scanNullInt(assetID)
	return c, nil
}

func (s *Store) ListPIDStateLogs(componentID int64) ([]models.PIDStateLog, error) {
	rows, err := s.db().Query(`
SELECT id, component_id, previous_state, recorded_state, changed_by, changed_at, note
FROM pid_state_logs
WHERE component_id = ?
ORDER BY changed_at DESC, id DESC`, componentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.PIDStateLog{}
	for rows.Next() {
		var l models.PIDStateLog
		if err := rows.Scan(&l.ID, &l.ComponentID, &l.PreviousState, &l.RecordedState, &l.ChangedBy, &l.ChangedAt, &l.Note); err != nil {
			return nil, err
		}
		l.Photos = []models.SitePhoto{}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		photos, err := s.photosForPIDStateLog(out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Photos = photos
	}
	return out, nil
}

func (s *Store) photosForPIDStateLog(logID int64) ([]models.SitePhoto, error) {
	rows, err := s.db().Query(`
SELECT p.id, p.filename, p.original_name, p.content_type, p.building, p.floor, p.room,
       p.asset_name, p.asset_id, p.pin_id, p.notes, p.created_at, p.updated_at
FROM pid_state_log_photos lp
JOIN site_photos p ON p.id = lp.photo_id
WHERE lp.log_id = ?
ORDER BY lp.id ASC`, logID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.SitePhoto{}
	for rows.Next() {
		p, err := scanPhoto(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) CreatePIDStateLog(componentID int64, recordedState, changedBy, changedAt, note string, photoIDs []int64) (models.PIDStateLog, error) {
	var out models.PIDStateLog
	state := strings.TrimSpace(recordedState)
	if !models.ValidPIDRecordedState(state) {
		return out, fmt.Errorf("invalid recorded_state: %s", recordedState)
	}
	if strings.TrimSpace(changedAt) == "" {
		changedAt = now()
	}
	err := s.WithTx(func(tx *Store) error {
		comp, err := tx.PIDComponentByID(componentID)
		if err != nil {
			return err
		}
		res, err := tx.db().Exec(`
INSERT INTO pid_state_logs(component_id, previous_state, recorded_state, changed_by, changed_at, note)
VALUES (?,?,?,?,?,?)`,
			componentID, comp.RecordedState, state, strings.TrimSpace(changedBy), changedAt, note,
		)
		if err != nil {
			return err
		}
		logID, _ := res.LastInsertId()
		for _, pid := range photoIDs {
			if pid <= 0 {
				continue
			}
			if _, err := tx.db().Exec(`INSERT OR IGNORE INTO pid_state_log_photos(log_id, photo_id) VALUES (?,?)`, logID, pid); err != nil {
				return err
			}
		}
		if _, err := tx.db().Exec(`UPDATE pid_components SET recorded_state=?, updated_at=? WHERE id=?`, state, now(), componentID); err != nil {
			return err
		}
		photos, err := tx.photosForPIDStateLog(logID)
		if err != nil {
			return err
		}
		out = models.PIDStateLog{
			ID:            logID,
			ComponentID:   componentID,
			PreviousState: comp.RecordedState,
			RecordedState: state,
			ChangedBy:     strings.TrimSpace(changedBy),
			ChangedAt:     changedAt,
			Note:          note,
			Photos:        photos,
		}
		return nil
	})
	return out, err
}

func (s *Store) LinkPIDWorkOrder(componentID, workOrderID int64) error {
	_, err := s.db().Exec(
		`INSERT OR IGNORE INTO pid_component_work_orders(component_id, work_order_id, created_at) VALUES (?,?,?)`,
		componentID, workOrderID, now(),
	)
	return err
}

func (s *Store) UnlinkPIDWorkOrder(componentID, workOrderID int64) error {
	_, err := s.db().Exec(
		`DELETE FROM pid_component_work_orders WHERE component_id=? AND work_order_id=?`,
		componentID, workOrderID,
	)
	return err
}

func (s *Store) ListWorkOrdersForPIDComponent(componentID int64) ([]models.WorkOrder, error) {
	rows, err := s.db().Query(`
SELECT work_order_id
FROM pid_component_work_orders
WHERE component_id = ?
ORDER BY id DESC`, componentID)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	out := []models.WorkOrder{}
	for _, id := range ids {
		wo, err := s.WorkOrderByID(id)
		if err != nil {
			continue
		}
		out = append(out, wo)
	}
	return out, nil
}

func (s *Store) ListPIDComponentsForWorkOrder(workOrderID int64) ([]models.PIDLinkedComponent, error) {
	rows, err := s.db().Query(`
SELECT c.id, c.diagram_id, d.name, c.tag, c.name, c.kind, c.recorded_state
FROM pid_component_work_orders l
JOIN pid_components c ON c.id = l.component_id
JOIN pid_diagrams d ON d.id = c.diagram_id
WHERE l.work_order_id = ?
ORDER BY d.name COLLATE NOCASE ASC, c.tag COLLATE NOCASE ASC`, workOrderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.PIDLinkedComponent{}
	for rows.Next() {
		var item models.PIDLinkedComponent
		if err := rows.Scan(&item.ComponentID, &item.DiagramID, &item.DiagramName, &item.Tag, &item.Name, &item.Kind, &item.RecordedState); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) ListAllPIDWorkOrderLinks() (map[int64][]models.PIDLinkedComponent, error) {
	rows, err := s.db().Query(`
SELECT l.work_order_id, c.id, c.diagram_id, d.name, c.tag, c.name, c.kind, c.recorded_state
FROM pid_component_work_orders l
JOIN pid_components c ON c.id = l.component_id
JOIN pid_diagrams d ON d.id = c.diagram_id
ORDER BY d.name COLLATE NOCASE ASC, c.tag COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]models.PIDLinkedComponent{}
	for rows.Next() {
		var woID int64
		var item models.PIDLinkedComponent
		if err := rows.Scan(&woID, &item.ComponentID, &item.DiagramID, &item.DiagramName, &item.Tag, &item.Name, &item.Kind, &item.RecordedState); err != nil {
			return nil, err
		}
		out[woID] = append(out[woID], item)
	}
	return out, rows.Err()
}
