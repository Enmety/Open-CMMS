package directory

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"open-cmms/internal/importhub"
)

// HTTPDoer allows tests to inject httptest servers.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

func defaultClient(c HTTPDoer) HTTPDoer {
	if c != nil {
		return c
	}
	return &http.Client{Timeout: 20 * time.Second}
}

// PullMicrosoftGraphUsers fetches GET /v1.0/users (Graph token or client-credentials handled by caller).
func PullMicrosoftGraphUsers(client HTTPDoer, token, apiBase string) ([]Person, error) {
	if apiBase == "" {
		apiBase = "https://graph.microsoft.com/v1.0"
	}
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(apiBase, "/")+"/users?$select=id,displayName,userPrincipalName,mail,jobTitle,department,mobilePhone,accountEnabled,employeeId", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := defaultClient(client).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("graph users: HTTP %d: %s", resp.StatusCode, truncate(string(body), 200))
	}
	var payload struct {
		Value []struct {
			ID                string `json:"id"`
			DisplayName       string `json:"displayName"`
			UserPrincipalName string `json:"userPrincipalName"`
			Mail              string `json:"mail"`
			JobTitle          string `json:"jobTitle"`
			Department        string `json:"department"`
			MobilePhone       string `json:"mobilePhone"`
			AccountEnabled    bool   `json:"accountEnabled"`
			EmployeeID        string `json:"employeeId"`
		} `json:"value"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	out := make([]Person, 0, len(payload.Value))
	for _, u := range payload.Value {
		email := first(u.Mail, u.UserPrincipalName)
		status := "active"
		if !u.AccountEnabled {
			status = "terminated"
		}
		out = append(out, Person{
			ExternalSource: "entra", ExternalID: u.ID, Username: first(u.UserPrincipalName, email),
			Email: email, DisplayName: u.DisplayName, Phone: u.MobilePhone, Department: u.Department,
			JobTitle: u.JobTitle, EmployeeID: u.EmployeeID, EmploymentStatus: status,
			LoginEnabled: u.AccountEnabled, TeamsEmail: email,
		})
	}
	return out, nil
}

// SlackAPIBase overrides the Slack API root (tests / air-gapped proxies). Empty = https://slack.com/api
var SlackAPIBase = "https://slack.com/api"

// PullSlackUsers fetches users.list (bots skipped; deleted flagged terminated).
func PullSlackUsers(client HTTPDoer, botToken string) ([]Person, error) {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(SlackAPIBase, "/")+"/users.list", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+botToken)
	resp, err := defaultClient(client).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var payload struct {
		OK     bool `json:"ok"`
		Error  string `json:"error"`
		Members []struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Deleted bool   `json:"deleted"`
			IsBot   bool   `json:"is_bot"`
			IsAppUser bool `json:"is_app_user"`
			Profile struct {
				Email              string `json:"email"`
				RealName           string `json:"real_name"`
				Title              string `json:"title"`
				DisplayName        string `json:"display_name"`
				Phone              string `json:"phone"`
			} `json:"profile"`
		} `json:"members"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	if !payload.OK {
		return nil, fmt.Errorf("slack users.list: %s", payload.Error)
	}
	out := make([]Person, 0, len(payload.Members))
	for _, m := range payload.Members {
		if m.IsBot || m.IsAppUser || m.ID == "USLACKBOT" {
			continue
		}
		status := "active"
		enabled := true
		if m.Deleted {
			status = "terminated"
			enabled = false
		}
		email := m.Profile.Email
		out = append(out, Person{
			ExternalSource: "slack", ExternalID: m.ID, Username: first(m.Name, email),
			Email: email, DisplayName: first(m.Profile.RealName, m.Profile.DisplayName, m.Name),
			Phone: m.Profile.Phone, JobTitle: m.Profile.Title, EmploymentStatus: status,
			LoginEnabled: enabled, SlackHandle: "@" + m.Name,
		})
	}
	return out, nil
}

// PullNotionUsers fetches GET /v1/users.
func PullNotionUsers(client HTTPDoer, token, apiBase string) ([]Person, error) {
	if apiBase == "" {
		apiBase = "https://api.notion.com"
	}
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(apiBase, "/")+"/v1/users", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Notion-Version", "2022-06-28")
	resp, err := defaultClient(client).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("notion users: HTTP %d: %s", resp.StatusCode, truncate(string(body), 200))
	}
	var payload struct {
		Results []struct {
			ID     string `json:"id"`
			Type   string `json:"type"`
			Name   string `json:"name"`
			Person *struct {
				Email string `json:"email"`
			} `json:"person"`
			Bot *struct{} `json:"bot"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	out := make([]Person, 0, len(payload.Results))
	for _, u := range payload.Results {
		if u.Type == "bot" || u.Bot != nil {
			continue
		}
		email := ""
		if u.Person != nil {
			email = u.Person.Email
		}
		out = append(out, Person{
			ExternalSource: "notion", ExternalID: u.ID, Username: first(email, u.Name, u.ID),
			Email: email, DisplayName: u.Name, EmploymentStatus: "active", LoginEnabled: email != "",
		})
	}
	return out, nil
}

// PullUniFiAccessUsers fetches UniFi Access users (best-effort endpoints).
func PullUniFiAccessUsers(client HTTPDoer, baseURL, apiKey string, insecure bool) ([]Person, error) {
	_ = insecure
	baseURL = strings.TrimRight(baseURL, "/")
	paths := []string{
		"/proxy/access/api/v2/users",
		"/proxy/access/api/v1/developer/users",
		"/api/users",
	}
	var lastErr error
	for _, p := range paths {
		req, err := http.NewRequest(http.MethodGet, baseURL+p, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("X-API-KEY", apiKey)
		req.Header.Set("Accept", "application/json")
		resp, err := defaultClient(client).Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			lastErr = fmt.Errorf("unifi access users %s: HTTP %d", p, resp.StatusCode)
			continue
		}
		people, err := parseUniFiUsersJSON(body)
		if err != nil {
			lastErr = err
			continue
		}
		return people, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("unifi access users: no endpoint succeeded")
	}
	return nil, lastErr
}

func parseUniFiUsersJSON(body []byte) ([]Person, error) {
	var asArray []map[string]any
	if err := json.Unmarshal(body, &asArray); err != nil {
		var wrap struct {
			Data []map[string]any `json:"data"`
		}
		if err2 := json.Unmarshal(body, &wrap); err2 != nil {
			return nil, err
		}
		asArray = wrap.Data
	}
	out := make([]Person, 0, len(asArray))
	for _, m := range asArray {
		id := fmt.Sprint(m["id"], m["user_id"], m["uuid"])
		id = strings.TrimSpace(strings.ReplaceAll(id, "<nil>", ""))
		name := first(strAny(m["name"]), strAny(m["full_name"]), strAny(m["username"]))
		email := first(strAny(m["email"]), strAny(m["username"]))
		status := "active"
		enabled := true
		if v, ok := m["status"]; ok && strings.Contains(strings.ToLower(fmt.Sprint(v)), "disable") {
			status = "terminated"
			enabled = false
		}
		out = append(out, Person{
			ExternalSource: "unifi_access", ExternalID: id, Username: first(email, name, id),
			Email: email, DisplayName: name, EmploymentStatus: status, LoginEnabled: enabled,
		})
	}
	return out, nil
}

// PeopleFromTable converts an importhub table (people/payroll) into Person records.
func PeopleFromTable(table importhub.ParsedTable, source string) []Person {
	entity := importhub.DetectEntity(table.Headers, table.EntityHint)
	if entity != importhub.EntityPeople && entity != importhub.EntityPayroll {
		entity = importhub.EntityPeople
	}
	mappings := importhub.AutoMap(table.Headers, entity)
	out := make([]Person, 0, len(table.Rows))
	for _, row := range table.Rows {
		vals := importhub.ApplyMapping(row, mappings)
		status := strings.ToLower(vals["employment_status"])
		enabled := true
		if status == "terminated" || status == "disabled" || status == "inactive" || vals["login_enabled"] == "false" {
			enabled = false
			status = "terminated"
		} else {
			status = "active"
		}
		out = append(out, Person{
			ExternalSource: first(vals["external_source"], source), ExternalID: vals["external_id"],
			Username: first(vals["username"], vals["email"]), Email: vals["email"],
			DisplayName: first(vals["display_name"], vals["name"]), Phone: vals["phone"],
			Department: vals["department"], JobTitle: vals["job_title"], EmployeeID: vals["employee_id"],
			Manager: vals["manager"], EmploymentStatus: status, LoginEnabled: enabled,
			TeamsEmail: vals["teams_email"], SlackHandle: vals["slack_handle"],
		})
	}
	return out
}

// ParseUACDisabled reports whether an Active Directory userAccountControl value has ACCOUNTDISABLE (0x2).
func ParseUACDisabled(uac string) bool {
	uac = strings.TrimSpace(uac)
	n, err := strconv.Atoi(uac)
	if err != nil {
		return strings.Contains(strings.ToLower(uac), "disable")
	}
	return n&0x0002 != 0
}

func strAny(v any) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
