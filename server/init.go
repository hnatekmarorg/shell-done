package server

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/server"

	"github.com/hnatekmarorg/shell-done/env"
	"github.com/hnatekmarorg/shell-done/tools"
)

func NewMCPServer(envs []*env.Env, dryRun bool) *server.MCPServer {
	store := env.NewEnvironmentStore(envs)
	s := server.NewMCPServer("shell-done", "1.0.0", server.WithToolCapabilities(false), server.WithRecovery())

	tools.Init(s, store, dryRun)

	return s
}

// LoadEnvironments loads environment configurations from a JSON file.
// If path is empty, it defaults to "environments.json" in the current directory.
// Returns an error if the file doesn't exist or cannot be read/parsed.
func LoadEnvironments(path string) (map[string]env.EnvironmentConfig, error) {
	if path == "" {
		path = "environments.json"
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("environments file not found: %s", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read environments file: %w", err)
	}

	var envConfigs map[string]env.EnvironmentConfig
	if err := json.Unmarshal(data, &envConfigs); err != nil {
		return nil, fmt.Errorf("failed to parse environments JSON: %w", err)
	}

	return envConfigs, nil
}

// LoadEnvironmentsAsStore loads environment configurations and returns an EnvironmentStore
func LoadEnvironmentsAsStore(path string) (*env.EnvironmentStore, error) {
	if path == "" {
		path = "environments.json"
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("environments file not found: %s", path)
	}

	envs, err := env.LoadFromFile(path)
	if err != nil {
		return nil, err
	}
	return env.NewEnvironmentStore(envs), nil
}
