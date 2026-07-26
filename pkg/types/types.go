package types

import "time"

type Tool string

const (
	ToolClaudeCode Tool = "claude-code"
	ToolCodex      Tool = "codex"
	ToolCursor     Tool = "cursor"
	ToolCopilot    Tool = "copilot"
	ToolOpencode   Tool = "opencode"
	ToolGeminiCLI  Tool = "gemini-cli"
)

type Model string

const (
	ModelClaude35Sonnet Model = "claude-3.5-sonnet"
	ModelClaude35Haiku  Model = "claude-3.5-haiku"
	ModelClaude4Sonnet  Model = "claude-4-sonnet"
	ModelClaude4Opus    Model = "claude-4-opus"
	ModelGPT4o          Model = "gpt-4o"
	ModelGPT4oMini      Model = "gpt-4o-mini"
	ModelGPT41          Model = "gpt-4.1"
	ModelGPT41Mini      Model = "gpt-4.1-mini"
	ModelGPT41Nano      Model = "gpt-4.1-nano"
	ModelDeepSeekV3     Model = "deepseek-v3"
	ModelDeepSeekR1     Model = "deepseek-r1"
	ModelGemini2Flash   Model = "gemini-2.0-flash"
	ModelGemini21Pro    Model = "gemini-2.5-pro"
	ModelQwenCoder      Model = "qwen2.5-coder"
	ModelCustom         Model = "custom"
)

type UsageRecord struct {
	Timestamp   time.Time `json:"timestamp"`
	Tool        Tool      `json:"tool"`
	Model       Model     `json:"model"`
	InputTokens int64     `json:"input_tokens"`
	OutputTokens int64    `json:"output_tokens"`
	CostUSD     float64   `json:"cost_usd"`
	SessionID   string    `json:"session_id"`
	Project     string    `json:"project,omitempty"`
	SourceFile  string    `json:"source_file"`
}

type CostSummary struct {
	Period     string              `json:"period"`
	TotalCost  float64             `json:"total_cost"`
	ByTool     map[Tool]float64    `json:"by_tool"`
	ByModel    map[Model]float64   `json:"by_model"`
	ByProject  map[string]float64  `json:"by_project"`
	TotalIn    int64               `json:"total_input_tokens"`
	TotalOut   int64               `json:"total_output_tokens"`
	RecordCount int                `json:"record_count"`
}

type BudgetConfig struct {
	MonthlyLimit      float64  `json:"monthly_limit"`
	AlertThresholds   []float64 `json:"alert_thresholds"`
	WebhookURL       string    `json:"webhook_url,omitempty"`
	SlackWebhook     string    `json:"slack_webhook,omitempty"`
	NtfyTopic        string    `json:"ntfy_topic,omitempty"`
}
