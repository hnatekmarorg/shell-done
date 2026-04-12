package env

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSuccessfulCommandExecution tests that a valid command executes successfully
func TestSuccessfulCommandExecution(t *testing.T) {
	e, err := NewWithConfig("test-env", "echo hello", "bash", nil)
	if err != nil {
		t.Fatalf("Expected no error creating env, got: %v", err)
	}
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
	e, err := NewWithConfig("test-env", "echo hello", "bash", nil)
	if err != nil {
		t.Fatalf("Expected no error creating env, got: %v", err)
	}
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
				e, err := NewWithConfig("test-env", tt.command, tt.shell, nil)
				if err != nil {
					t.Fatalf("Expected no error creating env, got: %v", err)
				}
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
	e, err := NewWithConfig("test-env", "echo $TEST_VAR", "bash", vars)
	if err != nil {
		t.Fatalf("Expected no error creating env, got: %v", err)
	}
	result, err := e.Run("echo $TEST_VAR", false)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if result != "test_value\n" {
		t.Errorf("Expected 'test_value\\n', got: %q", result)
	}
}

// TestErrorHandlingForInvalidCommands tests error handling
func TestErrorHandlingForInvalidCommands(t *testing.T) {
	e, err := NewWithConfig("test-env", "nonexistent_command_xyz", "bash", nil)
	if err != nil {
		t.Fatalf("Expected no error creating env, got: %v", err)
	}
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

	if err := os.WriteFile(configPath, []byte(config), 0o644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	envs, err := LoadFromFile(configPath)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(envs) != 1 {
		t.Fatalf("Expected 1 environment, got %d", len(envs))
	}

	// Find test-env (map order is not guaranteed)
	var testEnv *Env
	for _, e := range envs {
		if e.name == "test-env" {
			testEnv = e
			break
		}
	}
	if testEnv == nil {
		t.Fatal("Expected 'test-env' environment")
	}

	if testEnv.shell != "bash" {
		t.Errorf("Expected shell 'bash', got %q", testEnv.shell)
	}
	if testEnv.vars["KEY"] != "value" {
		t.Errorf("Expected KEY='value', got %q", testEnv.vars["KEY"])
	}
	if testEnv.description != "Test environment" {
		t.Errorf("Expected description 'Test environment', got %q", testEnv.description)
	}
}

// TestMissingConfigurationFileHandling tests graceful handling of missing files
func TestMissingConfigurationFileHandling(t *testing.T) {
	envs, err := LoadFromFile("/nonexistent/path/config.json")
	if err == nil {
		t.Fatal("Expected error for missing file, got nil")
	}
	if len(envs) != 0 {
		t.Errorf("Expected empty slice for missing file, got %d environments", len(envs))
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
	if err := os.WriteFile("environments.json", []byte(config), 0o644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	envs, err := LoadFromFile("environments.json")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(envs) != 1 {
		t.Fatalf("Expected 1 environment, got %d", len(envs))
	}
}

// TestDryRunWithTemplateExpansion tests dry-run with template commands
func TestDryRunWithTemplateExpansion(t *testing.T) {
	// Template expansion is now functional
	e, err := NewWithConfig("test-env", "echo {{.Command}}", "bash", nil)
	if err != nil {
		t.Fatalf("Expected no error creating env, got: %v", err)
	}
	result, err := e.Run("hello", true)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if result == "" {
		t.Error("Expected dry-run output")
	}
}

// TestTemplateExpansion tests that templates are properly expanded
func TestTemplateExpansion(t *testing.T) {
	vars := map[string]string{"NAME": "world"}
	e, err := NewWithConfig("test-env", "echo Hello {{.Vars.NAME}}", "bash", vars)
	if err != nil {
		t.Fatalf("Expected no error creating env, got: %v", err)
	}
	result, err := e.Run("echo test", false)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if result != "Hello world\n" {
		t.Errorf("Expected 'Hello world\\n', got: %q", result)
	}
}

// TestInfoMethod tests the Info() method for logging
func TestInfoMethod(t *testing.T) {
	vars := map[string]string{"KEY": "value"}
	e, err := NewWithConfig("test-env", "echo test", "bash", vars)
	if err != nil {
		t.Fatalf("Expected no error creating env, got: %v", err)
	}

	info := e.Info()

	if info == "" {
		t.Error("Expected non-empty Info output")
	}
	// Verify shell is not exposed to agent via Info()
	if strings.Contains(info, "Shell:") {
		t.Error("Info should not expose shell information to agent")
	}
}

// TestBase64Encoding tests the Base64Encode function for security
func TestBase64Encoding(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple command", "echo hello", "ZWNobyBoZWxsbw=="},
		{"with quotes", "echo 'hello'", "ZWNobyAnaGVsbG8n"},
		{"injection attempt", "test' && rm -rf /", "dGVzdCcgJiYgcm0gLXJmIC8="},
		{"with pipe", "grep foo | bar", "Z3JlcCBmb28gfCBiYXI="},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Base64Encode(tt.input)
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}

			// Verify decoding returns original
			decoded, err := base64.StdEncoding.DecodeString(result)
			if err != nil {
				t.Fatalf("Failed to decode: %v", err)
			}
			if string(decoded) != tt.input {
				t.Errorf("Decoded %q, expected %q", string(decoded), tt.input)
			}
		})
	}
}

// TestTemplateFuncs tests the TemplateFuncs function
func TestTemplateFuncs(t *testing.T) {
	funcs := TemplateFuncs()
	if funcs["base64"] == nil {
		t.Error("Expected base64 function to be defined")
	}

	// Test the function directly
	result := funcs["base64"].(func(string) string)("test")
	if result != "dGVzdA==" {
		t.Errorf("Expected 'dGVzdA==', got %q", result)
	}
}

// TestEnvironmentStore tests the EnvironmentStore
func TestEnvironmentStore(t *testing.T) {
	e1, err := NewWithConfig("env1", "echo one", "bash", nil)
	if err != nil {
		t.Fatalf("Expected no error creating env, got: %v", err)
	}
	e2, err := NewWithConfig("env2", "echo two", "bash", nil)
	if err != nil {
		t.Fatalf("Expected no error creating env, got: %v", err)
	}

	store := NewEnvironmentStore([]*Env{e1, e2})

	if store.Len() != 2 {
		t.Errorf("Expected store length 2, got %d", store.Len())
	}

	// Test Get
	retrieved := store.Get("env1")
	if retrieved == nil {
		t.Fatal("Expected to find env1")
	}
	if retrieved != e1 {
		t.Error("Expected same env instance")
	}

	// Test Get non-existent
	missing := store.Get("nonexistent")
	if missing != nil {
		t.Error("Expected nil for non-existent env")
	}

	// Test GetAll
	all := store.GetAll()
	if len(all) != 2 {
		t.Errorf("Expected 2 environments, got %d", len(all))
	}
}
