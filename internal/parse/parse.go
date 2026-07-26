package parse

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhuyh1606-oss/ai-cost/internal/pricing"
	"github.com/zhuyh1606-oss/ai-cost/pkg/types"
)

type Parser func(path string, tool types.Tool) ([]types.UsageRecord, error)

var parsers = map[types.Tool]Parser{
	types.ToolClaudeCode: parseClaudeJSONL,
	types.ToolCodex:      parseClaudeJSONL,
	types.ToolCursor:     parseCursorJSON,
	types.ToolOpencode:   parseOpencodeJSON,
}

func GetParser(tool types.Tool) Parser {
	if p, ok := parsers[tool]; ok {
		return p
	}
	return parseUnknown
}

func parseUnknown(path string, tool types.Tool) ([]types.UsageRecord, error) {
	return nil, nil
}

func parseClaudeJSONL(path string, tool types.Tool) ([]types.UsageRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var records []types.UsageRecord
	scanner := bufio.NewScanner(f)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var raw map[string]any
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			continue
		}

		rec := extractClaudeUsage(raw, path)
		if rec != nil {
			rec.Tool = tool
			records = append(records, *rec)
		}
	}

	return records, scanner.Err()
}

type claudeLogLine struct {
	Type    string `json:"type"`
	Content string `json:"content"`
	Created int64  `json:"created"`
}

type claudeUsageContent struct {
	InputTokens  int    `json:"inputTokens"`
	OutputTokens int    `json:"outputTokens"`
	Model        string `json:"model"`
	Cost         *float64 `json:"cost,omitempty"`
}

func extractClaudeUsage(raw map[string]any, path string) *types.UsageRecord {
	typeStr, _ := raw["type"].(string)
	if typeStr != "usage" {
		return nil
	}

	created, _ := raw["created"].(float64)
	contentRaw, _ := raw["content"].(string)

	var usage claudeUsageContent
	if err := json.Unmarshal([]byte(contentRaw), &usage); err != nil {
		return nil
	}

	model := pricing.ModelFromString(usage.Model)
	cost := pricing.CalculateCost(model, int64(usage.InputTokens), int64(usage.OutputTokens))
	if usage.Cost != nil {
		cost = *usage.Cost
	}

	// Extract session ID from filename
	sessionID := sessionFromPath(path)

	return &types.UsageRecord{
		Timestamp:    unixMsToTime(int64(created)),
		Model:        model,
		InputTokens:  int64(usage.InputTokens),
		OutputTokens: int64(usage.OutputTokens),
		CostUSD:      cost,
		SessionID:    sessionID,
		SourceFile:   path,
	}
}

func parseCursorJSON(path string, tool types.Tool) ([]types.UsageRecord, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var records []types.UsageRecord
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var raw map[string]any
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			continue
		}

		typeStr, _ := raw["type"].(string)
		if typeStr != "ai_tool_usage" {
			continue
		}

		created, _ := raw["created"].(float64)
		props, _ := raw["properties"].(map[string]any)
		if props == nil {
			continue
		}

		modelStr, _ := props["model"].(string)
		inTok, _ := props["inputTokens"].(float64)
		outTok, _ := props["outputTokens"].(float64)

		model := pricing.ModelFromString(modelStr)
		cost := pricing.CalculateCost(model, int64(inTok), int64(outTok))

		records = append(records, types.UsageRecord{
			Timestamp:    unixMsToTime(int64(created)),
			Tool:         tool,
			Model:        model,
			InputTokens:  int64(inTok),
			OutputTokens: int64(outTok),
			CostUSD:      cost,
			SourceFile:   path,
		})
	}

	return records, nil
}

func parseOpencodeJSON(path string, tool types.Tool) ([]types.UsageRecord, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	var records []types.UsageRecord

	if usage, ok := raw["usage"].(map[string]any); ok {
		modelStr, _ := usage["model"].(string)
		inTok, _ := usage["input_tokens"].(float64)
		outTok, _ := usage["output_tokens"].(float64)
		created, _ := raw["timestamp"].(float64)

		model := pricing.ModelFromString(modelStr)
		cost := pricing.CalculateCost(model, int64(inTok), int64(outTok))

		records = append(records, types.UsageRecord{
			Timestamp:    unixMsToTime(int64(created)),
			Tool:         tool,
			Model:        model,
			InputTokens:  int64(inTok),
			OutputTokens: int64(outTok),
			CostUSD:      cost,
			SourceFile:   path,
		})
	}

	return records, nil
}

func sessionFromPath(path string) string {
	base := filepath.Base(path)
	// e.g. log_2026-07-26T12-30-00_abc123.jsonl
	parts := strings.SplitN(base, "_", 3)
	if len(parts) >= 3 {
		return strings.TrimSuffix(parts[2], ".jsonl")
	}
	return base
}

func unixMsToTime(ms int64) time.Time {
	return time.Unix(ms/1000, 0)
}
