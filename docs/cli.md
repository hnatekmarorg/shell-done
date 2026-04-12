# shell-done CLI Reference

Complete reference for all `shell-done` command-line commands.

## Flags

### `--json`

Output as JSON instead of plain text. Available for commands that produce output.

### `--var <key=value>`

Override environment variable (can be used multiple times). Available for commands that support variable overrides.

### `--help`

Show help for command.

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
shell-done render ./docs/env.json docker-dev "npm test"
```

With variable overrides:

```bash
shell-done render ./docs/env.json docker-dev "npm test" --var NODE_ENV=test
```

JSON output:

```bash
shell-done render ./docs/env.json docker-dev "npm test" --json
```

**Output (plain text):**

```
docker run --rm --tmpfs /tmp --cap-drop=ALL -v $(pwd):$(pwd) -w /app alpine:latest sh -c 'echo "bnBtIHRlc3Q=" | base64 -d | sh'
```

**Output (JSON):**

```json
{
  "command": "docker run --rm --tmpfs /tmp --cap-drop=ALL -v $(pwd):$(pwd) -w /app alpine:latest sh -c 'echo \"bnBtIHRlc3Q=\" | base64 -d | sh'",
  "env": "docker-dev",
  "vars": {
    "NODE_ENV": "development"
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
shell-done run ./docs/env.json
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
shell-done validate ./docs/env.json
```

JSON output:

```bash
shell-done validate ./docs/env.json --json
```

**Output (valid file, plain text):**

```bash
shell-done validate ./docs/env.json
```

```
✅ All 3 environments are valid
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

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Error (displayed on stderr) |

## See Also

- [README.md](../README.md) - Project overview and quick start
