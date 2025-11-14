# Integration Tests

Comprehensive integration tests for the Rulefy Go backend migration.

## Overview

These tests verify end-to-end functionality of all CLI commands with real file I/O, ensuring TypeScript parity and validating the complete pipeline.

## Structure

```
test/integration/
├── main_test.go           - Test infrastructure and helpers
├── generate_test.go       - Generate command integration tests
├── aggregate_test.go      - Aggregate command integration tests
├── categorize_test.go     - Categorize command integration tests (future)
├── install_test.go        - Install command integration tests
├── specs_test.go          - Specs command integration tests
├── review_test.go         - Review command integration tests (future)
├── testdata/
│   ├── fixtures/          - Input test data
│   │   ├── .cursorrules   - Sample existing rules
│   │   └── repomix.txt    - Sample repomix output
│   └── golden/            - Expected output files
│       ├── generate/
│       ├── install/
│       ├── specs/
│       └── aggregate/
└── README.md              - This file
```

## Running Tests

### All Integration Tests

```bash
go test -v -tags=integration ./test/integration/...
```

### Specific Test File

```bash
go test -v -tags=integration ./test/integration/generate_test.go
```

### Short Mode (Fast Tests Only)

```bash
go test -v -tags=integration -short ./test/integration/...
```

### With Coverage

```bash
go test -v -tags=integration -cover -coverprofile=coverage.out ./test/integration/...
go tool cover -html=coverage.out
```

## Test Categories

### Generate Command Tests (`generate_test.go`)

Tests the complete generation pipeline:

1. **TestGenerateCommand_BasicFlow** - Full pipeline with dry-run
2. **TestGenerateCommand_NoChunks** - Skip chunking phase
3. **TestGenerateCommand_CustomThresholds** - Custom clustering thresholds
4. **TestGenerateCommand_DryRun** - Dry-run mode validation
5. **TestGenerateCommand_SummaryOnly** - Stop before categorization

### Install Command Tests (`install_test.go`)

Tests rule installation with various strategies:

1. **TestInstallCommand_Merge** - Merge with existing .cursorrules
2. **TestInstallCommand_Replace** - Complete replacement strategy
3. **TestInstallCommand_Backup** - Backup creation and validation
4. **TestInstallCommand_CharterOnly** - Install only charter
5. **TestInstallCommand_DryRun** - Dry-run mode validation

### Specs Command Tests (`specs_test.go`)

Tests specification manifest management:

1. **TestSpecsCommand_InitAddList** - Initialize, add, and list workflow
2. **TestSpecsCommand_Show** - Display specific segment
3. **TestSpecsCommand_Validate** - Manifest validation
4. **TestSpecsCommand_AddWithFile** - Add segment from file
5. **TestSpecsCommand_ForceOverwrite** - Force update existing segment

### Aggregate Command Tests (`aggregate_test.go`)

Tests insight aggregation:

1. **TestAggregateCommand_ExistingRun** - Aggregate specific run
2. **TestAggregateCommand_LatestRun** - Use latest run automatically
3. **TestAggregateCommand_CustomThresholds** - Custom clustering parameters
4. **TestAggregateCommand_SummaryOnly** - Summary-only mode

## Test Infrastructure

### Environment Setup (`testEnv`)

Each test gets a clean, isolated environment:

- Temporary directories for runs, output, cursor config
- Test configuration with mock API keys
- Automatic cleanup on test completion

```go
env := newTestEnv(t)
defer env.cleanup()
```

### Helper Functions

**File Operations:**
- `fileExists(path)` - Check if file exists
- `readFile(t, path)` - Read file content
- `writeFile(t, path, content)` - Write file content
- `copyFixture(src, dest)` - Copy test fixture

**Test Data:**
- `createSampleRepo()` - Create minimal test repository
- `createMockRun(t, env)` - Create mock run directory
- `createMockRunWithChunks(t, env)` - Create run with chunk insights

**Golden Files:**
- `compareGoldenFile(t, actual, goldenPath)` - Compare with expected output
- `compareGoldenJSON(t, actual, goldenPath)` - Compare JSON structures

### Golden Files

Golden files contain expected outputs for regression testing. They are automatically normalized to handle:

- **Timestamps** - Replaced with `TIMESTAMP` placeholder
- **Run IDs** - Replaced with `RUN_ID` placeholder
- **Line endings** - Normalized to `\n`
- **Trailing whitespace** - Removed

#### Updating Golden Files

When you intentionally change output format:

```bash
UPDATE_GOLDEN=true go test -tags=integration ./test/integration/...
```

This updates all golden files to match current output.

## CI/CD Integration

Integration tests run automatically on every push and pull request via GitHub Actions.

See `.github/workflows/integration.yml` for configuration.

### Local Pre-commit Validation

Run before committing:

```bash
# Quick validation
go test -tags=integration -short ./test/integration/...

# Full validation
go test -tags=integration ./test/integration/...
```

## Mocking Strategy

### External Dependencies

**Anthropic API:**
- Tests use dummy API key: `test-api-key-12345`
- Most tests run in dry-run mode to avoid actual API calls
- Mock responses used where needed

**File System:**
- All file operations use temporary directories
- Cleaned up automatically after tests
- No pollution of working directory

**Repomix:**
- Uses fixture file `testdata/fixtures/repomix.txt`
- No external process invocation

## Writing New Tests

### Basic Test Template

```go
func TestNewCommand_Scenario(t *testing.T) {
    if testing.Short() && *shortTests {
        t.Skip("Skipping integration test in short mode")
    }

    env := newTestEnv(t)
    defer env.cleanup()

    // Setup
    // ...

    // Initialize container
    c := container.New(env.config)
    handler := c.SomeHandler()

    // Create context
    hctx := handler.NewHandlerContext(context.Background(), env.config, true)

    // Execute command
    opts := handler.SomeOptions{
        // ...
    }

    err := handler.Execute(hctx, opts)
    if err != nil {
        t.Fatalf("command failed: %v", err)
    }

    // Verify results
    // ...
}
```

### Best Practices

1. **Use table-driven tests** for multiple scenarios
2. **Run in parallel** when tests are independent (`t.Parallel()`)
3. **Use sub-tests** for related scenarios (`t.Run()`)
4. **Always defer cleanup** to prevent resource leaks
5. **Verify both success and error paths**
6. **Test boundary conditions** (empty input, large input, etc.)
7. **Use descriptive names** that explain what is being tested

## Troubleshooting

### Tests Fail Locally

1. **Clean build artifacts:**
   ```bash
   go clean -testcache
   ```

2. **Check file permissions:**
   ```bash
   ls -la test/integration/testdata/
   ```

3. **Verify fixtures exist:**
   ```bash
   find test/integration/testdata/fixtures -type f
   ```

### Tests Pass Locally but Fail in CI

1. **Check for hardcoded paths** (use `filepath.Join`)
2. **Verify fixture files are committed** to git
3. **Check for timing dependencies** (use timeouts)
4. **Review OS-specific code** (path separators, etc.)

### Golden File Mismatches

1. **Review the diff** to understand what changed
2. **If intentional:** Update golden files with `UPDATE_GOLDEN=true`
3. **If unintentional:** Fix the code to match expected output

## Performance

Integration tests are slower than unit tests due to:

- File I/O operations
- Full pipeline execution
- Mock data setup and teardown

**Typical execution times:**
- Short mode: ~2-5 seconds
- Full suite: ~10-30 seconds
- With API calls: ~60-120 seconds (when not in dry-run)

## Coverage Goals

- **Overall integration coverage:** >70%
- **Critical paths:** 100% (generate, install, specs)
- **Error handling:** >80%
- **Edge cases:** >60%

## Future Enhancements

- [ ] Add categorize command integration tests
- [ ] Add review command integration tests
- [ ] Add charter command integration tests
- [ ] Add prompt command integration tests
- [ ] Add performance benchmarks
- [ ] Add stress tests for concurrent operations
- [ ] Add fuzzing tests for input validation
- [ ] Add API contract tests

## Contact

For questions about integration tests, see:
- Week 14 implementation plan
- Handler documentation in `internal/handler/`
- DI container in `internal/container/`
