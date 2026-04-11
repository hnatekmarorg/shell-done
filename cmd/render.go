package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"text/template"

	"github.com/hnatekmarorg/shell-done/server"
)

// RenderOptions holds options for the render command
type RenderOptions struct {
	EnvFile    string
	EnvName    string
	Command    string
	Cwd        string
	Vars       map[string]string
	JSONOutput bool
}

// Render expands the template for the given environment and command
func Render(opts RenderOptions) error {
	// Load environments
	envConfigs, err := server.LoadEnvironments(opts.EnvFile)
	if err != nil {
		return fmt.Errorf("failed to load environments: %w", err)
	}

	envConfig, ok := envConfigs[opts.EnvName]
	if !ok {
		return fmt.Errorf("environment %q not found", opts.EnvName)
	}

	// Parse the template
	tmpl, err := template.New("command").Parse(envConfig.CommandTemplate)
	if err != nil {
		return fmt.Errorf("invalid template: %w", err)
	}

	// Merge vars: env defaults first, then runtime overrides
	mergedVars := make(map[string]string)
	for k, v := range envConfig.Vars {
		mergedVars[k] = v
	}
	for k, v := range opts.Vars {
		mergedVars[k] = v
	}

	// Build template context
	ctx := map[string]interface{}{
		"Command": opts.Command,
		"Vars":    mergedVars,
	}

	// Execute template
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, ctx)
	if err != nil {
		return fmt.Errorf("template execution failed: %w", err)
	}

	expandedCommand := buf.String()

	// Output
	if opts.JSONOutput {
		output := map[string]interface{}{
			"command": expandedCommand,
			"env":     opts.EnvName,
			"vars":    mergedVars,
		}
		jsonBytes, err := json.MarshalIndent(output, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal JSON: %w", err)
		}
		fmt.Println(string(jsonBytes))
	} else {
		fmt.Println(expandedCommand)
	}

	return nil
}
