package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/hnatekmarorg/shell-done/env"
	"github.com/hnatekmarorg/shell-done/server"
)

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run <env_file>",
	Short: "Start MCP server with environment config",
	Long: `Start the MCP server with environment configuration.

The server loads environment configurations from the specified JSON file
and makes them available through the MCP protocol.

Examples:
  shell-done run ./envs.json
  shell-done run ./environments/dev.json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		envFile := args[0]

		store, err := server.LoadEnvironmentsAsStore(envFile)
		if err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "Warning: failed to load environments: %v\n", err)
			store = env.NewEnvironmentStore(make([]*env.Env, 0))
		}

		s := server.NewMCPServer(store.GetAll())

		if err := mcpserver.ServeStdio(s); err != nil {
			return fmt.Errorf("server error: %w", err)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}
