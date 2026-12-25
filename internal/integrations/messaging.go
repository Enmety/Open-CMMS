package integrations

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"open-cmms/internal/models"
)

const DefaultNotionAPIBase = "https://api.notion.com"

type TeamMessagingConfig struct {
	AutoPushWO bool   `json:"auto_push_wo"`
	AppBaseURL string `json:"app_base_url"`

	// Microsoft Teams
	TeamsEnabled    bool   `json:"teams_enabled"`
	TeamsWebhookURL string `json:"teams_webhook_url"`

	// Slack
	SlackEnabled    bool   `json:"slack_enabled"`
	SlackWebhookURL string `json:"slack_webhook_url"`

	// Notion
	NotionEnabled    bool   `json:"notion_enabled"`
	NotionToken      string `json:"notion_token,omitempty"`
	HasNotionToken   bool   `json:"has_notion_token"`
	NotionDatabaseID string `json:"notion_database_id"`
	NotionAPIBase    string `json:"notion_api_base,omitempty"`
}

type ProviderResult struct {
	Provider string `json:"provider"`
	OK       bool   `json:"ok"`
	Error    string `json:"error,omitempty"`
}

// BuildSlackWorkOrderPayload builds a Slack Incoming Webhook Block Kit + mrkdwn payload.
func BuildSlackWorkOrderPayload(wo models.WorkOrder, assetName, locationName, assigneeName, assigneeSlack, assigneeEmail, woURL string) map[string]any {
	mention := strings.TrimSpace(assigneeSlack)
	if mention == "" {
		mention = strings.TrimSpace(assigneeEmail)
	}
	if mention == "" {
		mention = strings.TrimSpace(assigneeName)
	}
	if mention != "" && !strings.HasPrefix(mention, "<@") && !strings.HasPrefix(mention, "@") && !strings.Contains(mention, " ") && !strings.Contains(mention, "@") {
		mention = "@" + mention
	}

	headerText := fmt.Sprintf("Open-CMMS · %s: %s", wo.Number, wo.Title)
	fields := []any{
		map[string]any{"type": "mrkdwn", "text": fmt.Sprintf("*Priority:*\n%s", strings.ToUpper(wo.Priority))},
		map[string]any{"type": "mrkdwn", "text": fmt.Sprintf("*Status:*\n%s", wo.Status)},
	}
	if assetName != "" {
		fields = append(fields, map[string]any{"type": "mrkdwn", "text": fmt.Sprintf("*Asset:*\n%s", assetName)})
	}
	if locationName != "" {
		fields = append(fields, map[string]any{"type": "mrkdwn", "text": fmt.Sprintf("*Location:*\n%s", locationName)})
	}
	if mention != "" {
		fields = append(fields, map[string]any{"type": "mrkdwn", "text": fmt.Sprintf("*Assigned To:*\n%s", mention)})
	}

	blocks := []any{
		map[string]any{
			"type": "header",
			"text": map[string]any{"type": "plain_text", "text": headerText},
		},
		map[string]any{
			"type":   "section",
			"fields": fields,
		},
	}
	if strings.TrimSpace(wo.Description) != "" {
		blocks = append(blocks, map[string]any{
			"type": "section",
			"text": map[string]any{"type": "mrkdwn", "text": wo.Description},
		})
	}
	if strings.TrimSpace(woURL) != "" {
		blocks = append(blocks, map[string]any{
			"type": "actions",
			"elements": []any{
				map[string]any{
					"type": "button",
					"text": map[string]any{"type": "plain_text", "text": "Open Work Order in Open-CMMS"},
					"url":  woURL,
				},
			},
		})
	}

	fallback := headerText
	if mention != "" {
		fallback += " · Assigned: " + mention
	}
	if strings.TrimSpace(woURL) != "" {
		fallback += " · " + woURL
	}
	return map[string]any{
		"text":   fallback,
		"blocks": blocks,
	}
}

// BuildSlackKPIPayload builds a Slack Block Kit payload for a KPI summary.
func BuildSlackKPIPayload(orgName string, openWOs int, pmCompliance float64, avgMTBF float64, pmVsReactive string, costPerAsset float64, appURL string) map[string]any {
	if strings.TrimSpace(orgName) == "" {
		orgName = "Open-CMMS"
	}
	summary := fmt.Sprintf("*%s — KPI Summary*\n• Open Work Orders: *%d*\n• PM Compliance: *%.1f%%*\n• Avg MTBF: *%.1f Days*\n• PM vs Reactive: *%s*\n• Cost per Asset: *$%.2f*",
		orgName, openWOs, pmCompliance, avgMTBF, pmVsReactive, costPerAsset)
	blocks := []any{
		map[string]any{
			"type": "section",
			"text": map[string]any{"type": "mrkdwn", "text": summary},
		},
	}
	if strings.TrimSpace(appURL) != "" {
		blocks = append(blocks, map[string]any{
			"type": "actions",
			"elements": []any{
				map[string]any{
					"type": "button",
					"text": map[string]any{"type": "plain_text", "text": "Open KPI Cockpit"},
					"url":  appURL,
				},
			},
		})
	}
	return map[string]any{
		"text":   fmt.Sprintf("%s — KPI Summary (Open WOs: %d, PM Compliance: %.1f%%)", orgName, openWOs, pmCompliance),
		"blocks": blocks,
	}
}

// BuildSlackTestPayload builds a Slack test webhook payload.
func BuildSlackTestPayload(orgName, appURL string) map[string]any {
	if strings.TrimSpace(orgName) == "" {
		orgName = "Open-CMMS"
	}
	text := fmt.Sprintf("Open-CMMS · Slack Connected (%s). Work order alerts and KPI summaries will arrive here.", orgName)
	blocks := []any{
		map[string]any{
			"type": "section",
			"text": map[string]any{"type": "mrkdwn", "text": "*" + text + "*"},
		},
	}
	if strings.TrimSpace(appURL) != "" {
		blocks = append(blocks, map[string]any{
			"type": "actions",
			"elements": []any{
				map[string]any{
					"type": "button",
					"text": map[string]any{"type": "plain_text", "text": "Open Open-CMMS"},
					"url":  appURL,
				},
			},
		})
	}
	return map[string]any{"text": text, "blocks": blocks}
}

// PostSlackWebhook sends a JSON payload to a Slack Incoming Webhook URL.
func PostSlackWebhook(ctx context.Context, client *http.Client, webhookURL string, payload map[string]any) error {
	webhookURL = strings.TrimSpace(webhookURL)
	if webhookURL == "" {
		return fmt.Errorf("Slack webhook URL is not configured")
	}
	if !strings.HasPrefix(webhookURL, "http://") && !strings.HasPrefix(webhookURL, "https://") {
		return fmt.Errorf("Slack webhook URL must start with http:// or https://")
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("Slack webhook returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return nil
}

// BuildNotionWorkOrderPage builds a Notion API POST /v1/pages payload for a Work Order.
func BuildNotionWorkOrderPage(databaseID string, wo models.WorkOrder, assetName, locationName, assigneeName, assigneeEmail, woURL string) map[string]any {
	title := fmt.Sprintf("%s: %s", wo.Number, wo.Title)
	assignedLabel := strings.TrimSpace(assigneeName)
	if strings.TrimSpace(assigneeEmail) != "" {
		if assignedLabel != "" {
			assignedLabel += " (" + strings.TrimSpace(assigneeEmail) + ")"
		} else {
			assignedLabel = strings.TrimSpace(assigneeEmail)
		}
	}

	props := map[string]any{
		"Name": map[string]any{
			"title": []any{
				map[string]any{"text": map[string]any{"content": title}},
			},
		},
		"Status": map[string]any{
			"rich_text": []any{
				map[string]any{"text": map[string]any{"content": wo.Status}},
			},
		},
		"Priority": map[string]any{
			"rich_text": []any{
				map[string]any{"text": map[string]any{"content": strings.ToUpper(wo.Priority)}},
			},
		},
	}
	if assetName != "" {
		props["Asset"] = map[string]any{
			"rich_text": []any{
				map[string]any{"text": map[string]any{"content": assetName}},
			},
		}
	}
	if assignedLabel != "" {
		props["Assigned Tech"] = map[string]any{
			"rich_text": []any{
				map[string]any{"text": map[string]any{"content": assignedLabel}},
			},
		}
	}
	if strings.TrimSpace(woURL) != "" {
		props["Work Order Link"] = map[string]any{
			"url": woURL,
		}
	}

	details := fmt.Sprintf("Work Order %s | Priority: %s | Status: %s", wo.Number, strings.ToUpper(wo.Priority), wo.Status)
	if assetName != "" {
		details += " | Asset: " + assetName
	}
	if locationName != "" {
		details += " | Location: " + locationName
	}
	if assignedLabel != "" {
		details += " | Assigned: " + assignedLabel
	}
	children := []any{
		map[string]any{
			"object": "block",
			"type":   "paragraph",
			"paragraph": map[string]any{
				"rich_text": []any{
					map[string]any{"type": "text", "text": map[string]any{"content": details}},
				},
			},
		},
	}
	if strings.TrimSpace(wo.Description) != "" {
		children = append(children, map[string]any{
			"object": "block",
			"type":   "paragraph",
			"paragraph": map[string]any{
				"rich_text": []any{
					map[string]any{"type": "text", "text": map[string]any{"content": wo.Description}},
				},
			},
		})
	}
	if strings.TrimSpace(woURL) != "" {
		children = append(children, map[string]any{
			"object": "block",
			"type":   "paragraph",
			"paragraph": map[string]any{
				"rich_text": []any{
					map[string]any{
						"type": "text",
						"text": map[string]any{
							"content": "Open Work Order in Open-CMMS",
							"link":    map[string]any{"url": woURL},
						},
					},
				},
			},
		})
	}

	return map[string]any{
		"parent": map[string]any{
			"database_id": strings.TrimSpace(databaseID),
		},
		"properties": props,
		"children":   children,
	}
}

// BuildNotionTestPage builds a test Notion page payload.
func BuildNotionTestPage(databaseID, orgName, appURL string) map[string]any {
	if strings.TrimSpace(orgName) == "" {
		orgName = "Open-CMMS"
	}
	props := map[string]any{
		"Name": map[string]any{
			"title": []any{
				map[string]any{"text": map[string]any{"content": fmt.Sprintf("Open-CMMS · Notion Connected (%s)", orgName)}},
			},
		},
	}
	if strings.TrimSpace(appURL) != "" {
		props["Work Order Link"] = map[string]any{"url": appURL}
	}
	return map[string]any{
		"parent":     map[string]any{"database_id": strings.TrimSpace(databaseID)},
		"properties": props,
	}
}

// PostNotionPage creates a page in Notion via POST <base>/v1/pages.
func PostNotionPage(ctx context.Context, client *http.Client, apiBase, token string, payload map[string]any) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("Notion integration token is not configured")
	}
	if strings.TrimSpace(apiBase) == "" {
		apiBase = DefaultNotionAPIBase
	}
	endpoint := strings.TrimRight(apiBase, "/") + "/v1/pages"
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Notion-Version", "2022-06-28")
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("Notion API returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return nil
}
