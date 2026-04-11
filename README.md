<div align="center">

![shell-done](docs/logo.jpeg)

</div>

[![Go](https://img.shields.io/badge/Go-1.26.1+-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
![GitHub Release](https://img.shields.io/github/v/release/hnatekmarorg/shell-done)

> Execute first, panic later... Strong protection against shell shock.

**shell-done** is an MCP server for sandboxed command execution. Define environments in JSON, then execute commands safely across local, Docker, SSH, and cloud setups.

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

```bash
cp sampleEnvs/command_template.json my-envs.json
```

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

### `render` - Preview Commands

Test how a command will execute:

```bash
shell-done render <env_file> <env_name> <command> [--var KEY=VALUE] [--json]
```

**Example:**

```bash
shell-done render sampleEnvs/command_template.json docker-dev "npm test"
```

### `run` - Start MCP Server

```bash
shell-done run <env_file>
```

Environment files define execution contexts:

```json
{
  "docker-dev": {
    "shell": "bash",
    "vars": { "NODE_ENV": "development" },
    "description": "Docker development",
    "command_template": "docker run --rm -v $(pwd):/app alpine:latest sh -c '{{.Command}}'"
  }
}
```

### Template Syntax

| Template | Description |
|----------|-------------|
| `{{.Command}}` | Command to execute |
| `{{.Vars.KEY}}` | Environment variable |
| `{{.Command \| base64}}` | Base64-encode for security |

---

## Security

shell-done uses **base64 encoding** to prevent command injection:

```json
"command_template": "echo {{.Command | base64}} | base64 -d | bash"
```

**Benefits:**

- Eliminates shell injection
- No escaping complexity
- Works with any command

> **Tip:** Always test with `render` first.

---

## Troubleshooting

| Issue | Solution |
|-------|----------|
| `shell-done: command not found` | `export PATH=$PATH:$(go env GOPATH)/bin` |
| Command fails on Windows | Use WSL or configure for PowerShell |
| MCP not connecting | Verify absolute path, restart AI tool |

---

## Sample Environments

See [sampleEnvs/command_template.json](sampleEnvs/command_template.json) for:

- `local` - Local shell
- `docker-dev` - Docker development
- `docker-test` - Docker test
- `docker-gpu` - Docker with GPU

---

## Contributing

1. Fork the repository
2. Create a feature branch
3. Submit a pull request

## License

MIT - see [LICENSE](LICENSE)
