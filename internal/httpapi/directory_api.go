package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"open-cmms/internal/directory"
	"open-cmms/internal/importhub"
)

func (s *Server) requireDirectoryPerm(w http.ResponseWriter, cu ctxUser) bool {
	if authIsAdmin(cu) || s.hasFeaturePerm(cu.User, "manage_integrations") || s.hasModulePerm(cu.User, "users_permissions", "add") {
		return true
	}
	writeJSON(w, http.StatusForbidden, map[string]string{"error": "directory sync requires Admin, manage_integrations, or users_permissions.add"})
	return false
}

func (s *Server) httpClient() directory.HTTPDoer {
	if s.HTTPClient != nil {
		return s.HTTPClient
	}
	return http.DefaultClient
}

func (s *Server) directoryDemoPull(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireDirectoryPerm(w, cu) {
		return
	}
	source := strings.ToLower(r.URL.Query().Get("source"))
	if source == "" {
		var in struct {
			Source string `json:"source"`
		}
		_ = readJSON(r, &in)
		source = strings.ToLower(in.Source)
	}
	if source == "" {
		source = "ldap"
	}
	people := directory.DemoPeople(source)
	writeJSON(w, http.StatusOK, map[string]any{
		"source": source,
		"mode":   "demo",
		"people": people,
		"count":  len(people),
	})
}

func (s *Server) directoryPull(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireDirectoryPerm(w, cu) {
		return
	}
	var in struct {
		Source string `json:"source"`
		Demo   bool   `json:"demo"`
	}
	_ = readJSON(r, &in)
	source := strings.ToLower(firstNonEmpty(in.Source, r.URL.Query().Get("source"), "ldap"))
	if in.Demo || r.URL.Query().Get("demo") == "1" {
		people := directory.DemoPeople(source)
		writeJSON(w, http.StatusOK, map[string]any{"source": source, "mode": "demo", "people": people, "count": len(people)})
		return
	}
	people, mode, err := s.pullLiveDirectory(source)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"source": source, "mode": mode, "people": people, "count": len(people)})
}

func (s *Server) pullLiveDirectory(source string) ([]directory.Person, string, error) {
	switch source {
	case "entra", "graph", "microsoft":
		token := s.Store.Setting("graph_token", "")
		if token == "" {
			token = s.Store.Setting("entra_token", "")
		}
		base := s.Store.Setting("graph_api_base", "")
		if token == "" {
			return nil, "", errString("Microsoft Graph token not configured (Settings → Directory Sync)")
		}
		people, err := directory.PullMicrosoftGraphUsers(s.httpClient(), token, base)
		return people, "live", err
	case "slack":
		token := s.Store.Setting("slack_bot_token", "")
		if token == "" {
			return nil, "", errString("Slack bot token not configured (needs users:read)")
		}
		people, err := directory.PullSlackUsers(s.httpClient(), token)
		return people, "live", err
	case "notion":
		token := s.Store.Setting("notion_token", "")
		base := s.Store.Setting("notion_api_base", "")
		if token == "" {
			return nil, "", errString("Notion token not configured")
		}
		people, err := directory.PullNotionUsers(s.httpClient(), token, base)
		return people, "live", err
	case "unifi", "unifi_access":
		url := s.Store.Setting("unifi_url", "")
		key := s.Store.Setting("unifi_api_key", "")
		insecure := s.Store.Setting("unifi_insecure_tls", "true") != "false"
		if url == "" || key == "" {
			return nil, "", errString("UniFi URL/API key not configured")
		}
		people, err := directory.PullUniFiAccessUsers(s.httpClient(), url, key, insecure)
		return people, "live", err
	case "ldap", "ad", "active_directory":
		return nil, "", errString("live LDAP bind uses offline LDIF upload or Demo Campus Users for air-gapped plants; POST /api/directory/sync with LDIF file")
	default:
		return nil, "", errString("unknown source")
	}
}

type stringError string

func (e stringError) Error() string { return string(e) }
func errString(s string) error     { return stringError(s) }

func (s *Server) directorySyncPreview(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireDirectoryPerm(w, cu) {
		return
	}
	people, source, deactivateMissing, err := s.readDirectoryMaster(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	preview, err := directory.BuildDiff(s.Store, source, people, deactivateMissing)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, preview)
}

func (s *Server) directorySyncCommit(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireDirectoryPerm(w, cu) {
		return
	}
	people, source, deactivateMissing, err := s.readDirectoryMaster(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	defaultRole := firstNonEmpty(r.URL.Query().Get("default_role"), "Technician")
	loginEnabled := r.URL.Query().Get("login_enabled") != "false"
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		// role may be in JSON body already consumed — re-parse via form fields if multipart
	}
	if v := r.FormValue("default_role"); v != "" {
		defaultRole = v
	}
	if r.FormValue("login_enabled") == "false" {
		loginEnabled = false
	}
	preview, err := directory.BuildDiff(s.Store, source, people, deactivateMissing)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	result, err := directory.ApplyDiff(s.Store, preview, directory.SyncOptions{
		Source: source, DefaultRole: defaultRole, LoginEnabled: loginEnabled, DeactivateMissing: deactivateMissing,
	})
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "directory_sync", source, 0, "master sync commit")
	writeJSON(w, http.StatusOK, map[string]any{"preview": preview, "result": result})
}

func (s *Server) readDirectoryMaster(r *http.Request) (people []directory.Person, source string, deactivateMissing bool, err error) {
	deactivateMissing = true
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/") {
		if err = r.ParseMultipartForm(16 << 20); err != nil {
			return
		}
		source = firstNonEmpty(r.FormValue("source"), "import")
		deactivateMissing = r.FormValue("deactivate_missing") != "false"
		if r.FormValue("demo") == "1" || r.FormValue("demo") == "true" {
			people = directory.DemoPeople(source)
			return
		}
		file, hdr, e := r.FormFile("file")
		if e == nil {
			defer file.Close()
			raw, e2 := io.ReadAll(io.LimitReader(file, 16<<20))
			if e2 != nil {
				err = e2
				return
			}
			name := hdr.Filename
			if strings.HasSuffix(strings.ToLower(name), ".ldif") {
				people, err = directory.PeopleFromLDIF(raw)
				source = firstNonEmpty(source, "ldap")
				return
			}
			table, e3 := importhub.ParseAuto(name, raw)
			if e3 != nil {
				err = e3
				return
			}
			people = directory.PeopleFromTable(table, source)
			return
		}
		people = directory.DemoPeople(source)
		return
	}
	var in struct {
		Source            string             `json:"source"`
		Demo              bool               `json:"demo"`
		DeactivateMissing *bool              `json:"deactivate_missing"`
		People            []directory.Person `json:"people"`
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if len(body) > 0 {
		if e := json.Unmarshal(body, &in); e != nil {
			err = e
			return
		}
	}
	source = firstNonEmpty(in.Source, r.URL.Query().Get("source"), "ldap")
	if in.DeactivateMissing != nil {
		deactivateMissing = *in.DeactivateMissing
	}
	if in.Demo || r.URL.Query().Get("demo") == "1" {
		people = directory.DemoPeople(source)
		return
	}
	if len(in.People) > 0 {
		people = in.People
		return
	}
	people = directory.DemoPeople(source)
	return
}

func (s *Server) putDirectorySettings(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireDirectoryPerm(w, cu) {
		return
	}
	var in struct {
		GraphToken     string `json:"graph_token"`
		ClearGraph     bool   `json:"clear_graph_token"`
		SlackBotToken  string `json:"slack_bot_token"`
		ClearSlackBot  bool   `json:"clear_slack_bot_token"`
		SCIMToken      string `json:"scim_token"`
		ClearSCIM      bool   `json:"clear_scim_token"`
		LDAPHost       string `json:"ldap_host"`
		LDAPPort       int    `json:"ldap_port"`
		LDAPUseTLS     bool   `json:"ldap_use_tls"`
		LDAPStartTLS   bool   `json:"ldap_start_tls"`
		LDAPBindDN     string `json:"ldap_bind_dn"`
		LDAPBindPass   string `json:"ldap_bind_password"`
		ClearLDAPPass  bool   `json:"clear_ldap_bind_password"`
		LDAPBaseDN     string `json:"ldap_base_dn"`
		LDAPFilter     string `json:"ldap_filter"`
		DefaultRole    string `json:"default_role"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	set := func(k, v string) { _ = s.Store.SetSetting(k, v) }
	if in.ClearGraph {
		set("graph_token", "")
	} else if strings.TrimSpace(in.GraphToken) != "" {
		set("graph_token", strings.TrimSpace(in.GraphToken))
	}
	if in.ClearSlackBot {
		set("slack_bot_token", "")
	} else if strings.TrimSpace(in.SlackBotToken) != "" {
		set("slack_bot_token", strings.TrimSpace(in.SlackBotToken))
	}
	if in.ClearSCIM {
		set("scim_bearer_token", "")
	} else if strings.TrimSpace(in.SCIMToken) != "" {
		set("scim_bearer_token", strings.TrimSpace(in.SCIMToken))
	}
	if in.LDAPHost != "" {
		set("ldap_host", in.LDAPHost)
	}
	if in.LDAPPort > 0 {
		set("ldap_port", strconv.Itoa(in.LDAPPort))
	}
	set("ldap_use_tls", boolStr(in.LDAPUseTLS))
	set("ldap_start_tls", boolStr(in.LDAPStartTLS))
	if in.LDAPBindDN != "" {
		set("ldap_bind_dn", in.LDAPBindDN)
	}
	if in.ClearLDAPPass {
		set("ldap_bind_password", "")
	} else if in.LDAPBindPass != "" {
		set("ldap_bind_password", in.LDAPBindPass)
	}
	if in.LDAPBaseDN != "" {
		set("ldap_base_dn", in.LDAPBaseDN)
	}
	if in.LDAPFilter != "" {
		set("ldap_filter", in.LDAPFilter)
	}
	if in.DefaultRole != "" {
		set("directory_default_role", in.DefaultRole)
	}
	writeJSON(w, http.StatusOK, s.publicDirectorySettings())
}

func (s *Server) getDirectorySettings(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	writeJSON(w, http.StatusOK, s.publicDirectorySettings())
}

func (s *Server) publicDirectorySettings() map[string]any {
	return map[string]any{
		"has_graph_token":     s.Store.Setting("graph_token", "") != "",
		"has_slack_bot_token": s.Store.Setting("slack_bot_token", "") != "",
		"has_scim_token":      s.Store.Setting("scim_bearer_token", "") != "",
		"has_notion_token":    s.Store.Setting("notion_token", "") != "",
		"has_unifi_key":       s.Store.Setting("unifi_api_key", "") != "",
		"ldap_host":           s.Store.Setting("ldap_host", ""),
		"ldap_port":           s.Store.Setting("ldap_port", "389"),
		"ldap_use_tls":        s.Store.Setting("ldap_use_tls", "false") == "true",
		"ldap_start_tls":      s.Store.Setting("ldap_start_tls", "false") == "true",
		"ldap_bind_dn":        s.Store.Setting("ldap_bind_dn", ""),
		"has_ldap_bind_password": s.Store.Setting("ldap_bind_password", "") != "",
		"ldap_base_dn":        s.Store.Setting("ldap_base_dn", ""),
		"ldap_filter":         s.Store.Setting("ldap_filter", directory.DefaultLDAPFilter()),
		"default_role":        s.Store.Setting("directory_default_role", "Technician"),
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func boolStr(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
