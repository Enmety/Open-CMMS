# Open-CMMS v1.5.0 — QA Change List (Maintenance-Only P&ID Module)

- **Version:** 1.5.0
- **Branch (local only):** `feature/pid-maintenance`
- **Base commit:** `8ba73b8` (v1.4.1)
- **Windows binary:** `Open-CMMS-v1.5.0.exe`
- **SHA256:** `53fabd79bea7acecdb397eef8a8455745e41438e8ef5e02de9e6df3343cb49df`

## Summary of Changes
1. **Database Migration V8 (`internal/db/migrate.go`):**
   - Added `pid_diagrams`, `pid_components`, `pid_state_logs`, `pid_state_log_photos`, and `pid_component_work_orders` tables with foreign keys and indexes.
   - Reuses existing `site_photos` table and `data/photos/` folder for valve state-log photos; stores uploaded diagram images/SVGs under `data/pid/`.
2. **Backend Models, Store & HTTP API (`internal/models/pid.go`, `internal/store/pid.go`, `internal/httpapi/pid.go`, `internal/httpapi/server.go`):**
   - CRUD for P&ID diagrams and placed valves/components.
   - Diagram image upload (PNG, JPG, GIF, WEBP, SVG) with safe sandbox headers for SVG serving.
   - Manual **Recorded State** log (`open`, `closed`, `throttled`, `locked_out`) with technician name, timestamp, note, and 0..N local photo uploads. Invalid states return HTTP 400.
   - Bidirectional work-order linking (create new WO from a valve, link/unlink existing WO, reverse lookup `GET /api/work-orders/{id}/pid-components` and `GET /api/pid/work-order-links`).
   - RBAC: Viewer role is read-only (HTTP 403 on mutations); Tech (with `manage_work_orders`) and Admin can edit.
   - Automated persistence test: `TestPIDEndToEndAndPersistence` in `internal/httpapi/pid_test.go`.
3. **Frontend UI & i18n (`web/static/pid.js`, `web/static/index.html`, `web/static/app.js`, `web/static/app.css`, `web/locales/en-US.json`):**
   - New **P&ID Diagrams** sidebar view with maintenance-only notice banner (*"Recorded states are entered manually by technicians... No live equipment control."*).
   - Create diagrams by uploading PNG/JPG/SVG or sketching pipes, tanks/vessels, and labels directly on the built-in schematic canvas.
   - Place clickable color-coded valves (Open = green, Closed = red, Throttled = amber, Locked Out = purple), zoom in/out, and inspect any valve in the side panel (linked asset record, current Recorded State, state log form with multi-photo upload, history timeline with clickable photo thumbnails, and linked work orders).
   - Work Orders table displays clickable valve badges that jump straight to that valve on its P&ID diagram.
   - Added English i18n keys under `nav.pid`, `tips.nav_pid`, and `pid.*` (other 15 locales fall back cleanly to English).

## Hard Limits Verified
- Zero PLC, SCADA, Modbus, OPC, or live device I/O code.
- All states are manually logged and explicitly labeled **Recorded State**.

## QA Reproduction Steps
1. **Launch on test data copy:** Run `Start-Open-CMMS-v1.5.0.bat` (or `Open-CMMS-v1.5.0.exe -addr 127.0.0.1:8095 -data <test-data-dir>`). Sign in as Admin or Tech.
2. **Create a P&ID:** Open **P&ID Diagrams** in the sidebar -> click **+ New P&ID** -> enter Name (e.g. `Chilled Water Loop`), System/Area, optionally upload a PNG/JPG/SVG -> **Save**.
3. **Sketch (optional):** Click **Draw Schematic** -> add a Pipe (click start & end), Tank/Vessel, and Text Label -> verify shapes persist on reload.
4. **Place a clickable valve:** Click **+ Place Valve** -> click anywhere on the diagram -> enter Tag (`XV-101`), Name (`Main Isolation Valve`), link an Asset, initial Recorded State `Open` -> **Place Component**.
5. **Log a Recorded State with photo:** Click the `XV-101` marker -> in the right panel under **Log Recorded State Change**, choose `Locked Out`, enter a note, attach 1+ image files -> click **Log Recorded State**. Confirm the marker turns purple, the history entry shows `Open -> Locked Out` with clickable photo thumbnail(s), and clicking a thumbnail loads the locally stored photo.
6. **Link Work Orders:** Under **Linked Work Orders**, create a new work order from the valve (and optionally link an existing one). Switch to **Work Orders** in the sidebar -> confirm the work order shows the `⋈ XV-101` badge -> click the badge and confirm it jumps back to `XV-101` on the P&ID view.
7. **Persistence across restart:** Stop `Open-CMMS-v1.5.0.exe`, start it again on the same data directory, refresh the browser, and confirm the diagram, valve, `Locked Out` recorded state, photo log, and work-order link are all intact.
8. **RBAC check:** Sign in as Viewer -> confirm you can view diagrams, valves, logs, and photos, but edit/create/log controls are hidden and direct POST requests return HTTP 403.
