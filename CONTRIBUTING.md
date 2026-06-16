# CONTRIBUTING

Thank you for contributing to the Go User API project! Here are some guidelines to follow.

## Code Style

We follow Go's standard conventions:

- Use `gofmt` to format code
- Use clear, descriptive variable names
- Add comments for exported functions
- Keep functions small and focused

## Running Code Quality Checks

```bash
# Format code
make format

# Run linter
make lint

# Run tests
make test
```

## Testing

- Write unit tests for business logic
- Use table-driven tests for multiple scenarios
- Aim for >80% code coverage
- Test edge cases

Example test structure:

```go
func TestFunction(t *testing.T) {
    tests := []struct {
        name     string
        input    interface{}
        expected interface{}
    }{
        {
            name:     "test case 1",
            input:    value1,
            expected: expected1,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Function(tt.input)
            if result != tt.expected {
                t.Errorf("got %v, want %v", result, tt.expected)
            }
        })
    }
}
```

## Commit Messages

Use clear, descriptive commit messages:

- Good: "Add pagination support to GET /users endpoint"
- Bad: "Fix stuff"

## Pull Request Process

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/your-feature`
3. Make changes and commit with clear messages
4. Run all tests and linter: `make test && make lint`
5. Push to your fork and create a pull request

## Architecture Guidelines

- **Handler**: Handle HTTP requests/responses
- **Service**: Business logic and validation
- **Repository**: Data access layer
- **Models**: Data structures and DTOs

## Error Handling

Always check for errors and log them:

```go
if err != nil {
    logger.Error("operation failed", zap.Error(err))
    return err
}
```

## Logging

Use structured logging with Zap:

```go
logger.Info("user created", zap.Int32("user_id", user.ID))
logger.Error("database error", zap.Error(err))
```

## Code Review

All pull requests will be reviewed for:
- Code quality and style
- Test coverage
- Documentation
- Performance implications

## Questions?

Feel free to open an issue for questions or discussions.

---

**Thank you for contributing!**
