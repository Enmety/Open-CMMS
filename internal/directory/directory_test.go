package directory

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"open-cmms/internal/auth"
	"open-cmms/internal/db"
	"open-cmms/internal/store"
)

func testStore(t *testing.T) *store.Store {
	t.Helper()
	sqlDB, err := db.Open(t.TempDir() + "/t.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return store.New(sqlDB)
}

func TestDemoPeopleSources(t *testing.T) {
	for _, src := range []string{"ldap", "entra", "slack", "notion", "unifi"} {
		p := DemoPeople(src)
		if len(p) < 2 {
			t.Fatalf("%s demo too small", src)
		}
	}
}

func TestMasterSyncHireUpdateDeactivateAndLastAdmin(t *testing.T) {
	st := testStore(t)
	admin, err := st.CreateUser("admin", "ChangeMe-Admin-1!", "Admin", auth.Preset(auth.RoleAdmin))
	if err != nil {
		t.Fatal(err)
	}
	_ = st.UpdateUserDetailedPermissions(admin.ID, "Admin", auth.DetailedPreset("Admin"))
	_ = st.UpdateUserDirectory(admin.ID, "admin@x.com", "Admin", "ldap", "admin-dn", "", "", "", "", "", "active")

	tech, err := st.CreateUser("old.tech", "tmp", "Tech", auth.Preset(auth.RoleTech))
	if err != nil {
		t.Fatal(err)
	}
	_ = st.UpdateUserDetailedPermissions(tech.ID, "Tech", auth.DetailedPreset("Tech"))
	_ = st.UpdateUserDirectory(tech.ID, "old.tech@x.com", "Old Tech", "ldap", "old-dn", "Maint", "Tech", "E1", "", "", "active")

	master := []Person{
		{ExternalSource: "ldap", ExternalID: "admin-dn", Username: "admin", Email: "admin@x.com", DisplayName: "Admin Updated", EmploymentStatus: "active", LoginEnabled: true},
		{ExternalSource: "ldap", ExternalID: "new-dn", Username: "new.hire", Email: "new@x.com", DisplayName: "New Hire", EmploymentStatus: "active", LoginEnabled: true},
		// old.tech missing → deactivate when deactivateMissing
	}
	preview, err := BuildDiff(st, "ldap", master, true)
	if err != nil {
		t.Fatal(err)
	}
	if preview.HireCount < 1 {
		t.Fatalf("expected hire: %+v", preview)
	}
	if preview.UpdateCount < 1 {
		t.Fatalf("expected update: %+v", preview)
	}
	if preview.DeactivateCount < 1 {
		t.Fatalf("expected deactivate: %+v", preview)
	}

	// Attempt to deactivate only admin from master — must protect
	onlyFireAdmin := []Person{
		{ExternalSource: "ldap", ExternalID: "admin-dn", Username: "admin", Email: "admin@x.com", EmploymentStatus: "terminated", LoginEnabled: false},
	}
	prev2, err := BuildDiff(st, "ldap", onlyFireAdmin, false)
	if err != nil {
		t.Fatal(err)
	}
	if prev2.ProtectedCount < 1 && prev2.DeactivateCount > 0 {
		// if only one admin, must protect
		t.Fatalf("last admin not protected: %+v", prev2)
	}

	res, err := ApplyDiff(st, preview, SyncOptions{Source: "ldap", DefaultRole: "Technician", LoginEnabled: true, DeactivateMissing: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Hired < 1 {
		t.Fatalf("hired=%d", res.Hired)
	}
	// idempotent re-sync
	preview3, _ := BuildDiff(st, "ldap", master, true)
	res2, err := ApplyDiff(st, preview3, SyncOptions{Source: "ldap", DefaultRole: "Technician", LoginEnabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if res2.Hired != 0 {
		t.Fatalf("re-sync should not re-hire: %+v", res2)
	}
}

func TestParseUACDisabled(t *testing.T) {
	if !ParseUACDisabled("514") {
		t.Fatal("514 should be disabled")
	}
	if ParseUACDisabled("512") {
		t.Fatal("512 should be enabled")
	}
}

func TestProviderMocks(t *testing.T) {
	graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"value": []map[string]any{{
				"id": "g1", "displayName": "Graph User", "userPrincipalName": "g@x.com",
				"mail": "g@x.com", "accountEnabled": true, "department": "IT",
			}},
		})
	}))
	defer graph.Close()
	people, err := PullMicrosoftGraphUsers(graph.Client(), "tok", graph.URL)
	if err != nil || len(people) != 1 {
		t.Fatalf("graph: %v %+v", err, people)
	}

	slack := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true,
			"members": []map[string]any{
				{"id": "U1", "name": "human", "deleted": false, "is_bot": false, "profile": map[string]any{"email": "h@x.com", "real_name": "Human"}},
				{"id": "B1", "name": "bot", "is_bot": true, "profile": map[string]any{}},
				{"id": "U2", "name": "gone", "deleted": true, "profile": map[string]any{"email": "g@x.com", "real_name": "Gone"}},
			},
		})
	}))
	defer slack.Close()
	oldSlack := SlackAPIBase
	SlackAPIBase = slack.URL
	defer func() { SlackAPIBase = oldSlack }()
	sp, err := PullSlackUsers(slack.Client(), "xoxb-test")
	if err != nil || len(sp) != 2 {
		t.Fatalf("slack: %v len=%d", err, len(sp))
	}
	if sp[1].EmploymentStatus != "terminated" {
		t.Fatalf("deleted slack user: %+v", sp[1])
	}

	notion := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"results": []map[string]any{
				{"id": "n1", "type": "person", "name": "Notion Person", "person": map[string]any{"email": "n@x.com"}},
				{"id": "b1", "type": "bot", "name": "Bot", "bot": map[string]any{}},
			},
		})
	}))
	defer notion.Close()
	np, err := PullNotionUsers(notion.Client(), "secret", notion.URL)
	if err != nil || len(np) != 1 {
		t.Fatalf("notion: %v %+v", err, np)
	}

	su := SCIMUser{UserName: "scim.user", DisplayName: "SCIM", Emails: []SCIMEmail{{Value: "s@x.com", Primary: true}}}
	active := true
	su.Active = &active
	p := PersonFromSCIM(su)
	if p.Email != "s@x.com" || p.Username != "scim.user" {
		t.Fatalf("scim person: %+v", p)
	}
}

func TestSCIMRoundTrip(t *testing.T) {
	p := Person{ExternalSource: "scim", ExternalID: "id-1", Username: "u1", Email: "u1@x.com", DisplayName: "U1", LoginEnabled: true, EmploymentStatus: "active", Department: "Ops", EmployeeID: "E1"}
	su := SCIMFromPerson(p, "http://localhost")
	raw, _ := json.Marshal(su)
	parsed, err := ParseSCIMUser(raw)
	if err != nil {
		t.Fatal(err)
	}
	back := PersonFromSCIM(parsed)
	if back.Username != "u1" || back.EmployeeID != "E1" {
		t.Fatalf("%+v", back)
	}
}
