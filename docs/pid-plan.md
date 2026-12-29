# Open-CMMS Interactive P&ID Module Plan (v1.5.0)

## Scope & Hard Limits
- **Maintenance-only, local-first P&ID module** for Open-CMMS (Go + SQLite + vanilla JS embedded UI).
- **No live equipment control**: zero PLC, SCADA, Modbus, OPC-UA, or industrial network I/O. Every valve state is manually logged by a technician and labeled **"Recorded State"** in the UI.
- **Reuses existing Open-CMMS patterns**:
  - SQLite migration `migrateV8` in `internal/db/migrate.go`
  - Local photo storage in `data/photos/` via `site_photos` table and `/api/photos/{id}/file`
  - Existing `assets`, `locations`, and `work_orders` tables
  - Existing `web/locales/en-US.json` + `CMMSI18n` fallback for all 16 languages

## Database Schema (Migration V8)
1. `pid_diagrams` — P&ID per system or area (`id`, `name`, `system_area`, `location_id`, `description`, `source_kind` [`image`|`svg`|`canvas`], `image_filename`, `image_original_name`, `image_content_type`, `svg_markup`, `canvas_json`, `width`, `height`, `created_by`, `created_at`, `updated_at`).
2. `pid_components` — clickable valves and components placed on a diagram (`id`, `diagram_id`, `asset_id`, `tag`, `name`, `kind`, `x`, `y` in 0..100%, `recorded_state` [`open`|`closed`|`throttled`|`locked_out`], `notes`, `created_at`, `updated_at`).
3. `pid_state_logs` — manual recorded-state history (`id`, `component_id`, `previous_state`, `recorded_state`, `changed_by`, `changed_at`, `note`).
4. `pid_state_log_photos` — join table linking state log entries to `site_photos(id)`.
5. `pid_component_work_orders` — many-to-many link between `pid_components(id)` and `work_orders(id)`.

## HTTP API Routes
- `GET /api/pid/diagrams` — list diagrams with component counts
- `POST /api/pid/diagrams` — create diagram (JSON canvas/SVG or blank)
- `GET /api/pid/diagrams/{id}` — get diagram with all components & linked WO counts
- `PUT /api/pid/diagrams/{id}` — update diagram metadata / canvas_json / svg_markup
- `DELETE /api/pid/diagrams/{id}` — delete diagram and cascade components/logs
- `POST /api/pid/diagrams/{id}/image` — upload diagram image (PNG/JPG/GIF/WEBP/SVG) to `data/pid/`
- `GET /api/pid/diagrams/{id}/image` — serve uploaded diagram image
- `POST /api/pid/diagrams/{id}/components` — place a valve/component on a diagram
- `GET /api/pid/components/{id}` — full valve panel payload (component, linked asset, state log with photos, linked work orders)
- `PUT /api/pid/components/{id}` — update component metadata/position/asset link
- `DELETE /api/pid/components/{id}` — remove component
- `POST /api/pid/components/{id}/state-logs` — log a manual recorded state change (multipart with 0..N photos or JSON)
- `POST /api/pid/components/{id}/work-orders` — link existing work order or create & link a new one
- `DELETE /api/pid/components/{id}/work-orders/{woId}` — unlink work order
- `GET /api/work-orders/{id}/pid-components` — list P&ID valves linked to a work order

## UI Design
- New sidebar view `P&ID` (`web/static/pid.js`, wired into `index.html`, `app.js`, `app.css`).
- Diagram selector + create/edit modal supporting image/SVG upload AND a built-in simple pipe/equipment sketcher (pipes, tanks/vessels, labels).
- Interactive pan/zoom canvas with clickable color-coded valve markers (`open` green, `closed` red, `throttled` amber, `locked_out` purple) and click-to-place mode.
- Valve Detail Panel showing:
  - Asset record link & metadata
  - Current **Recorded State** badge + maintenance-only disclaimer
  - Manual **Log Recorded State** form with technician, note, and multi-photo upload
  - Timestamped **Recorded State History** with clickable photo thumbnails
  - **Linked Work Orders** list, quick Create Work Order, and Link Existing Work Order
- Work Orders list/detail displays linked P&ID valve tags with click-through back to the P&ID view.

## Update: manual LOTO lists, unique tags, JSON export/import
- Migration V9: manual LOTO record tables (`loto_lists` per asset, `loto_points`, `loto_point_logs`, `loto_point_log_photos`, `loto_list_work_orders`) and a unique index on `(diagram_id, tag COLLATE NOCASE)`. Existing duplicate tags are suffixed.
- Manual LOTO list: the technician picks isolation points by hand from P&ID components or types free-text points, and records lock state, lock/tag number, who, when, note, and photos. History is kept. Lists link to work orders. The UI banner says it is a manual record, not a safety system, and the site's own procedure rules.
- JSON exchange format `open-cmms-pid` version 1, keyed by component tag.
