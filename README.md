<div align="center">

![shell-done](docs/logo.jpeg)

</div>

# shell-done

Environment-based command execution tool. Define execution environments in JSON templates and run commands consistently across local, Docker, and other environments.

## Installation

```bash
go install github.com/hnatekmarorg/shell-done@latest
```

Or download the binary from releases.

## Usage

### Render a Command Template

Preview how a command will be executed in a specific environment:

```bash
shell-done render <env_file> <env_name> <command>
```

**Examples:**

```bash
# Render command for Docker development environment
$ shell-done render sampleEnvs/command_template.json docker-dev "npm test"
docker run --rm -v $(pwd):/app -w /app -e NODE_ENV=development alpine:latest sh -c 'npm test'

# Render with variable override
$ shell-done render sampleEnvs/command_template.json docker-dev "npm test" --var NODE_ENV=production
docker run --rm -v $(pwd):/app -w /app -e NODE_ENV=production alpine:latest sh -c 'npm test'

# Output as JSON
$ shell-done render sampleEnvs/command_template.json docker-dev "npm test" --json
{
  "command": "docker run --rm -v $(pwd):/app -w /app -e NODE_ENV=development alpine:latest sh -c 'npm test'",
  "env": "docker-dev",
  "vars": {
    "NODE_ENV": "development"
  }
}

# Docker test environment
$ shell-done render sampleEnvs/command_template.json docker-test "npm run lint"
docker run --rm -v $(pwd):/app -w /app -e CI=false node:18 sh -c 'npm run lint'

# Docker GPU environment with GPU enabled
$ shell-done render sampleEnvs/command_template.json docker-gpu "python train.py" --var GPU=true
docker run --rm --gpus all -v $(pwd):/app -w /app alpine sh -c 'python train.py'
```

### Run Commands via MCP Server

Start the MCP server for integrated command execution:

```bash
shell-done run <env_file>
```

**Examples:**

```bash
# Start MCP server with sample environments
$ shell-done run sampleEnvs/command_template.json

# Start with custom environment configuration
$ shell-done run ./my-envs.json
```

The server loads environment configurations from the specified JSON file and listens for MCP protocol messages on stdin/stdout.

### MCP Server Integration

Configure shell-done as an MCP server in your AI tooling:

**Claude Desktop** (`~/Library/Application Support/Claude/claude_desktop_config.json` on macOS):

```json
{
  "mcpServers": {
    "shell-done": {
      "command": "/path/to/shell-done",
      "args": ["run", "/path/to/envs.json"]
    }
  }
}
```

Replace `/path/to/envs.json` with the path to your environment configuration file.

**Cursor** (`.cursor/mcp.json` in project root or global config):

```json
{
  "mcpServers": {
    "shell-done": {
      "command": "shell-done",
      "args": ["run", "/absolute/path/to/envs.json"],
      "env": {}
    }
  }
}
```

Replace `/absolute/path/to/envs.json` with the absolute path to your environment configuration file.

**Windsurf** (`~/.codeium/windsurf/mcp_config.json`):

```json
{
  "mcpServers": {
    "shell-done": {
      "command": "/usr/local/bin/shell-done",
      "args": ["run", "/path/to/envs.json"]
    }
  }
}
```

Replace `/path/to/envs.json` with the path to your environment configuration file.

**Zed** (`.zed/settings.json`):

```json
{
  "mcp_servers": {
    "shell-done": {
      "command": "shell-done",
      "args": ["run", "/absolute/path/to/envs.json"]
    }
  }
}
```

Replace `/absolute/path/to/envs.json` with the absolute path to your environment configuration file.

After configuration, restart your AI tool. The shell-done MCP server will provide tools for executing commands in defined environments.

## Environment Configuration

Environment files define execution contexts with variables and command templates. See [sampleEnvs/command_template.json](sampleEnvs/command_template.json) for examples.

### Example Environment

```json
{
  "docker-dev": {
    "shell": "bash",
    "vars": {
      "NODE_ENV": "development"
    },
    "description": "Docker development environment",
    "command_template": "docker run --rm -v $(pwd):/app -w /app -e NODE_ENV={{.Vars.NODE_ENV}} alpine:latest sh -c '{{.Command}}'"
  }
}
```

### Template Syntax

- `{{.Command}}` - The command to execute
- `{{.Vars.KEY}}` - Environment variable values

## Available Sample Environments

| Environment | Description |
|-------------|-------------|
| `local` | Local shell execution |
| `docker-dev` | Docker development environment |
| `docker-test` | Docker test environment |
| `docker-gpu` | Docker with optional GPU support |

See [sampleEnvs/command_template.json](sampleEnvs/command_template.json) for complete configurations.

## License

MIT
