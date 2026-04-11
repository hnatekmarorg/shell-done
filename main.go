package main

import (
	"context"
	"fmt"
	"text/template"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const (
	COMMAND     = "command"
	ENVIRONMENT = "environment"
)

// Env defines single environment
type Env struct {
	// Go template styled command
	commandTemplate *template.Template
}

func CreatEnv(command string) Env {
	t, err := template.New("command").Parse(command)
	if err != nil {
		panic(err)
	}
	return Env{
		t,
	}
}

func (e *Env) Run(command string, dryRun bool) (string, error) {
	return "", nil
}

func wrapperToolInit(s *server.MCPServer, envs map[string]Env) {
	envArg := mcp.WithString(ENVIRONMENT,
		mcp.Required(),
		mcp.Description("Name of the environment to run in (use list environments tool to discover names)"))
	commandArg := mcp.WithString(COMMAND,
		mcp.Required(),
		mcp.Description("Command to run inside sandboxed env"))
	tool := mcp.NewTool("sandbox",
		mcp.WithDescription("Runs command in sandboxed environment"),
		envArg,
		commandArg,
	)
	s.AddTool(tool,
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			envName, err := request.RequireString(ENVIRONMENT)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			command, err := request.RequireString(COMMAND)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			env, ok := envs[envName]
			if !ok {
				return mcp.NewToolResultError(fmt.Sprintf("Env %s not found", envName)), nil
			}
			result, err := env.Run(command, false)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.NewToolResultText(result), nil
		})
}

// Initialize mcp server with tools
func initServer(s *server.MCPServer) {
	envs := make(map[string]Env)
	wrapperToolInit(s, envs)
}

func main() {
	s := server.NewMCPServer("shell-done", "1.0.0", server.WithToolCapabilities(false), server.WithRecovery())
	initServer(s)
}
