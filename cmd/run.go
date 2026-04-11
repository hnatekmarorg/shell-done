package cmd

import (
	"fmt"
	"os"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/hnatekmarorg/shell-done/env"
	"github.com/hnatekmarorg/shell-done/server"
)

// Run executes the command in the environment (MCP server)
func Run(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: shell-done run <env_file>")
		fmt.Fprintln(os.Stderr, "  env_file: Path to JSON file containing environment configurations")
		os.Exit(1)
	}

	envFile := args[0]

	store, err := server.LoadEnvironmentsAsStore(envFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to load environments: %v\n", err)
		store = env.NewEnvironmentStore(make([]*env.Env, 0))
	} else if store == nil {
		store = env.NewEnvironmentStore(make([]*env.Env, 0))
	}

	s := server.NewMCPServer(store.GetAll())

	if err := mcpserver.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
