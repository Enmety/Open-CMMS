package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"open-cmms/internal/models"
)

func (s *Store) ListLocations() ([]models.Location, error) {
	rows, err := s.db().Query(`SELECT id, name, kind, parent_id, notes, color, created_at, updated_at FROM locations ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Location
	for rows.Next() {
		var l models.Location
		var parent sql.NullInt64
		var notes, color sql.NullString
		if err := rows.Scan(&l.ID, &l.Name, &l.Kind, &parent, &notes, &color, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		l.ParentID = scanNullInt(parent)
		l.Notes = scanNullString(notes)
		l.Color = scanNullString(color)
		out = append(out, l)
	}
	if out == nil {
		out = []models.Location{}
	}
	return out, rows.Err()
}

func (s *Store) CreateLocation(l models.Location) (models.Location, error) {
	ts := now()
	if l.Kind == "" {
		l.Kind = "room"
	}
	res, err := s.db().Exec(`INSERT INTO locations(name, kind, parent_id, notes, color, created_at, updated_at) VALUES (?,?,?,?,?,?,?)`,
		l.Name, l.Kind, nullInt(l.ParentID), l.Notes, l.Color, ts, ts)
	if err != nil {
		return l, err
	}
	l.ID, _ = res.LastInsertId()
	l.CreatedAt, l.UpdatedAt = ts, ts
	return l, nil
}

func (s *Store) UpdateLocation(l models.Location) error {
	_, err := s.db().Exec(`UPDATE locations SET name=?, kind=?, parent_id=?, notes=?, color=?, updated_at=? WHERE id=?`,
		l.Name, l.Kind, nullInt(l.ParentID), l.Notes, l.Color, now(), l.ID)
	return err
}

func (s *Store) DeleteLocation(id int64) error {
	_, err := s.db().Exec(`DELETE FROM locations WHERE id=?`, id)
	return err
}

func (s *Store) ListVendors() ([]models.Vendor, error) {
	rows, err := s.db().Query(`SELECT id, name, contact_name, phone, email, specialties, notes, created_at, updated_at FROM vendors ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Vendor
	for rows.Next() {
		var v models.Vendor
		var contact, phone, email, specialties, notes sql.NullString
		if err := rows.Scan(&v.ID, &v.Name, &contact, &phone, &email, &specialties, &notes, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		v.ContactName = scanNullString(contact)
		v.Phone = scanNullString(phone)
		v.Email = scanNullString(email)
		v.Specialties = scanNullString(specialties)
		v.Notes = scanNullString(notes)
		out = append(out, v)
	}
	if out == nil {
		out = []models.Vendor{}
	}
	return out, rows.Err()
}

func (s *Store) CreateVendor(v models.Vendor) (models.Vendor, error) {
	ts := now()
	res, err := s.db().Exec(`INSERT INTO vendors(name, contact_name, phone, email, specialties, notes, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
		v.Name, v.ContactName, v.Phone, v.Email, v.Specialties, v.Notes, ts, ts)
	if err != nil {
		return v, err
	}
	v.ID, _ = res.LastInsertId()
	v.CreatedAt, v.UpdatedAt = ts, ts
	return v, nil
}

func (s *Store) UpdateVendor(v models.Vendor) error {
	_, err := s.db().Exec(`UPDATE vendors SET name=?, contact_name=?, phone=?, email=?, specialties=?, notes=?, updated_at=? WHERE id=?`,
		v.Name, v.ContactName, v.Phone, v.Email, v.Specialties, v.Notes, now(), v.ID)
	return err
}

func scanAsset(scanner interface{ Scan(dest ...any) error }) (models.Asset, error) {
	var a models.Asset
	var parent, loc sql.NullInt64
	var mac, ip, serial, license, notes, layout, extSrc, extID sql.NullString
	var custom string
	err := scanner.Scan(&a.ID, &a.Name, &a.Kind, &parent, &loc, &a.Status, &mac, &ip, &serial, &license, &custom, &layout, &extSrc, &extID, &notes, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return a, err
	}
	a.ParentAssetID = scanNullInt(parent)
	a.LocationID = scanNullInt(loc)
	a.MAC = scanNullString(mac)
	a.IP = scanNullString(ip)
	a.Serial = scanNullString(serial)
	a.LicenseInfo = scanNullString(license)
	a.ExternalSource = scanNullString(extSrc)
	a.ExternalID = scanNullString(extID)
	a.Notes = scanNullString(notes)
	a.CustomFields = jsonMap(custom)
	a.FixtureLayout = jsonAny(scanNullString(layout))
	return a, nil
}

const assetCols = `id, name, kind, parent_asset_id, location_id, status, mac, ip, serial, license_info, custom_fields, fixture_layout, external_source, external_id, notes, created_at, updated_at`

func (s *Store) ListAssets() ([]models.Asset, error) {
	rows, err := s.db().Query(`SELECT ` + assetCols + ` FROM assets ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Asset
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if out == nil {
		out = []models.Asset{}
	}
	return out, rows.Err()
}

func (s *Store) AssetByID(id int64) (models.Asset, error) {
	return scanAsset(s.db().QueryRow(`SELECT `+assetCols+` FROM assets WHERE id=?`, id))
}

func (s *Store) CreateAsset(a models.Asset) (models.Asset, error) {
	ts := now()
	if a.Kind == "" {
		a.Kind = "equipment"
	}
	if a.Status == "" {
		a.Status = "operational"
	}
	if a.CustomFields == nil {
		a.CustomFields = map[string]any{}
	}
	layout := ""
	if a.FixtureLayout != nil {
		layout = mustJSON(a.FixtureLayout)
	}
	res, err := s.db().Exec(`INSERT INTO assets(name, kind, parent_asset_id, location_id, status, mac, ip, serial, license_info, custom_fields, fixture_layout, external_source, external_id, notes, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.Name, a.Kind, nullInt(a.ParentAssetID), nullInt(a.LocationID), a.Status, a.MAC, a.IP, a.Serial, a.LicenseInfo, mustJSON(a.CustomFields), nullIfEmpty(layout), a.ExternalSource, a.ExternalID, a.Notes, ts, ts)
	if err != nil {
		return a, err
	}
	id, _ := res.LastInsertId()
	return s.AssetByID(id)
}

func (s *Store) UpdateAsset(a models.Asset) error {
	layout := ""
	if a.FixtureLayout != nil {
		layout = mustJSON(a.FixtureLayout)
	}
	_, err := s.db().Exec(`UPDATE assets SET name=?, kind=?, parent_asset_id=?, location_id=?, status=?, mac=?, ip=?, serial=?, license_info=?, custom_fields=?, fixture_layout=?, external_source=?, external_id=?, notes=?, updated_at=? WHERE id=?`,
		a.Name, a.Kind, nullInt(a.ParentAssetID), nullInt(a.LocationID), a.Status, a.MAC, a.IP, a.Serial, a.LicenseInfo, mustJSON(a.CustomFields), nullIfEmpty(layout), a.ExternalSource, a.ExternalID, a.Notes, now(), a.ID)
	return err
}

func (s *Store) FindAssetByExternal(source, externalID string) (models.Asset, error) {
	return scanAsset(s.db().QueryRow(`SELECT `+assetCols+` FROM assets WHERE external_source=? AND external_id=?`, source, externalID))
}

func (s *Store) FindAssetByMAC(mac string) (models.Asset, error) {
	return scanAsset(s.db().QueryRow(`SELECT `+assetCols+` FROM assets WHERE LOWER(mac)=LOWER(?) AND mac != ''`, strings.TrimSpace(mac)))
}

func (s *Store) SetAssetStatus(id int64, status string) error {
	_, err := s.db().Exec(`UPDATE assets SET status=?, updated_at=? WHERE id=?`, status, now(), id)
	return err
}

func (s *Store) FindOpenWorkOrderForAssetTag(assetID int64, tag string) (*models.WorkOrder, error) {
	like := "%" + tag + "%"
	w, err := scanWO(s.db().QueryRow(`SELECT `+woCols+` FROM work_orders WHERE asset_id=? AND status != 'done' AND (title LIKE ? OR description LIKE ?) ORDER BY id DESC LIMIT 1`, assetID, like, like))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (s *Store) DeleteAsset(id int64) error {
	_, err := s.db().Exec(`DELETE FROM assets WHERE id=?`, id)
	return err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func scanWO(scanner interface{ Scan(dest ...any) error }) (models.WorkOrder, error) {
	var w models.WorkOrder
	var asset, loc, assignee, pm sql.NullInt64
	var desc, inspectNotes, due, closed sql.NullString
	var isPM, inspect int
	var custom string
	err := scanner.Scan(&w.ID, &w.Number, &w.Title, &desc, &asset, &loc, &w.Priority, &w.Status, &assignee, &w.LaborHours, &w.Cost, &isPM, &pm, &inspect, &inspectNotes, &custom, &due, &w.CreatedAt, &w.UpdatedAt, &closed)
	if err != nil {
		return w, err
	}
	w.Description = scanNullString(desc)
	w.AssetID = scanNullInt(asset)
	w.LocationID = scanNullInt(loc)
	w.AssigneeID = scanNullInt(assignee)
	w.PMScheduleID = scanNullInt(pm)
	w.IsPM = asBool(isPM)
	w.InspectFirst = asBool(inspect)
	w.InspectionNotes = scanNullString(inspectNotes)
	w.CustomFields = jsonMap(custom)
	w.DueAt = scanNullString(due)
	w.ClosedAt = scanNullString(closed)
	return w, nil
}

const woCols = `id, number, title, description, asset_id, location_id, priority, status, assignee_id, labor_hours, cost, is_pm, pm_schedule_id, inspect_first, inspection_notes, custom_fields, due_at, created_at, updated_at, closed_at`

func (s *Store) ListWorkOrders() ([]models.WorkOrder, error) {
	rows, err := s.db().Query(`SELECT ` + woCols + ` FROM work_orders ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.WorkOrder
	for rows.Next() {
		w, err := scanWO(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	if out == nil {
		out = []models.WorkOrder{}
	}
	return out, rows.Err()
}

func (s *Store) WorkOrderByID(id int64) (models.WorkOrder, error) {
	return scanWO(s.db().QueryRow(`SELECT `+woCols+` FROM work_orders WHERE id=?`, id))
}

func (s *Store) NextWONumber() (string, error) {
	var n int
	if err := s.db().QueryRow(`SELECT COUNT(*) FROM work_orders`).Scan(&n); err != nil {
		return "", err
	}
	return fmt.Sprintf("WO-%d", 1001+n), nil
}

// nextWONumberTx returns the next WO number from the highest existing number
// (not the row count, which repeats numbers after a wipe/restore or import).
func (s *Store) nextWONumberTx() (string, error) {
	var maxN sql.NullInt64
	if err := s.db().QueryRow("SELECT MAX(CAST(SUBSTR(number, 4) AS INTEGER)) FROM work_orders WHERE number LIKE 'WO-%'").Scan(&maxN); err != nil {
		return "", err
	}
	n := 1000
	if maxN.Valid && int(maxN.Int64) > n {
		n = int(maxN.Int64)
	}
	return fmt.Sprintf("WO-%d", n+1), nil
}

func (s *Store) CreateWorkOrder(w models.WorkOrder) (models.WorkOrder, error) {
	if s.tx == nil {
		// Allocate the number and insert in one transaction so concurrent creates
		// cannot pick the same number (UNIQUE constraint failed: work_orders.number).
		var out models.WorkOrder
		err := s.WithTx(func(tx *Store) error {
			var err error
			out, err = tx.CreateWorkOrder(w)
			return err
		})
		return out, err
	}
	ts := now()
	if w.CreatedAt != "" {
		ts = w.CreatedAt
	}
	if w.Number == "" {
		num, err := s.nextWONumberTx()
		if err != nil {
			return w, err
		}
		w.Number = num
	}
	if w.Priority == "" {
		w.Priority = "normal"
	}
	if w.Status == "" {
		w.Status = "open"
	}
	if w.CustomFields == nil {
		w.CustomFields = map[string]any{}
	}
	res, err := s.db().Exec(`INSERT INTO work_orders(number, title, description, asset_id, location_id, priority, status, assignee_id, labor_hours, cost, is_pm, pm_schedule_id, inspect_first, inspection_notes, custom_fields, due_at, created_at, updated_at, closed_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		w.Number, w.Title, w.Description, nullInt(w.AssetID), nullInt(w.LocationID), w.Priority, w.Status, nullInt(w.AssigneeID), w.LaborHours, w.Cost, boolInt(w.IsPM), nullInt(w.PMScheduleID), boolInt(w.InspectFirst), w.InspectionNotes, mustJSON(w.CustomFields), nullIfEmpty(w.DueAt), ts, ts, nullIfEmpty(w.ClosedAt))
	if err != nil {
		return w, err
	}
	id, _ := res.LastInsertId()
	return s.WorkOrderByID(id)
}

func (s *Store) UpdateWorkOrder(w models.WorkOrder) error {
	closed := w.ClosedAt
	if w.Status == "done" && closed == "" {
		closed = now()
	}
	if w.Status != "done" {
		closed = ""
	}
	_, err := s.db().Exec(`UPDATE work_orders SET title=?, description=?, asset_id=?, location_id=?, priority=?, status=?, assignee_id=?, labor_hours=?, cost=?, is_pm=?, pm_schedule_id=?, inspect_first=?, inspection_notes=?, custom_fields=?, due_at=?, updated_at=?, closed_at=? WHERE id=?`,
		w.Title, w.Description, nullInt(w.AssetID), nullInt(w.LocationID), w.Priority, w.Status, nullInt(w.AssigneeID), w.LaborHours, w.Cost, boolInt(w.IsPM), nullInt(w.PMScheduleID), boolInt(w.InspectFirst), w.InspectionNotes, mustJSON(w.CustomFields), nullIfEmpty(w.DueAt), now(), nullIfEmpty(closed), w.ID)
	return err
}

func scanPM(scanner interface{ Scan(dest ...any) error }) (models.PMSchedule, error) {
	var p models.PMSchedule
	var asset, loc sql.NullInt64
	var wear, last sql.NullString
	var inspect, approved int
	var checklist string
	err := scanner.Scan(&p.ID, &p.Name, &asset, &loc, &inspect, &p.IntervalDays, &wear, &p.NextDue, &last, &checklist, &approved, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return p, err
	}
	p.AssetID = scanNullInt(asset)
	p.LocationID = scanNullInt(loc)
	p.InspectFirst = asBool(inspect)
	p.WearNotes = scanNullString(wear)
	p.LastInspected = scanNullString(last)
	p.Checklist = jsonList(checklist)
	p.Approved = asBool(approved)
	return p, nil
}

const pmCols = `id, name, asset_id, location_id, inspect_first, interval_days, wear_notes, next_due, last_inspected, checklist, approved, created_at, updated_at`

func (s *Store) ListPMSchedules() ([]models.PMSchedule, error) {
	rows, err := s.db().Query(`SELECT ` + pmCols + ` FROM pm_schedules ORDER BY next_due`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.PMSchedule
	for rows.Next() {
		p, err := scanPM(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if out == nil {
		out = []models.PMSchedule{}
	}
	return out, rows.Err()
}

func (s *Store) PMByID(id int64) (models.PMSchedule, error) {
	return scanPM(s.db().QueryRow(`SELECT `+pmCols+` FROM pm_schedules WHERE id=?`, id))
}

func (s *Store) CreatePM(p models.PMSchedule) (models.PMSchedule, error) {
	ts := now()
	if p.IntervalDays <= 0 {
		p.IntervalDays = 30
	}
	if p.NextDue == "" {
		p.NextDue = time.Now().UTC().AddDate(0, 0, p.IntervalDays).Format("2006-01-02")
	}
	if !p.InspectFirst {
		p.InspectFirst = true
	}
	res, err := s.db().Exec(`INSERT INTO pm_schedules(name, asset_id, location_id, inspect_first, interval_days, wear_notes, next_due, last_inspected, checklist, approved, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.Name, nullInt(p.AssetID), nullInt(p.LocationID), boolInt(p.InspectFirst), p.IntervalDays, p.WearNotes, p.NextDue, nullIfEmpty(p.LastInspected), mustJSONList(p.Checklist), boolInt(p.Approved), ts, ts)
	if err != nil {
		return p, err
	}
	id, _ := res.LastInsertId()
	return s.PMByID(id)
}

func (s *Store) UpdatePM(p models.PMSchedule) error {
	_, err := s.db().Exec(`UPDATE pm_schedules SET name=?, asset_id=?, location_id=?, inspect_first=?, interval_days=?, wear_notes=?, next_due=?, last_inspected=?, checklist=?, approved=?, updated_at=? WHERE id=?`,
		p.Name, nullInt(p.AssetID), nullInt(p.LocationID), boolInt(p.InspectFirst), p.IntervalDays, p.WearNotes, p.NextDue, nullIfEmpty(p.LastInspected), mustJSONList(p.Checklist), boolInt(p.Approved), now(), p.ID)
	return err
}

func (s *Store) ListParts() ([]models.Part, error) {
	rows, err := s.db().Query(`SELECT id, name, sku, vendor_id, qty_on_hand, unit_cost, reorder_level, manufacturer_life_days, notes, created_at, updated_at FROM parts ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Part
	for rows.Next() {
		var p models.Part
		var sku, notes sql.NullString
		var vendor sql.NullInt64
		var life sql.NullInt64
		if err := rows.Scan(&p.ID, &p.Name, &sku, &vendor, &p.QtyOnHand, &p.UnitCost, &p.ReorderLevel, &life, &notes, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.SKU = scanNullString(sku)
		p.VendorID = scanNullInt(vendor)
		p.Notes = scanNullString(notes)
		if life.Valid {
			v := int(life.Int64)
			p.ManufacturerLifeDays = &v
		}
		out = append(out, p)
	}
	if out == nil {
		out = []models.Part{}
	}
	return out, rows.Err()
}

func (s *Store) CreatePart(p models.Part) (models.Part, error) {
	ts := now()
	var life any
	if p.ManufacturerLifeDays != nil {
		life = *p.ManufacturerLifeDays
	}
	res, err := s.db().Exec(`INSERT INTO parts(name, sku, vendor_id, qty_on_hand, unit_cost, reorder_level, manufacturer_life_days, notes, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		p.Name, p.SKU, nullInt(p.VendorID), p.QtyOnHand, p.UnitCost, p.ReorderLevel, life, p.Notes, ts, ts)
	if err != nil {
		return p, err
	}
	p.ID, _ = res.LastInsertId()
	p.CreatedAt, p.UpdatedAt = ts, ts
	return p, nil
}

func (s *Store) UpdatePart(p models.Part) error {
	var life any
	if p.ManufacturerLifeDays != nil {
		life = *p.ManufacturerLifeDays
	}
	_, err := s.db().Exec(`UPDATE parts SET name=?, sku=?, vendor_id=?, qty_on_hand=?, unit_cost=?, reorder_level=?, manufacturer_life_days=?, notes=?, updated_at=? WHERE id=?`,
		p.Name, p.SKU, nullInt(p.VendorID), p.QtyOnHand, p.UnitCost, p.ReorderLevel, life, p.Notes, now(), p.ID)
	return err
}

func (s *Store) ListPartUsages() ([]models.PartUsage, error) {
	rows, err := s.db().Query(`SELECT id, part_id, work_order_id, asset_id, qty, installed_at, removed_at, actual_life_days, notes, created_at FROM part_usages ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.PartUsage
	for rows.Next() {
		var u models.PartUsage
		var wo, asset sql.NullInt64
		var installed, removed, notes sql.NullString
		var life sql.NullInt64
		if err := rows.Scan(&u.ID, &u.PartID, &wo, &asset, &u.Qty, &installed, &removed, &life, &notes, &u.CreatedAt); err != nil {
			return nil, err
		}
		u.WorkOrderID = scanNullInt(wo)
		u.AssetID = scanNullInt(asset)
		u.InstalledAt = scanNullString(installed)
		u.RemovedAt = scanNullString(removed)
		u.Notes = scanNullString(notes)
		if life.Valid {
			v := int(life.Int64)
			u.ActualLifeDays = &v
		}
		out = append(out, u)
	}
	if out == nil {
		out = []models.PartUsage{}
	}
	return out, rows.Err()
}

func (s *Store) CreatePartUsage(u models.PartUsage) (models.PartUsage, error) {
	ts := now()
	var life any
	if u.ActualLifeDays != nil {
		life = *u.ActualLifeDays
	}
	created := ts
	if u.CreatedAt != "" {
		created = u.CreatedAt
	}
	res, err := s.db().Exec(`INSERT INTO part_usages(part_id, work_order_id, asset_id, qty, installed_at, removed_at, actual_life_days, notes, created_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		u.PartID, nullInt(u.WorkOrderID), nullInt(u.AssetID), u.Qty, nullIfEmpty(u.InstalledAt), nullIfEmpty(u.RemovedAt), life, u.Notes, created)
	if err != nil {
		return u, err
	}
	u.ID, _ = res.LastInsertId()
	if u.CreatedAt == "" {
		u.CreatedAt = ts
	}
	_, _ = s.db().Exec(`UPDATE parts SET qty_on_hand = qty_on_hand - ?, updated_at=? WHERE id=?`, u.Qty, ts, u.PartID)
	return u, nil
}

func (s *Store) ListCustomFieldDefs(entity string) ([]models.CustomFieldDef, error) {
	q := `SELECT id, entity, field_key, label, field_type, hidden, sort_order, category FROM custom_field_defs`
	args := []any{}
	if entity != "" {
		q += ` WHERE entity=?`
		args = append(args, entity)
	}
	q += ` ORDER BY entity, sort_order, id`
	rows, err := s.db().Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.CustomFieldDef
	for rows.Next() {
		var d models.CustomFieldDef
		var hidden int
		var category sql.NullString
		if err := rows.Scan(&d.ID, &d.Entity, &d.FieldKey, &d.Label, &d.FieldType, &hidden, &d.SortOrder, &category); err != nil {
			return nil, err
		}
		d.Hidden = asBool(hidden)
		d.Category = scanNullString(category)
		out = append(out, d)
	}
	if out == nil {
		out = []models.CustomFieldDef{}
	}
	return out, rows.Err()
}

// ErrDuplicateCustomField is returned when a custom field key already exists for the entity.
var ErrDuplicateCustomField = errors.New("custom field already exists")

func (s *Store) CreateCustomFieldDef(d models.CustomFieldDef) (models.CustomFieldDef, error) {
	if d.FieldKey == "" {
		d.FieldKey = slugKey(d.Label)
	}
	existing, err := s.ListCustomFieldDefs(d.Entity)
	if err != nil {
		return d, err
	}
	for _, e := range existing {
		if strings.EqualFold(e.FieldKey, d.FieldKey) {
			return d, fmt.Errorf("%w: A field named %q already exists", ErrDuplicateCustomField, d.Label)
		}
	}
	if d.FieldType == "" {
		d.FieldType = "text"
	}
	if d.Category == "" {
		d.Category = "all"
	}
	res, err := s.db().Exec(`INSERT INTO custom_field_defs(entity, field_key, label, field_type, hidden, sort_order, category) VALUES (?,?,?,?,?,?,?)`,
		d.Entity, d.FieldKey, d.Label, d.FieldType, boolInt(d.Hidden), d.SortOrder, d.Category)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return d, fmt.Errorf("%w: A field named %q already exists", ErrDuplicateCustomField, d.Label)
		}
		return d, err
	}
	d.ID, _ = res.LastInsertId()
	return d, nil
}

func (s *Store) UpdateCustomFieldDef(d models.CustomFieldDef) error {
	_, err := s.db().Exec(`UPDATE custom_field_defs SET label=?, field_type=?, hidden=?, sort_order=?, category=? WHERE id=?`,
		d.Label, d.FieldType, boolInt(d.Hidden), d.SortOrder, d.Category, d.ID)
	return err
}

func (s *Store) ReorderCustomFields(entity string, ids []int64) error {
	return s.WithTx(func(tx *Store) error {
		for i, id := range ids {
			if _, err := tx.db().Exec(`UPDATE custom_field_defs SET sort_order=? WHERE id=? AND entity=?`, i, id, entity); err != nil {
				return err
			}
		}
		return nil
	})
}
