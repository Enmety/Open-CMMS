package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"open-cmms/internal/backup"
	"open-cmms/internal/models"
	"open-cmms/internal/seed"
	"open-cmms/internal/tmpl"
)

func TestV121ParentOrderImportAndRollback(t *testing.T) {
	srv, st := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)

	parent := int64(1)
	pack := tmpl.Pack{
		Name: "Ordered Shop",
		Locations: []models.Location{
			{ID: 2, Name: "Alpha Bay", Kind: "room", ParentID: &parent},
			{ID: 1, Name: "Zebra Hall", Kind: "building"},
		},
	}
	raw, _ := json.Marshal(pack)
	res := postRaw(t, srv, "/api/templates/import", raw, cookies)
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("import reversed locations %d %s", res.StatusCode, b)
	}
	res.Body.Close()
	locs, _ := st.ListLocations()
	var hall, bay models.Location
	for _, loc := range locs {
		if loc.Name == "Zebra Hall" {
			hall = loc
		}
		if loc.Name == "Alpha Bay" {
			bay = loc
		}
	}
	if hall.ID == 0 || bay.ParentID == nil || *bay.ParentID != hall.ID {
		t.Fatalf("parent link hall=%#v bay=%#v", hall, bay)
	}

	res = get(t, srv, "/api/templates/export", cookies, nil)
	var exported tmpl.Pack
	decode(t, res, &exported)
	if len(exported.Locations) < 2 || exported.Locations[0].ParentID != nil {
		names := []string{}
		for _, loc := range exported.Locations {
			names = append(names, loc.Name)
		}
		t.Fatalf("export not parent-first %v", names)
	}
	seenParent := false
	for _, loc := range exported.Locations {
		if loc.Name == "Alpha Bay" && !seenParent {
			t.Fatal("child exported before parent")
		}
		if loc.Name == "Zebra Hall" {
			seenParent = true
		}
	}

	before, _ := st.ListLocations()
	bad := tmpl.Pack{
		Name:      "Should Roll Back",
		Locations: []models.Location{{ID: 9, Name: "Do Not Keep", Kind: "building"}},
		Assets:    []models.Asset{{ID: 3, Name: "Ghost Press", Kind: "welder", ParentAssetID: ptrID(99999)}},
	}
	raw, _ = json.Marshal(bad)
	res = postRaw(t, srv, "/api/templates/import", raw, cookies)
	if res.StatusCode < 400 {
		t.Fatalf("bad import status %d", res.StatusCode)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !bytes.Contains(body, []byte("error")) {
		t.Fatalf("missing error %s", body)
	}
	after, _ := st.ListLocations()
	if len(after) != len(before) {
		t.Fatalf("import mutated locations %d -> %d", len(before), len(after))
	}
	for _, loc := range after {
		if loc.Name == "Do Not Keep" {
			t.Fatal("failed import left a location")
		}
	}
}

func TestV121BackupRestoreRollbackAndEmpty(t *testing.T) {
	srv, st := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := postJSON(t, srv, "/api/locations", map[string]any{"name": "Keep Me", "kind": "building"}, cookies)
	res.Body.Close()
	before, _ := st.ListLocations()

	bad := map[string]any{
		"version": "1.2.1", "org_name": "Broken",
		"locations": []map[string]any{{"id": 1, "name": "Should Not Stick", "kind": "building"}},
		"assets":    []map[string]any{{"id": 4, "name": "Orphan", "kind": "lift", "parent_asset_id": 424242}},
	}
	plain, _ := json.Marshal(bad)
	blob, err := backup.Seal("shop-pass-1", plain)
	if err != nil {
		t.Fatal(err)
	}
	res = postBackup(t, srv, blob, "shop-pass-1", cookies)
	if res.StatusCode < 400 {
		t.Fatalf("bad restore %d", res.StatusCode)
	}
	res.Body.Close()
	after, _ := st.ListLocations()
	if len(after) != len(before) {
		t.Fatalf("restore mutated %d -> %d", len(before), len(after))
	}
	found := false
	for _, loc := range after {
		if loc.Name == "Keep Me" {
			found = true
		}
		if loc.Name == "Should Not Stick" {
			t.Fatal("failed restore wrote a building")
		}
	}
	if !found {
		t.Fatal("Keep Me missing")
	}

	res = postJSON(t, srv, "/api/workspace/reset", map[string]any{"confirm": "START BLANK", "facility_name": "Empty Shop"}, cookies)
	res.Body.Close()
	res = postJSON(t, srv, "/api/backup/export", map[string]string{"passphrase": "empty-pass-1"}, cookies)
	emptyBlob, _ := io.ReadAll(res.Body)
	res.Body.Close()
	res = postJSON(t, srv, "/api/workspace", map[string]string{"facility_name": "Renamed"}, cookies)
	res.Body.Close()
	res = postBackup(t, srv, emptyBlob, "empty-pass-1", cookies)
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("empty restore %d %s", res.StatusCode, b)
	}
	res.Body.Close()
	if st.Setting("org_name", "") != "Empty Shop" {
		t.Fatalf("org after empty restore %s", st.Setting("org_name", ""))
	}
	locs, _ := st.ListLocations()
	if len(locs) != 0 {
		t.Fatalf("empty restore locations %#v", locs)
	}

	res = postJSON(t, srv, "/api/locations", map[string]any{"name": "Weld Hall", "kind": "building"}, cookies)
	var hall models.Location
	decode(t, res, &hall)
	res = postJSON(t, srv, "/api/locations", map[string]any{"name": "Alpha Bay", "kind": "room", "parent_id": hall.ID}, cookies)
	res.Body.Close()
	res = postJSON(t, srv, "/api/backup/export", map[string]string{"passphrase": "full-pass-1"}, cookies)
	full, _ := io.ReadAll(res.Body)
	res.Body.Close()
	opened, err := backup.Open("full-pass-1", full)
	if err != nil {
		t.Fatal(err)
	}
	var snap struct {
		Locations []models.Location `json:"locations"`
	}
	if err := json.Unmarshal(opened, &snap); err != nil {
		t.Fatal(err)
	}
	if len(snap.Locations) < 2 || snap.Locations[0].Name != "Weld Hall" {
		t.Fatalf("backup locations not parent-first %#v", snap.Locations)
	}
}

func TestV121WizardPersistsAcrossLogin(t *testing.T) {
	srv, _ := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := get(t, srv, "/api/me", cookies, nil)
	var me map[string]any
	decode(t, res, &me)
	if me["wizard_completed"] != false {
		t.Fatalf("fresh wizard %#v", me["wizard_completed"])
	}
	res = postJSON(t, srv, "/api/workspace/wizard", map[string]any{}, cookies)
	if res.StatusCode != 200 {
		t.Fatalf("wizard %d", res.StatusCode)
	}
	res.Body.Close()
	cookies = login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res = get(t, srv, "/api/me", cookies, nil)
	decode(t, res, &me)
	if me["wizard_completed"] != true {
		t.Fatalf("wizard not persisted %#v", me["wizard_completed"])
	}
}

func TestV121PMIntervalRecalculatesNextDue(t *testing.T) {
	srv, st := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	assets, _ := st.ListAssets()
	res := postJSON(t, srv, "/api/pm-schedules", map[string]any{"name": "Weld inspect", "asset_id": assets[0].ID, "interval_days": 7}, cookies)
	var pm models.PMSchedule
	decode(t, res, &pm)
	want := time.Now().UTC().AddDate(0, 0, 7).Format("2006-01-02")
	if pm.NextDue != want {
		t.Fatalf("create due %s", pm.NextDue)
	}
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/pm-schedules/"+itoa(pm.ID), bytes.NewReader(mustJSON(map[string]any{
		"name": pm.Name, "asset_id": assets[0].ID, "interval_days": 21, "next_due": pm.NextDue, "inspect_first": true,
	})))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	decode(t, res, &pm)
	want = time.Now().UTC().AddDate(0, 0, 21).Format("2006-01-02")
	if pm.NextDue != want {
		t.Fatalf("updated due %s want %s", pm.NextDue, want)
	}
	custom := "2030-01-15"
	req, _ = http.NewRequest(http.MethodPut, srv.URL+"/api/pm-schedules/"+itoa(pm.ID), bytes.NewReader(mustJSON(map[string]any{
		"name": pm.Name, "interval_days": 10, "next_due": custom,
	})))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, _ = http.DefaultClient.Do(req)
	decode(t, res, &pm)
	if pm.NextDue != custom {
		t.Fatalf("custom due %s", pm.NextDue)
	}
}

func TestV121PrintTemplates(t *testing.T) {
	srv, st := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := putJSON(t, srv, "/api/print/template", map[string]any{
		"id": "baseline", "name": "Baseline (Free)", "tier": "baseline",
		"companyName": "Fab Shop Letterhead", "address": "12 Weld St", "contactLine": "desk@example.test",
		"accentColor": "#1f4e79", "borderStyle": "clean", "headerAlign": "left",
		"footerText": "Printed in the shop", "showSignoff": true, "showPartsBox": true,
	}, cookies)
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("save pack %d %s", res.StatusCode, b)
	}
	res.Body.Close()
	res = get(t, srv, "/api/print/template/export", cookies, nil)
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !bytes.Contains(body, []byte("Fab Shop Letterhead")) {
		t.Fatalf("export pack %s", body)
	}
	res = postRaw(t, srv, "/api/print/template/import", []byte(`{"id":"gold","name":"Gold Trim","tier":"branded","companyName":"Executive Letterhead","borderStyle":"gold-trim","headerAlign":"center","footerText":"Gold footer","showSignoff":true,"showPartsBox":true}`), cookies)
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("import pack %d %s", res.StatusCode, b)
	}
	res.Body.Close()
	if !strings.Contains(st.Setting("print_template", ""), "Executive Letterhead") {
		t.Fatalf("stored %s", st.Setting("print_template", ""))
	}
	wos, _ := st.ListWorkOrders()
	if len(wos) == 0 {
		t.Fatal("no work orders")
	}
	res = get(t, srv, "/api/print/work-orders/"+itoa(wos[0].ID), cookies, nil)
	html, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || !bytes.Contains(html, []byte(wos[0].Number)) || !bytes.Contains(html, []byte("Technician")) || !bytes.Contains(html, []byte("Executive Letterhead")) {
		t.Fatalf("wo print %d %s", res.StatusCode, html[:min(200, len(html))])
	}
	res = get(t, srv, "/api/print/kpis?range=1M", cookies, nil)
	html, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if !bytes.Contains(html, []byte("Open Work Orders")) || !bytes.Contains(html, []byte("1M")) || !bytes.Contains(html, []byte("Completion Rate")) {
		t.Fatalf("kpi print %s", html[:min(240, len(html))])
	}
	res = get(t, srv, "/api/print/template/schema", cookies, nil)
	schema, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !bytes.Contains(schema, []byte("baseline")) || !bytes.Contains(schema, []byte("companyName")) {
		t.Fatalf("schema %s", schema)
	}
}

func postRaw(t *testing.T, srv *httptest.Server, path string, body []byte, cookies []*http.Cookie) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func putJSON(t *testing.T, srv *httptest.Server, path string, body any, cookies []*http.Cookie) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPut, srv.URL+path, bytes.NewReader(mustJSON(body)))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func postBackup(t *testing.T, srv *httptest.Server, blob []byte, pass string, cookies []*http.Cookie) *http.Response {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("backup", "workspace.cmms.enc")
	_, _ = fw.Write(blob)
	_ = mw.WriteField("passphrase", pass)
	_ = mw.Close()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/backup/restore", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func ptrID(id int64) *int64 { return &id }
