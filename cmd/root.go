package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/zhuyh1606-oss/ai-cost/internal/alert"
	"github.com/zhuyh1606-oss/ai-cost/internal/discover"
	"github.com/zhuyh1606-oss/ai-cost/internal/parse"
	"github.com/zhuyh1606-oss/ai-cost/internal/pricing"
	"github.com/zhuyh1606-oss/ai-cost/internal/report"
	"github.com/zhuyh1606-oss/ai-cost/pkg/types"
)

func Run(args []string) {
	if len(args) < 2 {
		printUsage()
		return
	}

	command := args[1]
	jsonFlag := false
	for _, a := range args {
		if a == "--json" || a == "-j" {
			jsonFlag = true
		}
	}

	switch command {
	case "today", "week", "month", "all":
		showReport(command, jsonFlag)
	case "sources", "paths":
		showSources()
	case "models":
		showModels(jsonFlag)
	case "watch":
		watchMode(jsonFlag)
	case "init":
		initConfig()
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Printf("未知命令: %s\n\n", command)
		printUsage()
	}
}

func showReport(period string, jsonFlag bool) {
	cfg := loadConfig()
	var p report.Period
	switch period {
	case "today":
		p = report.PeriodToday
	case "week":
		p = report.PeriodWeek
	case "month":
		p = report.PeriodMonth
	case "all":
		p = report.PeriodAll
	}

	records := collectAllRecords()
	filtered := report.FilterRecords(records, p)
	summary := report.Summarize(filtered, p)

	sort.Slice(filtered, func(i, j int) bool { return filtered[i].Timestamp.Before(filtered[j].Timestamp) })

	if jsonFlag {
		out, _ := json.MarshalIndent(summary, "", "  ")
		fmt.Println(string(out))
		return
	}

	fmt.Println(report.SummaryToText(summary, filtered))

	alerts := alert.CheckBudget(summary, cfg)
	if len(alerts) > 0 {
		for _, a := range alerts {
			fmt.Printf("\n⚠️  %s: %s\n", a.Level, a.Message)
		}
		errs := alert.SendAlerts(alerts, cfg)
		for _, err := range errs {
			fmt.Fprintf(os.Stderr, "通知失败: %v\n", err)
		}
	}

	saveCache(records)
}

func showSources() {
	fmt.Println("搜索日志路径:")
	for _, s := range discover.AllSources() {
		files := discover.FindLogs(s)
		if len(files) > 0 {
			fmt.Printf("  ✅ %s: %d 个文件\n", s.Tool, len(files))
			for _, f := range files {
				fmt.Printf("     %s\n", f)
			}
		} else {
			fmt.Printf("  ❌ %s: 未找到日志\n", s.Tool)
			for _, p := range s.Paths {
				fmt.Printf("     (搜索: %s)\n", p)
			}
		}
	}
}

func showModels(jsonFlag bool) {
	models := pricing.SupportedModels()
	if jsonFlag {
		out, _ := json.MarshalIndent(models, "", "  ")
		fmt.Println(string(out))
		return
	}
	fmt.Println("支持的模型及价格 (每百万 tokens):")
	fmt.Printf("%-30s %10s %10s\n", "模型", "输入 ($)", "输出 ($)")
	fmt.Println(strings.Repeat("-", 55))
	for _, p := range models {
		fmt.Printf("%-30s %10.2f %10.2f\n", p.Model, p.InputPerM, p.OutputPerM)
	}
}

func watchMode(jsonFlag bool) {
	fmt.Println("监控模式 - 每60秒刷新")
	for {
		showReport("today", jsonFlag)
		time.Sleep(60 * time.Second)
	}
}

func initConfig() {
	configDir := configPath()
	os.MkdirAll(configDir, 0755)

	cfg := types.BudgetConfig{
		MonthlyLimit:    50.0,
		AlertThresholds: []float64{50, 80, 90, 100},
		NtfyTopic:       "",
		SlackWebhook:    "",
	}

	data, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(filepath.Join(configDir, "config.json"), data, 0644)

	fmt.Println("配置文件已创建: " + filepath.Join(configDir, "config.json"))
	fmt.Println("编辑此文件设置预算上限和通知方式。")
}

func collectAllRecords() []types.UsageRecord {
	var all []types.UsageRecord
	for _, source := range discover.AllSources() {
		files := discover.FindLogs(source)
		for _, f := range files {
			parser := parse.GetParser(source.Tool)
			records, err := parser(f, source.Tool)
			if err != nil || len(records) == 0 {
				continue
			}
			all = append(all, records...)
		}
	}
	return all
}

func loadConfig() *types.BudgetConfig {
	cfgPath := filepath.Join(configPath(), "config.json")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil
	}
	var cfg types.BudgetConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil
	}
	return &cfg
}

func saveCache(records []types.UsageRecord) {
	dir := configPath()
	os.MkdirAll(dir, 0755)
	cache := struct {
		Records     []types.UsageRecord `json:"records"`
		LastUpdated int64               `json:"last_updated"`
	}{
		Records:     records,
		LastUpdated: time.Now().Unix(),
	}
	data, _ := json.Marshal(cache)
	os.WriteFile(filepath.Join(dir, "cache.json"), data, 0644)
}

func configPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "ai-cost")
}

func printUsage() {
	fmt.Println(`ai-cost — AI 编程工具费用追踪

用法:
  ai-cost today        显示今日费用
  ai-cost week         显示本周费用
  ai-cost month        显示本月费用
  ai-cost all          显示全部记录
  ai-cost sources      查看搜索的日志路径
  ai-cost models       列出支持的模型及价格
  ai-cost watch        监控模式 (每60秒刷新)
  ai-cost init         初始化配置文件
  ai-cost help         显示帮助

选项:
  --json, -j           JSON 格式输出

首次使用:
  1. ai-cost init     创建配置文件
  2. ai-cost today    查看今日费用

支持的 AI 工具: claude-code, codex, cursor, opencode`)
}
