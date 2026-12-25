package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"open-cmms/internal/auth"
	"open-cmms/internal/db"
	"open-cmms/internal/seed"
	"open-cmms/internal/store"
)

func TestDefaultLoginHintHidesAfterAdminPasswordChange(t *testing.T) {
	dir := t.TempDir()
	sqlDB, err := db.Open(filepath.Join(dir, "cmms.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	st := store.New(sqlDB)
	if err := seed.EnsureDemo(st); err != nil {
		t.Fatal(err)
	}
	srv := New(st, false, dir)

	readHint := func() bool {
		req := httptest.NewRequest(http.MethodGet, "/api/auth/login-hint", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("login-hint status %d: %s", rec.Code, rec.Body.String())
		}
		var body struct {
			Show bool `json:"show_default_login_hint"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.Show
	}

	if !readHint() {
		t.Fatal("seeded default admin password should show the login hint")
	}

	admin, err := st.UserByUsername(seed.DemoAdminUser)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := auth.HashPassword("Changed-Admin-Pass-9!")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetPasswordHash(admin.ID, hash); err != nil {
		t.Fatal(err)
	}
	if readHint() {
		t.Fatal("login hint should hide after the default admin password changes")
	}

	req := httptest.NewRequest(http.MethodGet, "/static/app.js", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	js := rec.Body.String()
	if !strings.Contains(js, "state.showDefaultLoginHint") || !strings.Contains(js, "defaultLoginHint") {
		t.Fatal("login UI should gate the default password hint on showDefaultLoginHint")
	}
}
