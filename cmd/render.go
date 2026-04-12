package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"

	"github.com/spf13/cobra"

	"github.com/hnatekmarorg/shell-done/env"
	"github.com/hnatekmarorg/shell-done/server"
)

// RenderOptions holds options for the render command
type RenderOptions struct {
	EnvFile    string
	EnvName    string
	Command    string
	Vars       map[string]string
	JSONOutput bool
}

// renderCmd represents the render command
var renderCmd = &cobra.Command{
	Use:   "render <env_file> <env_name> <command>",
	Short: "Expand template for given environment",
	Long: `Expand the command template for a specific environment.

The command reads environment configurations from a JSON file,
applies the specified environment's variables and template,
and outputs the expanded command.

Examples:
  shell-done render ./envs.json docker-dev "npm test"
  shell-done render ./envs.json docker-dev "npm test" --var NODE_ENV=test
  shell-done render ./envs.json docker-dev "npm test" --json`,
	Args: cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := RenderOptions{
			EnvFile:    args[0],
			EnvName:    args[1],
			Command:    args[2],
			Vars:       make(map[string]string),
			JSONOutput: jsonOutput,
		}

		// Parse --var overrides from persistent flags
		for _, v := range varOverrides {
			parts := strings.SplitN(v, "=", 2)
			if len(parts) != 2 {
				return fmt.Errorf("--var format must be key=value, got: %s", v)
			}
			opts.Vars[parts[0]] = parts[1]
		}

		return Render(opts)
	},
}

func init() {
	rootCmd.AddCommand(renderCmd)
}

// Render expands the template for the given environment and command
func Render(opts RenderOptions) error {
	envConfigs, err := server.LoadEnvironments(opts.EnvFile)
	if err != nil {
		return fmt.Errorf("failed to load environments: %w", err)
	}

	envConfig, ok := envConfigs[opts.EnvName]
	if !ok {
		return fmt.Errorf("environment %q not found", opts.EnvName)
	}

	tmpl, err := template.New("command").Funcs(env.TemplateFuncs()).Parse(envConfig.CommandTemplate)
	if err != nil {
		return fmt.Errorf("invalid template: %w", err)
	}

	mergedVars := make(map[string]string)
	for k, v := range envConfig.Vars {
		mergedVars[k] = v
	}
	for k, v := range opts.Vars {
		mergedVars[k] = v
	}

	ctx := map[string]interface{}{
		"Command": opts.Command,
		"Vars":    mergedVars,
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, ctx)
	if err != nil {
		return fmt.Errorf("template execution failed: %w", err)
	}

	expandedCommand := buf.String()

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
