package pricing

import (
	"testing"

	"github.com/zhuyh1606-oss/ai-cost/pkg/types"
)

func TestCalculateCost(t *testing.T) {
	tests := []struct {
		model       types.Model
		input       int64
		output      int64
		expectedMin float64
		expectedMax float64
	}{
		{types.ModelClaude35Sonnet, 1_000_000, 0, 2.99, 3.01},
		{types.ModelClaude35Sonnet, 0, 1_000_000, 14.99, 15.01},
		{types.ModelClaude35Sonnet, 1_000_000, 100_000, 4.49, 4.51},
		{types.ModelGPT4oMini, 1_000_000, 1_000_000, 0.74, 0.76},
	}

	for _, tt := range tests {
		cost := CalculateCost(tt.model, tt.input, tt.output)
		if cost < tt.expectedMin || cost > tt.expectedMax {
			t.Errorf("CalculateCost(%s, %d, %d) = %.4f, want ~%.2f-%.2f",
				tt.model, tt.input, tt.output, cost, tt.expectedMin, tt.expectedMax)
		}
	}
}

func TestModelFromString(t *testing.T) {
	tests := map[string]types.Model{
		"claude-3-5-sonnet-20241022": types.ModelClaude35Sonnet,
		"gpt-4o":                     types.ModelGPT4o,
		"deepseek-chat":              types.ModelDeepSeekV3,
		"unknown-model":              types.ModelCustom,
	}

	for input, expected := range tests {
		result := ModelFromString(input)
		if result != expected {
			t.Errorf("ModelFromString(%q) = %s, want %s", input, result, expected)
		}
	}
}
