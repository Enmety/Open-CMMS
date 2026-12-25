package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"mime/multipart"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"open-cmms/internal/auth"
	"open-cmms/internal/db"
	"open-cmms/internal/models"
	"open-cmms/internal/seed"
	"open-cmms/internal/store"
	"open-cmms/internal/tmpl"
	"github.com/pquerna/otp/totp"
)

func testServer(t *testing.T) (*httptest.Server, *store.Store) {
	t.Helper()
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "cmms.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	mode, err := db.JournalMode(sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(mode, "wal") {
		t.Fatalf("expected WAL, got %s", mode)
	}
	st := store.New(sqlDB)
	if err := seed.EnsureDemo(st); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(st, false, t.TempDir()).Handler())
	t.Cleanup(srv.Close)
	return srv, st
}

func login(t *testing.T, srv *httptest.Server, user, pass string) []*http.Cookie {
	t.Helper()
	res := postJSON(t, srv, "/api/auth/login", map[string]string{"username": user, "password": pass}, nil)
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("login %s: %d", user, res.StatusCode)
	}
	return res.Cookies()
}

func postJSON(t *testing.T, srv *httptest.Server, path string, body any, cookies []*http.Cookie) *http.Response {
	t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+path, bytes.NewReader(b))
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

func get(t *testing.T, srv *httptest.Server, path string, cookies []*http.Cookie, headers map[string]string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, srv.URL+path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func decode(t *testing.T, res *http.Response, dest any) {
	t.Helper()
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(dest); err != nil {
		t.Fatal(err)
	}
}

func TestLoginRejectsBadPassword(t *testing.T) {
	srv, _ := testServer(t)
	res := postJSON(t, srv, "/api/auth/login", map[string]string{"username": "admin", "password": "nope"}, nil)
	defer res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatalf("got %d", res.StatusCode)
	}
}

func TestArgon2idStoredHash(t *testing.T) {
	_, st := testServer(t)
	u, err := st.UserByUsername("admin")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(u.PasswordHash, "$argon2id$") {
		t.Fatalf("hash %s", u.PasswordHash)
	}
	if !auth.VerifyPassword(seed.DemoAdminPass, u.PasswordHash) {
		t.Fatal("demo password should verify")
	}
}

func TestTOTPEnrollmentAndLogin(t *testing.T) {
	srv, st := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := postJSON(t, srv, "/api/auth/totp/setup", map[string]string{}, cookies)
	var setup map[string]string
	decode(t, res, &setup)
	code, err := totp.GenerateCode(setup["secret"], time.Now())
	if err != nil {
		t.Fatal(err)
	}
	res = postJSON(t, srv, "/api/auth/totp/confirm", map[string]string{"code": code}, cookies)
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("confirm %d %s", res.StatusCode, b)
	}
	res.Body.Close()

	res = postJSON(t, srv, "/api/auth/login", map[string]string{"username": "admin", "password": seed.DemoAdminPass}, nil)
	var loginRes map[string]any
	pending := res.Cookies()
	decode(t, res, &loginRes)
	if loginRes["need_totp"] != true {
		t.Fatalf("expected totp challenge, got %#v", loginRes)
	}
	res = get(t, srv, "/api/assets", pending, nil)
	if res.StatusCode != 401 {
		t.Fatalf("pending totp session must not access assets, got %d", res.StatusCode)
	}
	res.Body.Close()
	code, _ = totp.GenerateCode(setup["secret"], time.Now())
	res = postJSON(t, srv, "/api/auth/totp", map[string]string{"code": code}, pending)
	if res.StatusCode != 200 {
		t.Fatalf("totp login %d", res.StatusCode)
	}
	res.Body.Close()
	u, _ := st.UserByUsername("admin")
	if !u.TOTPEnabled {
		t.Fatal("totp should be enabled")
	}
}

func TestRBACViewerCannotCreateWorkOrder(t *testing.T) {
	srv, _ := testServer(t)
	cookies := login(t, srv, seed.DemoViewerUser, seed.DemoViewerPass)
	res := postJSON(t, srv, "/api/work-orders", map[string]any{"title": "Nope"}, cookies)
	defer res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("viewer create wo: %d", res.StatusCode)
	}
	res = get(t, srv, "/api/assets", cookies, nil)
	if res.StatusCode != 200 {
		t.Fatalf("viewer should view assets, got %d", res.StatusCode)
	}
	res.Body.Close()
}

func TestRBACTechCannotApprovePM(t *testing.T) {
	srv, st := testServer(t)
	cookies := login(t, srv, seed.DemoTechUser, seed.DemoTechPass)
	pms, _ := st.ListPMSchedules()
	var id int64
	for _, p := range pms {
		if !p.Approved {
			id = p.ID
			break
		}
	}
	res := postJSON(t, srv, "/api/pm-schedules/"+itoa(id)+"/approve", map[string]any{}, cookies)
	defer res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("tech approve: %d", res.StatusCode)
	}
}

func TestAuditLogAppendOnlyAndRecordsCRUD(t *testing.T) {
	srv, st := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := postJSON(t, srv, "/api/locations", map[string]any{"name": "Annex", "kind": "building"}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("create location %d", res.StatusCode)
	}
	res.Body.Close()
	entries, err := st.ListAudit(50)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range entries {
		if e.Action == "create" && e.EntityType == "location" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected audit row for location create")
	}
	_, err = st.DB.Exec(`UPDATE audit_log SET action='tamper' WHERE id=1`)
	if err == nil {
		t.Fatal("audit_log updates must be rejected")
	}
	_, err = st.DB.Exec(`DELETE FROM audit_log WHERE id=1`)
	if err == nil {
		t.Fatal("audit_log deletes must be rejected")
	}
}

func TestCRUDAssetsAndWorkOrders(t *testing.T) {
	srv, _ := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := postJSON(t, srv, "/api/assets", map[string]any{"name": "SHOP-SAW-01", "kind": "equipment", "status": "operational"}, cookies)
	var asset models.Asset
	decode(t, res, &asset)
	if asset.ID == 0 {
		t.Fatal("asset id")
	}
	res = postJSON(t, srv, "/api/work-orders", map[string]any{"title": "Inspect saw guard", "asset_id": asset.ID, "inspect_first": true}, cookies)
	var wo models.WorkOrder
	decode(t, res, &wo)
	if wo.Number == "" || !wo.InspectFirst && wo.Title == "" {
		t.Fatalf("wo %#v", wo)
	}
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/work-orders/"+itoa(wo.ID), bytes.NewReader(mustJSON(map[string]any{
		"title": wo.Title, "status": "done", "priority": "normal", "asset_id": asset.ID, "inspect_first": true,
	})))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Fatalf("update wo %d", res.StatusCode)
	}
	res.Body.Close()
}

func TestCustomFieldsAddRenameHideReorder(t *testing.T) {
	srv, _ := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := postJSON(t, srv, "/api/custom-fields", map[string]any{"entity": "asset", "label": "Rack unit"}, cookies)
	var def models.CustomFieldDef
	decode(t, res, &def)
	if def.FieldKey == "" {
		t.Fatal("expected generated key")
	}
	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/custom-fields/"+itoa(def.ID), bytes.NewReader(mustJSON(map[string]any{
		"label": "Rack position", "field_type": "text", "hidden": true, "sort_order": 9,
	})))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 200 {
		t.Fatalf("rename/hide %d", res.StatusCode)
	}
	res.Body.Close()
	res = get(t, srv, "/api/custom-fields?entity=asset", cookies, nil)
	var defs []models.CustomFieldDef
	decode(t, res, &defs)
	res = postJSON(t, srv, "/api/custom-fields/reorder", map[string]any{"entity": "asset", "ids": reverseIDs(defs)}, cookies)
	if res.StatusCode != 200 {
		t.Fatalf("reorder %d", res.StatusCode)
	}
	res.Body.Close()
}

func TestAnalyticsEndpoint(t *testing.T) {
	srv, _ := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := get(t, srv, "/api/analytics", cookies, nil)
	var a models.Analytics
	decode(t, res, &a)
	if a.AssetCount == 0 || a.PMVsReactiveRatio == "" {
		t.Fatalf("analytics %#v", a)
	}
}

func TestTemplateImportExport(t *testing.T) {
	srv, st := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := get(t, srv, "/api/templates/export", cookies, nil)
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	pack, err := tmpl.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Assets) == 0 {
		t.Fatal("export should include assets")
	}
	res = get(t, srv, "/api/templates/starter", cookies, nil)
	yamlBytes, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !bytes.Contains(yamlBytes, []byte("Sample Facility")) {
		t.Fatal("starter template missing")
	}
	before, _ := st.ListLocations()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/templates/import", bytes.NewReader(yamlBytes))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("import %d %s", res.StatusCode, b)
	}
	res.Body.Close()
	after, _ := st.ListLocations()
	if len(after) <= len(before) {
		t.Fatal("import should add locations")
	}
}

func TestReadOnlyAPITokens(t *testing.T) {
	srv, _ := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := postJSON(t, srv, "/api/tokens", map[string]string{"name": "lab"}, cookies)
	var tok models.APIToken
	decode(t, res, &tok)
	if tok.Token == "" {
		t.Fatal("token secret returned once")
	}
	res = get(t, srv, "/api/v1/assets", nil, map[string]string{"Authorization": "Bearer " + tok.Token})
	if res.StatusCode != 200 {
		t.Fatalf("token assets %d", res.StatusCode)
	}
	res.Body.Close()
	res = get(t, srv, "/api/v1/analytics", nil, map[string]string{"Authorization": "Bearer " + tok.Token})
	if res.StatusCode != 200 {
		t.Fatalf("token analytics %d", res.StatusCode)
	}
	res.Body.Close()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/assets", bytes.NewReader([]byte(`{"name":"x"}`)))
	req.Header.Set("Authorization", "Bearer "+tok.Token)
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode == 200 || res.StatusCode == 201 {
		t.Fatal("read-only API must not create assets")
	}
	res.Body.Close()
	res = get(t, srv, "/api/v1/assets", nil, nil)
	if res.StatusCode != 401 {
		t.Fatalf("missing token %d", res.StatusCode)
	}
	res.Body.Close()
}

func TestDailySeriesAndCampusSeed(t *testing.T) {
	srv, _ := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := get(t, srv, "/api/analytics", cookies, nil)
	var a models.Analytics
	decode(t, res, &a)
	if len(a.DailySeries) < 360 {
		t.Fatalf("expected a year of daily points, got %d", len(a.DailySeries))
	}
	nonzero := 0
	for _, p := range a.DailySeries {
		if p.WorkOrders > 0 {
			nonzero++
		}
	}
	if nonzero < 100 {
		t.Fatalf("daily history too sparse: %d", nonzero)
	}
	if len(a.HourlySeries) != 24 {
		t.Fatalf("hourly series %d", len(a.HourlySeries))
	}
	res = get(t, srv, "/api/campus", cookies, nil)
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || !bytes.Contains(raw, []byte("Main Sanctuary / Studio")) {
		t.Fatalf("campus payload %d %s", res.StatusCode, raw)
	}
}

func TestPhotoUploadAndTag(t *testing.T) {
	srv, _ := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	fw, err := w.CreateFormFile("photo", "intake.png")
	if err != nil {
		t.Fatal(err)
	}
	// 1x1 PNG
	png := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137, 0, 0, 0, 10, 73, 68, 65, 84, 120, 156, 99, 0, 1, 0, 0, 5, 0, 1, 13, 10, 45, 180, 0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130}
	if _, err := fw.Write(png); err != nil {
		t.Fatal(err)
	}
	_ = w.WriteField("building", "Main Sanctuary / Studio")
	_ = w.Close()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/photos", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var photo models.SitePhoto
	decode(t, res, &photo)
	if photo.ID == 0 || photo.Building == "" {
		t.Fatalf("photo %#v", photo)
	}
	put, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/photos/"+itoa(photo.ID), bytes.NewReader(mustJSON(map[string]any{
		"building": "Main Sanctuary / Studio", "floor": "Top Floor", "room": "Camera Loft", "asset_name": "CAM-LOFT-01", "pin_id": "CAM-LOFT-01",
	})))
	put.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		put.AddCookie(c)
	}
	res, _ = http.DefaultClient.Do(put)
	decode(t, res, &photo)
	if photo.Floor != "Top Floor" || photo.PinID != "CAM-LOFT-01" {
		t.Fatalf("tagged %#v", photo)
	}
	res = get(t, srv, photo.URL, cookies, nil)
	if res.StatusCode != 200 {
		t.Fatalf("photo file %d", res.StatusCode)
	}
	res.Body.Close()
}

func TestOpenAPIAndUI(t *testing.T) {
	srv, _ := testServer(t)
	res := get(t, srv, "/api/v1/openapi.yaml", nil, nil)
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || !bytes.Contains(body, []byte("Open-Source CMMS")) {
		t.Fatalf("openapi %d", res.StatusCode)
	}
	res = get(t, srv, "/", nil, nil)
	html, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || !bytes.Contains(html, []byte("Open-CMMS")) {
		t.Fatal("ui not served")
	}
}

func TestAddMemberPreset(t *testing.T) {
	srv, _ := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := postJSON(t, srv, "/api/users", map[string]any{
		"username": "nighttech", "password": "ChangeMe-Night-1!", "role": "Tech",
		"permissions": auth.Preset(auth.RoleTech),
	}, cookies)
	if res.StatusCode != 201 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("add member %d %s", res.StatusCode, b)
	}
	res.Body.Close()
	login(t, srv, "nighttech", "ChangeMe-Night-1!")
}

func itoa(n int64) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(
		jsonNumber(n), "\n", ""), " ", ""))
}

func jsonNumber(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func TestV12BlankCRUDCampusAndBackup(t *testing.T) {
	srv, st := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)

	res := postJSON(t, srv, "/api/workspace/reset", map[string]any{"confirm": "START BLANK", "facility_name": "Alfred Bakery"}, cookies)
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("reset %d %s", res.StatusCode, b)
	}
	res.Body.Close()
	locs, _ := st.ListLocations()
	assets, _ := st.ListAssets()
	wos, _ := st.ListWorkOrders()
	pms, _ := st.ListPMSchedules()
	if len(locs) != 0 || len(assets) != 0 || len(wos) != 0 || len(pms) != 0 {
		t.Fatalf("workspace not blank: loc=%d asset=%d wo=%d pm=%d", len(locs), len(assets), len(wos), len(pms))
	}
	if st.Setting("org_name", "") != "Alfred Bakery" {
		t.Fatalf("org %s", st.Setting("org_name", ""))
	}
	res = get(t, srv, "/api/campus", cookies, nil)
	var campus struct {
		Buildings []map[string]any `json:"buildings"`
	}
	decode(t, res, &campus)
	if len(campus.Buildings) != 0 {
		t.Fatalf("campus should be empty %#v", campus.Buildings)
	}

	res = postJSON(t, srv, "/api/locations", map[string]any{"name": "Bake House", "kind": "building", "color": "#c47b2b"}, cookies)
	var building models.Location
	decode(t, res, &building)
	if building.ID == 0 {
		t.Fatal("building")
	}
	res = postJSON(t, srv, "/api/locations", map[string]any{"name": "Oven Room", "kind": "room", "parent_id": building.ID}, cookies)
	var room models.Location
	decode(t, res, &room)
	res = postJSON(t, srv, "/api/assets", map[string]any{"name": "Deck Oven 1", "kind": "oven", "location_id": room.ID, "status": "operational", "serial": "OV-1"}, cookies)
	var asset models.Asset
	decode(t, res, &asset)
	res = postJSON(t, srv, "/api/pm-schedules", map[string]any{"name": "Oven inspect", "asset_id": asset.ID, "interval_days": 14, "checklist": []string{"Check door seal"}}, cookies)
	var pm models.PMSchedule
	decode(t, res, &pm)
	if !pm.InspectFirst {
		t.Fatal("pm should default inspect-first")
	}
	wantDue := time.Now().UTC().AddDate(0, 0, 14).Format("2006-01-02")
	if pm.NextDue != wantDue {
		t.Fatalf("pm next due %s want %s", pm.NextDue, wantDue)
	}

	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/locations/"+itoa(building.ID), bytes.NewReader(mustJSON(map[string]any{
		"name": "Bake House", "kind": "building", "color": "#8a4b3a",
	})))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 200 {
		t.Fatalf("edit building %d", res.StatusCode)
	}
	res.Body.Close()

	res = get(t, srv, "/api/campus", cookies, nil)
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !bytes.Contains(raw, []byte("Bake House")) || !bytes.Contains(raw, []byte("Deck Oven 1")) || !bytes.Contains(raw, []byte("Oven Room")) {
		t.Fatalf("dynamic campus %s", raw)
	}
	if bytes.Contains(raw, []byte("Main Sanctuary")) {
		t.Fatal("sample campus leaked")
	}

	res = get(t, srv, "/api/templates/export", cookies, nil)
	exported, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if bytes.Contains(exported, []byte("EDIT-WS-01")) || !bytes.Contains(exported, []byte("Deck Oven 1")) {
		t.Fatalf("template export not clean %s", exported)
	}
	res = postJSON(t, srv, "/api/work-orders", map[string]any{"title": "Inspect oven door", "asset_id": asset.ID, "inspect_first": true}, cookies)
	res.Body.Close()
	res = get(t, srv, "/api/templates/export?include_work_orders=1", cookies, nil)
	exported, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if !bytes.Contains(exported, []byte("Inspect oven door")) {
		t.Fatalf("include work orders missing %s", exported)
	}

	res = postJSON(t, srv, "/api/backup/export", map[string]string{"passphrase": "bakery-pass-1"}, cookies)
	blob, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || len(blob) < 40 {
		t.Fatalf("backup export %d %d", res.StatusCode, len(blob))
	}

	res = postJSON(t, srv, "/api/workspace/reset", map[string]any{"confirm": "START BLANK", "facility_name": "Temp"}, cookies)
	res.Body.Close()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("backup", "workspace.cmms.enc")
	_, _ = fw.Write(blob)
	_ = mw.WriteField("passphrase", "wrong-pass-9")
	_ = mw.Close()
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/api/backup/restore", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 400 {
		t.Fatalf("wrong passphrase should fail, got %d", res.StatusCode)
	}
	res.Body.Close()

	body.Reset()
	mw = multipart.NewWriter(&body)
	fw, _ = mw.CreateFormFile("backup", "workspace.cmms.enc")
	_, _ = fw.Write(blob)
	_ = mw.WriteField("passphrase", "bakery-pass-1")
	_ = mw.Close()
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/api/backup/restore", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("restore %d %s", res.StatusCode, b)
	}
	res.Body.Close()
	assets, _ = st.ListAssets()
	if len(assets) != 1 || assets[0].Name != "Deck Oven 1" {
		t.Fatalf("restored assets %#v", assets)
	}

	req, _ = http.NewRequest(http.MethodDelete, srv.URL+"/api/pm-schedules/"+itoa(pm.ID), nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	// pm id changed after restore; delete current pm
	pms, _ = st.ListPMSchedules()
	if len(pms) == 0 {
		t.Fatal("pm missing after restore")
	}
	req, _ = http.NewRequest(http.MethodDelete, srv.URL+"/api/pm-schedules/"+itoa(pms[0].ID), nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 200 {
		t.Fatalf("delete pm %d", res.StatusCode)
	}
	res.Body.Close()
	req, _ = http.NewRequest(http.MethodDelete, srv.URL+"/api/assets/"+itoa(assets[0].ID), nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 200 {
		t.Fatalf("delete asset %d", res.StatusCode)
	}
	res.Body.Close()
	locs, _ = st.ListLocations()
	var bakeID int64
	for _, loc := range locs {
		if loc.Name == "Bake House" {
			bakeID = loc.ID
		}
	}
	req, _ = http.NewRequest(http.MethodDelete, srv.URL+"/api/locations/"+itoa(bakeID), nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 200 {
		t.Fatalf("delete building %d", res.StatusCode)
	}
	res.Body.Close()
	locs, _ = st.ListLocations()
	if len(locs) != 0 {
		t.Fatalf("cascade delete left %#v", locs)
	}
}

func reverseIDs(defs []models.CustomFieldDef) []int64 {
	ids := make([]int64, len(defs))
	for i, d := range defs {
		ids[len(defs)-1-i] = d.ID
	}
	return ids
}
