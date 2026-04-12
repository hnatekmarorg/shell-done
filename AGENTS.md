# Agent Development Guide

## Project: shell-done

Environment-based command execution tool with MCP server support.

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

## Testing

```bash
go test ./...
go test -v ./env/
```

## Running Locally

```bash
# Render command
go run main.go render ./envs.json dev "npm test"

# Start MCP server
go run main.go run ./envs.json
```
