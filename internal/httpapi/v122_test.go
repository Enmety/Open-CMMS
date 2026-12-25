package httpapi

import (
	"io"
	"strings"
	"testing"
	"time"

	"open-cmms/internal/models"
	"open-cmms/internal/seed"
)

func TestV122InspectKeepsIntervalAndWorkOrderPrint(t *testing.T) {
	srv, st := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	assets, err := st.ListAssets()
	if err != nil || len(assets) == 0 {
		t.Fatal(err)
	}
	res := postJSON(t, srv, "/api/pm-schedules", map[string]any{"name": "Weekly weld", "asset_id": assets[0].ID, "interval_days": 7}, cookies)
	var pm models.PMSchedule
	decode(t, res, &pm)
	res = postJSON(t, srv, "/api/pm-schedules/"+itoa(pm.ID)+"/complete-inspect", map[string]any{"finding": "tips clean", "interval_days": 7, "replace": false}, cookies)
	var inspected struct {
		PM models.PMSchedule `json:"pm"`
	}
	decode(t, res, &inspected)
	if inspected.PM.IntervalDays != 7 {
		t.Fatalf("interval became %d", inspected.PM.IntervalDays)
	}
	want := time.Now().UTC().Add(7 * 24 * time.Hour).Format("2006-01-02")
	if inspected.PM.NextDue != want {
		t.Fatalf("next due %s want %s", inspected.PM.NextDue, want)
	}

	res = postJSON(t, srv, "/api/pm-schedules", map[string]any{"name": "Quarterly oven", "asset_id": assets[0].ID, "interval_days": 90}, cookies)
	decode(t, res, &pm)
	res = postJSON(t, srv, "/api/pm-schedules/"+itoa(pm.ID)+"/complete-inspect", map[string]any{"finding": "heat even", "replace": false}, cookies)
	decode(t, res, &inspected)
	if inspected.PM.IntervalDays != 90 {
		t.Fatalf("omitted interval became %d", inspected.PM.IntervalDays)
	}

	res = postJSON(t, srv, "/api/work-orders", map[string]any{
		"title": "Seal the oven door", "description": "Replace the door seal", "priority": "medium", "asset_id": assets[0].ID,
	}, cookies)
	var wo models.WorkOrder
	decode(t, res, &wo)
	if wo.Description != "Replace the door seal" || wo.Priority != "medium" {
		t.Fatalf("work order %#v", wo)
	}
	res = putJSON(t, srv, "/api/print/template", map[string]any{
		"id": "baseline", "name": "Baseline (Free)", "tier": "baseline", "companyName": "Fab Shop",
		"footerText": "Shop copy", "borderStyle": "clean", "headerAlign": "left", "showSignoff": true, "showPartsBox": true,
	}, cookies)
	res.Body.Close()
	res = get(t, srv, "/api/print/work-orders/"+itoa(wo.ID), cookies, nil)
	html, _ := io.ReadAll(res.Body)
	res.Body.Close()
	page := string(html)
	if !strings.Contains(page, "Replace the door seal") || !strings.Contains(page, "medium") || !strings.Contains(page, "white-space: nowrap") || !strings.Contains(page, "Shop copy") {
		t.Fatalf("print sheet missing description or nowrap: %s", page)
	}
	if strings.Contains(page, "(baseline)") || strings.Contains(page, "Baseline (Free) (baseline)") {
		t.Fatalf("footer still repeats the pack name: %s", page)
	}
	res = postRaw(t, srv, "/api/print/template/import", []byte(`{"name":"Bad Trim","tier":"branded","borderStyle":"sparkle"}`), cookies)
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode < 400 || !strings.Contains(string(body), "clean") || !strings.Contains(string(body), "double-rule") || !strings.Contains(string(body), "gold-trim") {
		t.Fatalf("border error %d %s", res.StatusCode, body)
	}
}

func TestV122BackupKeepsWorkOrderNumbersAndUsers(t *testing.T) {
	srv, st := testServer(t)
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	res := postJSON(t, srv, "/api/users", map[string]any{"username": "tech1", "password": "ChangeMe-Bay-1!", "role": "Tech"}, cookies)
	if res.StatusCode != 201 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("create tech1 %d %s", res.StatusCode, b)
	}
	res.Body.Close()
	if _, err := st.DB.Exec(`UPDATE work_orders SET title=? WHERE number=?`, "Keep Alpha", "WO-1001"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(`UPDATE work_orders SET title=? WHERE number=?`, "Keep Gamma", "WO-1003"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(`UPDATE work_orders SET number=? WHERE number=?`, "WO-TMP", "WO-1001"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(`UPDATE work_orders SET number=? WHERE number=?`, "WO-1001", "WO-1003"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(`UPDATE work_orders SET number=? WHERE number=?`, "WO-1003", "WO-TMP"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(`UPDATE work_orders SET created_at=? WHERE number=?`, "2020-01-01T00:00:00Z", "WO-1003"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(`UPDATE work_orders SET created_at=? WHERE number=?`, "2024-06-01T00:00:00Z", "WO-1001"); err != nil {
		t.Fatal(err)
	}
	res = postJSON(t, srv, "/api/backup/export", map[string]string{"passphrase": "restore-pass-1"}, cookies)
	blob, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || len(blob) < 40 {
		t.Fatalf("export %d %d", res.StatusCode, len(blob))
	}
	if _, err := st.DB.Exec(`DELETE FROM users WHERE username=?`, "tech1"); err != nil {
		t.Fatal(err)
	}
	res = postJSON(t, srv, "/api/workspace/reset", map[string]any{"confirm": "START BLANK", "facility_name": "Temp"}, cookies)
	res.Body.Close()
	res = postBackup(t, srv, blob, "restore-pass-1", cookies)
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("restore %d %s", res.StatusCode, b)
	}
	res.Body.Close()
	var alpha, gamma string
	var oldID, newID int64
	if err := st.DB.QueryRow(`SELECT title, id FROM work_orders WHERE number=?`, "WO-1001").Scan(&alpha, &newID); err != nil {
		t.Fatal(err)
	}
	if err := st.DB.QueryRow(`SELECT title, id FROM work_orders WHERE number=?`, "WO-1003").Scan(&gamma, &oldID); err != nil {
		t.Fatal(err)
	}
	if alpha != "Keep Gamma" || gamma != "Keep Alpha" {
		t.Fatalf("numbers swapped or lost: WO-1001=%s WO-1003=%s", alpha, gamma)
	}
	if oldID > newID {
		t.Fatalf("creation order lost: older WO-1003 id %d newer WO-1001 id %d", oldID, newID)
	}
	tech := login(t, srv, "tech1", "ChangeMe-Bay-1!")
	if len(tech) == 0 {
		t.Fatal("tech1 did not survive restore")
	}
}
