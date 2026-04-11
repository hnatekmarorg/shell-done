package tools

import (
	"context"
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/hnatekmarorg/shell-done/env"
)

const (
	sandboxToolName = "sandbox"
	sandboxDesc     = "Runs command in sandboxed environment"
	envArgName      = "environment"
	envDesc         = "Name of the environment to run in (use list-environments tool to discover names)"
	cmdArgName      = "command"
	cmdDesc         = "Command to run inside sandboxed env"
)

// initSandboxTool initializes the sandbox tool on the given MCPServer
func initSandboxTool(s *server.MCPServer, store *env.EnvironmentStore) {
	envArg := mcp.WithString(envArgName,
		mcp.Required(),
		mcp.Description(envDesc))
	commandArg := mcp.WithString(cmdArgName,
		mcp.Required(),
		mcp.Description(cmdDesc))
	tool := mcp.NewTool(sandboxToolName,
		mcp.WithDescription(sandboxDesc),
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
			_, dryRun := os.LookupEnv("DRY_RUN")
			result, err := env.Run(command, dryRun)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.NewToolResultText(result), nil
		})
}
