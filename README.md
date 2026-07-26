# ai-cost

AI 编程工具费用追踪 CLI。一个命令看 Claude Code / Codex / Cursor / Opencode 花了多少钱。

```
╔══════════════════════════════════════╗
║  AI 费用报告 · 今日                   ║
╚══════════════════════════════════════╝

💰 总计: $12.47
📊 记录数: 142
📥 输入 tokens: 1,234,567
📤 输出 tokens: 234,567

🔧 按工具:
  claude-code         $8.23 (66%)
  cursor              $3.12 (25%)
  opencode            $1.12 (9%)

🤖 按模型:
  claude-4-sonnet     $9.35 (75%)
  gpt-4o-mini         $2.01 (16%)
  claude-3.5-haiku    $1.11 (9%)
```

## 安装

```bash
go install github.com/zhuyh1606-oss/ai-cost@latest
```

或下载预编译二进制。

## 用法

```bash
ai-cost init        # 创建配置文件
ai-cost today       # 今日费用
ai-cost week        # 本周费用
ai-cost month       # 本月费用
ai-cost all         # 全部记录
ai-cost sources     # 查看搜索的日志路径
ai-cost models      # 列出支持的模型及价格
ai-cost watch       # 监控模式
ai-cost today --json # JSON 格式输出
```

## 配置

`~/.config/ai-cost/config.json`:

```json
{
  "monthly_limit": 50,
  "alert_thresholds": [50, 80, 90, 100],
  "ntfy_topic": "",
  "slack_webhook": ""
}
```

## 支持的工具

| 工具 | 日志路径 |
|:----|:---------|
| Claude Code | `~/.claude/logs/log_*.jsonl` |
| Codex | `~/.codex/logs/log_*.jsonl` |
| Cursor | `~/.cursor/logs/*.jsonl` |
| Opencode | `~/.config/opencode/logs/*.log` |

## 支持的模型

Claude 4 Sonnet/Opus, GPT-4o/mini/4.1, DeepSeek V3/R1, Gemini 2.0 Flash/2.5 Pro, Qwen Coder 等。定价随市场更新。

## License

MIT
