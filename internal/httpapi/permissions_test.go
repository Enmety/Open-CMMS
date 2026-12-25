package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"open-cmms/internal/auth"
	"open-cmms/internal/seed"
)

func deleteReq(t *testing.T, srv *httptest.Server, path string, cookies []*http.Cookie) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodDelete, srv.URL+path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestFirstLoginPasswordChangeAndAutoTempPassword(t *testing.T) {
	srv, _ := testServer(t)
	adminCookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)

	// Admin creates a user with blank password -> auto-generates temp password + must_change_password=1
	res := postJSON(t, srv, "/api/users", map[string]any{
		"username":    "tech@example.com",
		"role":        "Technician",
		"teams_email": "tech@example.com",
	}, adminCookies)
	if res.StatusCode != 201 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("create user: %d %s", res.StatusCode, b)
	}
	var created map[string]any
	_ = json.NewDecoder(res.Body).Decode(&created)
	res.Body.Close()

	tempPw, _ := created["temp_password"].(string)
	if len(tempPw) < 4 {
		t.Fatalf("expected auto-generated temp_password >= 4 chars, got %q", tempPw)
	}
	if must, _ := created["must_change_password"].(bool); !must {
		t.Fatalf("expected must_change_password=true on newly created user")
	}

	// User logs in with temp password -> must_change_password=true
	loginRes := postJSON(t, srv, "/api/auth/login", map[string]string{
		"username": "tech@example.com",
		"password": tempPw,
	}, nil)
	if loginRes.StatusCode != 200 {
		b, _ := io.ReadAll(loginRes.Body)
		t.Fatalf("login with temp pw: %d %s", loginRes.StatusCode, b)
	}
	var loginBody map[string]any
	_ = json.NewDecoder(loginRes.Body).Decode(&loginBody)
	userCookies := loginRes.Cookies()
	loginRes.Body.Close()
	if must, _ := loginBody["must_change_password"].(bool); !must {
		t.Fatalf("expected login response must_change_password=true, got %v", loginBody)
	}

	// Reject < 4 char PIN
	shortRes := postJSON(t, srv, "/api/auth/change-password", map[string]string{
		"new_password": "123",
	}, userCookies)
	if shortRes.StatusCode != 400 {
		t.Fatalf("expected 400 for <4 char password, got %d", shortRes.StatusCode)
	}
	shortRes.Body.Close()

	// Set a 4-char PIN on first login (no current_password required when must_change_password=true)
	setRes := postJSON(t, srv, "/api/auth/change-password", map[string]string{
		"new_password": "4829",
	}, userCookies)
	if setRes.StatusCode != 200 {
		b, _ := io.ReadAll(setRes.Body)
		t.Fatalf("first-login set password: %d %s", setRes.StatusCode, b)
	}
	setRes.Body.Close()

	// Next login with new PIN succeeds with must_change_password=false
	nextLogin := postJSON(t, srv, "/api/auth/login", map[string]string{
		"username": "tech@example.com",
		"password": "4829",
	}, nil)
	if nextLogin.StatusCode != 200 {
		b, _ := io.ReadAll(nextLogin.Body)
		t.Fatalf("login with new PIN: %d %s", nextLogin.StatusCode, b)
	}
	var nextBody map[string]any
	_ = json.NewDecoder(nextLogin.Body).Decode(&nextBody)
	nextLogin.Body.Close()
	if must, _ := nextBody["must_change_password"].(bool); must {
		t.Fatalf("expected must_change_password=false after first-login change")
	}
}

func TestSelfChangePasswordAndDefaultAdminLoginHint(t *testing.T) {
	srv, _ := testServer(t)
	adminCookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)

	// Before change: login hint is true
	h1 := get(t, srv, "/api/auth/login-hint", nil, nil)
	var hb1 map[string]bool
	_ = json.NewDecoder(h1.Body).Decode(&hb1)
	h1.Body.Close()
	if !hb1["show_default_login_hint"] {
		t.Fatalf("expected show_default_login_hint=true before admin password change")
	}

	// Wrong current password rejected
	bad := postJSON(t, srv, "/api/auth/change-password", map[string]string{
		"current_password": "wrong-password",
		"new_password":     "NewAdminPass!2026",
	}, adminCookies)
	if bad.StatusCode != 400 {
		t.Fatalf("expected 400 for wrong current password, got %d", bad.StatusCode)
	}
	bad.Body.Close()

	// Valid current password succeeds
	ok := postJSON(t, srv, "/api/auth/change-password", map[string]string{
		"current_password": seed.DemoAdminPass,
		"new_password":     "NewAdminPass!2026",
	}, adminCookies)
	if ok.StatusCode != 200 {
		b, _ := io.ReadAll(ok.Body)
		t.Fatalf("self change password: %d %s", ok.StatusCode, b)
	}
	ok.Body.Close()

	// After change: login hint is false
	h2 := get(t, srv, "/api/auth/login-hint", nil, nil)
	var hb2 map[string]bool
	_ = json.NewDecoder(h2.Body).Decode(&hb2)
	h2.Body.Close()
	if hb2["show_default_login_hint"] {
		t.Fatalf("expected show_default_login_hint=false after admin password change")
	}
}

func TestAdminResetPasswordAndDisableLogin(t *testing.T) {
	srv, _ := testServer(t)
	adminCookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)

	// Create user
	res := postJSON(t, srv, "/api/users", map[string]any{
		"username": "techreset",
		"password": "InitPass1",
		"role":     "Technician",
	}, adminCookies)
	var created map[string]any
	_ = json.NewDecoder(res.Body).Decode(&created)
	res.Body.Close()
	uid := int64(created["id"].(float64))

	// Admin resets password with explicit temp PIN
	rst := postJSON(t, srv, "/api/users/"+itoa(uid)+"/reset-password", map[string]string{
		"temp_password": "9988",
	}, adminCookies)
	if rst.StatusCode != 200 {
		b, _ := io.ReadAll(rst.Body)
		t.Fatalf("reset password: %d %s", rst.StatusCode, b)
	}
	var rstBody map[string]any
	_ = json.NewDecoder(rst.Body).Decode(&rstBody)
	rst.Body.Close()
	if must, _ := rstBody["must_change_password"].(bool); !must {
		t.Fatalf("expected must_change_password=true after admin reset")
	}

	// User can log in with reset temp PIN and sees must_change_password=true
	l1 := postJSON(t, srv, "/api/auth/login", map[string]string{
		"username": "techreset",
		"password": "9988",
	}, nil)
	if l1.StatusCode != 200 {
		t.Fatalf("expected 200 login with reset temp PIN, got %d", l1.StatusCode)
	}
	l1.Body.Close()

	// Disable login via PUT /api/users/{id}/permissions
	preset := auth.DetailedPreset(auth.PresetTechnician)
	preset.Features.EnableLogin = false
	upd := putJSON(t, srv, "/api/users/"+itoa(uid)+"/permissions", map[string]any{
		"preset":   preset.Preset,
		"modules":  preset.Modules,
		"features": preset.Features,
	}, adminCookies)
	if upd.StatusCode != 200 {
		b, _ := io.ReadAll(upd.Body)
		t.Fatalf("disable login: %d %s", upd.StatusCode, b)
	}
	upd.Body.Close()

	// Login must now fail with 403
	l2 := postJSON(t, srv, "/api/auth/login", map[string]string{
		"username": "techreset",
		"password": "9988",
	}, nil)
	b2, _ := io.ReadAll(l2.Body)
	l2.Body.Close()
	if l2.StatusCode != 403 || !strings.Contains(string(b2), "Login is disabled") {
		t.Fatalf("expected 403 login disabled, got %d %s", l2.StatusCode, b2)
	}
}

func TestHippoPermissionsEnforcementAndGrant(t *testing.T) {
	srv, st := testServer(t)
	adminCookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)

	// Create a Requester user
	res := postJSON(t, srv, "/api/users", map[string]any{
		"username": "req1",
		"password": "ReqPass1!",
		"role":     "Requester",
	}, adminCookies)
	if res.StatusCode != 201 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("create requester: %d %s", res.StatusCode, b)
	}
	var created map[string]any
	_ = json.NewDecoder(res.Body).Decode(&created)
	res.Body.Close()
	uid := int64(created["id"].(float64))

	reqCookies := login(t, srv, "req1", "ReqPass1!")

	// Requester CAN submit a work order (work_orders.add + submit_wo_requests)
	woRes := postJSON(t, srv, "/api/work-orders", map[string]any{"title": "Flickering studio light", "priority": "normal"}, reqCookies)
	if woRes.StatusCode != 201 {
		b, _ := io.ReadAll(woRes.Body)
		t.Fatalf("requester create WO: %d %s", woRes.StatusCode, b)
	}
	var wo map[string]any
	_ = json.NewDecoder(woRes.Body).Decode(&wo)
	woRes.Body.Close()
	woID := int64(wo["id"].(float64))

	// Requester DENIED: users_permissions.view, manage_integrations, work_orders.delete
	uRes := get(t, srv, "/api/users", reqCookies, nil)
	if uRes.StatusCode != 403 {
		t.Fatalf("expected 403 for requester GET /api/users, got %d", uRes.StatusCode)
	}
	uRes.Body.Close()

	mRes := putJSON(t, srv, "/api/integrations/messaging", map[string]any{"teams_enabled": true}, reqCookies)
	if mRes.StatusCode != 403 {
		t.Fatalf("expected 403 for requester PUT /api/integrations/messaging, got %d", mRes.StatusCode)
	}
	mRes.Body.Close()

	dRes := deleteReq(t, srv, "/api/work-orders/"+itoa(woID), reqCookies)
	if dRes.StatusCode != 403 {
		t.Fatalf("expected 403 for requester DELETE /api/work-orders, got %d", dRes.StatusCode)
	}
	dRes.Body.Close()

	// Grant specific toggles: users_permissions.view, manage_integrations, work_orders.delete
	perms := auth.DetailedPreset(auth.PresetRequester)
	perms.Modules.UsersPermissions.View = true
	perms.Modules.WorkOrders.Delete = true
	perms.Features.ManageIntegrations = true

	gRes := putJSON(t, srv, "/api/users/"+itoa(uid)+"/permissions", map[string]any{
		"preset":   "Custom",
		"modules":  perms.Modules,
		"features": perms.Features,
	}, adminCookies)
	if gRes.StatusCode != 200 {
		b, _ := io.ReadAll(gRes.Body)
		t.Fatalf("grant perms: %d %s", gRes.StatusCode, b)
	}
	gRes.Body.Close()

	// Now all three actions succeed!
	uRes2 := get(t, srv, "/api/users", reqCookies, nil)
	if uRes2.StatusCode != 200 {
		t.Fatalf("expected 200 for granted GET /api/users, got %d", uRes2.StatusCode)
	}
	uRes2.Body.Close()

	mRes2 := putJSON(t, srv, "/api/integrations/messaging", map[string]any{"teams_enabled": false, "auto_push_wo": true}, reqCookies)
	if mRes2.StatusCode != 200 {
		b, _ := io.ReadAll(mRes2.Body)
		t.Fatalf("expected 200 for granted PUT /api/integrations/messaging, got %d %s", mRes2.StatusCode, b)
	}
	mRes2.Body.Close()

	dRes2 := deleteReq(t, srv, "/api/work-orders/"+itoa(woID), reqCookies)
	if dRes2.StatusCode != 200 {
		b, _ := io.ReadAll(dRes2.Body)
		t.Fatalf("expected 200 for granted DELETE /api/work-orders, got %d %s", dRes2.StatusCode, b)
	}
	dRes2.Body.Close()

	if _, err := st.WorkOrderByID(woID); err == nil {
		t.Fatalf("expected deleted work order to be removed from store")
	}
}
