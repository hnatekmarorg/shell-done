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

---

## ⚠️ Security Notice

**This tool is a router, not a sandbox. Security relies entirely on your configuration.**

- `shell-done` does not limit CPU, memory, or network access.
- The built-in `{{.Command | base64}}` pipeline prevents host-level injection, but it does **not** sanitize what happens *inside* the destination environment.
- **Never** use a configuration that executes directly on your local host (e.g., `"command_template": "{{.Command}}"`) unless you fully trust the AI and accept the risk of local file deletion or system modification.

---

## Why shell-done?

**shell-done** is a universal MCP server that routes AI commands to any execution environment you configure.

### Key Benefits

- **Infrastructure Agnostic** - Routes to any CLI-based target (Docker, Kubernetes, SSH, VMs, etc.)
- **Isolated Execution** - Fresh container/VM for each command, protecting your host system
- **Version Flexibility** - Test across runtimes (Node 25, Python 3.13, 3.14, etc.)
- **Injection Protection** - Base64 encoding prevents shell metacharacter attacks
- **Granular Contexts** - Multiple environments for different use cases
- **Clean Environments** - No dependency conflicts or "works on my machine" issues
- **Dry-Run Rendering** - Preview template expansion before execution
- **Safe Experimentation** - Risky commands won't affect your system

---

## Quick Start

### 1. Install

Download the latest binary for your platform from the [GitHub Releases](https://github.com/hnatekmarorg/shell-done/releases) page and add it to your PATH.

> **Note:** Binaries are platform-specific. Choose the appropriate release for your OS and architecture (e.g., `shell-done-linux-amd64`, `shell-done-darwin-arm64`, etc.).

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

### 3. Connect to Your AI Assistant

Add the server to your AI tool's MCP configuration:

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

Once connected, your AI assistant will have access to two tools:

### `execute_command`

Accepts two parameters:

1. `environment`: The name of the environment from your JSON file (e.g., `"secure-docker"`).
2. `command`: The raw shell command it wants to execute.

### `list_environments`

Returns a list of all configured environments with their descriptions, helping the AI choose the right environment for a given task.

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
    "shell": "sh",
    "description": "Backend API pod in the dev namespace. Use for database migrations, log inspection, and debugging.",
    "command_template": "kubectl exec -i my-backend-pod -n dev-namespace -- sh -c 'echo \"{{.Command | base64}}\" | base64 -d | sh'"
  }
}
```

### Example 2: Remote SSH Server

Safely pipe commands to a remote machine over SSH with custom environment variables.

```json
{
  "remote-staging": {
    "shell": "bash",
    "description": "Staging server for integration testing. All commands run as the 'deploy' user.",
    "vars": {
      "APP_ENV": "staging",
      "LOG_LEVEL": "info"
    },
    "command_template": "ssh user@staging.server.internal 'export APP_ENV={{.Vars.APP_ENV}} LOG_LEVEL={{.Vars.LOG_LEVEL}}; echo \"{{.Command | base64}}\" | base64 -d | bash'"
  }
}
```

### Example 3: Node.js REPL

Pipe AI-generated JavaScript directly into a Node interpreter.

```json
{
  "node-repl": {
    "shell": "node",
    "description": "Interactive Node.js REPL for JavaScript experimentation and debugging.",
    "vars": {
      "NODE_ENV": "development"
    },
    "command_template": "export NODE_ENV={{.Vars.NODE_ENV}}; echo \"{{.Command | base64}}\" | base64 -d | node"
  }
}
```

### Example 4: Docker with Custom Working Directory

Run commands in an isolated Docker container with project-specific environment variables.

```json
{
  "docker-dev": {
    "shell": "sh",
    "description": "Ephemeral Alpine container with project code mounted. Ideal for build and test commands.",
    "vars": {
      "WORKDIR": "/app",
      "ALPINE_VERSION": "3.19"
    },
    "command_template": "docker run --rm --tmpfs /tmp --cap-drop=ALL -v $(pwd):{{.Vars.WORKDIR}} -w {{.Vars.WORKDIR}} alpine:{{.Vars.ALPINE_VERSION}} sh -c 'echo \"{{.Command | base64}}\" | base64 -d | sh'"
  }
}
```

### Example 5: Multi-Version Runtime Testing

Run the same code across different runtime versions in isolated containers.

```json
{
  "python-3.14": {
    "shell": "bash",
    "vars": { "PYTHON_VERSION": "3.14-trixie" },
    "description": "Python 3.14 environment",
    "command_template": "docker run --rm -i python:{{.Vars.PYTHON_VERSION}} sh -c 'echo \"{{.Command | base64}}\" | base64 -d | python -'"
  },
  "python-3.13": {
    "shell": "bash",
    "vars": { "PYTHON_VERSION": "3.13-trixie" },
    "description": "Python 3.13 environment",
    "command_template": "docker run --rm -i python:{{.Vars.PYTHON_VERSION}} sh -c 'echo \"{{.Command | base64}}\" | base64 -d | python -'"
  }
}
```

The AI can now benchmark code across Python versions—no manual setup required. Ask it: *"Write a factorial function and benchmark it between 3.13 and 3.14."*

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

### CLI Reference

```bash
# Validate configuration
shell-done validate ./envs.json

# Preview template expansion
shell-done render ./envs.json secure-docker "npm test"

# Start MCP server
shell-done run ./envs.json
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Submit a pull request

## License

[MIT License](LICENSE)
