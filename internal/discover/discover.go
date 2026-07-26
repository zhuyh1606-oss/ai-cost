package discover

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/zhuyh1606-oss/ai-cost/pkg/types"
)

type LogSource struct {
	Tool    types.Tool
	Paths   []string
	Glob    string
}

func AllSources() []LogSource {
	home, _ := os.UserHomeDir()
	var sources []LogSource

	sources = append(sources, LogSource{
		Tool:  types.ToolClaudeCode,
		Paths: claudePaths(home),
		Glob:  "log_*.jsonl",
	})

	sources = append(sources, LogSource{
		Tool:  types.ToolCodex,
		Paths: codexPaths(home),
		Glob:  "log_*.jsonl",
	})

	sources = append(sources, LogSource{
		Tool:  types.ToolCursor,
		Paths: cursorPaths(home),
		Glob:  "*.jsonl",
	})

	sources = append(sources, LogSource{
		Tool:  types.ToolOpencode,
		Paths: opencodePaths(home),
		Glob:  "*.log",
	})

	return sources
}

func FindLogs(source LogSource) []string {
	var files []string
	for _, dir := range source.Paths {
		pattern := filepath.Join(dir, source.Glob)
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		files = append(files, matches...)
	}
	return files
}

func (s LogSource) Description() string {
	return fmt.Sprintf("%s (%s)", s.Tool, s.Paths)
}

func claudePaths(home string) []string {
	paths := []string{filepath.Join(home, ".claude", "logs")}
	if runtime.GOOS == "windows" {
		appdata := os.Getenv("APPDATA")
		if appdata != "" {
			paths = append(paths, filepath.Join(appdata, "Claude", "logs"))
		}
	}
	return paths
}

func codexPaths(home string) []string {
	paths := []string{filepath.Join(home, ".codex", "logs")}
	if runtime.GOOS == "windows" {
		appdata := os.Getenv("APPDATA")
		if appdata != "" {
			paths = append(paths, filepath.Join(appdata, "Codex", "logs"))
		}
	}
	return paths
}

func cursorPaths(home string) []string {
	if runtime.GOOS == "windows" {
		appdata := os.Getenv("APPDATA")
		if appdata != "" {
			return []string{filepath.Join(appdata, "Cursor", "logs")}
		}
	}
	return []string{filepath.Join(home, ".cursor", "logs")}
}

func opencodePaths(home string) []string {
	return []string{filepath.Join(home, ".config", "opencode", "logs")}
}
