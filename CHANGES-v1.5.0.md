# Open-CMMS v1.5.0 — QA Change List (Maintenance-Only P&ID Module)

- **Version:** 1.5.0
- **Branch (local only):** `feature/pid-maintenance`
- **Base commit:** `8ba73b8` (v1.4.1)
- **Windows binary:** `Open-CMMS-v1.5.0.exe`
- **SHA256:** see `SHA256SUMS.txt` in `Releases\v1.5.0\` (updated build; the first build `53fabd79...cb49df` is kept in `superseded-<timestamp>\`)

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

## Update: manual LOTO lists, unique tags, JSON export/import, QA fixes

### Added
1. **Manual LOTO lists (migration V9).** Tables `loto_lists`, `loto_points`, `loto_point_logs`, `loto_point_log_photos`, `loto_list_work_orders`.
   - One list belongs to one asset (piece of equipment). The technician adds isolation points by hand: pick a P&ID component from the open diagram (valves, breakers, etc.) or type a free-text point.
   - Each point records lock state (`unlocked`, `locked`, `verified_zero_energy`), lock/tag number, who, when, and a note. Photos are stored through the existing `site_photos` storage and served by `/api/photos/{id}/file`.
   - Every change appends a history entry (`loto_point_logs`).
   - Lists link to work orders; each work order shows its LOTO lists as badges in the Work Orders table.
   - Banner: "Manual LOTO record: This is a manual record, not a safety system. Your site's own lockout/tagout procedure rules. Isolation points are picked by hand."
   - API: `GET/POST /api/loto/lists`, `GET/PUT/DELETE /api/loto/lists/{id}`, `POST /api/loto/lists/{id}/points`, `POST /api/loto/points/{id}/logs` (JSON or multipart with photos), `DELETE /api/loto/points/{id}`, `POST /api/loto/lists/{id}/work-orders`, `DELETE /api/loto/lists/{id}/work-orders/{woId}`, `GET /api/work-orders/{id}/loto-lists`, `GET /api/loto/work-order-links`.
   - Viewer role is read-only (403 on changes).
2. **Unique tags per diagram.** Unique index on `(diagram_id, tag COLLATE NOCASE)`. A duplicate tag returns HTTP 409 with `tag "XV-101" is already used on this diagram; each tag must be unique per diagram`. The same tag on a different diagram is allowed. Existing duplicates from the first v1.5.0 build are kept and suffixed (`-2`, `-3`, ...) by migration V9, so the upgrade does not fail.
3. **JSON export/import keyed by tag.** Format `open-cmms-pid`, version 1: diagram, components, recorded-state history, and manual LOTO lists/points referenced by tag. `GET /api/pid/diagrams/{id}/export`, `POST /api/pid/import` (raw JSON or multipart `file`). Import always creates a new diagram. Assets are matched by name; unmatched assets are left unlinked or the LOTO list is skipped, and reported in `warnings`. Photos, uploaded diagram images, and work-order links are not in the file. Duplicate tags inside an import file return 409.
4. **en-US i18n keys** under `pid.export_json`, `pid.import_json`, `pid.imported_flash`, `pid.duplicate_tag`, and a new `loto.*` group.

### QA fixes (first v1.5.0 build)
- **O1:** bad `asset_id` returns 400 `asset 999999 not found`; missing `photo_ids` returns 400 `photo 999999 not found`. No partial write. Any other raw foreign-key error is replaced with a plain message.
- **O2:** `PUT /api/pid/diagrams/{id}` is partial: fields missing from the JSON keep their values. Sending a field as `""` still clears it.
- **O3:** a component created without `x`/`y` is placed at the center (50, 50). An explicit `0,0` stays at `0,0`.
- Old work-order partial-edit behavior is unchanged (same as v1.4.1).

### Hard limits (unchanged)
- Manual records only. No automatic isolation logic, no suggested isolation points, no live equipment control or I/O.

## QA Reproduction Steps (update)
9. **Duplicate tag:** place `XV-101`, then place another `XV-101` on the same diagram. Expect an error message saying the tag is already used on this diagram (API: 409). Place `XV-101` on a different diagram: allowed.
10. **Manual LOTO list:** open **P&ID Diagrams**, scroll to **Manual LOTO Lists** -> **+ New LOTO list** -> pick the equipment asset, title `Baghouse filter change` -> **Create LOTO list**. Confirm the amber banner says it is a manual record, not a safety system.
11. **Two isolation points:** under **Add isolation point**, pick `XV-101` from the P&ID component list -> **Add point**. Then leave the component on "free-text point", type `MCC-2 breaker 4` -> **Add point**.
12. **Lock with photo:** on the `XV-101` point, set Lock state `Locked`, Lock/Tag # `L-77`, attach a photo -> **Record lock state**. Confirm the pill turns Locked and **Lock record history** shows `Unlocked -> Locked` with the photo thumbnail.
13. **Link work order:** under **Linked work orders**, choose a work order -> **Link Existing**. Open **Work Orders** and confirm that work order shows a `LOTO: Baghouse filter change` badge; clicking it opens the list.
14. **Restart:** stop and restart the exe on the same data folder. Confirm the list, both points, lock state, lock number, photo, history, and work-order link are all still there.
15. **Export/import:** click **Export JSON** -> a `<diagram>.open-cmms-pid.json` file downloads. Click **Import JSON** and choose it. A new diagram appears with the same tags, recorded states, and LOTO points.
16. **QA fixes:** `POST /api/pid/diagrams/{id}/components` with `asset_id` 999999 -> 400 `asset 999999 not found`. State log with `photo_ids: [999999]` -> 400 `photo 999999 not found`, no new log. `PUT /api/pid/diagrams/{id}` with only `canvas_json` -> area, description, and location unchanged. `POST` component without `x`/`y` -> `x` 50, `y` 50.
17. **Upgrade from first v1.5.0 build:** start the new exe on a copy of data made by the first v1.5.0 build that has duplicate tags. It starts, and later duplicates show a `-2` suffix.

## QA fixes (second v1.5.0 build)
The previous build ed6e4917...3d1d is also kept in a superseded-<timestamp> folder in Releases/v1.5.0.

- **B1:** the Work Orders table now shows the LOTO list badge for every work order linked to a LOTO list, including work orders with no valve link. Clicking the badge opens the list. A work order linked to both a valve and a LOTO list shows both badges.
- **O4:** when an imported LOTO point has a tag that matches no component on the diagram, the point is still imported as a free-text point. The import result adds a warning naming the LOTO list and the unknown tag, and the P&ID view shows that warning. Free-text points without a tag import without a warning.
- Test: TestPIDImportWarnsOnUnknownLOTOTag.

## QA Reproduction Steps (second update)
18. **LOTO badge without a valve:** link a LOTO list to a work order that has no valve link. Open **Work Orders** and confirm the LOTO badge appears; click it and confirm the list opens. Then link a valve to the same work order and confirm both badges appear and both jumps work. A work order with neither link shows no badges.
19. **Unknown LOTO tag on import:** export a diagram that includes a LOTO list, add a LOTO point with tag QQ-404, an empty label, and lock state locked to that list, and import the file in the P&ID view. The diagram imports, the P&ID view shows a warning naming QQ-404, and the imported LOTO list contains QQ-404 as a free-text point.
