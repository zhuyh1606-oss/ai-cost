package report

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/zhuyh1606-oss/ai-cost/pkg/types"
)

type Period string

const (
	PeriodToday  Period = "today"
	PeriodWeek   Period = "week"
	PeriodMonth  Period = "month"
	PeriodAll    Period = "all"
)

func FilterRecords(records []types.UsageRecord, period Period) []types.UsageRecord {
	now := time.Now()
	var start time.Time

	switch period {
	case PeriodToday:
		start = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	case PeriodWeek:
		weekday := now.Weekday()
		if weekday == time.Sunday {
			weekday = 7
		}
		start = now.AddDate(0, 0, -int(weekday-time.Monday))
		start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, now.Location())
	case PeriodMonth:
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	case PeriodAll:
		return records
	}

	var filtered []types.UsageRecord
	for _, r := range records {
		if r.Timestamp.After(start) || r.Timestamp.Equal(start) {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

func Summarize(records []types.UsageRecord, period Period) *types.CostSummary {
	s := &types.CostSummary{
		Period:    string(period),
		ByTool:    make(map[types.Tool]float64),
		ByModel:   make(map[types.Model]float64),
		ByProject: make(map[string]float64),
	}

	for _, r := range records {
		s.TotalCost += r.CostUSD
		s.TotalIn += r.InputTokens
		s.TotalOut += r.OutputTokens
		s.ByTool[r.Tool] += r.CostUSD
		s.ByModel[r.Model] += r.CostUSD
		if r.Project != "" {
			s.ByProject[r.Project] += r.CostUSD
		}
	}
	s.RecordCount = len(records)
	return s
}

func SummaryToText(summary *types.CostSummary, allRecords []types.UsageRecord) string {
	var b strings.Builder

	periodLabel := map[string]string{
		"today": "今日",
		"week":  "本周",
		"month": "本月",
		"all":   "全部",
	}

	b.WriteString(fmt.Sprintf("╔══════════════════════════════════════╗\n"))
	b.WriteString(fmt.Sprintf("║  AI 费用报告 · %-20s ║\n", periodLabel[summary.Period]))
	b.WriteString(fmt.Sprintf("╚══════════════════════════════════════╝\n"))
	b.WriteString(fmt.Sprintf("\n"))
	b.WriteString(fmt.Sprintf("💰 总计: $%.2f\n", summary.TotalCost))
	b.WriteString(fmt.Sprintf("📊 记录数: %d\n", summary.RecordCount))
	b.WriteString(fmt.Sprintf("📥 输入 tokens: %d\n", summary.TotalIn))
	b.WriteString(fmt.Sprintf("📤 输出 tokens: %d\n", summary.TotalOut))

	if len(summary.ByTool) > 0 {
		b.WriteString(fmt.Sprintf("\n🔧 按工具:\n"))
		type kv struct {
			k types.Tool
			v float64
		}
		var sorted []kv
		for k, v := range summary.ByTool {
			sorted = append(sorted, kv{k, v})
		}
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].v > sorted[j].v })
		for _, p := range sorted {
			pct := 0.0
			if summary.TotalCost > 0 {
				pct = p.v / summary.TotalCost * 100
			}
			b.WriteString(fmt.Sprintf("  %-20s $%.2f (%.0f%%)\n", p.k, p.v, pct))
		}
	}

	if len(summary.ByModel) > 0 {
		b.WriteString(fmt.Sprintf("\n🤖 按模型:\n"))
		type kv2 struct {
			k types.Model
			v float64
		}
		var sorted []kv2
		for k, v := range summary.ByModel {
			sorted = append(sorted, kv2{k, v})
		}
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].v > sorted[j].v })
		for _, p := range sorted {
			pct := 0.0
			if summary.TotalCost > 0 {
				pct = p.v / summary.TotalCost * 100
			}
			b.WriteString(fmt.Sprintf("  %-25s $%.2f (%.0f%%)\n", p.k, p.v, pct))
		}
	}

	if len(summary.ByProject) > 0 {
		b.WriteString(fmt.Sprintf("\n📁 按项目:\n"))
		type kv3 struct {
			k string
			v float64
		}
		var sorted []kv3
		for k, v := range summary.ByProject {
			sorted = append(sorted, kv3{k, v})
		}
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].v > sorted[j].v })
		for _, p := range sorted {
			pct := 0.0
			if summary.TotalCost > 0 {
				pct = p.v / summary.TotalCost * 100
			}
			b.WriteString(fmt.Sprintf("  %-20s $%.2f (%.0f%%)\n", truncate(p.k, 20), p.v, pct))
		}
	}

	// Recent records
	if len(allRecords) > 0 {
		b.WriteString(fmt.Sprintf("\n📋 最近记录:\n"))
		show := 5
		if len(allRecords) < show {
			show = len(allRecords)
		}
		for i := len(allRecords) - show; i < len(allRecords); i++ {
			r := allRecords[i]
			b.WriteString(fmt.Sprintf("  %s %-12s %-16s $%.4f\n",
				r.Timestamp.Format("01-02 15:04"), r.Tool, r.Model, r.CostUSD))
		}
	}

	return b.String()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
