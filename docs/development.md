# Rulefy Development Guide

## Table of Contents

1. [Setup](#setup)
2. [Project Structure](#project-structure)
3. [Development Workflow](#development-workflow)
4. [Code Style](#code-style)
5. [Testing](#testing)
6. [Adding Features](#adding-features)
7. [Release Process](#release-process)
8. [Debugging](#debugging)

---

## Setup

### Prerequisites

- **Go 1.21 or higher**: [Download](https://go.dev/dl/)
- **Git**: Version control
- **Make**: Build automation (optional)
- **golangci-lint**: Code linting
- **Anthropic API key**: For testing LLM features

### Clone and Build

```bash
# Clone repository
git clone https://github.com/niklub/rulefy
cd rulefy

# Install dependencies
go mod download

# Build
go build ./cmd/rulefy

# Verify
./rulefy version
```

### IDE Setup

#### VS Code

Install extensions:
- **Go** (golang.go)
- **Go Test Explorer** (premparihar.gotestexplorer)

Settings (`.vscode/settings.json`):
```json
{
  "go.useLanguageServer": true,
  "go.lintTool": "golangci-lint",
  "go.lintOnSave": "package",
  "editor.formatOnSave": true,
  "go.formatTool": "goimports"
}
```

#### GoLand/IntelliJ

- Enable Go Modules integration
- Configure file watchers for gofmt/goimports
- Enable golangci-lint inspections

### Environment Setup

```bash
# API keys (for testing)
export ANTHROPIC_API_KEY="your-test-key"

# Optional: custom paths
export RULEFY_OUTPUT_DIR="./test-output"
export RULEFY_LOG_LEVEL="debug"
```

---

## Project Structure

```
rulefy/
├── cmd/
│   └── rulefy/              # CLI entrypoint
│       ├── main.go          # Main function, root command
│       ├── commands.go      # Command definitions
│       ├── container.go     # Dependency injection
│       └── options.go       # Option parsers
│
├── internal/
│   ├── config/              # Configuration management
│   │   ├── config.go
│   │   └── config_test.go
│   │
│   ├── domain/              # Domain models and interfaces
│   │   ├── models.go        # Core domain types
│   │   └── repository.go   # Repository interfaces
│   │
│   ├── handler/             # Command handlers
│   │   ├── generate_handler.go
│   │   ├── categorize_handler.go
│   │   ├── install_handler.go
│   │   ├── prompt_handler.go
│   │   ├── specs_handler.go
│   │   ├── review_handler.go
│   │   ├── context.go       # Handler context
│   │   └── *_test.go
│   │
│   ├── service/             # Business logic services
│   │   ├── analysis/        # Analysis services
│   │   │   ├── tokenizer.go
│   │   │   ├── chunker.go
│   │   │   ├── insight_extractor.go
│   │   │   └── clustering.go
│   │   ├── aggregation/     # Aggregation services
│   │   ├── llm/             # LLM services
│   │   ├── targeting/       # Targeting services
│   │   └── install/         # Installation services
│   │
│   ├── repository/          # Data persistence
│   │   ├── cache/           # Caching layer
│   │   └── filesystem/      # Filesystem repositories
│   │
│   └── middleware/          # Cross-cutting concerns
│
├── pkg/                     # Public packages (if any)
│
├── test/                    # Integration and E2E tests
│   ├── integration/         # Integration tests
│   ├── fixtures/            # Test fixtures
│   └── golden/              # Golden files
│
├── docs/                    # Documentation
│   ├── user-guide.md
│   ├── api-reference.md
│   ├── architecture.md
│   ├── development.md       # This file
│   └── migration-from-typescript.md
│
├── examples/                # Usage examples
│
├── scripts/                 # Build and utility scripts
│
├── .golangci.yml            # Linter configuration
├── Makefile                 # Build automation
├── go.mod                   # Go module definition
├── go.sum                   # Dependency checksums
└── README.md                # Project overview
```

### Module Organization

**Clean Architecture Layers**:
```
domain ← service ← handler ← cmd
   ↑
   └── repository
```

Dependencies always point **inward** toward domain.

---

## Development Workflow

### Daily Development

```bash
# 1. Pull latest changes
git pull origin main

# 2. Create feature branch
git checkout -b feature/my-feature

# 3. Make changes
# ... edit files ...

# 4. Run tests
go test ./...

# 5. Run linter
golangci-lint run

# 6. Build
go build ./cmd/rulefy

# 7. Test manually
./rulefy --help

# 8. Commit
git add .
git commit -m "feat: add my feature"

# 9. Push
git push origin feature/my-feature

# 10. Create PR
gh pr create
```

### Running Tests

```bash
# All tests
go test ./...

# With coverage
go test -cover ./...

# Specific package
go test ./internal/service/analysis/...

# Integration tests
go test -tags=integration ./test/integration/...

# Verbose output
go test -v ./...

# Race detection
go test -race ./...
```

### Running Linter

```bash
# Run all linters
golangci-lint run

# Auto-fix issues
golangci-lint run --fix

# Specific linters
golangci-lint run --disable-all --enable=gofmt,govet
```

### Building

```bash
# Development build
go build ./cmd/rulefy

# Production build with version info
go build -ldflags="-X main.version=v1.0.0 -X main.commit=$(git rev-parse HEAD) -X main.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" ./cmd/rulefy

# Cross-compile for different platforms
GOOS=linux GOARCH=amd64 go build -o rulefy-linux-amd64 ./cmd/rulefy
GOOS=darwin GOARCH=arm64 go build -o rulefy-darwin-arm64 ./cmd/rulefy
GOOS=windows GOARCH=amd64 go build -o rulefy-windows-amd64.exe ./cmd/rulefy
```

---

## Code Style

### Go Conventions

Follow the [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md).

**Key principles**:

1. **Use gofmt and goimports**
   ```bash
   gofmt -s -w .
   goimports -w .
   ```

2. **Short, focused functions**
   - Typically 10-30 lines
   - Single responsibility
   - Clear inputs and outputs

3. **Descriptive names**
   ```go
   // Good
   func extractInsightsFromChunk(ctx context.Context, chunk Chunk) (*ChunkInsight, error)

   // Bad
   func process(ctx context.Context, c Chunk) (*ChunkInsight, error)
   ```

4. **Explicit error handling**
   ```go
   // Good
   user, err := repo.FindByID(ctx, userID)
   if err != nil {
       return nil, fmt.Errorf("fetching user %s: %w", userID, err)
   }

   // Bad
   user, _ := repo.FindByID(ctx, userID)
   ```

5. **Interface-driven design**
   ```go
   // Define interfaces in the package that uses them
   type ChunkRepository interface {
       Save(ctx context.Context, runID string, insights []ChunkInsight) error
   }

   // Accept interfaces, return concrete types
   func NewMyService(repo ChunkRepository) *MyService {
       return &MyService{repo: repo}
   }
   ```

### Error Handling

**Wrapping errors**:
```go
// Add context to errors
if err != nil {
    return fmt.Errorf("processing chunk %s: %w", chunkID, err)
}
```

**Custom errors**:
```go
// For domain errors
var ErrNotFound = errors.New("not found")

// Check errors
if errors.Is(err, ErrNotFound) {
    // Handle not found
}
```

### Context Usage

**Always accept context as first parameter**:
```go
func ProcessData(ctx context.Context, data Data) error {
    // Check for cancellation
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
    }

    // Use context for I/O operations
    result, err := repo.Load(ctx, id)
    // ...
}
```

**Propagate context through all layers**:
```go
// Handler
func (h *MyHandler) Execute(ctx HandlerContext, opts Options) error {
    return h.service.Process(ctx.Context, data)
}

// Service
func (s *MyService) Process(ctx context.Context, data Data) error {
    return s.repo.Save(ctx, data)
}

// Repository
func (r *MyRepo) Save(ctx context.Context, data Data) error {
    // Use ctx for I/O
}
```

### Dependency Injection

**Constructor injection**:
```go
// Service with dependencies
type MyService struct {
    repo       MyRepository
    llmClient  LLMClient
    tokenizer  Tokenizer
}

// Constructor
func NewMyService(repo MyRepository, llmClient LLMClient, tokenizer Tokenizer) *MyService {
    return &MyService{
        repo:      repo,
        llmClient: llmClient,
        tokenizer: tokenizer,
    }
}
```

**No global state**:
```go
// Bad
var globalRepo MyRepository

// Good
type MyService struct {
    repo MyRepository
}
```

---

## Testing

### Unit Tests

**Table-driven tests**:
```go
func TestExtractInsights(t *testing.T) {
    tests := []struct {
        name    string
        chunk   Chunk
        want    *ChunkInsight
        wantErr bool
    }{
        {
            name:    "valid chunk",
            chunk:   validChunk,
            want:    expectedInsight,
            wantErr: false,
        },
        {
            name:    "empty chunk",
            chunk:   emptyChunk,
            want:    nil,
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel() // Run tests in parallel

            extractor := NewInsightExtractor()
            got, err := extractor.Extract(context.Background(), tt.chunk, nil)

            if (err != nil) != tt.wantErr {
                t.Errorf("Extract() error = %v, wantErr %v", err, tt.wantErr)
                return
            }

            if !reflect.DeepEqual(got, tt.want) {
                t.Errorf("Extract() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

**Mock dependencies**:
```go
// Mock repository
type mockChunkRepository struct {
    saveFunc func(ctx context.Context, runID string, insights []ChunkInsight) error
    loadFunc func(ctx context.Context, runID string) ([]ChunkInsight, error)
}

func (m *mockChunkRepository) Save(ctx context.Context, runID string, insights []ChunkInsight) error {
    if m.saveFunc != nil {
        return m.saveFunc(ctx, runID, insights)
    }
    return nil
}

// Use in tests
func TestMyService(t *testing.T) {
    mockRepo := &mockChunkRepository{
        saveFunc: func(ctx context.Context, runID string, insights []ChunkInsight) error {
            return nil // Or return specific error
        },
    }

    service := NewMyService(mockRepo)
    // Test service...
}
```

### Integration Tests

**Separate with build tags**:
```go
// +build integration

package integration

import "testing"

func TestFullPipeline(t *testing.T) {
    // Integration test...
}
```

**Run integration tests**:
```bash
go test -tags=integration ./test/integration/...
```

**Golden files**:
```go
func TestGenerateOutput(t *testing.T) {
    result := generateRules(input)

    // Compare with golden file
    goldenPath := filepath.Join("testdata", "expected.md")
    if *update {
        // Update golden file
        os.WriteFile(goldenPath, []byte(result), 0644)
    }

    expected, _ := os.ReadFile(goldenPath)
    if result != string(expected) {
        t.Errorf("Output differs from golden file")
    }
}
```

### Benchmarks

```go
func BenchmarkTokenCount(b *testing.B) {
    tokenizer := NewTokenCounter()
    text := loadLargeText()

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = tokenizer.Count(context.Background(), text)
    }
}

// Run benchmarks
// go test -bench=. -benchmem
```

---

## Adding Features

### Adding a New Command

**Example: Adding a `validate` command**

1. **Define command in `cmd/rulefy/commands.go`**:
```go
func newValidateCommand(container *Container) *cobra.Command {
    cmd := &cobra.Command{
        Use:   "validate [path]",
        Short: "Validate generated rules",
        Long:  "Checks generated rules for quality and consistency",
        Args:  cobra.MaximumNArgs(1),
        Example: `  # Validate latest run
  rulefy validate

  # Validate specific run
  rulefy validate --run-id run-2025-11-14`,
        RunE: func(cmd *cobra.Command, args []string) error {
            opts, err := parseValidateOptions(cmd, args)
            if err != nil {
                return err
            }

            container, err := initializeContainer()
            if err != nil {
                return err
            }
            defer container.Close()

            h := handler.NewValidateHandler(
                container.CategoryRepo,
                container.ValidatorService,
            )

            verbose, _ := cmd.Flags().GetBool("verbose")
            hctx := handler.NewHandlerContext(cmd.Context(), container.Config, verbose)

            return h.Execute(hctx, opts)
        },
    }

    // Flags
    cmd.Flags().String("run-id", "", "Run ID to validate (default: latest)")
    cmd.Flags().Bool("strict", false, "Enable strict validation")

    return cmd
}
```

2. **Create handler in `internal/handler/validate_handler.go`**:
```go
package handler

import "context"

type ValidateHandler struct {
    categoryRepo      CategoryRepository
    validatorService  ValidatorService
}

type ValidateOptions struct {
    RunID  string
    Strict bool
}

func NewValidateHandler(categoryRepo CategoryRepository, validator ValidatorService) *ValidateHandler {
    return &ValidateHandler{
        categoryRepo:     categoryRepo,
        validatorService: validator,
    }
}

func (h *ValidateHandler) Execute(ctx HandlerContext, opts ValidateOptions) error {
    // Implementation
    runID := opts.RunID
    if runID == "" {
        // Get latest run
    }

    // Load rules
    manifest, err := h.categoryRepo.LoadManifest(ctx.Context, runID)
    if err != nil {
        return fmt.Errorf("loading manifest: %w", err)
    }

    // Validate
    results, err := h.validatorService.Validate(ctx.Context, manifest, opts.Strict)
    if err != nil {
        return err
    }

    // Report results
    for _, result := range results {
        fmt.Fprintf(ctx.Out, "[%s] %s: %s\n", result.Level, result.Rule, result.Message)
    }

    return nil
}
```

3. **Create service in `internal/service/validation/validator.go`**:
```go
package validation

type ValidatorService interface {
    Validate(ctx context.Context, manifest *CategoryManifest, strict bool) ([]ValidationResult, error)
}

type validatorService struct {
    // Dependencies
}

func NewValidatorService() ValidatorService {
    return &validatorService{}
}

func (s *validatorService) Validate(ctx context.Context, manifest *CategoryManifest, strict bool) ([]ValidationResult, error) {
    // Validation logic
}
```

4. **Add to container in `cmd/rulefy/container.go`**:
```go
validatorService := validation.NewValidatorService()
container.ValidatorService = validatorService
```

5. **Add to root command in `cmd/rulefy/main.go`**:
```go
rootCmd.AddCommand(newValidateCommand(containerPlaceholder))
```

6. **Add tests**:
```go
// internal/handler/validate_handler_test.go
func TestValidateHandler_Execute(t *testing.T) {
    // Test implementation
}

// internal/service/validation/validator_test.go
func TestValidatorService_Validate(t *testing.T) {
    // Test implementation
}
```

---

### Adding a New Service

1. **Define interface in domain**:
```go
// internal/domain/service.go
type MyNewService interface {
    Process(ctx context.Context, input Input) (*Output, error)
}
```

2. **Implement service**:
```go
// internal/service/mynew/service.go
package mynew

type service struct {
    dependency1 Dependency1
    dependency2 Dependency2
}

func NewService(dep1 Dependency1, dep2 Dependency2) MyNewService {
    return &service{
        dependency1: dep1,
        dependency2: dep2,
    }
}

func (s *service) Process(ctx context.Context, input Input) (*Output, error) {
    // Implementation
}
```

3. **Add tests**:
```go
// internal/service/mynew/service_test.go
func TestService_Process(t *testing.T) {
    // Test with mocked dependencies
}
```

---

## Release Process

### Versioning

Follow [Semantic Versioning](https://semver.org/):
- **MAJOR**: Breaking changes
- **MINOR**: New features (backward compatible)
- **PATCH**: Bug fixes

### Creating a Release

1. **Update CHANGELOG.md**:
```markdown
## [1.2.0] - 2025-11-15

### Added
- New validate command for rule quality checking
- Support for custom validation rules

### Changed
- Improved error messages in install command
- Updated default chunk size to 100K tokens

### Fixed
- Fixed crash when no rules found
- Corrected token counting for multi-byte characters
```

2. **Update version**:
```bash
# In cmd/rulefy/main.go (during build)
go build -ldflags="-X main.version=v1.2.0" ./cmd/rulefy
```

3. **Tag release**:
```bash
git tag -a v1.2.0 -m "Release v1.2.0"
git push origin v1.2.0
```

4. **Build binaries**:
```bash
# Linux
GOOS=linux GOARCH=amd64 go build -ldflags="-X main.version=v1.2.0" -o dist/rulefy-linux-amd64 ./cmd/rulefy

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -ldflags="-X main.version=v1.2.0" -o dist/rulefy-darwin-amd64 ./cmd/rulefy

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -ldflags="-X main.version=v1.2.0" -o dist/rulefy-darwin-arm64 ./cmd/rulefy

# Windows
GOOS=windows GOARCH=amd64 go build -ldflags="-X main.version=v1.2.0" -o dist/rulefy-windows-amd64.exe ./cmd/rulefy
```

5. **Create GitHub release** with binaries

---

## Debugging

### Enabling Debug Logging

```bash
# Set log level
export RULEFY_LOG_LEVEL=debug

# Or use flag
rulefy generate --log-level debug
```

### Using Debugger

**VS Code** (`.vscode/launch.json`):
```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug Rulefy",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}/cmd/rulefy",
      "args": ["generate", "."],
      "env": {
        "ANTHROPIC_API_KEY": "your-key",
        "RULEFY_LOG_LEVEL": "debug"
      }
    }
  ]
}
```

**Delve** (command line):
```bash
dlv debug ./cmd/rulefy -- generate .
```

### Profiling

**CPU profiling**:
```bash
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof
```

**Memory profiling**:
```bash
go test -memprofile=mem.prof -bench=.
go tool pprof mem.prof
```

**Live profiling**:
```go
import _ "net/http/pprof"

func main() {
    go func() {
        log.Println(http.ListenAndServe("localhost:6060", nil))
    }()
    // ... rest of main
}

// Access at http://localhost:6060/debug/pprof/
```

---

## Contributing

### Pull Request Process

1. **Fork and branch**:
```bash
git checkout -b feature/my-feature
```

2. **Make changes**:
   - Follow code style guide
   - Add tests for new code
   - Update documentation

3. **Test**:
```bash
go test ./...
golangci-lint run
```

4. **Commit**:
```bash
git commit -m "feat: add my feature"
```

Follow [Conventional Commits](https://www.conventionalcommits.org/).

5. **Push and create PR**:
```bash
git push origin feature/my-feature
gh pr create
```

6. **Code review**:
   - Address review comments
   - Keep PR focused and small
   - Squash commits if needed

### Commit Message Format

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Types**:
- **feat**: New feature
- **fix**: Bug fix
- **docs**: Documentation
- **style**: Formatting
- **refactor**: Code restructuring
- **test**: Adding tests
- **chore**: Maintenance

**Examples**:
```
feat(cli): add validate command

Add new validate command for checking rule quality.
Includes strict mode for enhanced validation.

Closes #123
```

---

## Resources

- [Effective Go](https://go.dev/doc/effective_go)
- [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Go Testing](https://go.dev/doc/tutorial/add-a-test)
