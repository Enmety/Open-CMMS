package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"open-cmms/internal/analytics"
	"open-cmms/internal/integrations"
	"open-cmms/internal/models"
)

func (s *Server) loadMessagingConfig() integrations.TeamMessagingConfig {
	token := s.Store.Setting("notion_token", "")
	autoPush := s.Store.Setting("messaging_auto_push_wo", "")
	if autoPush == "" {
		autoPush = s.Store.Setting("teams_auto_push_wo", "true")
	}
	baseURL := s.Store.Setting("messaging_app_base_url", "")
	if baseURL == "" {
		baseURL = s.Store.Setting("teams_app_base_url", "")
	}
	return integrations.TeamMessagingConfig{
		AutoPushWO:       autoPush == "true",
		AppBaseURL:       baseURL,
		TeamsEnabled:     s.Store.Setting("teams_enabled", "false") == "true",
		TeamsWebhookURL:  s.Store.Setting("teams_webhook_url", ""),
		SlackEnabled:     s.Store.Setting("slack_enabled", "false") == "true",
		SlackWebhookURL:  s.Store.Setting("slack_webhook_url", ""),
		NotionEnabled:    s.Store.Setting("notion_enabled", "false") == "true",
		NotionToken:      token,
		HasNotionToken:   strings.TrimSpace(token) != "",
		NotionDatabaseID: s.Store.Setting("notion_database_id", ""),
		NotionAPIBase:    s.Store.Setting("notion_api_base", ""),
	}
}

func (s *Server) publicMessagingConfig() integrations.TeamMessagingConfig {
	cfg := s.loadMessagingConfig()
	cfg.NotionToken = "" // never echo secret token back to UI
	return cfg
}

func requestOrigin(r *http.Request, configured string) string {
	if strings.TrimSpace(configured) != "" {
		return strings.TrimRight(strings.TrimSpace(configured), "/")
	}
	if r != nil && r.Host != "" {
		scheme := "http"
		if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			scheme = "https"
		}
		return scheme + "://" + r.Host
	}
	return "http://127.0.0.1:8080"
}

func (s *Server) listAssignees(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	users, err := s.Store.ListUsers()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	out := make([]map[string]any, 0, len(users))
	for _, u := range users {
		out = append(out, map[string]any{
			"id":           u.ID,
			"username":     u.Username,
			"role":         u.Role,
			"teams_email":  u.TeamsEmail,
			"slack_handle": u.SlackHandle,
			"avatar_url":   u.AvatarURL,
			"avatar_icon":  u.AvatarIcon,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) getMessagingConfig(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	writeJSON(w, http.StatusOK, s.publicMessagingConfig())
}

func (s *Server) putMessagingConfig(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireFeaturePerm(w, cu, "manage_integrations") {
		return
	}
	var in struct {
		AutoPushWO       *bool  `json:"auto_push_wo"`
		AppBaseURL       string `json:"app_base_url"`
		TeamsEnabled     *bool  `json:"teams_enabled"`
		TeamsWebhookURL  string `json:"teams_webhook_url"`
		SlackEnabled     *bool  `json:"slack_enabled"`
		SlackWebhookURL  string `json:"slack_webhook_url"`
		NotionEnabled    *bool  `json:"notion_enabled"`
		NotionToken      string `json:"notion_token"`
		ClearNotionToken bool   `json:"clear_notion_token"`
		NotionDatabaseID string `json:"notion_database_id"`
		NotionAPIBase    string `json:"notion_api_base"`
		// Backwards-compatible aliases for Teams-only callers
		WebhookURL string `json:"webhook_url"`
		Enabled    *bool  `json:"enabled"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	if in.TeamsWebhookURL == "" && in.WebhookURL != "" {
		in.TeamsWebhookURL = in.WebhookURL
	}
	if in.TeamsEnabled == nil && in.Enabled != nil {
		in.TeamsEnabled = in.Enabled
	}

	if in.AutoPushWO != nil {
		_ = s.Store.SetSetting("messaging_auto_push_wo", fmt.Sprintf("%t", *in.AutoPushWO))
		_ = s.Store.SetSetting("teams_auto_push_wo", fmt.Sprintf("%t", *in.AutoPushWO))
	}
	_ = s.Store.SetSetting("messaging_app_base_url", strings.TrimSpace(in.AppBaseURL))
	_ = s.Store.SetSetting("teams_app_base_url", strings.TrimSpace(in.AppBaseURL))

	if in.TeamsEnabled != nil {
		_ = s.Store.SetSetting("teams_enabled", fmt.Sprintf("%t", *in.TeamsEnabled))
	}
	_ = s.Store.SetSetting("teams_webhook_url", strings.TrimSpace(in.TeamsWebhookURL))

	if in.SlackEnabled != nil {
		_ = s.Store.SetSetting("slack_enabled", fmt.Sprintf("%t", *in.SlackEnabled))
	}
	_ = s.Store.SetSetting("slack_webhook_url", strings.TrimSpace(in.SlackWebhookURL))

	if in.NotionEnabled != nil {
		_ = s.Store.SetSetting("notion_enabled", fmt.Sprintf("%t", *in.NotionEnabled))
	}
	if in.ClearNotionToken {
		_ = s.Store.SetSetting("notion_token", "")
	} else if strings.TrimSpace(in.NotionToken) != "" {
		_ = s.Store.SetSetting("notion_token", strings.TrimSpace(in.NotionToken))
	}
	_ = s.Store.SetSetting("notion_database_id", strings.TrimSpace(in.NotionDatabaseID))
	if strings.TrimSpace(in.NotionAPIBase) != "" {
		_ = s.Store.SetSetting("notion_api_base", strings.TrimSpace(in.NotionAPIBase))
	}

	s.audit(cu, "update", "team_messaging", 0, "updated messaging providers")
	writeJSON(w, http.StatusOK, s.publicMessagingConfig())
}

func (s *Server) testMessaging(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireFeaturePerm(w, cu, "manage_integrations") {
		return
	}
	var in struct {
		Provider string `json:"provider"` // "" (all enabled) | "teams" | "slack" | "notion"
	}
	_ = readJSON(r, &in)

	cfg := s.loadMessagingConfig()
	orgName := s.Store.Setting("org_name", "Open-CMMS")
	appURL := requestOrigin(r, cfg.AppBaseURL)
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()

	results := []integrations.ProviderResult{}
	want := func(name string, enabled bool) bool {
		if in.Provider != "" {
			return strings.EqualFold(in.Provider, name)
		}
		return enabled
	}

	if want("teams", cfg.TeamsEnabled) {
		card := integrations.BuildTestCard(orgName, appURL)
		err := integrations.PostCard(ctx, s.HTTPClient, cfg.TeamsWebhookURL, card)
		res := integrations.ProviderResult{Provider: "teams", OK: err == nil}
		if err != nil {
			res.Error = err.Error()
		}
		results = append(results, res)
	}
	if want("slack", cfg.SlackEnabled) {
		payload := integrations.BuildSlackTestPayload(orgName, appURL)
		err := integrations.PostSlackWebhook(ctx, s.HTTPClient, cfg.SlackWebhookURL, payload)
		res := integrations.ProviderResult{Provider: "slack", OK: err == nil}
		if err != nil {
			res.Error = err.Error()
		}
		results = append(results, res)
	}
	if want("notion", cfg.NotionEnabled) {
		if strings.TrimSpace(cfg.NotionDatabaseID) == "" {
			results = append(results, integrations.ProviderResult{Provider: "notion", OK: false, Error: "Notion Database ID is not configured"})
		} else {
			payload := integrations.BuildNotionTestPage(cfg.NotionDatabaseID, orgName, appURL)
			err := integrations.PostNotionPage(ctx, s.HTTPClient, cfg.NotionAPIBase, cfg.NotionToken, payload)
			res := integrations.ProviderResult{Provider: "notion", OK: err == nil}
			if err != nil {
				res.Error = err.Error()
			}
			results = append(results, res)
		}
	}

	if len(results) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":   "Enable at least one Team Messaging provider (Teams, Slack, or Notion) and save before sending a test.",
			"results": results,
		})
		return
	}
	allOK := true
	for _, res := range results {
		if !res.OK {
			allOK = false
		}
	}
	status := http.StatusOK
	if !allOK {
		status = http.StatusBadGateway
	}
	writeJSON(w, status, map[string]any{"ok": allOK, "results": results})
}

func (s *Server) shareKPIToMessaging(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireFeaturePerm(w, cu, "run_share_kpis") {
		return
	}
	cfg := s.loadMessagingConfig()
	orgName := s.Store.Setting("org_name", "Open-CMMS")
	appURL := requestOrigin(r, cfg.AppBaseURL)

	summary, err := analytics.Compute(s.Store)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()

	results := []integrations.ProviderResult{}
	if cfg.TeamsEnabled && strings.TrimSpace(cfg.TeamsWebhookURL) != "" {
		card := integrations.BuildKPICard(orgName, summary.OpenWorkOrders, summary.PMCompliancePct, summary.AvgMTBFDays, summary.PMVsReactiveRatio, summary.CostPerAsset, appURL)
		err := integrations.PostCard(ctx, s.HTTPClient, cfg.TeamsWebhookURL, card)
		res := integrations.ProviderResult{Provider: "teams", OK: err == nil}
		if err != nil {
			res.Error = err.Error()
		}
		results = append(results, res)
	}
	if cfg.SlackEnabled && strings.TrimSpace(cfg.SlackWebhookURL) != "" {
		payload := integrations.BuildSlackKPIPayload(orgName, summary.OpenWorkOrders, summary.PMCompliancePct, summary.AvgMTBFDays, summary.PMVsReactiveRatio, summary.CostPerAsset, appURL)
		err := integrations.PostSlackWebhook(ctx, s.HTTPClient, cfg.SlackWebhookURL, payload)
		res := integrations.ProviderResult{Provider: "slack", OK: err == nil}
		if err != nil {
			res.Error = err.Error()
		}
		results = append(results, res)
	}

	if len(results) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "No messaging webhook is enabled. Configure Microsoft Teams or Slack in Team & Audit → Team Messaging first.",
		})
		return
	}
	allOK := true
	for _, res := range results {
		if !res.OK {
			allOK = false
		}
	}
	status := http.StatusOK
	if !allOK {
		status = http.StatusBadGateway
	}
	writeJSON(w, status, map[string]any{"ok": allOK, "results": results})
}

// pushWorkOrderToMessaging dispatches WO notifications to all enabled providers
// (Teams, Slack, Notion). Used synchronously in tests and asynchronously in handlers.
func (s *Server) pushWorkOrderToMessaging(ctx context.Context, baseURL string, wo models.WorkOrder) []integrations.ProviderResult {
	cfg := s.loadMessagingConfig()
	if !cfg.AutoPushWO {
		return nil
	}
	if !cfg.TeamsEnabled && !cfg.SlackEnabled && !cfg.NotionEnabled {
		return nil
	}

	assetName := ""
	if wo.AssetID != nil {
		if a, err := s.Store.AssetByID(*wo.AssetID); err == nil {
			assetName = a.Name
		}
	}
	locationName := ""
	if wo.LocationID != nil {
		if locs, err := s.Store.ListLocations(); err == nil {
			for _, l := range locs {
				if l.ID == *wo.LocationID {
					locationName = l.Name
					break
				}
			}
		}
	}
	assigneeName, assigneeTeamsEmail, assigneeSlack := "", "", ""
	if wo.AssigneeID != nil {
		if u, err := s.Store.UserByID(*wo.AssigneeID); err == nil {
			assigneeName = u.Username
			assigneeTeamsEmail = u.TeamsEmail
			assigneeSlack = u.SlackHandle
		}
	}

	woURL := fmt.Sprintf("%s/?wo=%d", strings.TrimRight(baseURL, "/"), wo.ID)
	results := []integrations.ProviderResult{}

	if cfg.TeamsEnabled && strings.TrimSpace(cfg.TeamsWebhookURL) != "" {
		card := integrations.BuildWorkOrderCard(wo, assetName, locationName, assigneeName, assigneeTeamsEmail, woURL)
		err := integrations.PostCard(ctx, s.HTTPClient, cfg.TeamsWebhookURL, card)
		res := integrations.ProviderResult{Provider: "teams", OK: err == nil}
		if err != nil {
			res.Error = err.Error()
		}
		results = append(results, res)
	}
	if cfg.SlackEnabled && strings.TrimSpace(cfg.SlackWebhookURL) != "" {
		payload := integrations.BuildSlackWorkOrderPayload(wo, assetName, locationName, assigneeName, assigneeSlack, assigneeTeamsEmail, woURL)
		err := integrations.PostSlackWebhook(ctx, s.HTTPClient, cfg.SlackWebhookURL, payload)
		res := integrations.ProviderResult{Provider: "slack", OK: err == nil}
		if err != nil {
			res.Error = err.Error()
		}
		results = append(results, res)
	}
	if cfg.NotionEnabled && strings.TrimSpace(cfg.NotionToken) != "" && strings.TrimSpace(cfg.NotionDatabaseID) != "" {
		payload := integrations.BuildNotionWorkOrderPage(cfg.NotionDatabaseID, wo, assetName, locationName, assigneeName, assigneeTeamsEmail, woURL)
		err := integrations.PostNotionPage(ctx, s.HTTPClient, cfg.NotionAPIBase, cfg.NotionToken, payload)
		res := integrations.ProviderResult{Provider: "notion", OK: err == nil}
		if err != nil {
			res.Error = err.Error()
		}
		results = append(results, res)
	}
	return results
}

func (s *Server) maybePushWorkOrderAsync(r *http.Request, wo models.WorkOrder, isNew bool, prevAssigneeID *int64) {
	assigneeChanged := false
	if wo.AssigneeID != nil {
		if prevAssigneeID == nil || *prevAssigneeID != *wo.AssigneeID {
			assigneeChanged = true
		}
	}
	if !isNew && !assigneeChanged {
		return
	}
	cfg := s.loadMessagingConfig()
	if !cfg.AutoPushWO || (!cfg.TeamsEnabled && !cfg.SlackEnabled && !cfg.NotionEnabled) {
		return
	}
	baseURL := requestOrigin(r, cfg.AppBaseURL)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		_ = s.pushWorkOrderToMessaging(ctx, baseURL, wo)
	}()
}
