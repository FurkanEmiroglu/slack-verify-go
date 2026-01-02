# Contributing to slack-verify-go

Thank you for your interest in contributing to slack-verify-go! We welcome contributions from the community.

## How to Contribute

### Reporting Bugs

If you find a bug, please open an issue with:
- A clear, descriptive title
- Steps to reproduce the issue
- Expected behavior
- Actual behavior
- Your Go version and operating system

### Suggesting Enhancements

We welcome suggestions for enhancements! Please open an issue with:
- A clear description of the enhancement
- Why this enhancement would be useful
- Any potential implementation approaches you've considered

### Pull Requests

1. **Fork the repository** and create your branch from `main`

2. **Make your changes**
   - Write clear, concise commit messages
   - Follow the existing code style
   - Add tests for new functionality
   - Update documentation as needed

3. **Ensure tests pass**
   ```bash
   go test -v -race ./...
   ```

4. **Run linters**
   ```bash
   golangci-lint run
   ```

5. **Submit your pull request**
   - Provide a clear description of the changes
   - Reference any related issues
   - Ensure CI checks pass

## Development Setup

1. Clone the repository:
   ```bash
   git clone https://github.com/FurkanEmiroglu/slack-verify-go.git
   cd slack-verify-go
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Run tests:
   ```bash
   go test -v ./...
   ```

4. Run linter:
   ```bash
   golangci-lint run
   ```

## Code Style

- Follow standard Go conventions and idioms
- Use `gofmt` to format your code
- Write clear, self-documenting code
- Add comments for exported functions and types
- Keep functions small and focused

## Testing

- Write unit tests for new functionality
- Maintain or improve code coverage
- Test edge cases and error conditions
- Use table-driven tests where appropriate

## Documentation

- Update README.md if you change functionality
- Add godoc comments for exported types and functions
- Include examples in documentation where helpful
- Update CHANGELOG.md (if applicable)

## Commit Messages

- Use the present tense ("Add feature" not "Added feature")
- Use the imperative mood ("Move cursor to..." not "Moves cursor to...")
- Limit the first line to 72 characters or less
- Reference issues and pull requests after the first line

Example:
```
Add custom tolerance for timestamp validation

- Implement IsSignatureVerifiedWithTolerance function
- Add tests for custom tolerance scenarios
- Update README with usage examples

Fixes #123
```

## Code of Conduct

### Our Pledge

We are committed to providing a welcoming and inclusive environment for all contributors.

### Our Standards

- Be respectful and considerate
- Welcome newcomers and help them get started
- Accept constructive criticism gracefully
- Focus on what is best for the community
- Show empathy towards other community members

### Unacceptable Behavior

- Harassment, discrimination, or offensive comments
- Trolling or insulting/derogatory comments
- Publishing others' private information
- Other conduct which could reasonably be considered inappropriate

## Questions?

Feel free to open an issue with your question, or reach out to the maintainers.

## License

By contributing to slack-verify-go, you agree that your contributions will be licensed under the MIT License.
