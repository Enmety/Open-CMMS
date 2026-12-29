package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"open-cmms/internal/models"
	"open-cmms/internal/seed"
	"open-cmms/internal/store"
)

func TestManualLOTOAndExportImportRoundTrip(t *testing.T) {
	env := newPIDEnv(t)
	srv, st, cleanup := env.open(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	assets, err := st.ListAssets()
	if err != nil || len(assets) == 0 {
		t.Fatalf("seeded assets: %v", err)
	}
	asset := assets[0]

	d := mustCreateDiagram(t, srv, cookies, "Baghouse")
	var comps []models.PIDComponent
	for i, tag := range []string{"XV-101", "BKR-201"} {
		res, data := doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/pid/diagrams/%d/components", d.ID), map[string]any{
			"tag": tag, "name": tag + " name", "asset_id": asset.ID, "x": 20 + i*10, "y": 30,
		}, cookies)
		if res.StatusCode != 201 {
			t.Fatalf("component %s: %d %s", tag, res.StatusCode, data)
		}
		var c models.PIDComponent
		_ = json.Unmarshal(data, &c)
		comps = append(comps, c)
	}
	res, data := doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/pid/components/%d/state-logs", comps[0].ID), map[string]any{"recorded_state": "closed", "changed_by": "Justin", "note": "closed by hand"}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("state log: %d %s", res.StatusCode, data)
	}

	res, data = doJSON(t, srv, http.MethodPost, "/api/loto/lists", map[string]any{"asset_id": 999999, "title": "bad"}, cookies)
	if res.StatusCode != 400 || !strings.Contains(string(data), "not found") {
		t.Fatalf("LOTO bad asset: %d %s", res.StatusCode, data)
	}
	res, data = doJSON(t, srv, http.MethodPost, "/api/loto/lists", map[string]any{"asset_id": asset.ID, "title": "Baghouse filter change"}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("create LOTO list: %d %s", res.StatusCode, data)
	}
	var list models.LOTOList
	_ = json.Unmarshal(data, &list)

	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/loto/lists/%d/points", list.ID), map[string]any{"component_id": comps[0].ID}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("add component point: %d %s", res.StatusCode, data)
	}
	var p1 models.LOTOPoint
	_ = json.Unmarshal(data, &p1)
	if p1.Tag != "XV-101" || p1.LockState != "unlocked" {
		t.Fatalf("unexpected point: %+v", p1)
	}
	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/loto/lists/%d/points", list.ID), map[string]any{"component_id": comps[0].ID}, cookies)
	if res.StatusCode != 400 {
		t.Fatalf("duplicate point on list: %d %s", res.StatusCode, data)
	}
	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/loto/lists/%d/points", list.ID), map[string]any{"label": "MCC-2 breaker 4"}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("add free-text point: %d %s", res.StatusCode, data)
	}
	var p2 models.LOTOPoint
	_ = json.Unmarshal(data, &p2)

	res, _ = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/loto/points/%d/logs", p1.ID), map[string]any{"lock_state": "energized"}, cookies)
	if res.StatusCode != 400 {
		t.Fatalf("invalid lock state: %d", res.StatusCode)
	}

	res, data = multipartPost(t, srv, fmt.Sprintf("/api/loto/points/%d/logs", p1.ID), map[string]string{
		"lock_state": "locked", "lock_number": "L-77", "changed_by": "Justin", "note": "Locked and tagged",
	}, "photos", "lock.png", tinyPNG, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("lock with photo: %d %s", res.StatusCode, data)
	}
	var entry models.LOTOPointLog
	_ = json.Unmarshal(data, &entry)
	if entry.PreviousLockState != "unlocked" || entry.LockState != "locked" || len(entry.Photos) != 1 {
		t.Fatalf("unexpected lock entry: %+v", entry)
	}
	res, _ = doJSON(t, srv, http.MethodGet, entry.Photos[0].URL, nil, cookies)
	if res.StatusCode != 200 {
		t.Fatalf("LOTO photo not served: %d", res.StatusCode)
	}
	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/loto/points/%d/logs", p2.ID), map[string]any{"lock_state": "locked", "photo_ids": []int{999999}}, cookies)
	if res.StatusCode != 400 || strings.Contains(string(data), "FOREIGN KEY") {
		t.Fatalf("LOTO missing photo: %d %s", res.StatusCode, data)
	}
	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/loto/points/%d/logs", p2.ID), map[string]any{"lock_state": "verified_zero_energy", "lock_number": "L-78", "changed_by": "Justin"}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("verify point 2: %d %s", res.StatusCode, data)
	}

	wo, err := st.CreateWorkOrder(models.WorkOrder{Title: "Change baghouse filters", AssetID: &asset.ID, Priority: "normal", Status: "open"})
	if err != nil {
		t.Fatal(err)
	}
	res, data = doJSON(t, srv, http.MethodPost, fmt.Sprintf("/api/loto/lists/%d/work-orders", list.ID), map[string]any{"work_order_id": wo.ID}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("link WO: %d %s", res.StatusCode, data)
	}

	viewer := login(t, srv, seed.DemoViewerUser, seed.DemoViewerPass)
	res, _ = doJSON(t, srv, http.MethodPost, "/api/loto/lists", map[string]any{"asset_id": asset.ID}, viewer)
	if res.StatusCode != 403 {
		t.Fatalf("viewer create LOTO: %d", res.StatusCode)
	}

	cleanup()

	srv2, _, cleanup2 := env.open(t)
	defer cleanup2()
	cookies2 := login(t, srv2, seed.DemoAdminUser, seed.DemoAdminPass)
	res, data = doJSON(t, srv2, http.MethodGet, fmt.Sprintf("/api/loto/lists/%d", list.ID), nil, cookies2)
	if res.StatusCode != 200 {
		t.Fatalf("get LOTO after restart: %d %s", res.StatusCode, data)
	}
	var ld models.LOTOListDetail
	_ = json.Unmarshal(data, &ld)
	if len(ld.Points) != 2 || !strings.Contains(ld.Notice, "not a safety system") {
		t.Fatalf("LOTO detail after restart: %+v", ld)
	}
	if ld.Points[0].LockState != "locked" || ld.Points[0].LockNumber != "L-77" || ld.Points[1].LockState != "verified_zero_energy" {
		t.Fatalf("LOTO points after restart: %+v", ld.Points)
	}
	photoLogs := 0
	for _, g := range ld.Logs {
		if len(g.Photos) == 1 {
			photoLogs++
		}
	}
	if len(ld.Logs) != 4 || photoLogs != 1 {
		t.Fatalf("LOTO history after restart: %d logs, %d with photo", len(ld.Logs), photoLogs)
	}
	if len(ld.WorkOrders) != 1 || ld.WorkOrders[0].ID != wo.ID {
		t.Fatalf("LOTO WO link after restart: %+v", ld.WorkOrders)
	}
	_, data = doJSON(t, srv2, http.MethodGet, fmt.Sprintf("/api/work-orders/%d/loto-lists", wo.ID), nil, cookies2)
	var rev []models.LOTOLinkedList
	_ = json.Unmarshal(data, &rev)
	if len(rev) != 1 || rev[0].ListID != list.ID {
		t.Fatalf("work order -> LOTO lists: %s", data)
	}

	_, exportAfter := doJSON(t, srv2, http.MethodGet, fmt.Sprintf("/api/pid/diagrams/%d/export", d.ID), nil, cookies2)
	var ex store.PIDExport
	if err := json.Unmarshal(exportAfter, &ex); err != nil {
		t.Fatal(err)
	}
	if ex.Format != "open-cmms-pid" || ex.Version != 1 || len(ex.Components) != 2 || len(ex.StateLogs) != 1 || len(ex.LOTOLists) != 1 || len(ex.LOTOLists[0].Points) != 2 {
		t.Fatalf("unexpected export: %s", exportAfter)
	}
	req, _ := http.NewRequest(http.MethodPost, srv2.URL+"/api/pid/import", bytes.NewReader(exportAfter))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies2 {
		req.AddCookie(c)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	data, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 201 {
		t.Fatalf("import: %d %s", resp.StatusCode, data)
	}
	var ir store.PIDImportResult
	_ = json.Unmarshal(data, &ir)
	if ir.DiagramID == 0 || ir.DiagramID == d.ID || ir.Components != 2 || ir.StateLogs != 1 || ir.LOTOLists != 1 || ir.LOTOPoints != 2 {
		t.Fatalf("import result: %s", data)
	}
	_, reexport := doJSON(t, srv2, http.MethodGet, fmt.Sprintf("/api/pid/diagrams/%d/export", ir.DiagramID), nil, cookies2)
	var ex2 store.PIDExport
	_ = json.Unmarshal(reexport, &ex2)
	ex.ExportedAt, ex2.ExportedAt = "", ""
	a, _ := json.Marshal(ex)
	b, _ := json.Marshal(ex2)
	if !bytes.Equal(a, b) {
		t.Fatalf("round trip differs:\n%s\n%s", a, b)
	}

	ex2.Components[1].Tag = strings.ToLower(ex2.Components[0].Tag)
	dupBody, _ := json.Marshal(ex2)
	req, _ = http.NewRequest(http.MethodPost, srv2.URL+"/api/pid/import", bytes.NewReader(dupBody))
	for _, c := range cookies2 {
		req.AddCookie(c)
	}
	resp, _ = http.DefaultClient.Do(req)
	data, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 409 {
		t.Fatalf("import duplicate tags: %d %s", resp.StatusCode, data)
	}
	req, _ = http.NewRequest(http.MethodPost, srv2.URL+"/api/pid/import", strings.NewReader("{\"format\":\"other\",\"version\":1}"))
	for _, c := range cookies2 {
		req.AddCookie(c)
	}
	resp, _ = http.DefaultClient.Do(req)
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("import wrong format: %d", resp.StatusCode)
	}
}
