# ADR 005: TypeScript Bridge and Migration Path

**Status:** Accepted

**Date:** 2025-11-13

**Context:** Rulify migrates from TypeScript to Go

---

## Context

Rulify currently exists as a TypeScript/Node.js CLI published to npm. Users install it via:

```bash
npm install -g rulefy
# or
npx rulefy
```

We are migrating to Go to achieve:
- 2-3x performance improvement
- Reduced memory usage
- Portable binary distribution
- Better concurrency support

However, we must ensure a smooth migration for existing users who:
- Have `rulefy` in their `package.json` scripts
- Use the TypeScript CLI in CI/CD pipelines
- Depend on specific output formats and manifest schemas
- May have automation built around the current tool

An abrupt replacement would break existing workflows and erode trust. We need a migration strategy that:
- **Maintains backward compatibility** during transition
- **Allows gradual adoption** of the Go binary
- **Preserves output formats** exactly
- **Enables rollback** if issues arise
- **Provides clear migration path** for users

---

## Decision

We will implement a **TypeScript bridge wrapper** that delegates to the Go binary, providing a transparent migration path with feature flags for gradual rollout.

### 1. Architecture

```
┌─────────────────┐
│  User (npm)     │
└────────┬────────┘
         │
         v
┌─────────────────┐
│  TypeScript CLI │ (thin wrapper)
│  (rulefy npm)   │
└────────┬────────┘
         │
         ├──────> (default) Go binary
         │
         └──────> (fallback) TypeScript implementation
```

**Components:**

1. **TypeScript Wrapper (`src/bridge.ts`):**
   - Detects if Go binary is available
   - Parses CLI arguments
   - Invokes Go binary via `child_process`
   - Falls back to TypeScript if Go binary unavailable or disabled
   - Forwards exit codes and output

2. **Go Binary:**
   - Standalone executable
   - Feature-complete implementation
   - Writes output in TypeScript-compatible format
   - Bundled with npm package

3. **Feature Flags:**
   - Environment variable to control engine selection
   - Per-command fallback configuration
   - Metrics for adoption tracking

---

### 2. TypeScript Bridge Implementation

**Entry Point (`bin/rulefy.cjs`):**

```javascript
#!/usr/bin/env node
import { runBridge } from '../lib/bridge.js';

runBridge(process.argv.slice(2))
  .then(exitCode => process.exit(exitCode))
  .catch(err => {
    console.error(err);
    process.exit(1);
  });
```

**Bridge Logic (`src/bridge.ts`):**

```typescript
import { spawn } from 'node:child_process';
import { existsSync } from 'node:fs';
import path from 'node:path';
import { run as runTypeScript } from './index.js';

interface BridgeConfig {
  forceTypeScript?: boolean;
  goBinaryPath?: string;
  enableMetrics?: boolean;
}

function loadConfig(): BridgeConfig {
  return {
    forceTypeScript: process.env.RULEFY_FORCE_TS === 'true',
    goBinaryPath: process.env.RULEFY_GO_BINARY || path.join(__dirname, '..', 'bin', 'rulefy-go'),
    enableMetrics: process.env.RULEFY_METRICS === 'true',
  };
}

function goBinaryExists(binaryPath: string): boolean {
  // Check for platform-specific binary
  const platform = process.platform;
  const arch = process.arch;
  const extension = platform === 'win32' ? '.exe' : '';
  const platformBinary = `${binaryPath}-${platform}-${arch}${extension}`;

  if (existsSync(platformBinary)) {
    return true;
  }

  // Check for generic binary
  return existsSync(binaryPath + extension);
}

function getGoBinaryPath(basePath: string): string {
  const platform = process.platform;
  const arch = process.arch;
  const extension = platform === 'win32' ? '.exe' : '';

  const platformBinary = `${basePath}-${platform}-${arch}${extension}`;
  if (existsSync(platformBinary)) {
    return platformBinary;
  }

  return basePath + extension;
}

async function runGoBinary(binaryPath: string, args: string[]): Promise<number> {
  return new Promise((resolve, reject) => {
    const child = spawn(binaryPath, args, {
      stdio: 'inherit',
      env: process.env,
    });

    child.on('error', (err) => {
      if ((err as NodeJS.ErrnoException).code === 'ENOENT') {
        // Binary not found, will fall back to TypeScript
        reject(new Error('Go binary not found'));
      } else {
        reject(err);
      }
    });

    child.on('close', (code) => {
      resolve(code ?? 0);
    });
  });
}

export async function runBridge(args: string[]): Promise<number> {
  const config = loadConfig();
  const startTime = Date.now();

  // Force TypeScript mode if flag set
  if (config.forceTypeScript) {
    console.log('Running TypeScript implementation (forced)');
    await runTypeScript();
    return 0;
  }

  // Check if Go binary exists
  if (!goBinaryExists(config.goBinaryPath!)) {
    console.log('Go binary not found, using TypeScript implementation');
    await runTypeScript();
    return 0;
  }

  try {
    // Try to run Go binary
    const binaryPath = getGoBinaryPath(config.goBinaryPath!);
    const exitCode = await runGoBinary(binaryPath, args);

    // Emit metrics if enabled
    if (config.enableMetrics) {
      const duration = Date.now() - startTime;
      console.error(`[METRICS] engine=go duration=${duration}ms exitCode=${exitCode}`);
    }

    return exitCode;
  } catch (err) {
    // Fallback to TypeScript on error
    console.warn('Go binary failed, falling back to TypeScript:', (err as Error).message);

    await runTypeScript();

    if (config.enableMetrics) {
      const duration = Date.now() - startTime;
      console.error(`[METRICS] engine=typescript duration=${duration}ms fallback=true`);
    }

    return 0;
  }
}
```

---

### 3. Output Format Compatibility

**Manifest Compatibility (`runs.json`):**

Go implementation MUST produce identical manifest structure:

```typescript
// Validate manifest compatibility in tests
import { readFileSync } from 'node:fs';

test('Go binary produces compatible manifest', () => {
  const tsManifest = JSON.parse(readFileSync('test/fixtures/ts-manifest.json', 'utf-8'));
  const goManifest = JSON.parse(readFileSync('test/fixtures/go-manifest.json', 'utf-8'));

  expect(goManifest).toMatchObject({
    runs: expect.arrayContaining([
      expect.objectContaining({
        runId: expect.stringMatching(/^run-\d{8}-\d{6}$/),
        createdAt: expect.stringMatching(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$/),
        chunkCount: expect.any(Number),
        categoriesCount: expect.any(Number),
        reviewStatus: expect.stringMatching(/^(pending|approved)$/),
        outputDir: expect.any(String),
        aggregationEnabled: expect.any(Boolean),
        options: expect.any(Object),
      }),
    ]),
  });

  // JSON formatting: 2-space indent, sorted keys
  expect(JSON.stringify(goManifest, null, 2)).toBe(JSON.stringify(tsManifest, null, 2));
});
```

**.rules.mdc File Compatibility:**

```go
// Go implementation must match frontmatter and structure
func WriteRuleFile(path string, rule *Rule) error {
    var buf bytes.Buffer

    // YAML frontmatter with exact formatting
    buf.WriteString("---\n")
    buf.WriteString(fmt.Sprintf("id: %s\n", rule.ID))
    buf.WriteString(fmt.Sprintf("title: %s\n", rule.Title))
    buf.WriteString(fmt.Sprintf("group: %s\n", rule.Group))
    buf.WriteString("---\n\n")

    // Markdown content
    buf.WriteString(rule.Content)

    // Write with UTF-8 encoding, 0644 permissions
    return os.WriteFile(path, buf.Bytes(), 0644)
}
```

**Directory Layout Compatibility:**

```
rulefy_rules/
  run-20251113-143000/
    aggregation/
      summary.md
      clusters.json
      stats.json
      sources.json
    categorized/
      category-*.rules.mdc
      manifest.json
    charter/
      overarching.rules.mdc
    prompted/
      <timestamp>-<slug>/
        ...
  manifests/
    runs.json
  latest -> run-20251113-143000
```

---

### 4. Package Distribution

**NPM Package Structure:**

```
rulefy/
  bin/
    rulefy.cjs               # Entry point
    rulefy-go-darwin-amd64   # macOS Intel binary
    rulefy-go-darwin-arm64   # macOS Apple Silicon binary
    rulefy-go-linux-amd64    # Linux x64 binary
    rulefy-go-linux-arm64    # Linux ARM64 binary
    rulefy-go-windows-amd64.exe  # Windows x64 binary
  lib/
    bridge.js                # TypeScript bridge (compiled)
    index.js                 # TypeScript implementation (compiled)
    ...
  src/
    bridge.ts
    index.ts
    ...
  package.json
```

**package.json:**

```json
{
  "name": "rulefy",
  "version": "1.0.0",
  "description": "Transform GitHub repositories into Cursor AI rules",
  "bin": {
    "rulefy": "./bin/rulefy.cjs"
  },
  "files": [
    "bin/**/*",
    "lib/**/*",
    "src/prompts/**/*"
  ],
  "engines": {
    "node": ">=18.0.0"
  }
}
```

**Build Script:**

```bash
#!/bin/bash
# scripts/build-all.sh

set -e

# Build Go binaries for all platforms
echo "Building Go binaries..."

platforms=(
  "darwin/amd64"
  "darwin/arm64"
  "linux/amd64"
  "linux/arm64"
  "windows/amd64"
)

for platform in "${platforms[@]}"; do
  IFS='/' read -r os arch <<< "$platform"
  output="bin/rulefy-go-${os}-${arch}"

  if [ "$os" = "windows" ]; then
    output="${output}.exe"
  fi

  echo "Building $output..."

  GOOS=$os GOARCH=$arch go build \
    -ldflags="-s -w" \
    -o "$output" \
    ./cmd/rulefy
done

# Build TypeScript
echo "Building TypeScript..."
npm run build

echo "Build complete!"
```

---

### 5. Migration Phases

**Phase 1: Parallel Development (Weeks 1-16)**
- Go implementation developed alongside TypeScript
- TypeScript remains primary implementation
- Go binaries optionally included but not enabled by default

**Phase 2: Beta Testing (Weeks 17-18)**
- Include Go binaries in npm package
- Bridge enabled by default
- Feature flag to force TypeScript: `RULEFY_FORCE_TS=true`
- Collect metrics on usage and errors

**Phase 3: Full Rollout (Week 19+)**
- Go binary is default
- TypeScript kept as fallback
- Monitor error rates and performance

**Phase 4: TypeScript Deprecation (6 months)**
- Announce deprecation of TypeScript fallback
- Go binary becomes only implementation
- Remove TypeScript code in major version bump

---

### 6. Migration Guide for Users

**Documentation (`docs/migration-guide.md`):**

```markdown
# Migrating to Rulify Go

## What's Changing?

Rulify is migrating from TypeScript to Go for better performance and reliability.
The CLI interface remains identical, and output formats are unchanged.

## Do I Need to Change Anything?

**No!** The migration is transparent. Install/update as usual:

```bash
npm install -g rulefy@latest
# or
npx rulefy@latest
```

The tool will automatically use the Go implementation if available,
falling back to TypeScript if needed.

## Forcing TypeScript Implementation

If you encounter issues with the Go version, you can force TypeScript:

```bash
export RULEFY_FORCE_TS=true
rulefy [command]
```

## Performance Improvements

You should see 2-3x faster processing with the Go implementation:

- Faster chunk processing (parallel workers)
- Reduced memory usage
- Instant startup

## Reporting Issues

If you encounter differences in behavior, please report:
https://github.com/niklub/rulefy/issues

Include:
- Command executed
- Expected vs actual output
- Version: `rulefy --version`
```

---

### 7. Compatibility Testing

**Golden Test Strategy:**

```bash
# scripts/test-compatibility.sh

# Generate output with TypeScript
export RULEFY_FORCE_TS=true
rulefy ./test-repo --output ts-output

# Generate output with Go
export RULEFY_FORCE_TS=false
rulefy ./test-repo --output go-output

# Compare manifests (JSON normalized)
diff <(jq --sort-keys . ts-output/manifests/runs.json) \
     <(jq --sort-keys . go-output/manifests/runs.json)

# Compare rule files (semantic diff, not byte-for-byte)
diff -u ts-output/run-*/categorized/category-*.rules.mdc \
        go-output/run-*/categorized/category-*.rules.mdc
```

**CI/CD Integration:**

```yaml
# .github/workflows/compatibility.yml
name: Compatibility Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v3

      - name: Setup Node
        uses: actions/setup-node@v3
        with:
          node-version: '18'

      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.23'

      - name: Build binaries
        run: make build-all

      - name: Run compatibility tests
        run: npm run test:compatibility

      - name: Upload artifacts
        uses: actions/upload-artifact@v3
        with:
          name: compatibility-reports
          path: test/compatibility-reports/
```

---

## Consequences

### Positive

1. **Seamless User Experience**
   - Users get performance benefits without changing workflows
   - Existing scripts continue to work
   - Easy rollback if issues arise

2. **Gradual Migration**
   - Confidence builds over time
   - Issues caught before full rollout
   - Minimal disruption

3. **Backward Compatibility**
   - Existing CI/CD pipelines unaffected
   - Output formats preserved
   - Install commands unchanged

4. **Future Flexibility**
   - TypeScript fallback provides safety net
   - Can maintain both implementations during transition
   - Clear deprecation path

### Negative

1. **Maintenance Burden**
   - Must maintain both TypeScript and Go during transition
   - Compatibility tests required
   - Two codebases to keep in sync

2. **Package Size**
   - Binaries for all platforms increase package size (~50MB)
   - Longer npm install times

3. **Complexity**
   - Bridge logic adds indirection
   - More failure modes to handle
   - Metrics collection needed

### Mitigations

- **Maintenance:** Time-box TypeScript support (6 months)
- **Package Size:** Use platform-specific packages (future enhancement)
- **Complexity:** Comprehensive testing, clear documentation

---

## Validation Criteria

- [ ] Go binary runs on all supported platforms (macOS, Linux, Windows)
- [ ] TypeScript fallback works when Go binary missing
- [ ] Output formats match byte-for-byte (or semantically)
- [ ] All CLI flags supported identically
- [ ] Exit codes consistent
- [ ] Performance improvement measured (2-3x)
- [ ] Zero regressions in compatibility tests
- [ ] Migration guide published

---

## Related Decisions

- ADR 001: Module Boundaries (Go architecture)
- ADR 003: Error Handling (error consistency)
- ADR 004: Observability (metrics for adoption tracking)

---

## References

- npm package distribution: https://docs.npmjs.com/cli/v9/configuring-npm/package-json
- Cross-platform Go builds: https://go.dev/doc/install/source#environment
- child_process: https://nodejs.org/api/child_process.html
