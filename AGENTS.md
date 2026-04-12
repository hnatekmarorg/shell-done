# Agent Development Guide

## Project: shell-done

**Universal MCP router for AI-assisted command execution.**

---

## ⚠️ Design Philosophy (READ FIRST)

### What This Project IS

- A **routing layer** between AI assistants and execution environments
- A **template engine** that wraps commands in environment-specific syntax (Docker, Kubernetes, SSH, etc.)
- **Infrastructure agnostic** - works with any CLI-based execution target
- A **developer tool** for teams who understand their own security requirements

### What This Project IS NOT

- **NOT a sandbox** - Does not limit CPU, memory, network, or filesystem access
- **NOT a security boundary** - Security is defined by your configuration, not the tool
- **NOT opinionated** - Does not enforce "safe" patterns; trusts users to configure appropriately

### Security Model

> "This tool is a router, not a sandbox. Security relies entirely on your configuration."

**Base64 Encoding Pattern:**
- The `{{.Command | base64}}` template function prevents **shell escaping attacks** during template inclusion
- Example: `docker run ... sh -c 'echo "{{.Command | base64}}" | base64 -d | sh'`
- This prevents AI from injecting `"; rm -rf /"` into a template
- **NOT encryption** - Base64 is trivially reversible; it's for escaping, not confidentiality
- **Opt-in pattern** - Users can configure raw shell execution if they choose (their responsibility)

**What We Don't Protect Against:**
- Malicious commands inside the execution environment (e.g., `rm -rf /` inside Docker)
- Resource exhaustion (CPU, memory, disk)
- Network attacks from the execution environment
- Privilege escalation within the target environment

---

## Development Environment

### Go Version

- **Installed**: `go1.26.1 linux/amd64`
- **Required** (go.mod): `go 1.26.1`

### Dependencies

- `github.com/mark3labs/mcp-go v0.47.1` - MCP protocol server
- `github.com/spf13/cobra v1.10.2` - CLI framework
- `github.com/spf13/pflag v1.0.9` - Flag parsing
- `github.com/spf13/cast v1.7.1` - Type casting utilities

---

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         shell-done                               │
├─────────────────────────────────────────────────────────────────┤
│  ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐  │
│  │   cmd/   │───▶│ server/  │───▶│  tools/  │───▶│   env/   │  │
│  │  CLI     │    │  MCP     │    │  MCP     │    │  Core    │  │
│  │ Commands │    │  Server  │    │  Tools   │    │  Logic   │  │
│  └──────────┘    └──────────┘    └──────────┘    └──────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

### Package Responsibilities

| Package | Purpose | Should NOT |
|---------|---------|------------|
| `cmd/` | CLI command implementations | Know about MCP protocol details |
| `server/` | MCP server setup, environment loading | Know about CLI flags |
| `tools/` | MCP tool handlers (sandbox, list-environments) | Know about CLI output formatting |
| `env/` | Environment config, template expansion, command execution | Know about MCP or CLI |

### Key Design Decisions

1. **No Context Propagation** - `env.Run()` doesn't use `context.Context`. Cancellation/timeouts are environment-specific concerns.
2. **No Input Validation** - Command length, character sets, etc. are not validated. Environments enforce their own limits.
3. **No Mutable State** - `EnvironmentStore` is read-only after initialization. No synchronization needed.
4. **Opt-in Security** - Base64 encoding is available but not enforced. Users choose their security model.

---

## Testing

```bash
# Run all tests
go test ./...

# Run env package tests (most comprehensive)
go test -v ./env/
```

### Test Coverage Priorities

- ✅ Template expansion (base64 encoding, variable substitution)
- ✅ Environment loading from JSON
- ✅ Command execution (success and error paths)
- ⚠️ MCP tool integration (minimal coverage)
- ⚠️ CLI end-to-end (manual testing preferred)

---

## Running Locally

```bash
# Render command (preview template expansion)
go run main.go render ./envs.json dev "npm test"

# Start MCP server
go run main.go run ./envs.json

# Validate configuration
go run main.go validate ./envs.json
```

---

## Code Quality Guidelines

### Do's

- ✅ Return errors properly (non-zero exit codes for failures)
- ✅ Use `fmt.Errorf` with `%w` for error wrapping
- ✅ Keep packages focused (single responsibility)
- ✅ Document public APIs with godoc comments

### Don'ts

- ❌ Add validation that constrains user configurations (e.g., command length limits)
- ❌ Add mutexes to read-only data structures
- ❌ Add timeouts without knowing the execution environment
- ❌ Add "security" features that conflict with the router model

### Anti-Patterns to Avoid

```go
// ❌ DON'T: Add arbitrary limits
if len(command) > 64*1024 {
    return fmt.Errorf("command too long")
}

// ✅ DO: Let the environment enforce limits

// ❌ DON'T: Add mutexes to read-only store
type EnvironmentStore struct {
    mu    sync.RWMutex  // Unnecessary!
    cache map[string]*Env
}

// ✅ DO: Trust Go's concurrent map reads
type EnvironmentStore struct {
    cache map[string]*Env  // Safe for concurrent reads
}

// ❌ DON'T: Add "security" validation
if strings.Contains(command, "rm -rf") {
    return fmt.Errorf("dangerous command")
}

// ✅ DO: Let users configure their own security model
```

---

## Recent Fixes

### v1.0.1 (Current)

- **Bug Fix**: `validate` command now returns exit code 1 on validation failures
- **Bug Fix**: `run` command now returns error when environments file is missing (was silently starting with empty store)

---

## Contributing

1. Understand the design philosophy (router, not sandbox)
2. Don't add constraints that conflict with the open routing model
3. Fix bugs, don't add "security" features
4. Write tests for core functionality (env package)
5. Document public APIs

---

## License

MIT License. See LICENSE file.
