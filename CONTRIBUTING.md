# Contributing to shell-done

Thank you for your interest in contributing to shell-done! This document provides guidelines and instructions for contributing.

## Table of Contents

- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [Making Changes](#making-changes)
- [Submitting Changes](#submitting-changes)
- [Code Style](#code-style)
- [Testing](#testing)
- [Documentation](#documentation)

## Getting Started

1. Fork the repository on GitHub
2. Clone your fork locally:

   ```bash
   git clone https://github.com/your-username/shell-done.git
   cd shell-done
   ```

3. Create a new branch for your work:

   ```bash
   git checkout -b feature/your-feature-name
   ```

## Development Setup

### Prerequisites

- Go 1.26.1 or higher
- Git
- Docker (optional, for testing containerized environments)

### Build from Source

```bash
# Install dependencies
go mod download

# Build the binary
go build -o shell-done

# Run tests
go test ./...

# Install globally
go install
```

### Project Structure

```
shell-done/
├── cmd/              # Command implementations
├── server/           # MCP server implementation
├── env/              # Environment handling
├── docs/             # Documentation
├── sampleEnvs/       # Sample environment configurations
├── tools/            # Development tools
└── main.go           # Entry point
```

## Making Changes

### Code Guidelines

- Follow Go best practices and style guidelines
- Write clear, descriptive variable and function names
- Add comments for complex logic
- Keep functions focused and single-purpose
- Handle errors gracefully with meaningful messages

### Security Considerations

Since shell-done executes commands, security is paramount:

- Never expose sensitive data in logs or error messages
- Validate and sanitize all user inputs
- Use proper escaping for command injection prevention
- Follow the principle of least privilege
- Test command escaping with `shell-done render` before execution

### Environment Configuration Changes

If you modify environment handling:

1. Update sample configurations in `sampleEnvs/`
2. Test with multiple platforms (local, Docker, SSH)
3. Verify template rendering works correctly
4. Update documentation if needed

## Submitting Changes

### Commit Messages

Follow conventional commits format:

```
type(scope): description

[optional body]

[optional footer]
```

Types:

- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Test additions or changes
- `chore`: Build process or auxiliary tool changes

Examples:

```
feat(env): add support for nested variables
fix(server): handle empty command templates gracefully
docs(readme): update installation instructions
```

### Pull Request Process

1. Push your branch to GitHub:

   ```bash
   git push origin feature/your-feature-name
   ```

2. Open a Pull Request with:
   - Clear title and description
   - Reference any related issues
   - Complete the PR checklist
   - Ensure all CI checks pass

3. Address review feedback promptly

4. Once approved, your PR will be merged

## Testing

### Running Tests

```bash
# Run all tests
go test ./... -v

# Run tests with coverage
go test ./... -cover

# Run specific test
go test -run TestFunctionName ./...
```

### Test Requirements

- Unit tests for new functionality
- Integration tests for environment rendering
- Tests for edge cases and error handling
- Tests should be deterministic and not depend on external services

### Manual Testing

Test your changes with:

```bash
# Test render command
shell-done render sampleEnvs/command_template.json docker-dev "echo test"

# Test with variable overrides
shell-done render sampleEnvs/command_template.json docker-dev "echo test" --var NODE_ENV=production

# Test JSON output
shell-done render sampleEnvs/command_template.json docker-dev "echo test" --json
```

## Documentation

### Updating Documentation

- Keep README.md up to date with new features
- Update inline code comments
- Add examples for new functionality
- Document breaking changes clearly

### Adding Examples

If you add new features:

1. Create sample environment configurations in `sampleEnvs/`
2. Add usage examples to README.md
3. Include expected output in documentation

## Code Review

- Be respectful and constructive in reviews
- Explain the reasoning behind your suggestions
- Reviewers should respond to feedback promptly
- All changes require at least one approval

## Questions?

If you have questions or need help:

- Open a discussion on GitHub
- Check existing issues and documentation
- Reach out to maintainers

## License

By contributing to shell-done, you agree that your contributions will be licensed under the MIT License.

---

Thank you for contributing to shell-done!
