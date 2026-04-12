package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version information (set at build time via ldflags)
// Build with: go build -ldflags "-X github.com/hnatekmarorg/shell-done/cmd.Version=v1.0.1 -X github.com/hnatekmarorg/shell-done/cmd.Commit=abc123" ./...
var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

var rootCmd = &cobra.Command{
	Use:   "shell-done",
	Short: "Environment-based command execution",
	Long:  "shell-done is a mcp server for executing sandboxed commands defined in json\n\n" +
		"It allows you to define environment configurations in JSON files and\n" +
		"execute commands with environment-specific variables and templates.\n\n" +
		"Version: " + Version + "\n" +
		"Commit: " + Commit + "\n" +
		"Built: " + Date,
}

var (
	// Global flags
	jsonOutput   bool
	varOverrides []string
)

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output as JSON instead of plain text")
	rootCmd.PersistentFlags().StringArrayVar(&varOverrides, "var", nil, "Override environment variable (key=value format, can be used multiple times)")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
