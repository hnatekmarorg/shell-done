package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"text/template"

	"github.com/spf13/cobra"

	"github.com/hnatekmarorg/shell-done/env"
)

// ValidateOptions holds options for the validate command
type ValidateOptions struct {
	EnvFile    string
	JSONOutput bool
}

// validateCmd represents the validate command
var validateCmd = &cobra.Command{
	Use:   "validate <env_file>",
	Short: "Validate environment configuration file",
	Long: `Validate environment configuration file for correctness.

Checks the JSON file for:
- Valid JSON syntax
- Valid Go templates in command_template fields
- Required fields (command_template)
- Shell availability (if specified)

Examples:
  shell-done validate ./envs.json
  shell-done validate ./envs.json --json`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := ValidateOptions{
			EnvFile:    args[0],
			JSONOutput: jsonOutput,
		}
		return Validate(opts)
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}

// ValidationResult holds the result of validation
type ValidationResult struct {
	Valid       bool     `json:"valid"`
	File        string   `json:"file"`
	Environment string   `json:"environment,omitempty"`
	Errors      []string `json:"errors,omitempty"`
	Message     string   `json:"message,omitempty"`
}

// Validate validates the environment configuration file
func Validate(opts ValidateOptions) error {
	// Check if file exists
	if _, err := os.Stat(opts.EnvFile); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", opts.EnvFile)
	}

	// Read and parse JSON
	data, err := os.ReadFile(opts.EnvFile)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var envConfigs map[string]env.EnvironmentConfig
	if err := json.Unmarshal(data, &envConfigs); err != nil {
		if opts.JSONOutput {
			result := ValidationResult{
				Valid:  false,
				File:   opts.EnvFile,
				Errors: []string{fmt.Sprintf("Invalid JSON: %v", err)},
			}
			printJSONResult(result)
			return nil
		}
		fmt.Printf("❌ Invalid JSON: %v\n", err)
		return nil
	}

	// Validate each environment
	var allErrors []string
	var validCount int
	var invalidEnvs []string

	for name, config := range envConfigs {
		errors := validateEnvironment(name, config)
		if len(errors) > 0 {
			allErrors = append(allErrors, errors...)
			invalidEnvs = append(invalidEnvs, name)
		} else {
			validCount++
		}
	}

	// Prepare result
	var result ValidationResult
	if len(allErrors) == 0 {
		result = ValidationResult{
			Valid:   true,
			File:    opts.EnvFile,
			Message: fmt.Sprintf("All %d environments are valid", len(envConfigs)),
		}
	} else {
		result = ValidationResult{
			Valid:  false,
			File:   opts.EnvFile,
			Errors: allErrors,
		}
	}

	if opts.JSONOutput {
		printJSONResult(result)
		return nil
	}

	// Plain text output
	if result.Valid {
		fmt.Printf("✅ %s\n", result.Message)
	} else {
		fmt.Printf("❌ Validation failed with %d error(s):\n", len(allErrors))
		for _, errMsg := range allErrors {
			fmt.Printf("   - %s\n", errMsg)
		}
		fmt.Printf("\nSummary: %d valid, %d invalid out of %d environments\n",
			validCount, len(invalidEnvs), len(envConfigs))
	}

	return nil
}

// validateEnvironment validates a single environment configuration
func validateEnvironment(name string, config env.EnvironmentConfig) []string {
	var errors []string

	// Check required fields
	if config.CommandTemplate == "" {
		errors = append(errors, fmt.Sprintf("[%s] missing required field: command_template", name))
	} else {
		// Validate template
		_, err := template.New("command").Funcs(env.TemplateFuncs()).Parse(config.CommandTemplate)
		if err != nil {
			errors = append(errors, fmt.Sprintf("[%s] invalid template: %v", name, err))
		}
	}

	// Validate shell if specified
	if config.Shell != "" {
		if _, err := exec.LookPath(config.Shell); err != nil {
			errors = append(errors, fmt.Sprintf("[%s] shell not found: %s", name, config.Shell))
		}
	}

	// Check for suspicious patterns in Vars
	for key, value := range config.Vars {
		if strings.Contains(key, "..") {
			errors = append(errors, fmt.Sprintf("[%s] suspicious variable name: %s", name, key))
		}
		// Check for potential command injection in values
		if strings.Contains(value, "$(") || strings.Contains(value, "`") {
			errors = append(errors, fmt.Sprintf("[%s] potentially unsafe value in variable %s", name, key))
		}
	}

	return errors
}

func printJSONResult(result ValidationResult) {
	jsonBytes, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to marshal JSON: %v\n", err)
		return
	}
	fmt.Println(string(jsonBytes))
}
