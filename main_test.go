package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hnatekmarorg/shell-done/env"
	"github.com/hnatekmarorg/shell-done/server"
)

// TestSuccessfulCommandExecution tests that a valid command executes successfully
func TestSuccessfulCommandExecution(t *testing.T) {
	e := env.NewWithConfig("echo hello", "bash", "", nil)
	result, err := e.Run("echo hello", false)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if result != "hello\n" {
		t.Errorf("Expected 'hello\\n', got: %q", result)
	}
}

// TestDryRunModeBehavior tests that dry-run mode doesn't execute commands
func TestDryRunModeBehavior(t *testing.T) {
	e := env.NewWithConfig("echo hello", "bash", "", nil)
	result, err := e.Run("echo hello", true)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if result == "" {
		t.Error("Expected dry-run output, got empty string")
	}
	// Verify it's a preview, not actual execution
	if result != "Would execute: bash -c \"echo hello\"" {
		t.Errorf("Unexpected dry-run output: %q", result)
	}
}

// TestShellSpecificationHandling tests different shell specifications
func TestShellSpecificationHandling(t *testing.T) {
	tests := []struct {
		name     string
		shell    string
		command  string
		expected string
	}{
		{"bash shell", "bash", "echo test", "test\n"},
		{"sh shell", "sh", "echo test", "test\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := env.NewWithConfig(tt.command, tt.shell, "", nil)
			result, err := e.Run(tt.command, false)
			if err != nil {
				t.Fatalf("Expected no error, got: %v", err)
			}
			if result != tt.expected {
				t.Errorf("Expected %q, got: %q", tt.expected, result)
			}
		})
	}
}

// TestEnvironmentVariableInjection tests that env vars are set correctly
func TestEnvironmentVariableInjection(t *testing.T) {
	vars := map[string]string{"TEST_VAR": "test_value"}
	e := env.NewWithConfig("echo $TEST_VAR", "bash", "", vars)
	result, err := e.Run("echo $TEST_VAR", false)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if result != "test_value\n" {
		t.Errorf("Expected 'test_value\\n', got: %q", result)
	}
}

// TestWorkingDirectorySetting tests that cwd is set correctly
func TestWorkingDirectorySetting(t *testing.T) {
	// Create a temp directory for testing
	tmpDir := t.TempDir()

	e := env.NewWithConfig("pwd", "bash", tmpDir, nil)
	result, err := e.Run("pwd", false)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// The result should contain the temp directory path
	if result != tmpDir+"\n" {
		t.Errorf("Expected %q, got: %q", tmpDir+"\n", result)
	}
}

// TestErrorHandlingForInvalidCommands tests error handling
func TestErrorHandlingForInvalidCommands(t *testing.T) {
	e := env.NewWithConfig("nonexistent_command_xyz", "bash", "", nil)
	result, err := e.Run("nonexistent_command_xyz", false)
	if err == nil {
		t.Fatal("Expected error for invalid command, got nil")
	}
	// Error should include descriptive message
	if result == "" {
		t.Error("Expected some output in error response")
	}
}

// TestJSONConfigurationLoading tests loading environments from JSON
func TestJSONConfigurationLoading(t *testing.T) {
	// Create a temp directory with test config
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "environments.json")

	config := `{
		"test-env": {
			"shell": "bash",
			"vars": {"KEY": "value"},
			"description": "Test environment"
		}
	}`

	if err := os.WriteFile(configPath, []byte(config), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	envConfigs, err := server.LoadEnvironments(configPath)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(envConfigs) != 1 {
		t.Fatalf("Expected 1 environment, got %d", len(envConfigs))
	}

	envConfig, ok := envConfigs["test-env"]
	if !ok {
		t.Fatal("Expected 'test-env' environment")
	}

	if envConfig.Shell != "bash" {
		t.Errorf("Expected shell 'bash', got %q", envConfig.Shell)
	}
	if envConfig.Vars["KEY"] != "value" {
		t.Errorf("Expected KEY='value', got %q", envConfig.Vars["KEY"])
	}
	if envConfig.Description != "Test environment" {
		t.Errorf("Expected description 'Test environment', got %q", envConfig.Description)
	}
}

// TestMissingConfigurationFileHandling tests graceful handling of missing files
func TestMissingConfigurationFileHandling(t *testing.T) {
	envConfigs, err := server.LoadEnvironments("/nonexistent/path/config.json")
	if err != nil {
		t.Fatalf("Expected no error for missing file, got: %v", err)
	}
	if len(envConfigs) != 0 {
		t.Errorf("Expected empty map for missing file, got %d environments", len(envConfigs))
	}
}

// TestDefaultPathHandling tests that default path is used when none specified
func TestDefaultPathHandling(t *testing.T) {
	// Create environments.json in temp dir
	tmpDir := t.TempDir()
	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(oldWd)

	config := `{"default-env": {"shell": "sh"}}`
	if err := os.WriteFile("environments.json", []byte(config), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	envConfigs, err := server.LoadEnvironments("")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(envConfigs) != 1 {
		t.Fatalf("Expected 1 environment, got %d", len(envConfigs))
	}
}

// TestDryRunWithTemplateExpansion tests dry-run with template commands
func TestDryRunWithTemplateExpansion(t *testing.T) {
	// Note: Template expansion is a placeholder in current implementation
	e := env.NewWithConfig("echo {{.name}}", "bash", "", nil)
	result, err := e.Run("echo hello", true)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if result == "" {
		t.Error("Expected dry-run output")
	}
}
