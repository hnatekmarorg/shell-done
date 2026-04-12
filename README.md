<div align="center">

![shell-done](docs/logo.jpeg)

</div>

[![Go](https://img.shields.io/badge/Go-1.26.1+-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![GitHub Release](https://img.shields.io/github/v/release/hnatekmarorg/shell-done)](https://github.com/hnatekmarorg/shell-done/releases)

> Execute first, panic later... Strong protection against shell shock.

**shell-done** is a universal MCP server that acts as an agnostic routing layer between AI assistants and your infrastructure.

Instead of building custom MCP servers for every platform, you define execution environments using Go templates in a JSON file. The AI simply asks to run a command, and `shell-done` wraps it, encodes it, and routes it to **Docker, Kubernetes, remote SSH servers, local VMs, or anywhere else.**

---

## Documentation

- [CLI Reference](docs/cli.md) - Complete command documentation
- [Configuration Cookbook](#configuration-cookbook) - Environment examples
- [Security Notice](#-security-notice) - Important security information

---

## Why shell-done?

- **Infrastructure Agnostic:** If you can trigger it via a CLI, `shell-done` can route AI commands to it.
- **Smart Anti-Injection:** Built-in `base64` template pipelines prevent the AI from accidentally (or maliciously) injecting host-level shell metacharacter attacks.
- **Granular Contexts:** Define multiple environments (e.g., `local-sandbox`, `k8s-dev`, `prod-ssh`) and let the AI pick the right one.
- **Dry-Run Rendering:** Test exactly how an AI's command will expand in your template before connecting it to an MCP client.

---

## Quick Start

### 1. Install

```bash
go install github.com/hnatekmarorg/shell-done@latest
export PATH=$PATH:$(go env GOPATH)/bin
```

### 2. Create your Environment Config

Create a `my-envs.json` file. This is where you define your execution routing.

```json
{
  "secure-docker": {
    "shell": "sh",
    "description": "A secure, ephemeral Alpine Linux container.",
    "command_template": "docker run --rm --tmpfs /tmp --cap-drop=ALL -v $(pwd):$(pwd) -w /app alpine:latest sh -c 'echo \"{{.Command | base64}}\" | base64 -d | sh'"
  }
}
```

*(See the **Cookbook** below for Kubernetes, SSH, and more examples).*

### 3. Connect to your AI Assistant

Add the server to your AI tool's MCP configuration. For Claude Desktop:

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

> **Note:** Use absolute paths. Restart your AI tool after saving the configuration.

---

## The AI's Perspective

Once connected, your AI assistant will have access to a tool (e.g., `execute_command`) that accepts two parameters:

1. `environment`: The name of the environment from your JSON file (e.g., `"secure-docker"`).
2. `command`: The raw shell command it wants to execute.

The AI does not need to know how to construct Docker, Kubernetes, or SSH commands. It just sends `"npm test"`, and `shell-done` handles the heavy lifting of wrapping and routing it.

---

## Configuration Cookbook

Environment files are JSON maps containing named configurations. You have access to template variables like `{{.Command}}` and `{{.Vars.KEY}}`.

> **Important Base64 Note:** The examples below use GNU/Linux `base64 -d` for decoding. If your execution environment is macOS or BSD, you must change this to `base64 -D` (or `base64 --decode`).

### Example 1: Kubernetes Pod Routing

Route the AI's commands directly into a specific K8s namespace and pod.

```json
{
  "k8s-backend": {
    "command_template": "kubectl exec -i my-backend-pod -n dev-namespace -- sh -c 'echo \"{{.Command | base64}}\" | base64 -d | sh'"
  }
}
```

### Example 2: Remote SSH Server

Safely pipe commands to a remote machine over SSH.

```json
{
  "remote-staging": {
    "command_template": "ssh user@staging.server.internal 'echo \"{{.Command | base64}}\" | base64 -d | sh'"
  }
}
```

### Example 3: Node.js REPL

Pipe AI-generated JavaScript directly into a Node interpreter.

```json
{
  "node-repl": {
    "command_template": "echo \"{{.Command | base64}}\" | base64 -d | node"
  }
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
| `description` | string | No | Context passed to the AI agent about this environment |
| `command_template` | string | **Yes** | Go template for the command to execute |

### Template Variables

- `{{.Command}}` - The command being executed
- `{{.Vars.KEY}}` - Access environment variables defined in `vars`
- `{{.Command \| base64}}` - Base64 encode the command (for secure piping)

---

### Quick Examples

**Validate your configuration:**

```bash
shell-done validate ./envs.json
```

**Preview command expansion:**

```bash
shell-done render ./envs.json secure-docker "npm test"
```

---

## ⚠️ Security Notice

**This tool is a router, not a sandbox. Security relies entirely on your configuration.**

- `shell-done` does not limit CPU, memory, or network access.
- The built-in `{{.Command | base64}}` pipeline prevents host-level injection, but it does **not** sanitize what happens *inside* the destination environment.
- **Never** use a configuration that executes directly on your local host (e.g., `"command_template": "{{.Command}}"`) unless you fully trust the AI and accept the risk of local file deletion or system modification.

---

## Contributing & License

1. Fork the repository
2. Create a feature branch
3. Submit a pull request

[MIT License](LICENSE).
