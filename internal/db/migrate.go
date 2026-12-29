package db

import (
	"database/sql"
	"fmt"
	"time"
)

const schemaV1 = `
CREATE TABLE IF NOT EXISTS schema_migrations (
  version INTEGER PRIMARY KEY,
  applied_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL CHECK(role IN ('Admin','Tech','Viewer')),
  perm_view_assets INTEGER NOT NULL DEFAULT 1,
  perm_edit_custom_fields INTEGER NOT NULL DEFAULT 0,
  perm_manage_work_orders INTEGER NOT NULL DEFAULT 0,
  perm_approve_pms INTEGER NOT NULL DEFAULT 0,
  perm_export_reports INTEGER NOT NULL DEFAULT 0,
  totp_secret TEXT,
  totp_enabled INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash TEXT NOT NULL UNIQUE,
  pending_totp INTEGER NOT NULL DEFAULT 0,
  expires_at TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS api_tokens (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  token_hash TEXT NOT NULL UNIQUE,
  token_prefix TEXT NOT NULL,
  scopes TEXT NOT NULL DEFAULT 'read',
  created_by INTEGER REFERENCES users(id),
  created_at TEXT NOT NULL,
  last_used_at TEXT
);

CREATE TABLE IF NOT EXISTS audit_log (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  actor_id INTEGER,
  actor_name TEXT,
  action TEXT NOT NULL,
  entity_type TEXT NOT NULL,
  entity_id TEXT,
  details TEXT,
  created_at TEXT NOT NULL
);

CREATE TRIGGER IF NOT EXISTS audit_log_no_update
BEFORE UPDATE ON audit_log
BEGIN
  SELECT RAISE(ABORT, 'audit_log is append-only');
END;

CREATE TRIGGER IF NOT EXISTS audit_log_no_delete
BEFORE DELETE ON audit_log
BEGIN
  SELECT RAISE(ABORT, 'audit_log is append-only');
END;

CREATE TABLE IF NOT EXISTS locations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  kind TEXT NOT NULL DEFAULT 'room',
  parent_id INTEGER REFERENCES locations(id),
  notes TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS vendors (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  contact_name TEXT,
  phone TEXT,
  email TEXT,
  notes TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS assets (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  kind TEXT NOT NULL DEFAULT 'equipment',
  parent_asset_id INTEGER REFERENCES assets(id),
  location_id INTEGER REFERENCES locations(id),
  status TEXT NOT NULL DEFAULT 'operational',
  mac TEXT,
  ip TEXT,
  serial TEXT,
  license_info TEXT,
  custom_fields TEXT NOT NULL DEFAULT '{}',
  fixture_layout TEXT,
  notes TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS work_orders (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  number TEXT NOT NULL UNIQUE,
  title TEXT NOT NULL,
  description TEXT,
  asset_id INTEGER REFERENCES assets(id),
  location_id INTEGER REFERENCES locations(id),
  priority TEXT NOT NULL DEFAULT 'normal',
  status TEXT NOT NULL DEFAULT 'open',
  assignee_id INTEGER REFERENCES users(id),
  labor_hours REAL NOT NULL DEFAULT 0,
  cost REAL NOT NULL DEFAULT 0,
  is_pm INTEGER NOT NULL DEFAULT 0,
  pm_schedule_id INTEGER,
  inspect_first INTEGER NOT NULL DEFAULT 0,
  inspection_notes TEXT,
  custom_fields TEXT NOT NULL DEFAULT '{}',
  due_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  closed_at TEXT
);

CREATE TABLE IF NOT EXISTS pm_schedules (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  asset_id INTEGER REFERENCES assets(id),
  location_id INTEGER REFERENCES locations(id),
  inspect_first INTEGER NOT NULL DEFAULT 1,
  interval_days INTEGER NOT NULL DEFAULT 30,
  wear_notes TEXT,
  next_due TEXT NOT NULL,
  last_inspected TEXT,
  checklist TEXT NOT NULL DEFAULT '[]',
  approved INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS parts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  sku TEXT,
  vendor_id INTEGER REFERENCES vendors(id),
  qty_on_hand REAL NOT NULL DEFAULT 0,
  unit_cost REAL NOT NULL DEFAULT 0,
  manufacturer_life_days INTEGER,
  notes TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS part_usages (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  part_id INTEGER NOT NULL REFERENCES parts(id),
  work_order_id INTEGER REFERENCES work_orders(id),
  asset_id INTEGER REFERENCES assets(id),
  qty REAL NOT NULL DEFAULT 1,
  installed_at TEXT,
  removed_at TEXT,
  actual_life_days INTEGER,
  notes TEXT,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS custom_field_defs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  entity TEXT NOT NULL CHECK(entity IN ('asset','work_order')),
  field_key TEXT NOT NULL,
  label TEXT NOT NULL,
  field_type TEXT NOT NULL DEFAULT 'text',
  hidden INTEGER NOT NULL DEFAULT 0,
  sort_order INTEGER NOT NULL DEFAULT 0,
  UNIQUE(entity, field_key)
);

CREATE TABLE IF NOT EXISTS org_settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_locations_parent ON locations(parent_id);
CREATE INDEX IF NOT EXISTS idx_assets_parent ON assets(parent_asset_id);
CREATE INDEX IF NOT EXISTS idx_assets_location ON assets(location_id);
CREATE INDEX IF NOT EXISTS idx_wo_status ON work_orders(status);
CREATE INDEX IF NOT EXISTS idx_wo_asset ON work_orders(asset_id);
CREATE INDEX IF NOT EXISTS idx_pm_due ON pm_schedules(next_due);
CREATE INDEX IF NOT EXISTS idx_sessions_token ON sessions(token_hash);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_log(created_at);
`

func Migrate(sqlDB *sql.DB) error {
	if _, err := sqlDB.Exec(schemaV1); err != nil {
		return fmt.Errorf("migrate v1: %w", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 1`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if _, err := sqlDB.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (1, ?)`, time.Now().UTC().Format(time.RFC3339)); err != nil {
			return err
		}
	}
	if err := migrateV2(sqlDB); err != nil {
		return err
	}
	if err := migrateV3(sqlDB); err != nil {
		return err
	}
	if err := migrateV4(sqlDB); err != nil {
		return err
	}
	if err := migrateV5(sqlDB); err != nil {
		return err
	}
	if err := migrateV6(sqlDB); err != nil {
		return err
	}
	if err := migrateV7(sqlDB); err != nil {
		return err
	}
	if err := migrateV8(sqlDB); err != nil {
		return err
	}
	return migrateV9(sqlDB)
}

const schemaV2 = `
CREATE TABLE IF NOT EXISTS site_photos (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  filename TEXT NOT NULL,
  original_name TEXT NOT NULL,
  content_type TEXT NOT NULL,
  building TEXT,
  floor TEXT,
  room TEXT,
  asset_name TEXT,
  asset_id INTEGER REFERENCES assets(id),
  pin_id TEXT,
  notes TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_photos_building ON site_photos(building);
`

func migrateV2(sqlDB *sql.DB) error {
	if _, err := sqlDB.Exec(schemaV2); err != nil {
		return fmt.Errorf("migrate v2: %w", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 2`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := sqlDB.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (2, ?)`, time.Now().UTC().Format(time.RFC3339))
		return err
	}
	return nil
}

func migrateV3(sqlDB *sql.DB) error {
	if err := addColumn(sqlDB, "locations", "color", "TEXT"); err != nil {
		return fmt.Errorf("migrate v3 locations.color: %w", err)
	}
	if err := addColumn(sqlDB, "custom_field_defs", "category", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate v3 custom_field_defs.category: %w", err)
	}
	_, _ = sqlDB.Exec(`UPDATE custom_field_defs SET category='it' WHERE field_key IN ('assigned_role','os','battery_installed') AND (category='' OR category IS NULL)`)
	_, _ = sqlDB.Exec(`UPDATE custom_field_defs SET category='all' WHERE field_key IN ('warranty_ends','parts_on_hand') AND (category='' OR category IS NULL)`)
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 3`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := sqlDB.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (3, ?)`, time.Now().UTC().Format(time.RFC3339))
		return err
	}
	return nil
}

func addColumn(sqlDB *sql.DB, table, column, decl string) error {
	rows, err := sqlDB.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	_, err = sqlDB.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + column + ` ` + decl)
	return err
}

func migrateV4(sqlDB *sql.DB) error {
	if err := addColumn(sqlDB, "users", "teams_email", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate v4 users.teams_email: %w", err)
	}
	if err := addColumn(sqlDB, "users", "slack_handle", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate v4 users.slack_handle: %w", err)
	}
	if err := addColumn(sqlDB, "assets", "external_source", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate v4 assets.external_source: %w", err)
	}
	if err := addColumn(sqlDB, "assets", "external_id", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate v4 assets.external_id: %w", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 4`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := sqlDB.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (4, ?)`, time.Now().UTC().Format(time.RFC3339))
		return err
	}
	return nil
}

func migrateV5(sqlDB *sql.DB) error {
	if err := addColumn(sqlDB, "users", "must_change_password", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return fmt.Errorf("migrate v5 users.must_change_password: %w", err)
	}
	if err := addColumn(sqlDB, "users", "permissions_json", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate v5 users.permissions_json: %w", err)
	}
	if err := addColumn(sqlDB, "users", "login_enabled", "INTEGER NOT NULL DEFAULT 1"); err != nil {
		return fmt.Errorf("migrate v5 users.login_enabled: %w", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 5`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := sqlDB.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (5, ?)`, time.Now().UTC().Format(time.RFC3339))
		return err
	}
	return nil
}

const schemaV6 = `
CREATE TABLE IF NOT EXISTS work_requests (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  title TEXT NOT NULL,
  description TEXT,
  asset_id INTEGER REFERENCES assets(id),
  location_id INTEGER REFERENCES locations(id),
  priority TEXT NOT NULL DEFAULT 'normal',
  status TEXT NOT NULL DEFAULT 'pending',
  requester_id INTEGER REFERENCES users(id),
  requester_name TEXT NOT NULL DEFAULT '',
  work_order_id INTEGER REFERENCES work_orders(id),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  decided_at TEXT,
  decided_by TEXT
);
CREATE INDEX IF NOT EXISTS idx_work_requests_status ON work_requests(status);

CREATE TABLE IF NOT EXISTS meters (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  asset_id INTEGER REFERENCES assets(id),
  meter_type TEXT NOT NULL DEFAULT 'runtime_hours',
  unit TEXT NOT NULL DEFAULT 'hours',
  threshold REAL NOT NULL DEFAULT 0,
  last_value REAL NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS meter_readings (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  meter_id INTEGER NOT NULL REFERENCES meters(id) ON DELETE CASCADE,
  value REAL NOT NULL,
  notes TEXT,
  recorded_by TEXT,
  recorded_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_meter_readings_meter ON meter_readings(meter_id);

CREATE TABLE IF NOT EXISTS categories (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  kind TEXT NOT NULL DEFAULT 'both',
  color TEXT NOT NULL DEFAULT '#6366f1',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS files (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  title TEXT NOT NULL DEFAULT '',
  filename TEXT NOT NULL,
  original_name TEXT NOT NULL,
  content_type TEXT NOT NULL,
  kind TEXT NOT NULL DEFAULT 'document',
  size_bytes INTEGER NOT NULL DEFAULT 0,
  notes TEXT,
  uploaded_by TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
`

func migrateV6(sqlDB *sql.DB) error {
	if _, err := sqlDB.Exec(schemaV6); err != nil {
		return fmt.Errorf("migrate v6 tables: %w", err)
	}
	if err := addColumn(sqlDB, "users", "avatar_url", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate v6 users.avatar_url: %w", err)
	}
	if err := addColumn(sqlDB, "users", "avatar_icon", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate v6 users.avatar_icon: %w", err)
	}
	if err := addColumn(sqlDB, "vendors", "specialties", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate v6 vendors.specialties: %w", err)
	}
	if err := addColumn(sqlDB, "parts", "reorder_level", "REAL NOT NULL DEFAULT 0"); err != nil {
		return fmt.Errorf("migrate v6 parts.reorder_level: %w", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 6`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := sqlDB.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (6, ?)`, time.Now().UTC().Format(time.RFC3339))
		return err
	}
	return nil
}

func migrateV7(sqlDB *sql.DB) error {
	cols := []struct{ name, decl string }{
		{"email", "TEXT NOT NULL DEFAULT ''"},
		{"display_name", "TEXT NOT NULL DEFAULT ''"},
		{"external_source", "TEXT NOT NULL DEFAULT ''"},
		{"external_id", "TEXT NOT NULL DEFAULT ''"},
		{"department", "TEXT NOT NULL DEFAULT ''"},
		{"job_title", "TEXT NOT NULL DEFAULT ''"},
		{"employee_id", "TEXT NOT NULL DEFAULT ''"},
		{"phone", "TEXT NOT NULL DEFAULT ''"},
		{"manager", "TEXT NOT NULL DEFAULT ''"},
		{"employment_status", "TEXT NOT NULL DEFAULT 'active'"},
	}
	for _, c := range cols {
		if err := addColumn(sqlDB, "users", c.name, c.decl); err != nil {
			return fmt.Errorf("migrate v7 users.%s: %w", c.name, err)
		}
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 7`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := sqlDB.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (7, ?)`, time.Now().UTC().Format(time.RFC3339))
		return err
	}
	return nil
}


const schemaV8 = `
CREATE TABLE IF NOT EXISTS pid_diagrams (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  system_area TEXT NOT NULL DEFAULT '',
  location_id INTEGER REFERENCES locations(id) ON DELETE SET NULL,
  description TEXT NOT NULL DEFAULT '',
  source_kind TEXT NOT NULL DEFAULT 'canvas',
  image_filename TEXT NOT NULL DEFAULT '',
  image_original_name TEXT NOT NULL DEFAULT '',
  image_content_type TEXT NOT NULL DEFAULT '',
  svg_markup TEXT NOT NULL DEFAULT '',
  canvas_json TEXT NOT NULL DEFAULT '',
  width INTEGER NOT NULL DEFAULT 1200,
  height INTEGER NOT NULL DEFAULT 720,
  created_by TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS pid_components (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  diagram_id INTEGER NOT NULL REFERENCES pid_diagrams(id) ON DELETE CASCADE,
  asset_id INTEGER REFERENCES assets(id) ON DELETE SET NULL,
  tag TEXT NOT NULL,
  name TEXT NOT NULL,
  kind TEXT NOT NULL DEFAULT 'valve',
  x REAL NOT NULL DEFAULT 50,
  y REAL NOT NULL DEFAULT 50,
  recorded_state TEXT NOT NULL DEFAULT 'open',
  notes TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_pid_components_diagram ON pid_components(diagram_id);
CREATE INDEX IF NOT EXISTS idx_pid_components_asset ON pid_components(asset_id);

CREATE TABLE IF NOT EXISTS pid_state_logs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  component_id INTEGER NOT NULL REFERENCES pid_components(id) ON DELETE CASCADE,
  previous_state TEXT NOT NULL DEFAULT '',
  recorded_state TEXT NOT NULL,
  changed_by TEXT NOT NULL DEFAULT '',
  changed_at TEXT NOT NULL,
  note TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_pid_state_logs_component ON pid_state_logs(component_id);

CREATE TABLE IF NOT EXISTS pid_state_log_photos (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  log_id INTEGER NOT NULL REFERENCES pid_state_logs(id) ON DELETE CASCADE,
  photo_id INTEGER NOT NULL REFERENCES site_photos(id) ON DELETE CASCADE,
  UNIQUE(log_id, photo_id)
);

CREATE TABLE IF NOT EXISTS pid_component_work_orders (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  component_id INTEGER NOT NULL REFERENCES pid_components(id) ON DELETE CASCADE,
  work_order_id INTEGER NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
  created_at TEXT NOT NULL,
  UNIQUE(component_id, work_order_id)
);
CREATE INDEX IF NOT EXISTS idx_pid_cwo_wo ON pid_component_work_orders(work_order_id);
`

func migrateV8(sqlDB *sql.DB) error {
	if _, err := sqlDB.Exec(schemaV8); err != nil {
		return fmt.Errorf("migrate v8 pid tables: %w", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 8`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := sqlDB.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (8, ?)`, time.Now().UTC().Format(time.RFC3339))
		return err
	}
	return nil
}
