<div align="center">

![shell-done](docs/logo.jpeg)

</div>

[![Go](https://img.shields.io/badge/Go-1.26.1+-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
![GitHub Release](https://img.shields.io/github/v/release/hnatekmarorg/shell-done)

> Execute first, panic later... Strong protection against shell shock.

**shell-done** is an MCP server that executes commands with configurable environment contexts. Define environments in JSON, then run commands locally, in Docker, over SSH, or in any setup you configure.

---

## ⚠️ Security Notice

**This tool executes arbitrary commands. Security is your responsibility.**

| What shell-done DOES | What shell-done DOES NOT DO |
|---------------------|---------------------------|
| Execute commands with environment variables | Provide sandboxing or isolation |
| Support Go templates for command construction | Validate or sanitize input |
| Configure different execution contexts (local, Docker, SSH) | Limit resource usage (CPU, memory, time) |
| Base64 encoding helper for shell safety | Prevent malicious commands |

**Before using with AI-generated commands:**

1. Review the environment's `command_template`
2. Ensure it includes security hardening (read-only fs, dropped capabilities, etc.)
3. Test with `shell-done render` first
4. Understand the attack surface of your configuration

---

## Table of Contents

- [Quick Start](#quick-start)
- [CLI Commands](#cli-commands)
- [Environment Configuration](#environment-configuration)
- [Security](#security)
- [Troubleshooting](#troubleshooting)

---

## Quick Start

**1. Install:**

```bash
go install github.com/hnatekmarorg/shell-done@latest
export PATH=$PATH:$(go env GOPATH)/bin
```

**2. Create Environment File:**

Copy the secure configuration from the [Security](#security) section above into a file like `my-envs.json`.

**3. Configure MCP:**

Add to your AI tool's MCP config. For example, for Claude Desktop:

- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Linux**: `~/.config/Claude/claude_desktop_config.json`
- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

```json
{
  "mcpServers": {
    "shell-done": {
      "command": "shell-done",
      "args": ["run", "/absolute/path/to/my-envs.json"]
    }
  }
}
```

> **Note:** Use absolute paths. Restart your AI tool after configuration.

---

## CLI Commands

### `render` - Preview Command Expansion

Test how a command will be constructed before execution:

```bash
shell-done render <env_file> <env_name> <command> [--var KEY=VALUE] [--json]
```

**Example:**

```bash
shell-done render my-envs.json secure "npm test"
shell-done render my-envs.json secure "npm test" --var NODE_ENV=test --json
```

### `run` - Start MCP Server

```bash
shell-done run <env_file>
```

---

## Environment Configuration

Environment files are JSON with named configurations:

```json
{
  "environment-name": {
    "shell": "bash",
    "vars": { "KEY": "value" },
    "description": "What this environment does",
    "command_template": "How to execute the command"
  }
}
```

### Fields

| Field | Required | Description |
|-------|----------|-------------|
| `shell` | No | Shell to use (default: `bash`) |
| `vars` | No | Environment variables passed to the command |
| `description` | No | Human-readable description |
| `command_template` | **Yes** | Go template for command construction |

### Template Variables

| Variable | Description |
|----------|-------------|
| `{{.Command}}` | The command to execute |
| `{{.Vars.KEY}}` | Environment variable value |
| `{{.Command \| base64}}` | Base64-encoded command (for safe shell inclusion) |

---

## Security

**shell-done executes commands. Use the secure configuration below for AI-generated commands.**

### Secure Default (Recommended)

Create your environment file with this configuration:

```json
{
  "secure": {
    "shell": "sh",
    "command_template": "docker run --rm --tmpfs /tmp --cap-drop=ALL -v $(pwd):$(pwd) -w /app alpine:latest sh -c 'echo \"{{.Command | base64}}\" | base64 -d | sh'"
  }
}
```

**Use the `secure` environment name** in your MCP configuration when working with AI-generated commands.

### What This Protects Against

| Protection | Prevents |
|------------|----------|
| `base64` encoding | Shell metacharacter injection (quotes, pipes, `&&`) |
| `--cap-drop=ALL` | Privilege escalation attacks |

### What It Doesn't Prevent

- Network attacks (container can still make outbound requests)
- Resource exhaustion (no CPU/memory limits)
- Reading your files (read-only volumes can still be read)

### Testing Your Configuration

Before connecting to your AI assistant, test with the CLI:

```bash
# Preview how a command will be executed
shell-done render ./my-envs.json secure "echo hello"

# Verify the output looks safe before using in MCP
```

---

## Troubleshooting

| Issue | Solution |
|-------|----------|
| `shell-done: command not found` | `export PATH=$PATH:$(go env GOPATH)/bin` |
| Command fails on Windows | Use WSL or configure for PowerShell |
| MCP not connecting | Verify absolute path, restart AI tool |
| Permission denied in Docker | Add `--tmpfs /tmp` or use writable volume |
| Command hangs | Add timeout to your Docker command |

---

## Contributing

1. Fork the repository
2. Create a feature branch
3. Submit a pull request

## License

[MIT](LICENSE)
