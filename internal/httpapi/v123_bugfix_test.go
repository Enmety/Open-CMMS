package httpapi

import (
	"strings"
	"testing"

	"open-cmms/internal/models"
	"open-cmms/internal/seed"
)

func TestV123BugfixesAPIValidation(t *testing.T) {
	srv, _ := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)

	// Bug 1: invalid work-order priority rejected with 400; valid & omitted accepted
	res := postJSON(t, srv, "/api/work-orders", map[string]any{
		"title": "Bad priority test", "priority": "super-urgent",
	}, cookies)
	if res.StatusCode != 400 {
		t.Fatalf("invalid priority expected 400, got %d", res.StatusCode)
	}
	res.Body.Close()

	res = postJSON(t, srv, "/api/work-orders", map[string]any{
		"title": "   ", "priority": "high",
	}, cookies)
	if res.StatusCode != 400 {
		t.Fatalf("whitespace title expected 400, got %d", res.StatusCode)
	}
	res.Body.Close()

	res = postJSON(t, srv, "/api/work-orders", map[string]any{
		"title": "Good priority test", "priority": "critical",
	}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("valid priority expected 201, got %d", res.StatusCode)
	}
	var wo models.WorkOrder
	decode(t, res, &wo)
	if wo.Priority != "critical" {
		t.Fatalf("expected critical priority, got %q", wo.Priority)
	}

	// Bug 2: negative PM interval rejected with 400; omitted (0) still defaults to 30
	res = postJSON(t, srv, "/api/pm-schedules", map[string]any{
		"name": "Negative PM", "interval_days": -5,
	}, cookies)
	if res.StatusCode != 400 {
		t.Fatalf("negative PM interval expected 400, got %d", res.StatusCode)
	}
	res.Body.Close()

	res = postJSON(t, srv, "/api/pm-schedules", map[string]any{
		"name": "Default PM",
	}, cookies)
	if res.StatusCode != 201 {
		t.Fatalf("default PM interval expected 201, got %d", res.StatusCode)
	}
	var pm models.PMSchedule
	decode(t, res, &pm)
	if pm.IntervalDays != 30 {
		t.Fatalf("expected default 30 days, got %d", pm.IntervalDays)
	}

	// Bug 3: whitespace-only asset name rejected with 400
	res = postJSON(t, srv, "/api/assets", map[string]any{
		"name": "   ",
	}, cookies)
	if res.StatusCode != 400 {
		t.Fatalf("whitespace asset name expected 400, got %d", res.StatusCode)
	}
	res.Body.Close()

	// Bug 4: asset with missing location_id returns 400 friendly error (no raw SQLite FK error)
	res = postJSON(t, srv, "/api/assets", map[string]any{
		"name": "Ghost Location Asset", "location_id": 999999,
	}, cookies)
	if res.StatusCode != 400 {
		t.Fatalf("missing location_id expected 400, got %d", res.StatusCode)
	}
	var errBody map[string]string
	decode(t, res, &errBody)
	if strings.Contains(errBody["error"], "FOREIGN KEY") || strings.Contains(errBody["error"], "787") {
		t.Fatalf("leaked raw SQLite error: %q", errBody["error"])
	}
	if errBody["error"] != "location not found" {
		t.Fatalf("expected 'location not found', got %q", errBody["error"])
	}
}
