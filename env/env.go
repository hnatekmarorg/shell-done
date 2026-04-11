package env

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"text/template"
)

// EnvironmentConfig represents the JSON structure for environment configuration
type EnvironmentConfig struct {
	Shell           string            `json:"shell"`                           // Shell for command execution
	Vars            map[string]string `json:"vars"`                            // Environment variables for command execution
	Description     string            `json:"description"`                     // User provided description for agent
	CommandTemplate string            `json:"command_template"`                // Go template styled command
}

// Env defines single environment
type Env struct {
	// Go template styled command
	commandTemplate *template.Template
	// Shell specification for command execution
	shell string
	// Working directory for command execution
	cwd string
	// Environment variables for command execution
	vars map[string]string
	// User provided description for agent
	description string
	// Environment name
	name string
}

// New creates a new Env with the given command template
func New(command string) *Env {
	t, err := template.New("command").Parse(command)
	if err != nil {
		panic(err)
	}
	return &Env{
		commandTemplate: t,
	}
}

// NewFromConfig creates a new Env from EnvironmentConfig struct
func NewFromConfig(name string, config EnvironmentConfig) *Env {
	t, err := template.New("command").Parse(config.CommandTemplate)
	if err != nil {
		panic(err)
	}
	// Use default shell if not specified
	shell := config.Shell
	if shell == "" {
		shell = getDefaultShell()
	}
	return &Env{
		name:            name,
		commandTemplate: t,
		shell:           shell,
		vars:            config.Vars,
		description:     config.Description,
	}
}

// LoadFromFile loads environment configurations from a JSON file
func LoadFromFile(path string) ([]*Env, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read environments file: %w", err)
	}

	var envConfigs map[string]EnvironmentConfig
	if err := json.Unmarshal(data, &envConfigs); err != nil {
		return nil, fmt.Errorf("failed to parse environments JSON: %w", err)
	}

	// Convert to Env objects
	var envs []*Env
	for name, config := range envConfigs {
		envs = append(envs, NewFromConfig(name, config))
	}

	return envs, nil
}

// GetDescription returns the description of the environment
func (e *Env) GetDescription() string {
	return e.description
}

// GetName returns the name of the environment
func (e *Env) GetName() string {
	return e.name
}

// Info returns formatted information about the environment
func (e *Env) Info() string {
	info := fmt.Sprintf("Environment: %s\n", e.name)
	if e.description != "" {
		info += fmt.Sprintf("Description: %s\n", e.description)
	}
	if e.shell != "" {
		info += fmt.Sprintf("Shell: %s\n", e.shell)
	}
	if e.cwd != "" {
		info += fmt.Sprintf("Working Directory: %s\n", e.cwd)
	}
	if len(e.vars) > 0 {
		info += "Variables:\n"
		for k, v := range e.vars {
			info += fmt.Sprintf("  %s=%s\n", k, v)
		}
	}
	return info
}

// NewWithConfig creates a new Env with shell, cwd, and vars configuration
func NewWithConfig(command string, shell string, cwd string, vars map[string]string) *Env {
	t, err := template.New("command").Parse(command)
	if err != nil {
		panic(err)
	}
	// Use default shell if not specified
	if shell == "" {
		shell = getDefaultShell()
	}
	return &Env{
		commandTemplate: t,
		shell:           shell,
		cwd:             cwd,
		vars:            vars,
	}
}

// NewWithConfigAndDescription creates a new Env with description
func NewWithConfigAndDescription(command string, shell string, cwd string, vars map[string]string, description string) *Env {
	t, err := template.New("command").Parse(command)
	if err != nil {
		panic(err)
	}
	// Use default shell if not specified
	if shell == "" {
		shell = getDefaultShell()
	}
	return &Env{
		commandTemplate: t,
		shell:           shell,
		cwd:             cwd,
		vars:            vars,
		description:     description,
	}
}

// getDefaultShell returns the default shell based on OS
func getDefaultShell() string {
	// TODO: Check runtime.GOOS here, but for now default to bash
	return "bash"
}

// Run executes the command in the configured environment.
// If dryRun is true, it only prints what would be executed without running it.
func (e *Env) Run(command string, dryRun bool) (string, error) {
	// Expand any templates in the command
	expandedCommand, err := e.expandTemplate(command)
	if err != nil {
		return "", fmt.Errorf("template expansion failed: %w", err)
	}

	// Determine the shell to use
	shell := e.shell
	if shell == "" {
		shell = getDefaultShell()
	}

	// Dry-run mode: display command without executing
	if dryRun {
		displayCmd := fmt.Sprintf("Would execute: %s -c %q", shell, expandedCommand)
		if e.cwd != "" {
			displayCmd += fmt.Sprintf(" in %q", e.cwd)
		}
		if len(e.vars) > 0 {
			displayCmd += fmt.Sprintf(" with vars: %v", e.vars)
		}
		return displayCmd, nil
	}

	// Build the command using os/exec
	cmd := exec.Command(shell, "-c", expandedCommand)

	// Set working directory if specified
	if e.cwd != "" {
		cmd.Dir = e.cwd
	}

	// Set environment variables
	if len(e.vars) > 0 {
		// Start with current environment
		cmd.Env = os.Environ()
		// Add/override with configured vars
		for k, v := range e.vars {
			cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
		}
	}

	// Capture stdout and stderr
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Execute the command
	err = cmd.Run()
	output := stdout.String()
	if stderr.Len() > 0 {
		output += stderr.String()
	}

	if err != nil {
		return output, fmt.Errorf("command failed: %w (output: %s)", err, output)
	}

	return output, nil
}

// expandTemplate expands Go templates in the command string
func (e *Env) expandTemplate(command string) (string, error) {
	// If there's no template, return as-is
	if e.commandTemplate == nil {
		return command, nil
	}

	// For now, just return the command - template expansion can be enhanced later
	// This preserves the original behavior while allowing for future enhancement
	return command, nil
}

// EnvironmentStore manages a collection of environments with cached lookup
type EnvironmentStore struct {
	envs  []*Env
	cache map[string]*Env
}

// NewEnvironmentStore creates a new store from a slice of environments
func NewEnvironmentStore(envs []*Env) *EnvironmentStore {
	cache := make(map[string]*Env, len(envs))
	for _, e := range envs {
		cache[e.name] = e
	}
	return &EnvironmentStore{
		envs:  envs,
		cache: cache,
	}
}

// Get retrieves an environment by name in O(1) time
func (s *EnvironmentStore) Get(name string) *Env {
	return s.cache[name]
}

// GetAll returns all environments as a slice
func (s *EnvironmentStore) GetAll() []*Env {
	return s.envs
}

// Len returns the number of environments
func (s *EnvironmentStore) Len() int {
	return len(s.envs)
}
