package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/hnatekmarorg/shell-done/cmd"
	"github.com/hnatekmarorg/shell-done/env"
	"github.com/hnatekmarorg/shell-done/server"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "render":
		handleRender(os.Args[2:])
	case "run":
		handleRun(os.Args[2:])
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`shell-done - Environment-based command execution

Usage:
  shell-done <command> [options]

Commands:
  render <env_file> <env_name> <command>   Expand template for given environment
  run <env_file> <env_name> <command>      Execute command in environment (MCP server)
  help                                     Show this help message

Render Options:
  --var <key>=<value>   Override/add environment variable (can be used multiple times)
  --json                Output as JSON instead of plain text

Examples:
  shell-done render ./envs.json docker-dev "npm test"
  shell-done render ./envs.json docker-dev "npm test" --var NODE_ENV=test
  shell-done render ./envs.json docker-dev "npm test" --json`)
}

func handleRender(args []string) {
	if len(args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: shell-done render <env_file> <env_name> <command>")
		os.Exit(1)
	}

	envFile := args[0]
	envName := args[1]
	command := args[2]

	var overrides cmd.RenderOptions
	overrides.EnvFile = envFile
	overrides.EnvName = envName
	overrides.Command = command
	overrides.Vars = make(map[string]string)

	// Parse remaining args
	for i := 3; i < len(args); i++ {
		switch args[i] {
		case "--var":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "Error: --var requires a value")
				os.Exit(1)
			}
			parts := strings.SplitN(args[i+1], "=", 2)
			if len(parts) != 2 {
				fmt.Fprintf(os.Stderr, "Error: --var format must be key=value, got: %s\n", args[i+1])
				os.Exit(1)
			}
			overrides.Vars[parts[0]] = parts[1]
			i++
		case "--json":
			overrides.JSONOutput = true
		default:
			fmt.Fprintf(os.Stderr, "Unknown option: %s\n", args[i])
			os.Exit(1)
		}
	}

	err := cmd.Render(overrides)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func handleRun(args []string) {
	// Load environments from JSON configuration into a store
	store, err := server.LoadEnvironmentsAsStore("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to load environments: %v\n", err)
		store = env.NewEnvironmentStore(make([]*env.Env, 0))
	}

	// Create and run the server
	s := server.NewMCPServer(store.GetAll())
	_ = s // Server will handle its own lifecycle
}
