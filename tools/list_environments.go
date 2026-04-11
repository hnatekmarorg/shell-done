package tools

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/hnatekmarorg/shell-done/env"
)

const (
	ListEnvsToolName   = "list-environments"
	ListEnvsDesc       = "List all available environments with their names. Use this tool to discover environment names before using the sandbox tool."
)

// InitListEnvironmentsTool initializes the list-environments tool on the given MCPServer
func InitListEnvironmentsTool(s *server.MCPServer, store *env.EnvironmentStore) {
	tool := mcp.NewTool(ListEnvsToolName,
		mcp.WithDescription(ListEnvsDesc))

	s.AddTool(tool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if store.Len() == 0 {
			return mcp.NewToolResultText("No environments configured."), nil
		}

		var result string
		for _, e := range store.GetAll() {
			result += e.Info()
		}
		return mcp.NewToolResultText(result), nil
	})
}
