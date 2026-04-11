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
	SandboxToolName = "sandbox"
	SandboxDesc     = "Runs command in sandboxed environment"
	EnvArgName      = "environment"
	EnvDesc         = "Name of the environment to run in (use list-environments tool to discover names)"
	CmdArgName      = "command"
	CmdDesc         = "Command to run inside sandboxed env"
)

// InitSandboxTool initializes the sandbox tool on the given MCPServer
func InitSandboxTool(s *server.MCPServer, store *env.EnvironmentStore) {
	envArg := mcp.WithString(EnvArgName,
		mcp.Required(),
		mcp.Description(EnvDesc))
	commandArg := mcp.WithString(CmdArgName,
		mcp.Required(),
		mcp.Description(CmdDesc))
	tool := mcp.NewTool(SandboxToolName,
		mcp.WithDescription(SandboxDesc),
		envArg,
		commandArg,
	)
	s.AddTool(tool,
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			envName, err := request.RequireString(EnvArgName)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			command, err := request.RequireString(CmdArgName)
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
