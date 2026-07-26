package alert

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/zhuyh1606-oss/ai-cost/pkg/types"
)

type AlertLevel string

const (
	LevelInfo  AlertLevel = "info"
	LevelWarn  AlertLevel = "warn"
	LevelAlert AlertLevel = "alert"
)

type AlertMessage struct {
	Level       AlertLevel `json:"level"`
	Title       string     `json:"title"`
	Message     string     `json:"message"`
	CurrentCost float64    `json:"current_cost"`
	Limit       float64    `json:"limit"`
	PercentUsed float64    `json:"percent_used"`
}

func CheckBudget(summary *types.CostSummary, cfg *types.BudgetConfig) []AlertMessage {
	if cfg == nil || cfg.MonthlyLimit <= 0 {
		return nil
	}

	used := summary.TotalCost / cfg.MonthlyLimit * 100
	var alerts []AlertMessage

	for _, threshold := range cfg.AlertThresholds {
		if used >= threshold {
			level := LevelWarn
			if used >= 90 {
				level = LevelAlert
			}

			alerts = append(alerts, AlertMessage{
				Level:       level,
				Title:       fmt.Sprintf("AI 预算告警: %.0f%% 已用", used),
				Message:     fmt.Sprintf("本月已花 $%.2f / $%.2f (%.0f%%)", summary.TotalCost, cfg.MonthlyLimit, used),
				CurrentCost: summary.TotalCost,
				Limit:       cfg.MonthlyLimit,
				PercentUsed: used,
			})
		}
	}

	return alerts
}

func SendAlerts(alerts []AlertMessage, cfg *types.BudgetConfig) []error {
	var errs []error

	for _, alert := range alerts {
		if cfg.NtfyTopic != "" {
			if err := sendNtfy(alert, cfg.NtfyTopic); err != nil {
				errs = append(errs, fmt.Errorf("ntfy: %w", err))
			}
		}
		if cfg.SlackWebhook != "" {
			if err := sendSlack(alert, cfg.SlackWebhook); err != nil {
				errs = append(errs, fmt.Errorf("slack: %w", err))
			}
		}
		if cfg.WebhookURL != "" {
			if err := sendWebhook(alert, cfg.WebhookURL); err != nil {
				errs = append(errs, fmt.Errorf("webhook: %w", err))
			}
		}
	}

	return errs
}

func sendNtfy(alert AlertMessage, topic string) error {
	msg := map[string]any{
		"topic": topic,
		"title": alert.Title,
		"message": fmt.Sprintf("%s\n$%.2f / $%.2f (%.0f%%)",
			alert.Message, alert.CurrentCost, alert.Limit, alert.PercentUsed),
		"priority": map[AlertLevel]int{LevelInfo: 2, LevelWarn: 4, LevelAlert: 5}[alert.Level],
		"tags":     []string{"moneybag"},
	}
	return postJSON("https://ntfy.sh/"+topic, msg)
}

func sendSlack(alert AlertMessage, webhook string) error {
	color := map[AlertLevel]string{LevelInfo: "#3498db", LevelWarn: "#f39c12", LevelAlert: "#e74c3c"}[alert.Level]
	msg := map[string]any{
		"attachments": []map[string]any{
			{
				"color":  color,
				"title":  alert.Title,
				"text":   alert.Message,
				"fields": []map[string]any{
					{"title": "当前", "value": fmt.Sprintf("$%.2f", alert.CurrentCost), "short": true},
					{"title": "上限", "value": fmt.Sprintf("$%.2f", alert.Limit), "short": true},
					{"title": "已用", "value": fmt.Sprintf("%.0f%%", alert.PercentUsed), "short": true},
				},
			},
		},
	}
	return postJSON(webhook, msg)
}

func sendWebhook(alert AlertMessage, url string) error {
	return postJSON(url, alert)
}

func postJSON(url string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 && !strings.Contains(url, "hooks.slack.com") {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}
