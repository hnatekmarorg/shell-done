package tools

import (
	"github.com/mark3labs/mcp-go/server"

	"github.com/hnatekmarorg/shell-done/env"
)

// Init initializes all tools on the given MCPServer
func Init(s *server.MCPServer, store *env.EnvironmentStore, dryRun bool) {
	initSandboxTool(s, store, dryRun)
	initListEnvironmentsTool(s, store)
}
