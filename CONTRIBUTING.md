# Contributing to wineventlog

[English](CONTRIBUTING.md) | [繁體中文](CONTRIBUTING.zh-TW.md) | [简体中文](CONTRIBUTING.zh-CN.md)

Thank you for your interest in contributing to the wineventlog library! We welcome contributions from the community and appreciate your help in making this project better.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [How to Contribute](#how-to-contribute)
- [Development Setup](#development-setup)
- [Code Style Guidelines](#code-style-guidelines)
- [Testing Requirements](#testing-requirements)
- [Pull Request Process](#pull-request-process)
- [Reporting Bugs](#reporting-bugs)
- [Suggesting Features](#suggesting-features)
- [Contact Information](#contact-information)

## Code of Conduct

This project adheres to a Code of Conduct that all contributors are expected to follow. Please be respectful and constructive in all interactions with other community members.

## How to Contribute

There are several ways you can contribute to this project:

1. **Report bugs** - Help us identify and fix issues
2. **Suggest features** - Share ideas for new functionality
3. **Submit pull requests** - Contribute code improvements
4. **Improve documentation** - Help make the docs clearer and more comprehensive
5. **Write tests** - Increase test coverage and reliability
6. **Share feedback** - Let us know how you're using the library

## Development Setup

### Prerequisites

- **Operating System**: Windows (for full functionality)
- **Go Version**: 1.21 or later
- **Git**: For version control
- **Administrator Privileges**: Required for testing certain features (e.g., Security log access)

### Setup Steps

1. **Fork the repository** on GitHub

2. **Clone your fork**:
   ```bash
   git clone https://github.com/YOUR_USERNAME/wineventlog.git
   cd wineventlog
   ```

3. **Add upstream remote**:
   ```bash
   git remote add upstream https://github.com/Ricemug/wineventlog.git
   ```

4. **Install dependencies**:
   ```bash
   go mod download
   ```

5. **Verify setup**:
   ```bash
   go test ./...
   ```

### Building the Project

```bash
# Build the library
go build ./...

# Run tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...
```

## Code Style Guidelines

### Go Conventions

This project follows standard Go conventions and idioms:

1. **Use `gofmt`** - All code must be formatted with `gofmt`:
   ```bash
   gofmt -w .
   ```

2. **Run `go vet`** - Check for common mistakes:
   ```bash
   go vet ./...
   ```

3. **Follow effective Go** - Adhere to guidelines from [Effective Go](https://golang.org/doc/effective_go)

### Specific Guidelines

1. **Naming Conventions**:
   - Use descriptive names for variables, functions, and types
   - Follow Go naming conventions (e.g., `EventID` not `eventId`)
   - Use camelCase for unexported names, PascalCase for exported names

2. **Error Handling**:
   - Always check and handle errors
   - Return errors rather than panicking
   - Provide meaningful error messages
   - Example:
     ```go
     if err != nil {
         return fmt.Errorf("failed to read event: %w", err)
     }
     ```

3. **Comments**:
   - Add godoc comments for all exported types, functions, and methods
   - Start comments with the name of the thing being described
   - Example:
     ```go
     // Event represents a Windows event log event with all its properties.
     type Event struct {
         // ...
     }
     ```

4. **Resource Management**:
   - Always close Windows handles properly
   - Use `defer` for cleanup operations
   - Example:
     ```go
     func NewQuery(channel string) (*Query, error) {
         // ... create query
         // Ensure cleanup with Close()
         return query, nil
     }
     ```

5. **Thread Safety**:
   - Document thread-safety characteristics
   - Use mutexes when necessary
   - Avoid global mutable state

6. **Windows API Integration**:
   - Use meaningful constant names from Windows API
   - Add comments referencing official Microsoft documentation
   - Keep platform-specific code in `*_windows.go` files

## Testing Requirements

### Writing Tests

1. **Test Coverage**:
   - Aim for high test coverage of new code
   - Include both positive and negative test cases
   - Test edge cases and error conditions

2. **Test Structure**:
   - Use table-driven tests where appropriate
   - Keep tests focused and independent
   - Use descriptive test names (e.g., `TestEvent_GetEventData_Success`)

3. **Example Test**:
   ```go
   func TestEvent_GetEventData(t *testing.T) {
       // Setup
       event := createTestEvent(t)
       defer event.Close()

       // Execute
       data, err := event.GetEventData()

       // Verify
       if err != nil {
           t.Fatalf("unexpected error: %v", err)
       }
       if len(data) == 0 {
           t.Error("expected non-empty event data")
       }
   }
   ```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests with coverage report
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run specific test
go test -v -run TestEventName ./...
```

### Administrator Privileges

Some tests require administrator privileges to access certain event logs (e.g., Security log). When running these tests:

```bash
# Run as administrator (PowerShell)
# Right-click PowerShell, "Run as Administrator"
go test ./...
```

## Pull Request Process

### Before Submitting

1. **Create a feature branch**:
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **Make your changes**:
   - Write clear, focused commits
   - Follow the code style guidelines
   - Add tests for new functionality
   - Update documentation as needed

3. **Test your changes**:
   ```bash
   go test ./...
   go vet ./...
   gofmt -w .
   ```

4. **Commit your changes**:
   ```bash
   git add .
   git commit -m "Add: brief description of changes"
   ```

   Use conventional commit messages:
   - `Add: ...` for new features
   - `Fix: ...` for bug fixes
   - `Update: ...` for updates to existing features
   - `Docs: ...` for documentation changes
   - `Test: ...` for test changes

5. **Push to your fork**:
   ```bash
   git push origin feature/your-feature-name
   ```

### Submitting the Pull Request

1. **Create pull request** on GitHub from your fork to the main repository

2. **PR Description** should include:
   - Clear description of what changes were made
   - Motivation for the changes
   - Any related issue numbers (e.g., "Fixes #123")
   - Testing performed
   - Breaking changes (if any)

3. **PR Template**:
   ```markdown
   ## Description
   Brief description of changes

   ## Motivation
   Why are these changes needed?

   ## Changes Made
   - List of specific changes

   ## Testing
   - How was this tested?
   - What test cases were added?

   ## Breaking Changes
   - Any breaking changes? (Yes/No)
   - If yes, describe migration path

   ## Related Issues
   Fixes #issue_number
   ```

### Review Process

1. Maintainers will review your PR
2. Address any feedback or requested changes
3. Once approved, your PR will be merged

### After Merge

1. **Update your local repository**:
   ```bash
   git checkout main
   git pull upstream main
   ```

2. **Delete feature branch** (optional):
   ```bash
   git branch -d feature/your-feature-name
   ```

## Reporting Bugs

When reporting bugs, please include:

1. **Clear title** - Brief description of the issue
2. **Environment**:
   - Go version (`go version`)
   - Windows version
   - Library version
3. **Steps to reproduce**:
   - Minimal code example
   - Exact steps to trigger the bug
4. **Expected behavior** - What should happen
5. **Actual behavior** - What actually happens
6. **Error messages** - Complete error output
7. **Additional context** - Screenshots, logs, etc.

### Bug Report Template

```markdown
**Environment**
- Go version:
- Windows version:
- Library version:

**Description**
Clear description of the bug

**Steps to Reproduce**
1. Step one
2. Step two
3. ...

**Expected Behavior**
What should happen

**Actual Behavior**
What actually happens

**Error Messages**
```
Paste error messages here
```

**Additional Context**
Any other relevant information
```

## Suggesting Features

We welcome feature suggestions! When proposing a new feature:

1. **Check existing issues** - Ensure it hasn't been suggested already
2. **Describe the feature** - Clear explanation of what you want
3. **Provide use cases** - Why is this feature needed?
4. **Example API** - How would users interact with this feature?
5. **Implementation ideas** - Any thoughts on how to implement it?

### Feature Request Template

```markdown
**Feature Description**
Clear description of the proposed feature

**Use Cases**
- Use case 1
- Use case 2

**Proposed API**
```go
// Example of how the feature might be used
```

**Benefits**
Why this feature would be valuable

**Possible Implementation**
Ideas on how to implement (if any)
```

## Contact Information

- **GitHub Issues**: [https://github.com/Ricemug/wineventlog/issues](https://github.com/Ricemug/wineventlog/issues)
- **GitHub Discussions**: For questions and general discussions
- **Documentation**: [https://pkg.go.dev/github.com/Ricemug/wineventlog](https://pkg.go.dev/github.com/Ricemug/wineventlog)

## Resources

- [Go Documentation](https://golang.org/doc/)
- [Effective Go](https://golang.org/doc/effective_go)
- [Windows Event Log API](https://docs.microsoft.com/en-us/windows/win32/wes/windows-event-log)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

## License

By contributing to this project, you agree that your contributions will be licensed under the MIT License.

---

## Donate

If you find this project helpful, consider supporting its development:

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/ivanh0906)
