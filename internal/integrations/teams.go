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

type TeamsConfig struct {
	WebhookURL string `json:"webhook_url"`
	Enabled    bool   `json:"enabled"`
	AutoPushWO bool   `json:"auto_push_wo"`
	AppBaseURL string `json:"app_base_url"`
}

// BuildWorkOrderCard builds a Microsoft Teams Workflows / Power Automate
// Adaptive Card payload for a created or assigned Work Order.
func BuildWorkOrderCard(wo models.WorkOrder, assetName, locationName, assigneeName, assigneeTeamsEmail, woURL string) map[string]any {
	facts := []map[string]string{
		{"title": "Work Order", "value": wo.Number},
		{"title": "Priority", "value": strings.ToUpper(wo.Priority)},
		{"title": "Status", "value": wo.Status},
	}
	if assetName != "" {
		facts = append(facts, map[string]string{"title": "Asset", "value": assetName})
	}
	if locationName != "" {
		facts = append(facts, map[string]string{"title": "Location", "value": locationName})
	}

	body := []any{
		map[string]any{
			"type":   "TextBlock",
			"size":   "Large",
			"weight": "Bolder",
			"text":   fmt.Sprintf("Open-CMMS · %s: %s", wo.Number, wo.Title),
			"wrap":   true,
		},
		map[string]any{
			"type":  "FactSet",
			"facts": facts,
		},
	}

	if strings.TrimSpace(wo.Description) != "" {
		body = append(body, map[string]any{
			"type": "TextBlock",
			"text": wo.Description,
			"wrap": true,
		})
	}

	entities := []any{}
	email := strings.TrimSpace(assigneeTeamsEmail)
	display := strings.TrimSpace(assigneeName)
	if display == "" {
		display = email
	}
	if email != "" {
		mentionText := fmt.Sprintf("<at>%s</at>", display)
		body = append(body, map[string]any{
			"type": "TextBlock",
			"text": fmt.Sprintf("Assigned to: %s (%s)", mentionText, email),
			"wrap": true,
		})
		entities = append(entities, map[string]any{
			"type": "mention",
			"text": mentionText,
			"mentioned": map[string]string{
				"id":   email,
				"name": display,
			},
		})
	} else if display != "" {
		body = append(body, map[string]any{
			"type": "TextBlock",
			"text": fmt.Sprintf("Assigned to: %s", display),
			"wrap": true,
		})
	}

	content := map[string]any{
		"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
		"type":    "AdaptiveCard",
		"version": "1.4",
		"body":    body,
	}
	if len(entities) > 0 {
		content["msteams"] = map[string]any{
			"entities": entities,
		}
	}
	if strings.TrimSpace(woURL) != "" {
		content["actions"] = []any{
			map[string]any{
				"type":  "Action.OpenUrl",
				"title": "Open Work Order in Open-CMMS",
				"url":   woURL,
			},
		}
	}

	return map[string]any{
		"type": "message",
		"attachments": []any{
			map[string]any{
				"contentType": "application/vnd.microsoft.card.adaptive",
				"contentUrl":  nil,
				"content":     content,
			},
		},
	}
}

// BuildKPICard builds a Teams Adaptive Card summarizing current Open-CMMS KPIs.
func BuildKPICard(orgName string, openWOs int, pmCompliance float64, avgMTBF float64, pmVsReactive string, costPerAsset float64, appURL string) map[string]any {
	if strings.TrimSpace(orgName) == "" {
		orgName = "Open-CMMS"
	}
	content := map[string]any{
		"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
		"type":    "AdaptiveCard",
		"version": "1.4",
		"body": []any{
			map[string]any{
				"type":   "TextBlock",
				"size":   "Large",
				"weight": "Bolder",
				"text":   fmt.Sprintf("%s — KPI Summary", orgName),
				"wrap":   true,
			},
			map[string]any{
				"type": "FactSet",
				"facts": []map[string]string{
					{"title": "Open Work Orders", "value": fmt.Sprintf("%d", openWOs)},
					{"title": "PM Compliance", "value": fmt.Sprintf("%.1f%%", pmCompliance)},
					{"title": "Avg MTBF", "value": fmt.Sprintf("%.1f Days", avgMTBF)},
					{"title": "PM vs Reactive", "value": pmVsReactive},
					{"title": "Cost per Asset", "value": fmt.Sprintf("$%.2f", costPerAsset)},
				},
			},
		},
	}
	if strings.TrimSpace(appURL) != "" {
		content["actions"] = []any{
			map[string]any{
				"type":  "Action.OpenUrl",
				"title": "Open KPI Cockpit",
				"url":   appURL,
			},
		}
	}
	return map[string]any{
		"type": "message",
		"attachments": []any{
			map[string]any{
				"contentType": "application/vnd.microsoft.card.adaptive",
				"contentUrl":  nil,
				"content":     content,
			},
		},
	}
}

// BuildTestCard builds a verification Adaptive Card for the Send Test Card button.
func BuildTestCard(orgName, appURL string) map[string]any {
	if strings.TrimSpace(orgName) == "" {
		orgName = "Open-CMMS"
	}
	content := map[string]any{
		"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
		"type":    "AdaptiveCard",
		"version": "1.4",
		"body": []any{
			map[string]any{
				"type":   "TextBlock",
				"size":   "Large",
				"weight": "Bolder",
				"text":   fmt.Sprintf("Open-CMMS · Teams Connected (%s)", orgName),
				"wrap":   true,
			},
			map[string]any{
				"type": "TextBlock",
				"text": "Test card succeeded. Work order alerts and KPI summaries will arrive here.",
				"wrap": true,
			},
		},
	}
	if strings.TrimSpace(appURL) != "" {
		content["actions"] = []any{
			map[string]any{
				"type":  "Action.OpenUrl",
				"title": "Open Open-CMMS",
				"url":   appURL,
			},
		}
	}
	return map[string]any{
		"type": "message",
		"attachments": []any{
			map[string]any{
				"contentType": "application/vnd.microsoft.card.adaptive",
				"contentUrl":  nil,
				"content":     content,
			},
		},
	}
}

// PostCard sends an Adaptive Card payload to a Microsoft Teams Workflow webhook URL.
func PostCard(ctx context.Context, client *http.Client, webhookURL string, payload map[string]any) error {
	webhookURL = strings.TrimSpace(webhookURL)
	if webhookURL == "" {
		return fmt.Errorf("Teams webhook URL is not configured")
	}
	if !strings.HasPrefix(webhookURL, "http://") && !strings.HasPrefix(webhookURL, "https://") {
		return fmt.Errorf("Teams webhook URL must start with http:// or https://")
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
		return fmt.Errorf("Teams webhook returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return nil
}
