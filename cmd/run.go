package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/hnatekmarorg/shell-done/server"
)

// runCmd represents the run command
var (
	dryRun bool
)

var runCmd = &cobra.Command{
	Use:   "run <env_file>",
	Short: "Start MCP server with environment config",
	Long: `Start the MCP server with environment configuration.

The server loads environment configurations from the specified JSON file
and makes them available through the MCP protocol.

The --dry-run flag enables server-wide dry-run mode: all sandbox tool
calls will show what would be executed without actually running commands.
This is useful for testing configurations safely.

Examples:
  shell-done run ./envs.json
  shell-done run ./environments/dev.json
  shell-done run ./envs.json --dry-run`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		envFile := args[0]

		store, err := server.LoadEnvironmentsAsStore(envFile)
		if err != nil {
			return fmt.Errorf("failed to load environments: %w", err)
		}

		s := server.NewMCPServer(store.GetAll(), dryRun)

		if err := mcpserver.ServeStdio(s); err != nil {
			return fmt.Errorf("server error: %w", err)
		}
		return nil
	},
}

func init() {
	runCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Enable server-wide dry-run mode: all sandbox tool calls preview commands without execution")
	rootCmd.AddCommand(runCmd)
}
