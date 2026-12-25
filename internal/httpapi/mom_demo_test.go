package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestLocalesEndpoints(t *testing.T) {
	srv, _ := testServer(t)
	res := get(t, srv, "/api/locales", nil, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/locales status=%d", res.StatusCode)
	}
	var locales []struct {
		Code string `json:"code"`
		Name string `json:"name"`
		Dir  string `json:"dir"`
	}
	if err := json.NewDecoder(res.Body).Decode(&locales); err != nil {
		t.Fatalf("decode locales: %v", err)
	}
	if len(locales) != 16 {
		t.Fatalf("expected 16 locales, got %d", len(locales))
	}
	if locales[0].Code != "en-US" {
		t.Fatalf("expected en-US first, got %s", locales[0].Code)
	}
	foundAR := false
	for _, l := range locales {
		if l.Code == "ar-SA" {
			foundAR = true
			if l.Dir != "rtl" {
				t.Fatalf("expected ar-SA dir=rtl, got %s", l.Dir)
			}
		}
		r2 := get(t, srv, "/api/locales/"+l.Code+".json", nil, nil)
		if r2.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/locales/%s.json status=%d", l.Code, r2.StatusCode)
		}
		var dict map[string]any
		if err := json.NewDecoder(r2.Body).Decode(&dict); err != nil {
			t.Fatalf("decode %s.json: %v", l.Code, err)
		}
		if dict["brand"] == nil || dict["wizard"] == nil || dict["tips"] == nil {
			t.Fatalf("locale %s missing expected sections", l.Code)
		}
	}
	if !foundAR {
		t.Fatal("ar-SA missing from locales")
	}
	// Invalid locale rejected
	bad := get(t, srv, "/api/locales/bad..code.json", nil, nil)
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid locale code, got %d", bad.StatusCode)
	}
}

func TestHomesteadPersonalTemplateApply(t *testing.T) {
	srv, _ := testServer(t)
	cookies := login(t, srv, "admin", "ChangeMe-Admin-1!")

	res := get(t, srv, "/api/templates/homestead", cookies, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/templates/homestead status=%d", res.StatusCode)
	}

	res = postJSON(t, srv, "/api/templates/homestead/apply", map[string]any{}, cookies)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/templates/homestead/apply status=%d", res.StatusCode)
	}
	var out map[string]any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode apply: %v", err)
	}
	if out["name"] != "Homestead Personal" {
		t.Fatalf("expected Homestead Personal, got %v", out["name"])
	}

	// Verify assets & locations populated
	locsRes := get(t, srv, "/api/locations", cookies, nil)
	var locs []map[string]any
	_ = json.NewDecoder(locsRes.Body).Decode(&locs)
	if len(locs) != 15 {
		t.Fatalf("expected 15 homestead locations, got %d", len(locs))
	}
	assetsRes := get(t, srv, "/api/assets", cookies, nil)
	var assets []map[string]any
	_ = json.NewDecoder(assetsRes.Body).Decode(&assets)
	if len(assets) != 11 {
		t.Fatalf("expected 11 homestead assets, got %d", len(assets))
	}
}
