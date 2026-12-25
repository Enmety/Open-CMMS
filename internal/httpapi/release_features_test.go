package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"open-cmms/internal/auth"
	"open-cmms/internal/db"
	"open-cmms/internal/models"
	"open-cmms/internal/seed"
	"open-cmms/internal/store"
)

func newReleaseTestServer(t *testing.T) (*Server, *http.Cookie) {
	t.Helper()
	dir := t.TempDir()
	sqlDB, err := db.Open(filepath.Join(dir, "cmms.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	st := store.New(sqlDB)
	if err := seed.EnsureDemo(st); err != nil {
		t.Fatal(err)
	}
	srv := New(st, false, dir)
	loginBody, _ := json.Marshal(map[string]string{"username": seed.DemoAdminUser, "password": seed.DemoAdminPass})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(loginBody))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("login failed: %d %s", rec.Code, rec.Body.String())
	}
	var sess *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == cookieName {
			sess = c
		}
	}
	if sess == nil {
		t.Fatal("missing session cookie")
	}
	return srv, sess
}

func doAuthedJSON(t *testing.T, srv *Server, cookie *http.Cookie, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.AddCookie(cookie)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestReleaseStorageImportsLayout(t *testing.T) {
	srv, sess := newReleaseTestServer(t)
	rec := doAuthedJSON(t, srv, sess, http.MethodGet, "/api/storage/info", nil)
	if rec.Code != 200 {
		t.Fatalf("storage info: %d %s", rec.Code, rec.Body.String())
	}
	var info struct {
		DataDir    string            `json:"data_dir"`
		ImportsDir string            `json:"imports_dir"`
		Subfolders map[string]string `json:"subfolders"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"assets", "pictures", "floorplans", "manuals"} {
		p := info.Subfolders[key]
		if p == "" {
			t.Fatalf("missing subfolder %s", key)
		}
		if fi, err := os.Stat(p); err != nil || !fi.IsDir() {
			t.Fatalf("subfolder %s not created at %s: %v", key, p, err)
		}
	}
	recOpen := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/storage/open-imports", nil)
	if recOpen.Code != 200 {
		t.Fatalf("open-imports: %d %s", recOpen.Code, recOpen.Body.String())
	}
}

func TestReleaseTeamMessagingTeamsSlackNotion(t *testing.T) {
	srv, sess := newReleaseTestServer(t)

	var mu sync.Mutex
	var teamsPayload, slackPayload, notionPayload map[string]any
	var notionAuth, notionVer string

	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		var doc map[string]any
		_ = json.NewDecoder(r.Body).Decode(&doc)
		switch r.URL.Path {
		case "/teams":
			teamsPayload = doc
		case "/slack":
			slackPayload = doc
		case "/v1/pages":
			notionPayload = doc
			notionAuth = r.Header.Get("Authorization")
			notionVer = r.Header.Get("Notion-Version")
		default:
			w.WriteHeader(404)
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer mock.Close()

	// Create technician with Teams email and Slack handle
	tech, err := srv.Store.CreateUser("alex_tech", "StrongPass!2026", string(auth.RoleTech), auth.Preset(auth.RoleTech))
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Store.SetUserMessagingHandles(tech.ID, "tech@example.com", "@alex_tech"); err != nil {
		t.Fatal(err)
	}

	// Save unified Team Messaging settings (Teams + Slack + Notion enabled)
	recCfg := doAuthedJSON(t, srv, sess, http.MethodPut, "/api/integrations/messaging", map[string]any{
		"auto_push_wo":       true,
		"app_base_url":       "http://cmms.example.local:8080",
		"teams_enabled":      true,
		"teams_webhook_url":  mock.URL + "/teams",
		"slack_enabled":      true,
		"slack_webhook_url":  mock.URL + "/slack",
		"notion_enabled":     true,
		"notion_token":       "secret_notion_test_token",
		"notion_database_id": "db-wo-12345",
		"notion_api_base":    mock.URL,
	})
	if recCfg.Code != 200 {
		t.Fatalf("put messaging config: %d %s", recCfg.Code, recCfg.Body.String())
	}

	// Create an asset & WO assigned to alex_tech, then push synchronously
	assets, _ := srv.Store.ListAssets()
	var assetID *int64
	if len(assets) > 0 {
		id := assets[0].ID
		assetID = &id
	}
	techID := tech.ID
	wo, err := srv.Store.CreateWorkOrder(models.WorkOrder{
		Title:       "Core Switch SFP+ Link Flap",
		Description: "Inspect fiber transceiver on port 49",
		AssetID:     assetID,
		AssigneeID:  &techID,
		Priority:    "high",
		Status:      "open",
	})
	if err != nil {
		t.Fatal(err)
	}

	results := srv.pushWorkOrderToMessaging(context.Background(), "http://cmms.example.local:8080", wo)
	if len(results) != 3 {
		t.Fatalf("expected 3 provider results, got %d: %+v", len(results), results)
	}
	for _, r := range results {
		if !r.OK {
			t.Fatalf("provider %s failed: %s", r.Provider, r.Error)
		}
	}

	// Verify Teams Adaptive Card payload, mention entity, and direct WO link
	rawTeams, _ := json.Marshal(teamsPayload)
	sTeams := string(rawTeams)
	if !strings.Contains(sTeams, "application/vnd.microsoft.card.adaptive") || !strings.Contains(sTeams, "tech@example.com") || !strings.Contains(sTeams, "/?wo=") {
		t.Fatalf("unexpected Teams payload: %s", sTeams)
	}

	// Verify Slack Block Kit payload, handle, and direct WO link
	rawSlack, _ := json.Marshal(slackPayload)
	sSlack := string(rawSlack)
	if !strings.Contains(sSlack, "@alex_tech") || !strings.Contains(sSlack, "/?wo=") || !strings.Contains(sSlack, "Core Switch SFP+ Link Flap") {
		t.Fatalf("unexpected Slack payload: %s", sSlack)
	}

	// Verify Notion /v1/pages payload, auth header, database_id, and WO link
	rawNotion, _ := json.Marshal(notionPayload)
	sNotion := string(rawNotion)
	if notionAuth != "Bearer secret_notion_test_token" || notionVer == "" {
		t.Fatalf("unexpected Notion headers: auth=%q ver=%q", notionAuth, notionVer)
	}
	if !strings.Contains(sNotion, "db-wo-12345") || !strings.Contains(sNotion, "tech@example.com") || !strings.Contains(sNotion, "/?wo=") {
		t.Fatalf("unexpected Notion payload: %s", sNotion)
	}

	// Verify Send Test and Share KPI endpoints
	recTest := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/integrations/messaging/test", map[string]any{})
	if recTest.Code != 200 {
		t.Fatalf("test messaging: %d %s", recTest.Code, recTest.Body.String())
	}
	recKPI := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/integrations/messaging/share-kpi", map[string]any{})
	if recKPI.Code != 200 {
		t.Fatalf("share KPI: %d %s", recKPI.Code, recKPI.Body.String())
	}
}

func TestReleaseUniFiDemoImportIdempotencyAndDedupedAutoWO(t *testing.T) {
	srv, sess := newReleaseTestServer(t)

	// 1. Demo Campus Scan
	recScan := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/integrations/unifi/demo-scan", nil)
	if recScan.Code != 200 {
		t.Fatalf("demo-scan: %d %s", recScan.Code, recScan.Body.String())
	}
	var scanDoc struct {
		Devices []map[string]any `json:"devices"`
	}
	_ = json.Unmarshal(recScan.Body.Bytes(), &scanDoc)
	if len(scanDoc.Devices) < 10 {
		t.Fatalf("expected >=10 demo campus devices, got %d", len(scanDoc.Devices))
	}

	// 2. First 1-click import creates all devices
	recImp1 := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/integrations/unifi/import", map[string]any{"demo": true})
	if recImp1.Code != 200 {
		t.Fatalf("import 1: %d %s", recImp1.Code, recImp1.Body.String())
	}
	var imp1 struct {
		Created int `json:"created"`
		Updated int `json:"updated"`
	}
	_ = json.Unmarshal(recImp1.Body.Bytes(), &imp1)
	if imp1.Created != len(scanDoc.Devices) || imp1.Updated != 0 {
		t.Fatalf("expected %d created / 0 updated on first import, got %+v", len(scanDoc.Devices), imp1)
	}

	// 3. Second import is 100% idempotent (0 created, all updated)
	recImp2 := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/integrations/unifi/import", map[string]any{"demo": true})
	if recImp2.Code != 200 {
		t.Fatalf("import 2: %d %s", recImp2.Code, recImp2.Body.String())
	}
	var imp2 struct {
		Created int `json:"created"`
		Updated int `json:"updated"`
	}
	_ = json.Unmarshal(recImp2.Body.Bytes(), &imp2)
	if imp2.Created != 0 || imp2.Updated != len(scanDoc.Devices) {
		t.Fatalf("expected 0 created / %d updated on second import, got %+v", len(scanDoc.Devices), imp2)
	}

	// 4. Health check with simulated offline device opens exactly 1 WO, then deduplicates on repeat
	recHC1 := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/integrations/unifi/health-check", map[string]any{
		"simulate_offline_ids": []string{"unifi-demo-door-01"},
	})
	if recHC1.Code != 200 {
		t.Fatalf("health-check 1: %d %s", recHC1.Code, recHC1.Body.String())
	}
	var hc1 struct {
		Offline           int `json:"offline"`
		WorkOrdersOpened  int `json:"work_orders_opened"`
		WorkOrdersDeduped int `json:"work_orders_deduped"`
	}
	_ = json.Unmarshal(recHC1.Body.Bytes(), &hc1)
	if hc1.Offline != 1 || hc1.WorkOrdersOpened != 1 || hc1.WorkOrdersDeduped != 0 {
		t.Fatalf("unexpected hc1: %+v", hc1)
	}

	recHC2 := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/integrations/unifi/health-check", map[string]any{
		"simulate_offline_ids": []string{"unifi-demo-door-01"},
	})
	if recHC2.Code != 200 {
		t.Fatalf("health-check 2: %d %s", recHC2.Code, recHC2.Body.String())
	}
	var hc2 struct {
		Offline           int `json:"offline"`
		WorkOrdersOpened  int `json:"work_orders_opened"`
		WorkOrdersDeduped int `json:"work_orders_deduped"`
	}
	_ = json.Unmarshal(recHC2.Body.Bytes(), &hc2)
	if hc2.Offline != 1 || hc2.WorkOrdersOpened != 0 || hc2.WorkOrdersDeduped != 1 {
		t.Fatalf("expected deduped WO on repeat health check, got %+v", hc2)
	}
}
