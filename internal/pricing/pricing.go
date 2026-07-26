package pricing

import "github.com/zhuyh1606-oss/ai-cost/pkg/types"

type PriceEntry struct {
	InputPerM  float64
	OutputPerM float64
	Model      types.Model
}

var priceTable = []PriceEntry{
	{InputPerM: 3.00, OutputPerM: 15.00, Model: types.ModelClaude35Sonnet},
	{InputPerM: 0.80, OutputPerM: 4.00, Model: types.ModelClaude35Haiku},
	{InputPerM: 3.00, OutputPerM: 15.00, Model: types.ModelClaude4Sonnet},
	{InputPerM: 15.00, OutputPerM: 75.00, Model: types.ModelClaude4Opus},
	{InputPerM: 2.50, OutputPerM: 10.00, Model: types.ModelGPT4o},
	{InputPerM: 0.15, OutputPerM: 0.60, Model: types.ModelGPT4oMini},
	{InputPerM: 2.00, OutputPerM: 8.00, Model: types.ModelGPT41},
	{InputPerM: 0.40, OutputPerM: 1.60, Model: types.ModelGPT41Mini},
	{InputPerM: 0.10, OutputPerM: 0.40, Model: types.ModelGPT41Nano},
	{InputPerM: 0.27, OutputPerM: 1.10, Model: types.ModelDeepSeekV3},
	{InputPerM: 0.14, OutputPerM: 0.55, Model: types.ModelDeepSeekR1},
	{InputPerM: 0.10, OutputPerM: 0.40, Model: types.ModelGemini2Flash},
	{InputPerM: 1.25, OutputPerM: 10.00, Model: types.ModelGemini21Pro},
	{InputPerM: 0.35, OutputPerM: 1.40, Model: types.ModelQwenCoder},
}

func CalculateCost(model types.Model, inputTokens, outputTokens int64) float64 {
	for _, p := range priceTable {
		if p.Model == model {
			inCost := float64(inputTokens) / 1_000_000 * p.InputPerM
			outCost := float64(outputTokens) / 1_000_000 * p.OutputPerM
			return inCost + outCost
		}
	}
	return 0
}

func LookupPrice(model types.Model) (inputPerM, outputPerM float64, ok bool) {
	for _, p := range priceTable {
		if p.Model == model {
			return p.InputPerM, p.OutputPerM, true
		}
	}
	return 0, 0, false
}

func SupportedModels() []PriceEntry {
	return priceTable
}

func ModelFromString(s string) types.Model {
	m := map[string]types.Model{
		"claude-3-5-sonnet-20241022":  types.ModelClaude35Sonnet,
		"claude-3-5-haiku-20241022":   types.ModelClaude35Haiku,
		"claude-sonnet-4-20250514":    types.ModelClaude4Sonnet,
		"claude-opus-4-20250514":      types.ModelClaude4Opus,
		"gpt-4o":                     types.ModelGPT4o,
		"gpt-4o-mini":                types.ModelGPT4oMini,
		"gpt-4.1":                    types.ModelGPT41,
		"gpt-4.1-mini":               types.ModelGPT41Mini,
		"gpt-4.1-nano":               types.ModelGPT41Nano,
		"deepseek-chat":              types.ModelDeepSeekV3,
		"deepseek-reasoner":           types.ModelDeepSeekR1,
		"gemini-2.0-flash":           types.ModelGemini2Flash,
		"gemini-2.5-pro":             types.ModelGemini21Pro,
		"qwen2.5-coder":              types.ModelQwenCoder,
	}
	if v, ok := m[s]; ok {
		return v
	}
	return types.ModelCustom
}
