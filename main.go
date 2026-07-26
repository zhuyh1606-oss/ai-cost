package main

import (
	"fmt"
	"os"

	"github.com/zhuyh1606-oss/ai-cost/cmd"
)

func main() {
	if err := recover(); err != nil {
		fmt.Fprintf(os.Stderr, "ai-cost: %v\n", err)
		os.Exit(1)
	}
	cmd.Run(os.Args)
}
