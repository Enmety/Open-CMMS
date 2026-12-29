package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"open-cmms/internal/db"
	"open-cmms/internal/models"
	"open-cmms/internal/seed"
	"open-cmms/internal/store"
)

// 1x1 transparent PNG
var tinyPNG, _ = base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")

func TestPIDEndToEndAndPersistence(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "cmms.db")
	dataDir := filepath.Join(tmpDir, "data")

	openSrv := func() (*httptest.Server, *store.Store, func()) {
		sqlDB, err := db.Open(dbPath)
		if err != nil {
			t.Fatal(err)
		}
		st := store.New(sqlDB)
		if err := seed.EnsureDemo(st); err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewServer(New(st, false, dataDir).Handler())
		return srv, st, func() {
			srv.Close()
			_ = sqlDB.Close()
		}
	}

	srv, st, cleanup := openSrv()
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)

	// Grab an existing asset to link to the valve
	assets, err := st.ListAssets()
	if err != nil || len(assets) == 0 {
		t.Fatalf("expected seeded assets: %v", err)
	}
	assetID := assets[0].ID

	// 1. Create a P&ID diagram
	res := postJSON(t, srv, "/api/pid/diagrams", map[string]any{
		"name":        "Chilled Water Loop",
		"system_area": "Mechanical Room A",
		"description": "Main supply and return header",
		"source_kind": "canvas",
	}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("create diagram: got %d", res.StatusCode)
	}
	var diagram models.PIDDiagram
	_ = json.NewDecoder(res.Body).Decode(&diagram)
	res.Body.Close()
	if diagram.ID == 0 || diagram.Name != "Chilled Water Loop" {
		t.Fatalf("unexpected diagram: %+v", diagram)
	}

	// 2. Upload an SVG diagram image
	var svgBuf bytes.Buffer
	mw := multipart.NewWriter(&svgBuf)
	fw, _ := mw.CreateFormFile("image", "chilled-water.svg")
	_, _ = fw.Write([]byte("<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 800 400'><line x1='40' y1='200' x2='760' y2='200' stroke='#2563eb' stroke-width='6'/></svg>"))
	_ = mw.Close()
	req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/api/pid/diagrams/%d/image", srv.URL, diagram.ID), &svgBuf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err = http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("upload svg: err=%v status=%v", err, res)
	}
	res.Body.Close()

	// 3. Place a clickable valve on the diagram
	res = postJSON(t, srv, fmt.Sprintf("/api/pid/diagrams/%d/components", diagram.ID), map[string]any{
		"tag":            "XV-101",
		"name":           "Main Isolation Valve",
		"kind":           "valve",
		"asset_id":       assetID,
		"x":              35.5,
		"y":              48.0,
		"recorded_state": "open",
		"notes":          "2-inch butterfly isolation valve",
	}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("create component: got %d", res.StatusCode)
	}
	var comp models.PIDComponent
	_ = json.NewDecoder(res.Body).Decode(&comp)
	res.Body.Close()

	// 4. Reject invalid recorded_state (no live control states)
	res = postJSON(t, srv, fmt.Sprintf("/api/pid/components/%d/state-logs", comp.ID), map[string]any{
		"recorded_state": "actuate_open",
		"note":           "should fail",
	}, cookies)
	res.Body.Close()
	if res.StatusCode != 400 {
		t.Fatalf("expected 400 for invalid recorded_state, got %d", res.StatusCode)
	}

	// 5. Log a manual state change (open -> locked_out) with an attached photo
	var logBuf bytes.Buffer
	lw := multipart.NewWriter(&logBuf)
	_ = lw.WriteField("recorded_state", "locked_out")
	_ = lw.WriteField("changed_by", "Justin")
	_ = lw.WriteField("note", "Closed and locked out for gasket replacement")
	pfw, _ := lw.CreateFormFile("photos", "valve-lock.png")
	_, _ = pfw.Write(tinyPNG)
	_ = lw.Close()
	req, _ = http.NewRequest(http.MethodPost, fmt.Sprintf("%s/api/pid/components/%d/state-logs", srv.URL, comp.ID), &logBuf)
	req.Header.Set("Content-Type", lw.FormDataContentType())
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err = http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 201 {
		t.Fatalf("create state log: err=%v status=%v", err, res)
	}
	var logEntry models.PIDStateLog
	_ = json.NewDecoder(res.Body).Decode(&logEntry)
	res.Body.Close()
	if logEntry.PreviousState != "open" || logEntry.RecordedState != "locked_out" || len(logEntry.Photos) != 1 {
		t.Fatalf("unexpected state log: %+v", logEntry)
	}

	// Verify photo is served via existing /api/photos/{id}/file endpoint
	req, _ = http.NewRequest(http.MethodGet, srv.URL+logEntry.Photos[0].URL, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err = http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("fetch logged photo: err=%v status=%v", err, res)
	}
	res.Body.Close()

	// 6. Create and link a work order from the valve
	res = postJSON(t, srv, fmt.Sprintf("/api/pid/components/%d/work-orders", comp.ID), map[string]any{
		"title":       "Replace gasket on XV-101",
		"description": "Valve isolated and locked out",
		"priority":    "high",
	}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("create linked WO: got %d", res.StatusCode)
	}
	var wo models.WorkOrder
	_ = json.NewDecoder(res.Body).Decode(&wo)
	res.Body.Close()
	if wo.ID == 0 || wo.AssetID == nil || *wo.AssetID != assetID {
		t.Fatalf("unexpected linked WO: %+v", wo)
	}

	// Close server and DB to test full persistence across restart
	cleanup()

	// 7. Restart and verify everything persisted
	srv2, _, cleanup2 := openSrv()
	defer cleanup2()
	cookies2 := login(t, srv2, seed.DemoAdminUser, seed.DemoAdminPass)

	req, _ = http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/pid/components/%d", srv2.URL, comp.ID), nil)
	for _, c := range cookies2 {
		req.AddCookie(c)
	}
	res, err = http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("get component after restart: err=%v status=%v", err, res)
	}
	var detail models.PIDComponentDetail
	_ = json.NewDecoder(res.Body).Decode(&detail)
	res.Body.Close()

	if detail.Component.RecordedState != "locked_out" {
		t.Fatalf("expected persisted recorded_state locked_out, got %s", detail.Component.RecordedState)
	}
	if detail.Asset == nil || detail.Asset.ID != assetID {
		t.Fatalf("expected linked asset %d, got %+v", assetID, detail.Asset)
	}
	if len(detail.StateLogs) != 1 || len(detail.StateLogs[0].Photos) != 1 {
		t.Fatalf("expected 1 state log with 1 photo after restart, got %+v", detail.StateLogs)
	}
	if len(detail.WorkOrders) != 1 || detail.WorkOrders[0].ID != wo.ID {
		t.Fatalf("expected 1 linked WO after restart, got %+v", detail.WorkOrders)
	}

	// Verify reverse lookup from work order -> valve
	req, _ = http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/work-orders/%d/pid-components", srv2.URL, wo.ID), nil)
	for _, c := range cookies2 {
		req.AddCookie(c)
	}
	res, err = http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("reverse lookup: err=%v status=%v", err, res)
	}
	var linked []models.PIDLinkedComponent
	_ = json.NewDecoder(res.Body).Decode(&linked)
	res.Body.Close()
	if len(linked) != 1 || linked[0].Tag != "XV-101" {
		t.Fatalf("expected XV-101 linked to WO, got %+v", linked)
	}

	// 8. Viewer role cannot mutate
	viewerCookies := login(t, srv2, seed.DemoViewerUser, seed.DemoViewerPass)
	res = postJSON(t, srv2, "/api/pid/diagrams", map[string]any{"name": "Denied"}, viewerCookies)
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("expected 403 for viewer create diagram, got %d", res.StatusCode)
	}
}
