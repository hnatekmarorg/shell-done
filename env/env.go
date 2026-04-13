package env

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"text/template"
)

// EnvironmentConfig represents the JSON structure for environment configuration
type EnvironmentConfig struct {
	Shell           string            `json:"shell"`
	ShellFlag       string            `json:"shell_flag,omitempty"`
	Vars            map[string]string `json:"vars"`
	Description     string            `json:"description"`
	CommandTemplate string            `json:"command_template"`
}

// Env defines single environment
type Env struct {
	commandTemplate *template.Template
	shell           string
	shellFlag       string
	vars            map[string]string
	description     string
	name            string
}

// newFromConfig creates a new Env from EnvironmentConfig struct
func newFromConfig(name string, config EnvironmentConfig) (*Env, error) {
	t, err := template.New("command").Funcs(TemplateFuncs()).Parse(config.CommandTemplate)
	if err != nil {
		return nil, fmt.Errorf("invalid template for %s: %w", name, err)
	}
	shell := config.Shell
	shellFlag := config.ShellFlag
	if shell == "" {
		shell, shellFlag = getDefaultShell()
	}
	return &Env{
		name:            name,
		commandTemplate: t,
		shell:           shell,
		shellFlag:       shellFlag,
		vars:            config.Vars,
		description:     config.Description,
	}, nil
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

	var envs []*Env
	for name, config := range envConfigs {
		env, err := newFromConfig(name, config)
		if err != nil {
			return nil, fmt.Errorf("failed to load environment %s: %w", name, err)
		}
		envs = append(envs, env)
	}

	return envs, nil
}

// Info returns formatted information about the environment
func (e *Env) Info() string {
	info := fmt.Sprintf("Environment: %s\n", e.name)
	if e.description != "" {
		info += fmt.Sprintf("Description: %s\n", e.description)
	}
	return info
}

// NewWithConfig creates a new Env with name, shell and vars configuration
func NewWithConfig(name string, command string, shell string, vars map[string]string) (*Env, error) {
	t, err := template.New("command").Funcs(TemplateFuncs()).Parse(command)
	if err != nil {
		return nil, fmt.Errorf("invalid template: %w", err)
	}
	shellFlag := ""
	if shell == "" {
		shell, shellFlag = getDefaultShell()
	} else {
		// If shell is specified but no flag, try to determine appropriate flag
		// This maintains backward compatibility with existing configs
		switch shell {
		case "bash", "sh", "zsh", "fish":
			shellFlag = "-c"
		case "cmd.exe", "cmd":
			shellFlag = "/c"
		case "powershell", "pwsh":
			shellFlag = "-Command"
		}
	}
	return &Env{
		name:            name,
		commandTemplate: t,
		shell:           shell,
		shellFlag:       shellFlag,
		vars:            vars,
	}, nil
}

// Base64Encode encodes a string to base64 for secure template inclusion
func Base64Encode(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

// TemplateFuncs returns the FuncMap for command templates
func TemplateFuncs() template.FuncMap {
	return template.FuncMap{
		"base64": Base64Encode,
	}
}

// shellConfig holds shell and its command flag for the current OS
type shellConfig struct {
	shell string
	flag  string
}

// getDefaultShell returns the default shell and flag based on OS
func getDefaultShell() (string, string) {
	switch runtime.GOOS {
	case "windows":
		// Prefer PowerShell on Windows, fallback to cmd.exe
		if _, err := exec.LookPath("powershell"); err == nil {
			return "powershell", "-Command"
		}
		return "cmd.exe", "/c"
	default:
		// Unix-like systems (Linux, macOS, etc.)
		return "bash", "-c"
	}
}

// Run executes the command in the configured environment.
// If dryRun is true, it only prints what would be executed without running it.
func (e *Env) Run(command string, dryRun bool) (string, error) {
	expandedCommand, err := e.expandTemplate(command)
	if err != nil {
		return "", fmt.Errorf("template expansion failed: %w", err)
	}

	shell := e.shell
	shellFlag := e.shellFlag

	if dryRun {
		if shellFlag != "" {
			displayCmd := fmt.Sprintf("Would execute: %s %s %q", shell, shellFlag, expandedCommand)
			if len(e.vars) > 0 {
				displayCmd += fmt.Sprintf(" with vars: %v", e.vars)
			}
			return displayCmd, nil
		}
		displayCmd := fmt.Sprintf("Would execute: %s %q", shell, expandedCommand)
		if len(e.vars) > 0 {
			displayCmd += fmt.Sprintf(" with vars: %v", e.vars)
		}
		return displayCmd, nil
	}

	var cmd *exec.Cmd
	if shellFlag != "" {
		cmd = exec.Command(shell, shellFlag, expandedCommand)
	} else {
		cmd = exec.Command(shell, expandedCommand)
	}

	if len(e.vars) > 0 {
		cmd.Env = os.Environ()
		for k, v := range e.vars {
			cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
		}
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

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
	if e.commandTemplate == nil {
		return command, nil
	}

	var buf bytes.Buffer
	ctx := map[string]interface{}{
		"Command": command,
		"Vars":    e.vars,
	}
	err := e.commandTemplate.Execute(&buf, ctx)
	if err != nil {
		return "", fmt.Errorf("template execution failed: %w", err)
	}

	return buf.String(), nil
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
