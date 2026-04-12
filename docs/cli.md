# shell-done CLI Reference

Complete reference for all `shell-done` command-line commands.

## Global Flags

These flags are available for all commands:

| Flag | Type | Description |
|------|------|-------------|
| `--json` | boolean | Output as JSON instead of plain text |
| `--var` | string[] | Override environment variable (key=value format, can be used multiple times) |
| `--help` | boolean | Show help for command |

---

## Commands

### `render` - Expand Template for Given Environment

Preview how a command will be expanded with a specific environment's configuration. This is useful for testing templates before connecting to an MCP client.

**Usage:**

```bash
shell-done render <env_file> <env_name> <command> [flags]
```

**Arguments:**

- `<env_file>` - Path to the JSON file containing environment configurations
- `<env_name>` - Name of the environment to use (as defined in the JSON file)
- `<command>` - The command to expand

**Examples:**

Basic rendering:

```bash
shell-done render ./envs.json docker-dev "npm test"
```

With variable overrides:

```bash
shell-done render ./envs.json docker-dev "npm test" --var NODE_ENV=test
```

JSON output:

```bash
shell-done render ./envs.json docker-dev "npm test" --json
```

**Output (plain text):**

```
docker run --rm --tmpfs /tmp --cap-drop=ALL -v $(pwd):$(pwd) -w /app alpine:latest sh -c 'echo "bm1wIHRlc3Q=" | base64 -d | sh'
```

**Output (JSON):**

```json
{
  "command": "docker run --rm --tmpfs /tmp --cap-drop=ALL -v $(pwd):$(pwd) -w /app alpine:latest sh -c 'echo \"bm1wIHRlc3Q=\" | base64 -d | sh'",
  "env": "docker-dev",
  "vars": {
    "NODE_ENV": "test"
  }
}
```

---

### `run` - Start MCP Server

Start the MCP server with the specified environment configuration. This command is typically used in the MCP client configuration to launch the server.

**Usage:**

```bash
shell-done run <env_file>
```

**Arguments:**

- `<env_file>` - Path to the JSON file containing environment configurations

**Examples:**

Start with local config:

```bash
shell-done run ./envs.json
```

Start with specific environment:

```bash
shell-done run /absolute/path/to/environments.json
```

**Notes:**

- The server reads from stdin and writes to stdout (stdio transport)
- Use absolute paths in MCP client configurations
- The server runs continuously until terminated

---

### `validate` - Validate Environment Configuration File

Check if an environment configuration file is valid. This validates JSON syntax, template correctness, required fields, and shell availability.

**Usage:**

```bash
shell-done validate <env_file> [flags]
```

**Arguments:**

- `<env_file>` - Path to the JSON file to validate

**What it validates:**

- Valid JSON syntax
- Required `command_template` field in each environment
- Valid Go templates in `command_template` fields
- Shell availability (if `shell` field is specified)
- Suspicious patterns in variable names and values

**Examples:**

Basic validation:

```bash
shell-done validate ./envs.json
```

JSON output:

```bash
shell-done validate ./envs.json --json
```

**Output (valid file, plain text):**

```
✅ All 2 environments are valid
```

**Output (invalid file, plain text):**

```
❌ Validation failed with 2 error(s):
   - [dev] shell not found: nonexistent-shell
   - [prod] missing required field: command_template

Summary: 1 valid, 2 invalid out of 3 environments
```

**Output (JSON):**

```json
{
  "valid": false,
  "file": "./envs.json",
  "errors": [
    "[dev] shell not found: nonexistent-shell",
    "[prod] missing required field: command_template"
  ]
}
```

**Output (JSON - valid):**

```json
{
  "valid": true,
  "file": "./envs.json",
  "message": "All 3 environments are valid"
}
```

---

## Environment Configuration Reference

### Structure

```json
{
  "<env_name>": {
    "shell": "string (optional)",
    "vars": { "key": "value" },
    "description": "string (optional)",
    "command_template": "string (required)"
  }
}
```

### Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `shell` | string | No | Shell to use for execution (default: `bash`) |
| `vars` | object | No | Environment variables available in templates |
| `description` | string | No | Human-readable description of the environment |
| `command_template` | string | **Yes** | Go template for the command to execute |

### Template Variables

- `{{.Command}}` - The command being executed
- `{{.Vars.KEY}}` - Access environment variables defined in `vars`
- `{{.Command \| base64}}` - Base64 encode the command (for secure piping)

---

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Error (displayed on stderr) |

---

## Common Use Cases

### 1. Test Your Configuration

Before connecting to an MCP client, validate and test your environments:

```bash
# Validate the file
shell-done validate ./envs.json

# Test command expansion
shell-done render ./envs.json docker-dev "npm test"
```

### 2. Debug Template Issues

Use `render` with `--json` to see the exact output:

```bash
shell-done render ./envs.json docker-dev "npm test" --json
```

### 3. Override Variables Temporarily

Test different configurations without modifying the file:

```bash
shell-done render ./envs.json docker-dev "npm test" --var NODE_ENV=production
```

### 4. Integrate with MCP Client

Add to your MCP client configuration:

```json
{
  "mcpServers": {
    "shell-done": {
      "command": "shell-done",
      "args": ["run", "/absolute/path/to/envs.json"]
    }
  }
}
```

---

## See Also

- [README.md](../README.md) - Project overview and quick start
- [Environment Configuration](#environment-configuration-reference) - JSON structure and fields
- [Template Functions](#template-variables) - Available template functions
