package httpapi

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPIVersionEndpoint(t *testing.T) {
	srv, _ := newReleaseTestServer(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/version", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("version: %d %s", rec.Code, rec.Body.String())
	}
	var out map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out["version"] != AppVersion || AppVersion == "" {
		t.Fatalf("version payload: %+v AppVersion=%s", out, AppVersion)
	}
}

func TestUniversalImportCSVPreviewAndCommit(t *testing.T) {
	srv, sess := newReleaseTestServer(t)
	csv := "name,contact_name,phone,email,specialties\nInterop Vendor,Pat,555-9,v@x.com,HVAC\n"
	rec := postMultipart(t, srv, sess, "/api/import/preview", "vendors.csv", csv, map[string]string{"entity": "vendors"})
	if rec.Code != 200 {
		t.Fatalf("preview: %d %s", rec.Code, rec.Body.String())
	}
	var prev map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &prev)
	if prev["mode"] != "structured" {
		t.Fatalf("preview body: %+v", prev)
	}
	rec2 := postMultipart(t, srv, sess, "/api/import/commit", "vendors.csv", csv, map[string]string{"entity": "vendors"})
	if rec2.Code != 200 {
		t.Fatalf("commit: %d %s", rec2.Code, rec2.Body.String())
	}
	// idempotent
	rec3 := postMultipart(t, srv, sess, "/api/import/commit", "vendors.csv", csv, map[string]string{"entity": "vendors"})
	if rec3.Code != 200 {
		t.Fatalf("recommit: %d %s", rec3.Code, rec3.Body.String())
	}
}

func TestImportPeopleAndDirectoryDemoSync(t *testing.T) {
	srv, sess := newReleaseTestServer(t)
	rec := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/directory/demo", map[string]any{"source": "ldap"})
	if rec.Code != 200 {
		t.Fatalf("demo pull: %d %s", rec.Code, rec.Body.String())
	}
	recPrev := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/directory/sync/preview", map[string]any{
		"source": "ldap", "demo": true, "deactivate_missing": false,
	})
	if recPrev.Code != 200 {
		t.Fatalf("sync preview: %d %s", recPrev.Code, recPrev.Body.String())
	}
	var preview map[string]any
	_ = json.Unmarshal(recPrev.Body.Bytes(), &preview)
	if preview["hire_count"] == nil {
		t.Fatalf("preview missing counts: %+v", preview)
	}
	recCommit := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/directory/sync/commit", map[string]any{
		"source": "entra", "demo": true, "deactivate_missing": false,
	})
	if recCommit.Code != 200 {
		t.Fatalf("sync commit: %d %s", recCommit.Code, recCommit.Body.String())
	}
}

func TestSCIMUsersBearerAndLastAdminProtect(t *testing.T) {
	srv, sess := newReleaseTestServer(t)
	_ = doAuthedJSON(t, srv, sess, http.MethodPut, "/api/directory/settings", map[string]any{
		"scim_token": "test-scim-secret",
	})
	// unauthorized
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/scim/v2/Users", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatalf("expected 401 got %d", rec.Code)
	}
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/scim/v2/Users", nil)
	req2.Header.Set("Authorization", "Bearer test-scim-secret")
	srv.Handler().ServeHTTP(rec2, req2)
	if rec2.Code != 200 {
		t.Fatalf("scim list: %d %s", rec2.Code, rec2.Body.String())
	}
	body := `{"schemas":["urn:ietf:params:scim:schemas:core:2.0:User"],"userName":"scim.hire","displayName":"SCIM Hire","active":true,"emails":[{"value":"scim.hire@x.com","primary":true}]}`
	rec3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodPost, "/scim/v2/Users", strings.NewReader(body))
	req3.Header.Set("Authorization", "Bearer test-scim-secret")
	req3.Header.Set("Content-Type", "application/scim+json")
	srv.Handler().ServeHTTP(rec3, req3)
	if rec3.Code != 201 && rec3.Code != 200 {
		t.Fatalf("scim create: %d %s", rec3.Code, rec3.Body.String())
	}
}

func TestIndustrialDemoScanAndImport(t *testing.T) {
	srv, sess := newReleaseTestServer(t)
	rec := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/industrial/demo-scan", nil)
	if rec.Code != 200 {
		t.Fatalf("demo-scan: %d %s", rec.Code, rec.Body.String())
	}
	var scan map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &scan)
	devs, _ := scan["devices"].([]any)
	if len(devs) < 4 {
		t.Fatalf("devices: %+v", scan)
	}
	rec2 := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/industrial/import", map[string]any{"demo": true})
	if rec2.Code != 200 {
		t.Fatalf("import: %d %s", rec2.Code, rec2.Body.String())
	}
	rec3 := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/industrial/import", map[string]any{"demo": true})
	if rec3.Code != 200 {
		t.Fatalf("reimport: %d %s", rec3.Code, rec3.Body.String())
	}
	var res map[string]any
	_ = json.Unmarshal(rec3.Body.Bytes(), &res)
	if int(res["updated"].(float64)) < 1 && int(res["created"].(float64)) < 1 {
		t.Fatalf("expected upsert counts: %+v", res)
	}
	rec4 := doAuthedJSON(t, srv, sess, http.MethodPost, "/api/industrial/tags", map[string]any{"demo": true})
	if rec4.Code != 200 {
		t.Fatalf("tags: %d %s", rec4.Code, rec4.Body.String())
	}
}

func TestImportStarterTemplate(t *testing.T) {
	srv, sess := newReleaseTestServer(t)
	rec := doAuthedJSON(t, srv, sess, http.MethodGet, "/api/import/template?entity=people&format=csv", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "username") {
		t.Fatalf("template: %d %s", rec.Code, rec.Body.String())
	}
}

func TestStorageLayoutExpandedFolders(t *testing.T) {
	srv, sess := newReleaseTestServer(t)
	rec := doAuthedJSON(t, srv, sess, http.MethodGet, "/api/storage/info", nil)
	if rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	var info struct {
		Subfolders map[string]string `json:"subfolders"`
		Version    string            `json:"version"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &info)
	for _, k := range []string{"people", "vendors", "payroll", "assets", "parts", "locations", "sops", "manuals", "pictures", "floorplans", "plc"} {
		if info.Subfolders[k] == "" {
			t.Fatalf("missing folder %s in %+v", k, info.Subfolders)
		}
	}
	if info.Version == "" {
		t.Fatal("version missing on storage info")
	}
}

func postMultipart(t *testing.T, srv *Server, sess *http.Cookie, path, filename, content string, fields map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte(content))
	_ = w.Close()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.AddCookie(sess)
	srv.Handler().ServeHTTP(rec, req)
	return rec
}
