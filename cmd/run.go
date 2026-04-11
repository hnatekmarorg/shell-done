package cmd

import (
	"fmt"
	"os"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/hnatekmarorg/shell-done/env"
	"github.com/hnatekmarorg/shell-done/server"
)

// Run executes the command in the environment (MCP server)
func Run() {
	// Load environments from JSON configuration into a store
	store, err := server.LoadEnvironmentsAsStore("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to load environments: %v\n", err)
		store = env.NewEnvironmentStore(make([]*env.Env, 0))
	}

	// Create the server
	s := server.NewMCPServer(store.GetAll())

	// Run the MCP server via stdio
	if err := mcpserver.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
