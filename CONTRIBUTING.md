# Contributing to pomox

Thank you for your interest in contributing to pomox!

## Getting Started

1. **Fork the repository** on GitHub

2. **Clone your fork:**

   ```bash
   git clone https://github.com/YOUR_USERNAME/pomox.git
   cd pomox
   ```

3. **Add the upstream remote:**

   ```bash
   git remote add upstream https://github.com/AmanDhally/pomox.git
   ```

4. **Install dependencies:**

   ```bash
   go mod download
   ```

5. **Build the project:**

   ```bash
   go build -o pomox .
   ```

6. **Run the application:**

   ```bash
   ./pomox
   ```

## Project Structure

```
pomox/
├── .github/
│   ├── assets/          # Screenshots and demo assets
│   └── workflows/       # GitHub Actions (build.yml, release.yml)
├── actions/             # Post-action runner (notifications, sound, commands)
├── cmd/                 # CLI commands (Cobra)
│   ├── root.go          # Root command (pomox work session)
│   ├── break.go         # Break sub-command
│   ├── stats.go         # Stats sub-command
│   └── runner.go        # Shared task runner
├── config/              # Config loading (Viper), defaults, schema
├── db/                  # SQLite session storage (sqlx)
├── ui/                  # Bubble Tea TUI
│   ├── ascii/           # ASCII art font rendering
│   ├── colors/          # Color palette
│   ├── confirm/         # End-of-session confirmation dialog
│   ├── stats/           # Statistics TUI
│   │   └── components/  # Bar chart, stacked chart, heatmap, streak, ratio
│   └── summary/         # Session summary (printed on exit)
└── pomox.go             # main()
```

## Development Workflow

### Creating a Feature Branch

```bash
# Update your local main branch
git switch main
git pull upstream main

# Create a new feature branch
git switch -c feature/your-feature-name
```

### Building and Running

```bash
# Build the project
go build -o pomox .

# Run directly
go run .

# Run with debug logging
DEBUG=1 go run .
```

### Quality Checks

Before committing, run all checks:

```bash
go fmt ./...    # format
go vet ./...    # static analysis
go test ./...   # tests
go mod tidy     # tidy dependencies
```

## Code Style

- Follow standard Go conventions and [Effective Go](https://go.dev/doc/effective_go)
- Use `gofmt` for formatting (`go fmt ./...`)
- Run `go vet ./...` to catch common mistakes
- Always check and handle errors explicitly
- No comments unless the **why** is non-obvious

## Testing

Place tests in `*_test.go` files alongside the code they test. Use table-driven tests and `TestMain` to suppress logging:

```go
func TestMain(m *testing.M) {
    log.SetOutput(io.Discard)
    os.Exit(m.Run())
}
```

```bash
go test ./...          # all packages
go test ./config/...   # specific package
```

## Commit Messages

Use [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <description>
```

| Type | When to use |
|------|-------------|
| `feat` | New feature |
| `fix` | Bug fix |
| `docs` | Documentation only |
| `refactor` | Code change, no behaviour change |
| `test` | Adding or updating tests |
| `chore` | Dependencies, build config |
| `ci` | CI/CD changes |

## Pull Requests

1. Run all quality checks
2. Update documentation if behaviour changed
3. Rebase on latest main:

   ```bash
   git fetch upstream
   git rebase upstream/main
   ```

4. Push and open a PR against `AmanDhally/pomox:main`
5. Fill in what changed, why, and how to test it

## Release Process

Releases are automated via GoReleaser when a version tag is pushed:

```bash
git tag v1.2.3
git push origin v1.2.3
```

The `release.yml` workflow runs GoReleaser and publishes binaries to the GitHub releases page.

## License

By contributing to pomox, you agree your contributions will be licensed under the MIT License.
