<div align="center">

![shell-done](docs/logo.jpeg)

</div>

[![Go](https://img.shields.io/badge/Go-1.26.1+-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
![GitHub Release](https://img.shields.io/github/v/release/hnatekmarorg/shell-done)
[![Tests](https://github.com/hnatekmarorg/shell-done/actions/workflows/tests.yml/badge.svg)](https://github.com/hnatekmarorg/shell-done/actions/workflows/tests.yml)

> Execute first, panic later... Strong protection against shell shock.

An MCP server for sandbox command execution. Define environments in JSON, then execute commands safely across local, Docker, and cloud setups through any MCP-enabled AI tool.

**Examples:**

- Execute sandboxed commands on Windows or macOS via SSH
- Run `kubectl exec` in a Kubernetes pod without context switching

## Quick Start

1. **Install:** `go install github.com/hnatekmarorg/shell-done@latest`
2. **Create env file:** Copy [sampleEnvs/command_template.json](sampleEnvs/command_template.json)
3. **Connect to MCP:** Add shell-done to your AI tool's MCP config (see below)
4. **Run commands:** Ask your AI assistant to execute commands in your defined environments

## Installation

```bash
go install github.com/hnatekmarorg/shell-done@latest
```

Or download the binary from releases.

## Usage

### Render a Command Template

Preview how a command executes in a specific environment:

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

Start the MCP server for AI-integrated command execution:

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

Add shell-done to your AI tool's MCP configuration:

**Claude Desktop** (`~/Library/Application Support/Claude/claude_desktop_config.json`):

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

**Cursor**, **Windsurf**, **Zed**: Same config structure, use absolute path.

**Note:** Replace `/absolute/path/to/envs.json` with your environment file path. Restart your AI tool after configuration.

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

| Environment   | Description                       |
|---------------|-----------------------------------|
| `local`       | Local shell execution             |
| `docker-dev`  | Docker development environment    |
| `docker-test` | Docker test environment           |
| `docker-gpu`  | Docker with optional GPU support  |

See [sampleEnvs/command_template.json](sampleEnvs/command_template.json) for full configurations.

## Troubleshooting

**`shell-done: command not found`**

Add Go bin to your PATH:

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

**Windows users:** Configure environments to use `powershell` or `cmd` instead of `bash`.

## Contributing

Contributions welcome! Open an issue or submit a PR.

## License

MIT
