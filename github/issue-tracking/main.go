package main

import (
	"os"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
