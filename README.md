<div align="center">

![shell-done](docs/logo.jpeg)

</div>

[![Go](https://img.shields.io/badge/Go-1.26.1+-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
![GitHub Release](https://img.shields.io/github/v/release/hnatekmarorg/shell-done)
[![Tests](https://github.com/hnatekmarorg/shell-done/actions/workflows/tests.yml/badge.svg)](https://github.com/hnatekmarorg/shell-done/actions/workflows/tests.yml)

> Execute first, panic later... Strong protection against shell shock.

**shell-done** is an MCP server for sandboxed command execution. Define environments in JSON, then execute commands safely across local, Docker, SSH, and cloud setups through any MCP-enabled AI tool.

### Why shell-done?

- **Safe Execution**: Run commands in isolated environments without risking your system
- **Environment Management**: Define reusable execution contexts with variables and templates
- **Multi-Platform**: Works with local shells, Docker containers, SSH connections, and Kubernetes
- **AI Integration**: Seamlessly execute commands through Claude Desktop, Cursor, Windsurf, Zed, and more

### Quick Start

**Option 1: Install from Go**

```bash
go install github.com/hnatekmarorg/shell-done@latest
export PATH=$PATH:$(go env GOPATH)/bin
```

**Option 2: Download Binary**

Download the latest release from [GitHub Releases](https://github.com/hnatekmarorg/shell-done/releases) and add it to your PATH.

**Then:**

```bash
# Create environment file
cp sampleEnvs/command_template.json my-envs.json

# Start MCP server
shell-done run my-envs.json
```

## CLI Commands

### Render: Preview Commands

Preview how a command will execute in a specific environment:

```bash
shell-done render <env_file> <env_name> <command> [options]
```

> **Security Note:** Always test commands with `render` first to verify proper escaping and prevent agent injection attacks. This is your safety check before executing commands through the MCP server.

**Options:**

| Flag | Description |
|------|-------------|
| `--var KEY=VALUE` | Override environment variables |
| `--json` | Output as JSON |

**Examples:**

```bash
# Docker development environment
shell-done render sampleEnvs/command_template.json docker-dev "npm test"
# → docker run --rm -v $(pwd):/app -w /app -e NODE_ENV=development alpine:latest sh -c 'npm test'

# Override variables
shell-done render sampleEnvs/command_template.json docker-dev "npm test" --var NODE_ENV=production

# JSON output for scripting
shell-done render sampleEnvs/command_template.json docker-dev "npm test" --json
```

### Run: Start MCP Server

Start the MCP server for AI-integrated command execution:

```bash
shell-done run <env_file>
```

The server loads environment configurations and listens for MCP protocol messages on stdin/stdout.

## MCP Server Integration

Add shell-done to your AI tool's MCP configuration:

**Claude Desktop** (`~/Library/Application Support/Claude/claude_desktop_config.json` on macOS, `%APPDATA%/Claude/claude_desktop_config.json` on Windows):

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

> **Note:** Use absolute paths. Restart your AI tool after configuration.

## Environment Configuration

Environment files define execution contexts with variables and command templates. See [sampleEnvs/command_template.json](sampleEnvs/command_template.json) for complete examples.

### Environment Structure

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

### Fields

| Field | Description |
|-------|-------------|
| `shell` | Shell to use for command execution (bash recommended) |
| `vars` | Default environment variables |
| `description` | Human-readable description |
| `command_template` | Go template for command construction (uses `base64` encoding) |

### Template Syntax

| Template | Description |
|----------|-------------|
| `{{.Command}}` | The command to execute |
| `{{.Vars.KEY}}` | Environment variable values |
| `{{.Vars.KEY|default "value"}}` | Variable with default fallback |
| `{{.Command \| base64}}` | Base64-encode command for secure execution |

### Security: Base64 Encoding

shell-done uses **base64 encoding** to prevent command injection attacks:

```json
// ✅ Secure - base64 encoding (simplified)
"command_template": "echo {{.Command | base64}} | base64 -d | bash"
```

**Why base64?**
- Eliminates shell injection completely
- Preserves all characters (quotes, pipes, semicolons, etc.)
- No escaping complexity
- Works with any command
- No temp files needed

**How it works:**
1. Command is base64-encoded in the template
2. Decoded via `base64 -d`
3. Piped directly to `bash`
4. No files created, no cleanup needed

## Sample Environments

| Environment   | Description                       |
|---------------|-----------------------------------|
| `local`       | Local shell execution             |
| `docker-dev`  | Docker development environment    |
| `docker-test` | Docker test environment           |
| `docker-gpu`  | Docker with optional GPU support  |

See [sampleEnvs/command_template.json](sampleEnvs/command_template.json) for full configurations.

## Use Cases

- **Cross-Platform Development**: Execute commands on remote machines via SSH
- **Containerized Workflows**: Run commands in Docker without leaving your editor
- **Kubernetes Operations**: Execute `kubectl exec` directly from your AI assistant
- **CI/CD Testing**: Preview how commands will run in different environments
- **Team Standardization**: Share environment configs across your team

## Troubleshooting

| Issue | Solution |
|-------|----------|
| `shell-done: command not found` | Add to PATH: `export PATH=$PATH:$(go env GOPATH)/bin` |
| Command fails on Windows | Base64 approach requires bash - use WSL or configure for PowerShell |
| MCP server not connecting | Verify absolute path in config, restart AI tool |
| Temp file errors | Ensure `/tmp` is writable, check `mktemp` availability |

## Security Best Practices

### For Template Authors

- **Always use base64 encoding** for `{{.Command}}` to prevent injection
- **Use the simple pipe pattern**: `echo {{.Command | base64}} | base64 -d | bash`
- **Test with `render` first** to verify command execution

### For Command Authors

- Review rendered commands before execution
- Be aware that all shell features (pipes, redirects, etc.) are supported
- Use `--var` for passing sensitive data

### Security Model

shell-done uses base64 encoding to eliminate shell injection:
- Commands are encoded before template expansion
- Decoded to temporary script files
- Executed with automatic cleanup
- No special character escaping needed

## Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Submit a pull request

## License

MIT License - see [LICENSE](LICENSE) for details.
