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

## More Than Security: Convenient Sandboxed Runtimes

While `shell-done` provides a routing layer with injection protection, its primary value is **making sandboxed environments convenient to use**.

### Why Use Sandboxed Runtimes?

Running AI-generated commands in isolated environments protects your host system and provides consistent, reproducible execution contexts:

- **Ephemeral execution** - Each command runs in a fresh container/VM with no persistent state
- **Version flexibility** - Test code across different runtime versions (Node 25, Python 3.13, 3.14, etc.)
- **Clean environments** - No dependency conflicts or "works on my machine" issues
- **Safe experimentation** - AI can try risky commands without affecting your system
- **Consistent tooling** - Same base images across your team

### Example: Multi-Version Runtime Testing

With `shell-done`, you can easily run the same code across different runtime versions:

```json
{
  "python (3.14)": {
    "shell": "bash",
    "vars": { "PYTHON_VERSION": "3.14-trixie" },
    "description": "Python 3.14 environment",
    "command_template": "docker run --rm -i python:{{.Vars.PYTHON_VERSION}} sh -c 'echo \"{{.Command | base64}}\" | base64 -d | python -'"
  },
  "python (3.13)": {
    "shell": "bash",
    "vars": { "PYTHON_VERSION": "3.13-trixie" },
    "description": "Python 3.13 environment",
    "command_template": "docker run --rm -i python:{{.Vars.PYTHON_VERSION}} sh -c 'echo \"{{.Command | base64}}\" | base64 -d | python -'"
  }
}
```

The AI can now run n Python 3.13 or 3.14 - all in isolated, ephemeral containers without any manual setup. You can then ask ai for questions such as "Could you write simple factorial function in python and benchmark it between 3.13 and 3.14. Write code directly since sandboxes execute python directly (no shell)"

### The Bottom Line

`shell-done` is **both**:

1. A **security router** that prevents shell injection attacks via base64 encoding
2. A **convenience layer** that makes sandboxed runtimes trivial to use

Your configuration determines which value you get. Use Docker/Kubernetes for isolation, SSH for remote execution, or local shells for trusted environments.

---

## Why shell-done?

- **Infrastructure Agnostic:** If you can trigger it via a CLI, `shell-done` can route AI commands to it.
- **Smart Anti-Injection:** Built-in `base64` template pipelines prevent the AI from accidentally (or maliciously) injecting host-level shell metacharacter attacks.
- **Granular Contexts:** Define multiple environments (e.g., `local-sandbox`, `k8s-dev`, `prod-ssh`) and let the AI pick the right one.
- **Dry-Run Rendering:** Test exactly how an AI's command will expand in your template before connecting it to an MCP client.

---

## Quick Start

### 1. Install

Download the latest binary for your platform from the [GitHub Releases](https://github.com/hnatekmarorg/shell-done/releases) page and add it to your PATH.

> **Note:** Binaries are platform-specific. Choose the appropriate release for your OS and architecture (e.g., `shell-done-linux-amd64`, `shell-done-darwin-arm64`, etc.).

```bash
# Example for Linux/amd64
wget https://github.com/hnatekmarorg/shell-done/releases/latest/download/shell-done-linux-amd64.tar.gz
tar -xzf shell-done-linux-amd64.tar.gz
chmod +x shell-done
mkdir -p ~/.local/bin
mv shell-done ~/.local/bin/
```

Then add `~/.local/bin` to your PATH (add to your shell config if not already present):

```bash
export PATH=$HOME/.local/bin:$PATH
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

## Contributing & License

1. Fork the repository
2. Create a feature branch
3. Submit a pull request

[MIT License](LICENSE).
