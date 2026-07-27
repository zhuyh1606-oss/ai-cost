<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://img.shields.io/badge/go-1.26-00ADD8?style=flat&logo=go">
  <img alt="Go version" src="https://img.shields.io/badge/go-1.26-00ADD8?style=flat&logo=go">
</picture>
![License](https://img.shields.io/badge/license-MIT-green?style=flat)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey?style=flat)
[![Go Report Card](https://goreportcard.com/badge/github.com/zhuyh1606-oss/ai-cost)](https://goreportcard.com/report/github.com/zhuyh1606-oss/ai-cost)

# ai-cost

**Track your AI coding tool spending in one command.**

Claude Code, Codex, Cursor, Opencode — if you use multiple AI coding agents, you have no idea how much you're spending across them. `ai-cost` solves that.

```
╔══════════════════════════════════════╗
║  AI Cost Report · today             ║
╚══════════════════════════════════════╝

💰  Total: $12.47
📊  Records: 142
📥  Input tokens: 1,234,567
📤  Output tokens: 234,567

🔧  By tool:
  claude-code         $8.23 (66%)
  cursor              $3.12 (25%)
  opencode            $1.12 (9%)

🤖  By model:
  claude-4-sonnet     $9.35 (75%)
  gpt-4o-mini         $2.01 (16%)
  claude-3.5-haiku    $1.11 (9%)
```

## Why ai-cost?

| Problem | Solution |
|---------|----------|
| Each AI tool stores its own logs | Auto-discovers all log files across all tools |
| Pricing changes monthly | Centralized price table, updated as models launch |
| No budget awareness | Monthly budget + threshold alerts via ntfy/Slack/webhook |
| Can't aggregate across tools | One command: today/week/month/all |
| Manual tracking is tedious | Watch mode, JSON output for dashboards |

## Installation

```bash
# Go (any version)
go install github.com/zhuyh1606-oss/ai-cost@latest

# Or download from Releases
# macOS: curl -LO https://github.com/zhuyh1606-oss/ai-cost/releases/latest/download/ai-cost-darwin-amd64
# Linux: curl -LO https://github.com/zhuyh1606-oss/ai-cost/releases/latest/download/ai-cost-linux-amd64
# Windows: curl -LO https://github.com/zhuyh1606-oss/ai-cost/releases/latest/download/ai-cost-windows-amd64.exe
```

## Usage

```bash
# First run — creates config
ai-cost init

# Quick reports
ai-cost today       # Today's spending
ai-cost week        # This week
ai-cost month       # This month
ai-cost all         # Everything ever

# Budget monitoring
ai-cost watch       # Live-updating dashboard (60s interval)

# Utilities
ai-cost sources     # Show which log files are being scanned
ai-cost models      # List supported models and their prices
ai-cost today --json  # JSON output for piping to jq/dashboards
```

## Supported Tools

| Tool | Auto-detected logs | Status |
|:-----|:-------------------|:------:|
| **Claude Code** | `~/.claude/logs/log_*.jsonl` | ✅ |
| **Codex** | `~/.codex/logs/log_*.jsonl` | ✅ |
| **Cursor** | `~/.cursor/logs/*.jsonl` (or `%APPDATA%/Cursor/logs`) | ✅ |
| **Opencode** | `~/.config/opencode/logs/*.log` | ✅ |
| **GitHub Copilot** | Coming soon | 🚧 |
| **Gemini CLI** | Coming soon | 🚧 |

## Supported Models

All major models from Anthropic, OpenAI, DeepSeek, Google, and Qwen:

| Provider | Models |
|:---------|:-------|
| **Anthropic** | Claude 4 Sonnet/Opus, Claude 3.5 Sonnet/Haiku |
| **OpenAI** | GPT-4o, GPT-4o-mini, GPT-4.1, GPT-4.1-mini, GPT-4.1-nano |
| **DeepSeek** | DeepSeek V3, DeepSeek R1 |
| **Google** | Gemini 2.0 Flash, Gemini 2.5 Pro |
| **Alibaba** | Qwen 2.5 Coder |

Pricing auto-calculates from token counts in log files. Prices update as models change.

## Budget Alerts

Configure a monthly budget and get notified when you hit thresholds:

```json
{
  "monthly_limit": 50,
  "alert_thresholds": [50, 80, 90, 100],
  "ntfy_topic": "my-ai-costs",
  "slack_webhook": "https://hooks.slack.com/..."
}
```

Supported notification channels:
- **ntfy.sh** — push notifications to your phone (free)
- **Slack** — send alerts to your team channel
- **Webhook** — any custom endpoint (for Zapier, Discord, Telegram, etc.)

## JSON Mode

All commands support `--json` for integration with dashboards, scripts, or monitoring:

```bash
ai-cost month --json | jq '.total_cost'
# 42.17
```

## How It Works

1. `ai-cost` scans your machine for AI coding tool log files
2. Parses usage records (model, tokens, timestamp) from each log format
3. Looks up current pricing for each model
4. Aggregates costs by tool, model, project, and time period
5. Checks against budget thresholds and sends alerts if exceeded

All processing is local — no data leaves your machine.

## Roadmap

- [ ] GitHub Copilot log parsing
- [ ] Gemini CLI log parsing
- [ ] Custom pricing overrides
- [ ] Prometheus exporter for Grafana dashboards
- [ ] `ai-cost daemon` — background mode with periodic alerts
- [ ] `ai-cost export` — CSV/HTML export

## Contributing

PRs welcome! See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT

---

*Built by [zhuyh1606-oss](https://github.com/zhuyh1606-oss). Star it if you find it useful ⭐*