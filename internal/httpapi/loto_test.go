package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"open-cmms/internal/db"
	"open-cmms/internal/models"
	"open-cmms/internal/seed"
	"open-cmms/internal/store"
)

type pidEnv struct {
	dbPath  string
	dataDir string
}

func (e pidEnv) open(t *testing.T) (*httptest.Server, *store.Store, func()) {
	t.Helper()
	sqlDB, err := db.Open(e.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	st := store.New(sqlDB)
	if err := seed.EnsureDemo(st); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(st, false, e.dataDir).Handler())
	return srv, st, func() {
		srv.Close()
		_ = sqlDB.Close()
	}
}

func newPIDEnv(t *testing.T) pidEnv {
	tmp := t.TempDir()
	return pidEnv{dbPath: filepath.Join(tmp, "cmms.db"), dataDir: filepath.Join(tmp, "data")}
}

func doJSON(t *testing.T, srv *httptest.Server, method, path string, body any, cookies []*http.Cookie) (*http.Response, []byte) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, srv.URL+path, rd)
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, data
}

func multipartPost(t *testing.T, srv *httptest.Server, path string, fields map[string]string, fileField, fileName string, fileData []byte, cookies []*http.Cookie) (*http.Response, []byte) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	if fileField != "" {
		fw, _ := mw.CreateFormFile(fileField, fileName)
		_, _ = fw.Write(fileData)
	}
	_ = mw.Close()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, data
}

func mustCreateDiagram(t *testing.T, srv *httptest.Server, cookies []*http.Cookie, name string) models.PIDDiagram {
	t.Helper()
	res, data := doJSON(t, srv, http.MethodPost, "/api/pid/diagrams", map[string]any{"name": name}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("create diagram: %d %s", res.StatusCode, data)
	}
	var d models.PIDDiagram
	_ = json.Unmarshal(data, &d)
	return d
}

func TestPIDTagUniquePerDiagram(t *testing.T) {
	env := newPIDEnv(t)
	srv, _, cleanup := env.open(t)
	defer cleanup()
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	d1 := mustCreateDiagram(t, srv, cookies, "Loop A")
	d2 := mustCreateDiagram(t, srv, cookies, "Loop B")

	res, data := doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/pid/diagrams/%d/components", d1.ID), map[string]any{"tag": "XV-101", "name": "Main"}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("first XV-101: %d %s", res.StatusCode, data)
	}
	var c1 models.PIDComponent
	_ = json.Unmarshal(data, &c1)

	for _, dup := range []string{"XV-101", "xv-101", "  XV-101 "} {
		res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/pid/diagrams/%d/components", d1.ID), map[string]any{"tag": dup, "name": "Dup"}, cookies)
		if res.StatusCode != 409 || !strings.Contains(string(data), "already used on this diagram") {
			t.Fatalf("duplicate %q: got %d %s, want 409 friendly error", dup, res.StatusCode, data)
		}
	}
	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/pid/diagrams/%d/components", d2.ID), map[string]any{"tag": "XV-101", "name": "Other loop"}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("XV-101 on other diagram: %d %s", res.StatusCode, data)
	}
	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/pid/diagrams/%d/components", d1.ID), map[string]any{"tag": "XV-102", "name": "Second"}, cookies)
	var c2 models.PIDComponent
	_ = json.Unmarshal(data, &c2)
	res, data = doJSON(t, srv, http.MethodPut, fmt.Sprintf("/api/pid/components/%d", c2.ID), map[string]any{"tag": "XV-101", "name": "Second", "x": 10, "y": 10}, cookies)
	if res.StatusCode != 409 {
		t.Fatalf("rename to duplicate: got %d %s, want 409", res.StatusCode, data)
	}
	res, data = doJSON(t, srv, http.MethodPut, fmt.Sprintf("/api/pid/components/%d", c1.ID), map[string]any{"tag": "XV-101", "name": "Main renamed", "x": 10, "y": 10}, cookies)
	if res.StatusCode != 200 {
		t.Fatalf("update keeping own tag: %d %s", res.StatusCode, data)
	}
}

func TestPIDTagDedupeMigrationKeepsExistingDuplicates(t *testing.T) {
	env := newPIDEnv(t)
	srv, _, cleanup := env.open(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	d := mustCreateDiagram(t, srv, cookies, "Old data")
	cleanup()

	sqlDB, err := db.Open(env.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec("DROP INDEX IF EXISTS idx_pid_components_diagram_tag"); err != nil {
		t.Fatal(err)
	}
	for _, tag := range []string{"XV-101", "XV-101", "xv-101", "XV-101-2"} {
		if _, err := sqlDB.Exec("INSERT INTO pid_components(diagram_id, tag, name, kind, x, y, recorded_state, notes, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)",
			d.ID, tag, tag, "valve", 10, 10, "open", "", "2026-12-29T00:00:00Z", "2026-12-29T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	_ = sqlDB.Close()

	sqlDB, err = db.Open(env.dbPath)
	if err != nil {
		t.Fatalf("migration with duplicate tags failed: %v", err)
	}
	defer sqlDB.Close()
	rows, err := sqlDB.Query("SELECT tag FROM pid_components WHERE diagram_id=? ORDER BY id", d.ID)
	if err != nil {
		t.Fatal(err)
	}
	var tags []string
	for rows.Next() {
		var s string
		_ = rows.Scan(&s)
		tags = append(tags, s)
	}
	rows.Close()
	seen := map[string]bool{}
	for _, tg := range tags {
		k := strings.ToLower(tg)
		if seen[k] {
			t.Fatalf("duplicate tag left after migration: %v", tags)
		}
		seen[k] = true
	}
	if len(tags) != 4 || tags[0] != "XV-101" || tags[3] != "XV-101-2" {
		t.Fatalf("unexpected tags after dedupe: %v", tags)
	}
	if _, err := sqlDB.Exec("INSERT INTO pid_components(diagram_id, tag, name, created_at, updated_at) VALUES (?,?,?,?,?)", d.ID, "XV-101", "x", "a", "b"); err == nil {
		t.Fatalf("unique index not enforced after migration")
	}
	if err := db.Migrate(sqlDB); err != nil {
		t.Fatalf("rerun migration: %v", err)
	}
}

func TestQAFixesFriendlyErrorsPartialDiagramUpdateAndCenterDefault(t *testing.T) {
	env := newPIDEnv(t)
	srv, st, cleanup := env.open(t)
	defer cleanup()
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)

	locs, err := st.ListLocations()
	if err != nil || len(locs) == 0 {
		t.Fatalf("seeded locations: %v", err)
	}
	_, data := doJSON(t, srv, http.MethodPost, "/api/pid/diagrams", map[string]any{
		"name": "Meta", "system_area": "Mech A", "description": "keep me", "location_id": locs[0].ID,
	}, cookies)
	var d models.PIDDiagram
	_ = json.Unmarshal(data, &d)

	res, data := doJSON(t, srv, http.MethodPut, fmt.Sprintf("/api/pid/diagrams/%d", d.ID), map[string]any{"canvas_json": "[{\"type\":\"tank\"}]"}, cookies)
	if res.StatusCode != 200 {
		t.Fatalf("partial diagram update: %d %s", res.StatusCode, data)
	}
	_, data = doJSON(t, srv, http.MethodGet, fmt.Sprintf("/api/pid/diagrams/%d", d.ID), nil, cookies)
	var detail models.PIDDiagramDetail
	_ = json.Unmarshal(data, &detail)
	if detail.Diagram.SystemArea != "Mech A" || detail.Diagram.Description != "keep me" || detail.Diagram.LocationID == nil || *detail.Diagram.LocationID != locs[0].ID {
		t.Fatalf("partial update wiped metadata: %+v", detail.Diagram)
	}
	if detail.Diagram.CanvasJSON != "[{\"type\":\"tank\"}]" {
		t.Fatalf("canvas_json not saved: %q", detail.Diagram.CanvasJSON)
	}
	_, _ = doJSON(t, srv, http.MethodPut, fmt.Sprintf("/api/pid/diagrams/%d", d.ID), map[string]any{"description": ""}, cookies)
	_, data = doJSON(t, srv, http.MethodGet, fmt.Sprintf("/api/pid/diagrams/%d", d.ID), nil, cookies)
	_ = json.Unmarshal(data, &detail)
	if detail.Diagram.Description != "" || detail.Diagram.SystemArea != "Mech A" {
		t.Fatalf("explicit clear failed: %+v", detail.Diagram)
	}

	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/pid/diagrams/%d/components", d.ID), map[string]any{"tag": "XV-201", "name": "No position"}, cookies)
	var c models.PIDComponent
	_ = json.Unmarshal(data, &c)
	if res.StatusCode != 201 || c.X != 50 || c.Y != 50 {
		t.Fatalf("default position: %d x=%v y=%v", res.StatusCode, c.X, c.Y)
	}
	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/pid/diagrams/%d/components", d.ID), map[string]any{"tag": "XV-202", "name": "Corner", "x": 0, "y": 0}, cookies)
	var corner models.PIDComponent
	_ = json.Unmarshal(data, &corner)
	if res.StatusCode != 201 || corner.X != 0 || corner.Y != 0 {
		t.Fatalf("explicit 0,0 moved: %d x=%v y=%v", res.StatusCode, corner.X, corner.Y)
	}

	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/pid/diagrams/%d/components", d.ID), map[string]any{"tag": "XV-203", "asset_id": 999999}, cookies)
	if res.StatusCode != 400 || strings.Contains(string(data), "FOREIGN KEY") || !strings.Contains(string(data), "asset 999999 not found") {
		t.Fatalf("bad asset_id: %d %s", res.StatusCode, data)
	}
	comps, _ := st.ListPIDComponents(d.ID)
	if len(comps) != 2 {
		t.Fatalf("bad asset_id left a partial write: %d components", len(comps))
	}

	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/pid/components/%d/state-logs", c.ID), map[string]any{"recorded_state": "closed", "photo_ids": []int{999999}}, cookies)
	if res.StatusCode != 400 || strings.Contains(string(data), "FOREIGN KEY") || !strings.Contains(string(data), "photo 999999 not found") {
		t.Fatalf("missing photo: %d %s", res.StatusCode, data)
	}
	logs, _ := st.ListPIDStateLogs(c.ID)
	after, _ := st.PIDComponentByID(c.ID)
	if len(logs) != 0 || after.RecordedState != "open" {
		t.Fatalf("missing photo left partial write: logs=%d state=%s", len(logs), after.RecordedState)
	}
}
