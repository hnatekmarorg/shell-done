package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "shell-done",
	Short: "Environment-based command execution",
	Long: `shell-done is a mcp server for executing sandboxed commands defined in json

It allows you to define environment configurations in JSON files and
execute commands with environment-specific variables and templates.`,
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
