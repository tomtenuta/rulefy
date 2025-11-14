# Integration Test Suite

This directory contains integration tests for the Rulefy CLI, including comprehensive parity testing between Go and TypeScript implementations.

## Test Files

### `parity_test.go`
Comprehensive test suite comparing Go binary and TypeScript CLI outputs.

**Coverage:**
- 47 test cases across 12 test categories
- All 8 core commands: `generate`, `categorize`, `aggregate`, `charter`, `install`, `review`, `specs`, `prompt`
- Help output comparison
- Version information
- Flag validation
- Exit code verification
- Error message consistency

**Key Features:**
- Intelligent output normalization (paths, timestamps, whitespace)
- Parallel test execution
- Platform-independent binary detection
- Detailed failure reporting with line-by-line diffs

## Quick Start

### Prerequisites
```bash
# Build TypeScript CLI
npm run build

# Build Go binary (if not already built)
make build
```

### Run All Parity Tests
```bash
cd test/integration
go test -v parity_test.go
```

### Run Specific Tests
```bash
# Test specific command help
go test -v parity_test.go -run TestParityCommandHelp/generate

# Test version handling
go test -v parity_test.go -run TestParityVersion

# Test exit codes
go test -v parity_test.go -run TestParityExitCodeSuccess
```

## Test Results

Current Status: **39/47 tests passing (83%)**

### Known Issues

1. **Version Command** - TypeScript treats "version" as repo path
2. **Review Command Help** - Different descriptions and flags
3. **Specs Command Help** - Minor formatting differences

See [PARITY_TEST_REPORT.md](/Users/tomtenuta/Code/rulefy/PARITY_TEST_REPORT.md) for detailed analysis.

## Test Structure

### Helper Functions

```go
// Execute Go binary
runGoBinary(t, "command", "--flag")

// Execute TypeScript CLI
runTypeScriptCLI(t, "command", "--flag")

// Normalize output for comparison
normalizeOutput(output)

// Detect platform-specific binary
detectGoBinary(rootDir)
```

### Example Test

```go
func TestParityCommandHelp(t *testing.T) {
    for _, cmd := range commands {
        t.Run(cmd, func(t *testing.T) {
            t.Parallel()

            goResult := runGoBinary(t, cmd, "--help")
            tsResult := runTypeScriptCLI(t, cmd, "--help")

            assert.Equal(t, 0, goResult.ExitCode)
            assert.Equal(t, 0, tsResult.ExitCode)
            
            goOutput := normalizeOutput(goResult.Stdout)
            tsOutput := normalizeOutput(tsResult.Stdout)
            
            assert.Equal(t, goOutput, tsOutput)
        })
    }
}
```

## Output Normalization

The test suite normalizes outputs to ignore acceptable differences:

1. **Paths:** `/absolute/path` → `<ROOT>`
2. **Timestamps:** `2025-11-14T12:34:56Z` → `TIMESTAMP`
3. **Versions:** `version 1.2.3` → `version X.X.X`
4. **Whitespace:** Trailing spaces and line endings normalized

## Adding New Tests

1. Add test function following naming convention: `TestParity<Category>`
2. Use helper functions for execution
3. Enable parallel execution with `t.Parallel()`
4. Normalize outputs before comparison
5. Provide detailed failure messages

Example:
```go
func TestParityNewFeature(t *testing.T) {
    t.Parallel()
    
    goResult := runGoBinary(t, "new-feature", "--help")
    tsResult := runTypeScriptCLI(t, "new-feature", "--help")
    
    assert.Equal(t, normalizeOutput(goResult.Stdout), 
                 normalizeOutput(tsResult.Stdout),
                 "New feature help should match")
}
```

## CI/CD Integration

To add parity tests to CI/CD:

```yaml
# .github/workflows/test.yml
- name: Run Parity Tests
  run: |
    cd test/integration
    go test -v parity_test.go
```

## Troubleshooting

### "TypeScript build not found"
```bash
npm run build
```

### "Go binary not found"
```bash
make build
# or
go build -o bin/rulefy-darwin-arm64 ./cmd/rulefy
```

### Tests timing out
Increase timeout in test execution:
```bash
go test -v parity_test.go -timeout 5m
```

## Related Documentation

- [PARITY_TEST_REPORT.md](/Users/tomtenuta/Code/rulefy/PARITY_TEST_REPORT.md) - Detailed test results and recommendations
- [IMPLEMENTATION_CHECKLIST.md](/Users/tomtenuta/Code/rulefy/IMPLEMENTATION_CHECKLIST.md) - Migration progress
- [DELIVERABLES.md](/Users/tomtenuta/Code/rulefy/DELIVERABLES.md) - Overall project deliverables

## Maintenance

Run parity tests after:
- Adding new commands
- Modifying help text
- Changing flag behavior
- Updating error messages
- Release candidate builds

Update test expectations when intentional differences are introduced.
