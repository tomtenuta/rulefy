# Compatibility Checking System

Week 2 Day 4 of Phase 6: TypeScript Bridge & Migration

## Overview

The compatibility checking system validates that the Go binary implementation produces outputs compatible with TypeScript user expectations. It ensures seamless migration by verifying:

- Command-line interface consistency
- Output format compatibility
- Error message formatting
- Exit code conventions
- JSON structure validation

## Architecture

### Core Components

#### 1. OutputNormalizer (`output-normalizer.ts`)

Normalizes outputs for comparison by removing volatile fields:

- **Timestamps**: ISO 8601 timestamps → `<TIMESTAMP>`
- **Run IDs**: `run-20250114-123456` → `<RUN_ID>`
- **Absolute Paths**: `/Users/...` → `<ABS_PATH>`
- **Source Directories**: Specific paths → `<SOURCE_DIR>`
- **Output Directories**: Specific paths → `<OUTPUT_DIR>`

**Key Methods**:
```typescript
class OutputNormalizer {
  normalizeManifest(content: string): string
  normalizeCategories(content: string): string
  normalizeAggregation(content: string): string
  normalizePaths(content: string, sourceDir?: string, outputDir?: string): string
  normalizeTimestamps(content: string): string
  normalizeRunIds(content: string): string
  deepCompare(obj1: any, obj2: any, path?: string[]): string[]
}
```

#### 2. CompatibilityChecker (`compatibility-check.ts`)

Validates Go binary compatibility through multiple checks:

**Compatibility Checks**:
1. **Version Format**: Validates `rulefy version X.Y.Z` format
2. **Help Output**: Ensures all expected commands are documented
3. **Exit Codes**: Verifies success (0) and error (1) codes
4. **Error Messages**: Validates informative error formatting
5. **Manifest Structure**: Checks JSON schema compliance
6. **Category Manifest**: Validates category structure
7. **JSON Comparison**: Deep comparison with normalization

**Key Methods**:
```typescript
class CompatibilityChecker {
  async runCompatibilityCheck(binaryPath: string, tempDir: string): Promise<CompatibilityResult>
  private async checkVersionFormat(binaryPath: string): Promise<CompatibilityCheckResult>
  private async checkHelpFormat(binaryPath: string): Promise<CompatibilityCheckResult>
  private async checkExitCodes(binaryPath: string): Promise<CompatibilityCheckResult>
  private async checkErrorMessages(binaryPath: string): Promise<CompatibilityCheckResult>
  async checkManifestStructure(manifestPath: string): Promise<boolean>
  async checkCategoryManifest(manifestPath: string): Promise<boolean>
  async compareJsonFiles(file1Path: string, file2Path: string): Promise<boolean>
}
```

#### 3. CLI Runner (`run-compatibility-check.ts`)

Standalone script for running compatibility checks with multiple output formats.

## Usage

### Command Line

```bash
# Build the project first
npm run build

# Test binary in current directory
node lib/bridge/run-compatibility-check.js

# Test binary at specific path
node lib/bridge/run-compatibility-check.js /usr/local/bin/rulefy

# Verbose output (shows details for all checks)
node lib/bridge/run-compatibility-check.js --verbose ./rulefy

# JSON output (for CI/CD integration)
node lib/bridge/run-compatibility-check.js --json ./rulefy
```

### Programmatic Usage

```typescript
import { CompatibilityChecker } from './bridge/compatibility-check.js';
import { promises as fs } from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const checker = new CompatibilityChecker();
const tempDir = await fs.mkdtemp(path.join(os.tmpdir(), 'rulefy-compat-'));

try {
  const result = await checker.runCompatibilityCheck(
    './rulefy',
    tempDir
  );

  console.log(`Compatible: ${result.compatible}`);
  console.log(`Version: ${result.version}`);

  for (const check of result.checks) {
    console.log(`${check.name}: ${check.passed ? 'PASS' : 'FAIL'}`);
  }
} finally {
  await fs.rm(tempDir, { recursive: true, force: true });
}
```

### Output Formats

#### Human-Readable Output (Default)

```
Rulefy Compatibility Check
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Binary: /Users/tomtenuta/Code/rulefy/rulefy
Version: dev

Checks:
  ✓ Version Format
  ✓ Help Format
  ✓ Exit Codes
  ✓ Error Messages

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
✓ COMPATIBLE
Go binary is compatible with TypeScript implementation
```

#### Verbose Output (`--verbose`)

```
Checks:
  ✓ Version Format
    dev
  ✓ Help Format
    All expected commands present
  ✓ Exit Codes
    All exit codes correct
  ✓ Error Messages
    Error messages are informative
```

#### JSON Output (`--json`)

```json
{
  "binaryPath": "/Users/tomtenuta/Code/rulefy/rulefy",
  "compatible": true,
  "version": "dev",
  "checks": [
    {
      "name": "Version Format",
      "passed": true,
      "details": "dev"
    },
    {
      "name": "Help Format",
      "passed": true,
      "details": "All expected commands present"
    }
  ],
  "errors": [],
  "timestamp": "2025-11-14T14:50:21.320Z"
}
```

## Validation Checks

### 1. Version Format Check

**Expected Format**: `rulefy version X.Y.Z` or `rulefy version dev (commit: ...)`

**Validates**:
- Output starts with "rulefy version"
- Version string is present and valid

**Command**: `rulefy --version`

### 2. Help Format Check

**Expected Commands**:
- categorize
- aggregate
- charter
- install
- review
- prompt

**Validates**:
- All expected commands are documented
- Help text is displayed

**Command**: `rulefy --help`

### 3. Exit Codes Check

**Expected Behavior**:
- Success commands: exit code 0
- Error commands: exit code 1
- Invalid commands: exit code 1

**Validates**:
- `--version`: 0
- `--help`: 0
- Invalid command: 1

### 4. Error Messages Check

**Expected Format**:
- Informative error messages
- Contains "error", "required", "missing", or "usage"

**Validates**:
- Errors are human-readable
- Missing arguments produce helpful messages

**Command**: `rulefy categorize` (missing required argument)

### 5. Manifest Structure Check

**Required Fields**:
- `runId` (string, starts with "run-")
- `createdAt` (ISO 8601 timestamp)
- `outputDir` (string)

**Optional Fields**:
- `chunkCount` (number)
- `categoriesCount` (number)
- `aggregationEnabled` (boolean)
- `options` (object)
- `reviewStatus` ("pending" | "approved")

**Validates**:
- All required fields present
- Correct data types
- Valid timestamp format
- Valid runId format

### 6. Category Manifest Check

**Required Structure**:
```json
{
  "generatedAt": "ISO 8601 timestamp",
  "categories": [
    {
      "id": "string",
      "title": "string",
      "description": "string",
      "group": "string",
      "keyConcepts": ["array", "of", "strings"],
      "rulePath": "string"
    }
  ]
}
```

**Validates**:
- Categories array exists
- Each category has required fields
- Correct data types

### 7. JSON File Comparison

**Process**:
1. Read both JSON files
2. Normalize volatile fields (timestamps, paths, run IDs)
3. Parse normalized JSON
4. Deep compare structures
5. Report differences with paths

**Example Differences**:
```
At nested.value: value mismatch (expected: "123", actual: "456")
At categories.[0].name: missing in second object
At items: array length mismatch (expected: array[3], actual: array[2])
```

## Test Fixtures

Test fixtures are located in `src/bridge/__tests__/fixtures/`:

### sample-manifest.json

Example run manifest with all fields:
```json
{
  "runId": "run-20250114-123456",
  "createdAt": "2025-01-14T12:34:56.789Z",
  "chunkCount": 5,
  "categoriesCount": 3,
  "outputDir": "/Users/username/projects/test-repo/rulefy_rules/run-20250114-123456",
  "aggregationEnabled": true,
  "options": {
    "provider": "claude-opus-4-1-20250805",
    "synthesisLevel": 8
  },
  "reviewStatus": "pending"
}
```

### sample-categories.json

Example category manifest:
```json
{
  "generatedAt": "2025-01-14T12:35:30.456Z",
  "categories": [
    {
      "id": "error-handling",
      "title": "Error Handling Patterns",
      "description": "Best practices for handling errors",
      "group": "core",
      "keyConcepts": ["errors", "try-catch", "error boundaries"],
      "relatedCategories": ["logging", "testing"],
      "recommendedGlobs": ["**/*.ts", "**/*.tsx"],
      "rulePath": "/path/to/rule.md"
    }
  ]
}
```

### normalized-manifest.json

Expected normalized output (for comparison tests).

## Testing

### Unit Tests

**Output Normalizer Tests** (`output-normalizer.test.ts`):
- 30 tests covering all normalization scenarios
- Timestamp, run ID, and path normalization
- Deep comparison of complex structures
- Edge cases (null, undefined, arrays, nested objects)

**Compatibility Checker Tests** (`compatibility-check.test.ts`):
- 31 tests covering all validation checks
- Manifest structure validation
- Category manifest validation
- JSON file comparison
- Integration tests with real Go binary (if available)

### Running Tests

```bash
# Run all bridge tests
npm test -- src/bridge/__tests__/

# Run specific test file
npm test -- src/bridge/__tests__/output-normalizer.test.ts
npm test -- src/bridge/__tests__/compatibility-check.test.ts

# Run with coverage
npm run test:coverage -- src/bridge/
```

## CI/CD Integration

### GitHub Actions Example

```yaml
name: Go Binary Compatibility

on:
  push:
    branches: [main]
  pull_request:

jobs:
  compatibility:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '18'

      - name: Install dependencies
        run: npm ci

      - name: Build TypeScript
        run: npm run build

      - name: Download Go binary
        run: |
          # Download or build Go binary
          ./scripts/download-binary.sh

      - name: Run compatibility check
        run: |
          node lib/bridge/run-compatibility-check.js \
            --json ./rulefy > compatibility-result.json

      - name: Check result
        run: |
          if [ $(jq -r '.compatible' compatibility-result.json) != "true" ]; then
            echo "Compatibility check failed"
            cat compatibility-result.json
            exit 1
          fi
```

## Normalization Examples

### Timestamp Normalization

**Before**:
```json
{
  "createdAt": "2025-01-14T12:34:56.789Z",
  "updatedAt": "2025-01-15T09:00:00.000Z"
}
```

**After**:
```json
{
  "createdAt": "<TIMESTAMP>",
  "updatedAt": "<TIMESTAMP>"
}
```

### Run ID Normalization

**Before**:
```json
{
  "runId": "run-20250114-123456",
  "previousRun": "run-20250113-090000"
}
```

**After**:
```json
{
  "runId": "<RUN_ID>",
  "previousRun": "<RUN_ID>"
}
```

### Path Normalization

**Before**:
```json
{
  "outputDir": "/Users/alice/project/output",
  "sourceDir": "/Users/alice/project/src",
  "configPath": "/Users/alice/project/.rulefy/config.json"
}
```

**After** (with specific directory normalization):
```json
{
  "outputDir": "<OUTPUT_DIR>",
  "sourceDir": "<SOURCE_DIR>",
  "configPath": "<ABS_PATH>"
}
```

## Deep Comparison

The `deepCompare` method provides detailed difference reporting:

```typescript
const obj1 = {
  categories: [
    { id: 'cat1', name: 'Category 1', count: 5 }
  ]
};

const obj2 = {
  categories: [
    { id: 'cat1', name: 'Category 2', count: 5 }
  ]
};

const diffs = normalizer.deepCompare(obj1, obj2);
// Returns: ["At categories.[0].name: value mismatch (expected: "Category 1", actual: "Category 2")"]
```

## Error Handling

All methods include comprehensive error handling:

- **File not found**: Returns false with error message
- **JSON parse errors**: Returns false with parse error details
- **Process execution errors**: Captures stderr and exit codes
- **Timeout handling**: 5-second timeout for command execution

## Future Enhancements

Potential improvements for future iterations:

1. **Generate Command Testing**: Full end-to-end output validation
2. **Performance Benchmarks**: Compare execution times
3. **Binary Size Tracking**: Monitor binary size over versions
4. **Regression Detection**: Historical comparison tracking
5. **Automated Reporting**: Dashboard for compatibility trends
6. **Cross-Platform Testing**: Validate on Linux, macOS, Windows
7. **Semantic Versioning**: Validate version compatibility rules

## Troubleshooting

### Common Issues

**Binary not found**:
```
Error: Binary not found at: /path/to/rulefy
```
Solution: Ensure the binary path is correct and the file is executable.

**Permission denied**:
```
Error: EACCES: permission denied
```
Solution: Make the binary executable: `chmod +x ./rulefy`

**Version mismatch**:
```
✗ Version Format
  Invalid format: "rulefy v0.1.4"
```
Solution: Update Go binary to use format "rulefy version X.Y.Z" (without 'v' prefix).

**Missing commands in help**:
```
✗ Help Format
  Missing commands: charter, prompt
```
Solution: Ensure Go binary implements all required commands.

## Summary

The compatibility checking system provides:

- ✅ Automated validation of Go binary outputs
- ✅ Normalization for comparing volatile fields
- ✅ Deep JSON structure comparison
- ✅ Comprehensive test coverage (61 tests)
- ✅ CLI tool for manual and CI/CD testing
- ✅ Multiple output formats (human, verbose, JSON)
- ✅ Detailed error reporting with paths

This ensures seamless migration from TypeScript to Go implementation while maintaining 100% user experience compatibility.
