package httpapi

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"testing"
)

func TestUIOverhaulRequestsMetersCategoriesFilesAvatarsVendors(t *testing.T) {
	srv, _ := testServer(t)
	defer srv.Close()
	cookies := login(t, srv, "admin", "ChangeMe-Admin-1!")

	res := postJSON(t, srv, "/api/requests", map[string]any{"title": "Broken HVAC", "description": "Lobby unit noisy", "priority": "high"}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("create request: %d", res.StatusCode)
	}
	var createdReq map[string]any
	decode(t, res, &createdReq)
	reqID := int64(createdReq["id"].(float64))

	res = postJSON(t, srv, "/api/requests/"+itoa(reqID)+"/approve", map[string]any{}, cookies)
	if res.StatusCode != 200 {
		t.Fatalf("approve request: %d", res.StatusCode)
	}
	var approved map[string]any
	decode(t, res, &approved)
	wo, _ := approved["work_order"].(map[string]any)
	if wo == nil || wo["number"] == nil {
		t.Fatalf("expected work order on approve: %#v", approved)
	}

	res = postJSON(t, srv, "/api/requests", map[string]any{"title": "Decline me", "priority": "low"}, cookies)
	decode(t, res, &createdReq)
	reqID = int64(createdReq["id"].(float64))
	res = postJSON(t, srv, "/api/requests/"+itoa(reqID)+"/decline", map[string]any{}, cookies)
	if res.StatusCode != 200 {
		t.Fatalf("decline request: %d", res.StatusCode)
	}

	listRes := get(t, srv, "/api/requests", cookies, nil)
	var reqList map[string]any
	decode(t, listRes, &reqList)
	if _, ok := reqList["pending_count"]; !ok {
		t.Fatalf("expected pending_count in requests list")
	}

	res = postJSON(t, srv, "/api/meters", map[string]any{
		"name": "Compressor Hours", "meter_type": "runtime_hours", "threshold": 100,
	}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("create meter: %d", res.StatusCode)
	}
	var meter map[string]any
	decode(t, res, &meter)
	meterID := int64(meter["id"].(float64))
	res = postJSON(t, srv, "/api/meters/"+itoa(meterID)+"/readings", map[string]any{"value": 105, "notes": "weekly"}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("meter reading: %d", res.StatusCode)
	}
	var readingResp map[string]any
	decode(t, res, &readingResp)
	if readingResp["threshold_alert"] != true {
		t.Fatalf("expected threshold alert, got %#v", readingResp)
	}

	res = postJSON(t, srv, "/api/categories", map[string]any{"name": "HVAC", "kind": "asset", "color": "#ef4444"}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("create category: %d", res.StatusCode)
	}
	var cat map[string]any
	decode(t, res, &cat)
	catID := int64(cat["id"].(float64))
	putReq, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/categories/"+itoa(catID), bytes.NewReader(mustJSON(map[string]any{"name": "HVAC Systems", "kind": "both", "color": "#22c55e"})))
	putReq.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		putReq.AddCookie(c)
	}
	putRes, err := http.DefaultClient.Do(putReq)
	if err != nil {
		t.Fatal(err)
	}
	if putRes.StatusCode != 200 {
		t.Fatalf("update category: %d", putRes.StatusCode)
	}
	putRes.Body.Close()

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "manual.txt")
	_, _ = fw.Write([]byte("Open-CMMS equipment manual"))
	_ = mw.WriteField("title", "Equipment Manual")
	_ = mw.WriteField("kind", "manual")
	_ = mw.Close()
	upReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/files", &buf)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	for _, c := range cookies {
		upReq.AddCookie(c)
	}
	upRes, err := http.DefaultClient.Do(upReq)
	if err != nil {
		t.Fatal(err)
	}
	if upRes.StatusCode != 201 {
		t.Fatalf("upload file: %d", upRes.StatusCode)
	}
	var fileRec map[string]any
	decode(t, upRes, &fileRec)
	if fileRec["url"] == nil {
		t.Fatalf("expected file url")
	}

	avatarReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/users/1/avatar", bytes.NewReader(mustJSON(map[string]any{"avatar_icon": "wrench"})))
	avatarReq.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		avatarReq.AddCookie(c)
	}
	avatarRes, err := http.DefaultClient.Do(avatarReq)
	if err != nil {
		t.Fatal(err)
	}
	if avatarRes.StatusCode != 200 {
		t.Fatalf("set avatar: %d", avatarRes.StatusCode)
	}
	var user map[string]any
	decode(t, avatarRes, &user)
	if user["avatar_icon"] != "wrench" {
		t.Fatalf("expected avatar_icon wrench, got %#v", user["avatar_icon"])
	}

	vendors := get(t, srv, "/api/vendors", cookies, nil)
	var vendorList []map[string]any
	decode(t, vendors, &vendorList)
	if len(vendorList) == 0 {
		res = postJSON(t, srv, "/api/vendors", map[string]any{"name": "Acme Repair", "specialties": "HVAC"}, cookies)
		if res.StatusCode != 201 {
			t.Fatalf("create vendor: %d", res.StatusCode)
		}
		var createdVendor map[string]any
		decode(t, res, &createdVendor)
		vendors = get(t, srv, "/api/vendors", cookies, nil)
		decode(t, vendors, &vendorList)
	}
	vid := int64(vendorList[0]["id"].(float64))
	vPut, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/vendors/"+itoa(vid), bytes.NewReader(mustJSON(map[string]any{
		"name": "Acme Repair Co", "contact_name": "Sam", "phone": "555", "email": "a@b.c", "specialties": "HVAC,Electrical", "notes": "",
	})))
	vPut.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		vPut.AddCookie(c)
	}
	vRes, err := http.DefaultClient.Do(vPut)
	if err != nil {
		t.Fatal(err)
	}
	if vRes.StatusCode != 200 {
		t.Fatalf("update vendor: %d", vRes.StatusCode)
	}
	vRes.Body.Close()

	res = postJSON(t, srv, "/api/parts", map[string]any{"name": "Filter Pack", "sku": "FP-1", "qty_on_hand": 2, "reorder_level": 5, "unit_cost": 12.5}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("create part: %d", res.StatusCode)
	}
	var part map[string]any
	decode(t, res, &part)
	if part["reorder_level"].(float64) != 5 {
		t.Fatalf("expected reorder_level 5, got %#v", part["reorder_level"])
	}
}

