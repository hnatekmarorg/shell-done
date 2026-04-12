package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/hnatekmarorg/shell-done/env"
)

const (
	sandboxToolName = "sandbox"
	sandboxDesc     = "Runs command in sandboxed environment"
	sandboxDescDryRun = "[DRY RUN MODE] Commands will NOT be executed. This is a preview/simulation mode."
	envArgName      = "environment"
	envDesc         = "Name of the environment to run in (use list-environments tool to discover names)"
	cmdArgName      = "command"
	cmdDesc         = "Command to run inside sandboxed env"
)

// initSandboxTool initializes the sandbox tool on the given MCPServer
func initSandboxTool(s *server.MCPServer, store *env.EnvironmentStore, dryRun bool) {
	envArg := mcp.WithString(envArgName,
		mcp.Required(),
		mcp.Description(envDesc))
	commandArg := mcp.WithString(cmdArgName,
		mcp.Required(),
		mcp.Description(cmdDesc))
	
	// Dynamic description based on dry-run mode
	desc := sandboxDesc
	if dryRun {
		desc = sandboxDescDryRun
	}
	
	tool := mcp.NewTool(sandboxToolName,
		mcp.WithDescription(desc),
		envArg,
		commandArg,
	)
	s.AddTool(tool,
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			envName, err := request.RequireString(envArgName)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			command, err := request.RequireString(cmdArgName)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			// O(1) lookup from cached map
			env := store.Get(envName)
			if env == nil {
				return mcp.NewToolResultError(fmt.Sprintf("Env %s not found", envName)), nil
			}
			result, err := env.Run(command, dryRun)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			
			// In dry-run mode, prepend a clear notice to the result
			if dryRun {
				result = "⚠️  DRY RUN MODE - Command will NOT be executed:\n" + result
			}
			
			return mcp.NewToolResultText(result), nil
		})
}
