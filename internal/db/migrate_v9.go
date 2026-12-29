package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// migrateV9 adds the manual lockout/tagout (LOTO) record tables and makes each
// P&ID component tag unique per diagram (case-insensitive). Existing duplicate
// tags are kept and suffixed (-2, -3, ...) so the upgrade never fails on old data.
func migrateV9(sqlDB *sql.DB) error {
	if _, err := sqlDB.Exec(schemaV9); err != nil {
		return fmt.Errorf("migrate v9 loto tables: %w", err)
	}
	if err := dedupePIDTags(sqlDB); err != nil {
		return fmt.Errorf("migrate v9 dedupe pid tags: %w", err)
	}
	if _, err := sqlDB.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_pid_components_diagram_tag ON pid_components(diagram_id, tag COLLATE NOCASE)`); err != nil {
		return fmt.Errorf("migrate v9 unique pid tag index: %w", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 9`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := sqlDB.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (9, ?)`, time.Now().UTC().Format(time.RFC3339))
		return err
	}
	return nil
}

const schemaV9 = `
CREATE TABLE IF NOT EXISTS loto_lists (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  asset_id INTEGER NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  notes TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_loto_lists_asset ON loto_lists(asset_id);

CREATE TABLE IF NOT EXISTS loto_points (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  list_id INTEGER NOT NULL REFERENCES loto_lists(id) ON DELETE CASCADE,
  component_id INTEGER REFERENCES pid_components(id) ON DELETE SET NULL,
  tag TEXT NOT NULL DEFAULT '',
  label TEXT NOT NULL DEFAULT '',
  lock_state TEXT NOT NULL DEFAULT 'unlocked',
  lock_number TEXT NOT NULL DEFAULT '',
  recorded_by TEXT NOT NULL DEFAULT '',
  recorded_at TEXT NOT NULL,
  note TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_loto_points_list ON loto_points(list_id);
CREATE INDEX IF NOT EXISTS idx_loto_points_component ON loto_points(component_id);

CREATE TABLE IF NOT EXISTS loto_point_logs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  point_id INTEGER NOT NULL REFERENCES loto_points(id) ON DELETE CASCADE,
  previous_lock_state TEXT NOT NULL DEFAULT '',
  lock_state TEXT NOT NULL,
  lock_number TEXT NOT NULL DEFAULT '',
  changed_by TEXT NOT NULL DEFAULT '',
  changed_at TEXT NOT NULL,
  note TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_loto_point_logs_point ON loto_point_logs(point_id);

CREATE TABLE IF NOT EXISTS loto_point_log_photos (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  log_id INTEGER NOT NULL REFERENCES loto_point_logs(id) ON DELETE CASCADE,
  photo_id INTEGER NOT NULL REFERENCES site_photos(id) ON DELETE CASCADE,
  UNIQUE(log_id, photo_id)
);

CREATE TABLE IF NOT EXISTS loto_list_work_orders (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  list_id INTEGER NOT NULL REFERENCES loto_lists(id) ON DELETE CASCADE,
  work_order_id INTEGER NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
  created_at TEXT NOT NULL,
  UNIQUE(list_id, work_order_id)
);
CREATE INDEX IF NOT EXISTS idx_loto_lwo_wo ON loto_list_work_orders(work_order_id);
`

type pidTagRow struct {
	id        int64
	diagramID int64
	tag       string
}

// dedupePIDTags trims tags and renames later duplicates on the same diagram by
// appending -2, -3, ... The earliest component (lowest id) keeps its tag.
func dedupePIDTags(sqlDB *sql.DB) error {
	rows, err := sqlDB.Query(`SELECT id, diagram_id, tag FROM pid_components ORDER BY diagram_id ASC, id ASC`)
	if err != nil {
		return err
	}
	var all []pidTagRow
	for rows.Next() {
		var r pidTagRow
		if err := rows.Scan(&r.id, &r.diagramID, &r.tag); err != nil {
			rows.Close()
			return err
		}
		all = append(all, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	seen := map[int64]map[string]bool{}
	for _, r := range all {
		tag := strings.TrimSpace(r.tag)
		if tag == "" {
			tag = fmt.Sprintf("UNTAGGED-%d", r.id)
		}
		if seen[r.diagramID] == nil {
			seen[r.diagramID] = map[string]bool{}
		}
		used := seen[r.diagramID]
		final := tag
		if used[strings.ToLower(tag)] {
			for n := 2; ; n++ {
				cand := fmt.Sprintf("%s-%d", tag, n)
				if !used[strings.ToLower(cand)] && !pidTagTaken(all, r.diagramID, cand, r.id) {
					final = cand
					break
				}
			}
		}
		used[strings.ToLower(final)] = true
		if final != r.tag {
			if _, err := sqlDB.Exec(`UPDATE pid_components SET tag=? WHERE id=?`, final, r.id); err != nil {
				return err
			}
		}
	}
	return nil
}

// pidTagTaken reports whether another component on the diagram already has cand.
func pidTagTaken(all []pidTagRow, diagramID int64, cand string, selfID int64) bool {
	for _, o := range all {
		if o.diagramID == diagramID && o.id != selfID && strings.EqualFold(strings.TrimSpace(o.tag), cand) {
			return true
		}
	}
	return false
}
