package store

import (
	"database/sql"
	"fmt"
	"strings"

	"open-cmms/internal/models"
)

const lotoListSelect = `
SELECT l.id, l.asset_id, COALESCE(a.name, ''), l.title, l.notes, l.created_by, l.created_at, l.updated_at,
       (SELECT COUNT(*) FROM loto_points p WHERE p.list_id = l.id),
       (SELECT COUNT(*) FROM loto_points p WHERE p.list_id = l.id AND p.lock_state <> 'unlocked')
FROM loto_lists l
LEFT JOIN assets a ON a.id = l.asset_id`

func scanLOTOList(sc interface{ Scan(dest ...any) error }) (models.LOTOList, error) {
	var l models.LOTOList
	err := sc.Scan(&l.ID, &l.AssetID, &l.AssetName, &l.Title, &l.Notes, &l.CreatedBy, &l.CreatedAt, &l.UpdatedAt, &l.PointCount, &l.LockedCount)
	return l, err
}

// ListLOTOLists lists manual LOTO lists, optionally filtered by asset (assetID <= 0 means all).
func (s *Store) ListLOTOLists(assetID int64) ([]models.LOTOList, error) {
	q := lotoListSelect
	args := []any{}
	if assetID > 0 {
		q += ` WHERE l.asset_id = ?`
		args = append(args, assetID)
	}
	q += ` ORDER BY l.updated_at DESC, l.id DESC`
	rows, err := s.db().Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.LOTOList{}
	for rows.Next() {
		l, err := scanLOTOList(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) LOTOListByID(id int64) (models.LOTOList, error) {
	return scanLOTOList(s.db().QueryRow(lotoListSelect+` WHERE l.id = ?`, id))
}

func (s *Store) CreateLOTOList(l models.LOTOList) (models.LOTOList, error) {
	if l.AssetID <= 0 {
		return l, fmt.Errorf("asset_id is required: a LOTO list belongs to one piece of equipment")
	}
	if _, err := s.AssetByID(l.AssetID); err != nil {
		return l, fmt.Errorf("asset not found")
	}
	title := strings.TrimSpace(l.Title)
	if title == "" {
		if a, err := s.AssetByID(l.AssetID); err == nil {
			title = "LOTO list for " + a.Name
		} else {
			title = "LOTO list"
		}
	}
	ts := now()
	res, err := s.db().Exec(`INSERT INTO loto_lists(asset_id, title, notes, created_by, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		l.AssetID, title, strings.TrimSpace(l.Notes), strings.TrimSpace(l.CreatedBy), ts, ts)
	if err != nil {
		return l, err
	}
	id, _ := res.LastInsertId()
	return s.LOTOListByID(id)
}

func (s *Store) UpdateLOTOList(l models.LOTOList) error {
	title := strings.TrimSpace(l.Title)
	if title == "" {
		return fmt.Errorf("title is required")
	}
	_, err := s.db().Exec(`UPDATE loto_lists SET title=?, notes=?, updated_at=? WHERE id=?`, title, strings.TrimSpace(l.Notes), now(), l.ID)
	return err
}

func (s *Store) DeleteLOTOList(id int64) error {
	_, err := s.db().Exec(`DELETE FROM loto_lists WHERE id=?`, id)
	return err
}

const lotoPointSelect = `
SELECT p.id, p.list_id, p.component_id, c.diagram_id, COALESCE(d.name, ''),
       CASE WHEN p.component_id IS NOT NULL AND c.tag IS NOT NULL THEN c.tag ELSE p.tag END,
       p.label, p.lock_state, p.lock_number, p.recorded_by, p.recorded_at, p.note, p.created_at, p.updated_at
FROM loto_points p
LEFT JOIN pid_components c ON c.id = p.component_id
LEFT JOIN pid_diagrams d ON d.id = c.diagram_id`

func scanLOTOPoint(sc interface{ Scan(dest ...any) error }) (models.LOTOPoint, error) {
	var p models.LOTOPoint
	var compID, diagID sql.NullInt64
	err := sc.Scan(&p.ID, &p.ListID, &compID, &diagID, &p.DiagramName, &p.Tag, &p.Label, &p.LockState, &p.LockNumber, &p.RecordedBy, &p.RecordedAt, &p.Note, &p.CreatedAt, &p.UpdatedAt)
	p.ComponentID = scanNullInt(compID)
	p.DiagramID = scanNullInt(diagID)
	return p, err
}

func (s *Store) ListLOTOPoints(listID int64) ([]models.LOTOPoint, error) {
	rows, err := s.db().Query(lotoPointSelect+` WHERE p.list_id = ? ORDER BY p.id ASC`, listID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.LOTOPoint{}
	for rows.Next() {
		p, err := scanLOTOPoint(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) LOTOPointByID(id int64) (models.LOTOPoint, error) {
	return scanLOTOPoint(s.db().QueryRow(lotoPointSelect+` WHERE p.id = ?`, id))
}

// AddLOTOPoint adds an isolation point the technician picked by hand and writes the first history entry.
func (s *Store) AddLOTOPoint(p models.LOTOPoint, photoIDs []int64) (models.LOTOPoint, error) {
	var out models.LOTOPoint
	if _, err := s.LOTOListByID(p.ListID); err != nil {
		return out, fmt.Errorf("LOTO list not found")
	}
	state := strings.TrimSpace(p.LockState)
	if state == "" {
		state = models.LOTOStateUnlocked
	}
	if !models.ValidLOTOLockState(state) {
		return out, fmt.Errorf("invalid lock_state: %s (use unlocked, locked, or verified_zero_energy)", p.LockState)
	}
	tag := strings.TrimSpace(p.Tag)
	label := strings.TrimSpace(p.Label)
	if p.ComponentID != nil {
		comp, err := s.PIDComponentByID(*p.ComponentID)
		if err != nil {
			return out, fmt.Errorf("P&ID component not found")
		}
		tag = comp.Tag
		if label == "" {
			label = comp.Name
		}
		var n int
		if err := s.db().QueryRow(`SELECT COUNT(*) FROM loto_points WHERE list_id=? AND component_id=?`, p.ListID, comp.ID).Scan(&n); err != nil {
			return out, err
		}
		if n > 0 {
			return out, fmt.Errorf("%s is already on this LOTO list", comp.Tag)
		}
	} else if label == "" && tag == "" {
		return out, fmt.Errorf("pick a P&ID component or enter a free-text isolation point")
	}
	recordedAt := strings.TrimSpace(p.RecordedAt)
	if recordedAt == "" {
		recordedAt = now()
	}
	err := s.WithTx(func(tx *Store) error {
		ts := now()
		res, err := tx.db().Exec(`
INSERT INTO loto_points(list_id, component_id, tag, label, lock_state, lock_number, recorded_by, recorded_at, note, created_at, updated_at)
VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
			p.ListID, nullInt(p.ComponentID), tag, label, state, strings.TrimSpace(p.LockNumber), strings.TrimSpace(p.RecordedBy), recordedAt, strings.TrimSpace(p.Note), ts, ts)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		logRes, err := tx.db().Exec(`
INSERT INTO loto_point_logs(point_id, previous_lock_state, lock_state, lock_number, changed_by, changed_at, note)
VALUES (?,?,?,?,?,?,?)`, id, "", state, strings.TrimSpace(p.LockNumber), strings.TrimSpace(p.RecordedBy), recordedAt, strings.TrimSpace(p.Note))
		if err != nil {
			return err
		}
		logID, _ := logRes.LastInsertId()
		if err := tx.attachLOTOLogPhotos(logID, photoIDs); err != nil {
			return err
		}
		if _, err := tx.db().Exec(`UPDATE loto_lists SET updated_at=? WHERE id=?`, ts, p.ListID); err != nil {
			return err
		}
		out, err = tx.LOTOPointByID(id)
		return err
	})
	return out, err
}

// RecordLOTOPointChange appends a history entry and updates the point's current lock record.
func (s *Store) RecordLOTOPointChange(pointID int64, lockState, lockNumber, changedBy, changedAt, note string, photoIDs []int64) (models.LOTOPointLog, error) {
	var out models.LOTOPointLog
	state := strings.TrimSpace(lockState)
	if !models.ValidLOTOLockState(state) {
		return out, fmt.Errorf("invalid lock_state: %s (use unlocked, locked, or verified_zero_energy)", lockState)
	}
	if strings.TrimSpace(changedAt) == "" {
		changedAt = now()
	}
	err := s.WithTx(func(tx *Store) error {
		pt, err := tx.LOTOPointByID(pointID)
		if err != nil {
			return fmt.Errorf("LOTO point not found")
		}
		res, err := tx.db().Exec(`
INSERT INTO loto_point_logs(point_id, previous_lock_state, lock_state, lock_number, changed_by, changed_at, note)
VALUES (?,?,?,?,?,?,?)`, pointID, pt.LockState, state, strings.TrimSpace(lockNumber), strings.TrimSpace(changedBy), changedAt, strings.TrimSpace(note))
		if err != nil {
			return err
		}
		logID, _ := res.LastInsertId()
		if err := tx.attachLOTOLogPhotos(logID, photoIDs); err != nil {
			return err
		}
		if _, err := tx.db().Exec(`
UPDATE loto_points SET lock_state=?, lock_number=?, recorded_by=?, recorded_at=?, note=?, updated_at=? WHERE id=?`,
			state, strings.TrimSpace(lockNumber), strings.TrimSpace(changedBy), changedAt, strings.TrimSpace(note), now(), pointID); err != nil {
			return err
		}
		if _, err := tx.db().Exec(`UPDATE loto_lists SET updated_at=? WHERE id=?`, now(), pt.ListID); err != nil {
			return err
		}
		out = models.LOTOPointLog{
			ID: logID, PointID: pointID, PointTag: pt.Tag, PointLabel: pt.Label,
			PreviousLockState: pt.LockState, LockState: state, LockNumber: strings.TrimSpace(lockNumber),
			ChangedBy: strings.TrimSpace(changedBy), ChangedAt: changedAt, Note: strings.TrimSpace(note),
		}
		out.Photos, err = tx.photosForLOTOLog(logID)
		return err
	})
	return out, err
}

func (s *Store) attachLOTOLogPhotos(logID int64, photoIDs []int64) error {
	for _, pid := range photoIDs {
		if pid <= 0 {
			continue
		}
		if _, err := s.db().Exec(`INSERT OR IGNORE INTO loto_point_log_photos(log_id, photo_id) VALUES (?,?)`, logID, pid); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) photosForLOTOLog(logID int64) ([]models.SitePhoto, error) {
	rows, err := s.db().Query(`
SELECT p.id, p.filename, p.original_name, p.content_type, p.building, p.floor, p.room,
       p.asset_name, p.asset_id, p.pin_id, p.notes, p.created_at, p.updated_at
FROM loto_point_log_photos lp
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

// ListLOTOLogs returns the history of every point on a list, newest first.
func (s *Store) ListLOTOLogs(listID int64) ([]models.LOTOPointLog, error) {
	rows, err := s.db().Query(`
SELECT g.id, g.point_id,
       CASE WHEN p.component_id IS NOT NULL AND c.tag IS NOT NULL THEN c.tag ELSE p.tag END,
       p.label, g.previous_lock_state, g.lock_state, g.lock_number, g.changed_by, g.changed_at, g.note
FROM loto_point_logs g
JOIN loto_points p ON p.id = g.point_id
LEFT JOIN pid_components c ON c.id = p.component_id
WHERE p.list_id = ?
ORDER BY g.changed_at DESC, g.id DESC`, listID)
	if err != nil {
		return nil, err
	}
	out := []models.LOTOPointLog{}
	for rows.Next() {
		var g models.LOTOPointLog
		if err := rows.Scan(&g.ID, &g.PointID, &g.PointTag, &g.PointLabel, &g.PreviousLockState, &g.LockState, &g.LockNumber, &g.ChangedBy, &g.ChangedAt, &g.Note); err != nil {
			rows.Close()
			return nil, err
		}
		g.Photos = []models.SitePhoto{}
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for i := range out {
		photos, err := s.photosForLOTOLog(out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Photos = photos
	}
	return out, nil
}

// DeleteLOTOPoint removes a point. Its removal is not kept in history because the history rows cascade.
func (s *Store) DeleteLOTOPoint(id int64) error {
	_, err := s.db().Exec(`DELETE FROM loto_points WHERE id=?`, id)
	return err
}

func (s *Store) LinkLOTOWorkOrder(listID, workOrderID int64) error {
	if _, err := s.LOTOListByID(listID); err != nil {
		return fmt.Errorf("LOTO list not found")
	}
	if _, err := s.WorkOrderByID(workOrderID); err != nil {
		return fmt.Errorf("work order not found")
	}
	_, err := s.db().Exec(`INSERT OR IGNORE INTO loto_list_work_orders(list_id, work_order_id, created_at) VALUES (?,?,?)`, listID, workOrderID, now())
	return err
}

func (s *Store) UnlinkLOTOWorkOrder(listID, workOrderID int64) error {
	_, err := s.db().Exec(`DELETE FROM loto_list_work_orders WHERE list_id=? AND work_order_id=?`, listID, workOrderID)
	return err
}

func (s *Store) ListWorkOrdersForLOTOList(listID int64) ([]models.WorkOrder, error) {
	rows, err := s.db().Query(`SELECT work_order_id FROM loto_list_work_orders WHERE list_id=? ORDER BY id DESC`, listID)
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
	rows.Close()
	out := []models.WorkOrder{}
	for _, id := range ids {
		if wo, err := s.WorkOrderByID(id); err == nil {
			out = append(out, wo)
		}
	}
	return out, nil
}

const lotoLinkedSelect = `
SELECT w.work_order_id, l.id, l.asset_id, COALESCE(a.name, ''), l.title,
       (SELECT COUNT(*) FROM loto_points p WHERE p.list_id = l.id)
FROM loto_list_work_orders w
JOIN loto_lists l ON l.id = w.list_id
LEFT JOIN assets a ON a.id = l.asset_id`

func (s *Store) ListLOTOListsForWorkOrder(workOrderID int64) ([]models.LOTOLinkedList, error) {
	rows, err := s.db().Query(lotoLinkedSelect+` WHERE w.work_order_id = ? ORDER BY l.title COLLATE NOCASE ASC`, workOrderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.LOTOLinkedList{}
	for rows.Next() {
		var it models.LOTOLinkedList
		var wo int64
		if err := rows.Scan(&wo, &it.ListID, &it.AssetID, &it.AssetName, &it.Title, &it.PointCount); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) ListAllLOTOWorkOrderLinks() (map[int64][]models.LOTOLinkedList, error) {
	rows, err := s.db().Query(lotoLinkedSelect + ` ORDER BY l.title COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]models.LOTOLinkedList{}
	for rows.Next() {
		var it models.LOTOLinkedList
		var wo int64
		if err := rows.Scan(&wo, &it.ListID, &it.AssetID, &it.AssetName, &it.Title, &it.PointCount); err != nil {
			return nil, err
		}
		out[wo] = append(out[wo], it)
	}
	return out, rows.Err()
}

func (s *Store) LOTOListDetail(id int64) (models.LOTOListDetail, error) {
	var d models.LOTOListDetail
	l, err := s.LOTOListByID(id)
	if err != nil {
		return d, err
	}
	pts, err := s.ListLOTOPoints(id)
	if err != nil {
		return d, err
	}
	logs, err := s.ListLOTOLogs(id)
	if err != nil {
		return d, err
	}
	wos, err := s.ListWorkOrdersForLOTOList(id)
	if err != nil {
		return d, err
	}
	return models.LOTOListDetail{List: l, Points: pts, Logs: logs, WorkOrders: wos, Notice: models.LOTOManualNotice}, nil
}
