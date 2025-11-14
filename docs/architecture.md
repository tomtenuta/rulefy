# Rulefy Architecture

## Overview

Rulefy is built following **Clean Architecture** principles with clear separation between layers and explicit dependency injection. The system is designed for maintainability, testability, and extensibility.

## Table of Contents

1. [System Architecture](#system-architecture)
2. [Bridge System (v0.2.0)](#bridge-system-v020)
3. [Layers](#layers)
4. [Component Diagram](#component-diagram)
5. [Data Flow](#data-flow)
6. [Design Patterns](#design-patterns)
7. [Key Components](#key-components)
8. [Extension Points](#extension-points)

---

## System Architecture

### High-Level Overview (v0.2.0 with Bridge System)

```
┌─────────────────────────────────────────────────────────────────┐
│                      User Commands (npm)                        │
│                      (rulefy generate ...)                      │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         │ npm bin wrapper
                         │
┌────────────────────────▼────────────────────────────────────────┐
│                    Bridge Layer (TypeScript)                    │
│                      (src/bridge/)                              │
│                                                                 │
│  Components: 16 TypeScript modules                              │
│  - BinaryDetector: Locates Go binary                           │
│  - CompatibilityCheck: Validates binary version                │
│  - CLIBridge: Routes commands to Go or TypeScript              │
│  - FallbackHandler: Handles errors and failover               │
│  - PerformanceTracker: Monitors execution metrics              │
│  - CacheManager: Caches detection results                      │
│  - MigrationHelper: Assists with transition                    │
└────────────────────┬────────────────┬────────────────────────────┘
                     │                │
          [Binary exists?]            │
              ↙        ↘              │
            Yes         No            │
             ↓           ↓            ↓
┌────────────────┐  ┌──────────────────────────┐
│   Go Binary    │  │  TypeScript Fallback     │
│ (cmd/rulefy/)  │  │  (src/*.ts)              │
│                │  │                          │
│  32x faster    │  │  Compatibility layer     │
│  7.6x memory   │  │  100% feature parity     │
└────────────────┘  └──────────────────────────┘
         │                    │
         └────────┬───────────┘
                  │
                  ▼
         [Go Backend Architecture]

```

### Go Backend Architecture

This section describes the Go binary architecture (when Go binary is used):

```
┌─────────────────────────────────────────────────────────────────┐
│                         CLI Layer                               │
│                    (cmd/rulefy/main.go)                         │
│                                                                 │
│  Commands: generate, categorize, aggregate, charter,           │
│           install, prompt, specs, review                        │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         │ Cobra Commands
                         │
┌────────────────────────▼────────────────────────────────────────┐
│                      Handler Layer                              │
│                  (internal/handler/)                            │
│                                                                 │
│  Handlers: GenerateHandler, CategorizeHandler, InstallHandler   │
│                                                                 │
│  Responsibilities:                                              │
│  - Parse CLI options                                            │
│  - Coordinate service calls                                     │
│  - Format output for users                                      │
│  - Handle progress reporting                                    │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         │ Handler Options
                         │
┌────────────────────────▼────────────────────────────────────────┐
│                      Service Layer                              │
│                  (internal/service/)                            │
│                                                                 │
│  Services:                                                      │
│  ├── Analysis: TokenCounter, Chunker, InsightExtractor         │
│  ├── Aggregation: Aggregator, ConflictDetector                 │
│  ├── LLM: AnthropicClient, Orchestrator, PromptBuilder         │
│  ├── Targeting: ContextBuilder, ProfileMatcher, Critique       │
│  └── Install: Planner, Applier, BackupManager                  │
│                                                                 │
│  Responsibilities:                                              │
│  - Business logic implementation                                │
│  - Service orchestration                                        │
│  - External API integration                                     │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         │ Repository Interfaces
                         │
┌────────────────────────▼────────────────────────────────────────┐
│                    Repository Layer                             │
│                (internal/repository/)                           │
│                                                                 │
│  Repositories:                                                  │
│  ├── FileRepository: Basic file operations                     │
│  ├── ChunkRepository: Chunk insights persistence               │
│  ├── CategoryRepository: Category manifests and rules          │
│  ├── RunRepository: Run lifecycle management                   │
│  ├── SpecRepository: Specification management                  │
│  └── AggregationRepository: Aggregation artifacts              │
│                                                                 │
│  Responsibilities:                                              │
│  - Data persistence                                             │
│  - File system operations                                       │
│  - Data serialization/deserialization                           │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         │ File System
                         │
┌────────────────────────▼────────────────────────────────────────┐
│                    File System Layer                            │
│                                                                 │
│  Structures:                                                    │
│  ├── rulefy_rules/         # Output runs                       │
│  ├── rulefy_specs/         # Specifications                    │
│  └── .cursor/rules/        # Installed rules                   │
└─────────────────────────────────────────────────────────────────┘
```

### Dependency Direction

Dependencies always point **inward**:

```
CLI → Handler → Service → Domain ← Repository
                             ↑
                             │
                       Domain Models
                     (No Dependencies)
```

**Key Principle**: The domain layer has no external dependencies. All other layers depend on domain interfaces.

---

## Bridge System (v0.2.0)

### Overview

The Bridge System is a TypeScript-based routing layer that enables transparent integration of the Go binary while maintaining backward compatibility with the TypeScript implementation. It provides automatic binary detection, compatibility checking, performance monitoring, and intelligent fallback.

### Architecture

```
User Command
     │
     ├─> npm bin wrapper (bin/rulefy.cjs)
     │
     ├─> Bridge Entry Point (src/index.ts)
     │
     ├─> Binary Detection Flow
     │   │
     │   ├─> BinaryDetector.findBinary()
     │   │   - Checks RULEFY_BINARY_PATH
     │   │   - Searches ./bin/
     │   │   - Searches ~/.rulefy/bin/
     │   │   - Searches /usr/local/bin/
     │   │
     │   ├─> CompatibilityCheck.validate()
     │   │   - Tests binary execution
     │   │   - Validates version compatibility
     │   │   - Checks command support
     │   │
     │   └─> CacheManager.cache()
     │       - Cache detection results (5min TTL)
     │       - Avoid repeated filesystem checks
     │
     ├─> Routing Decision
     │   │
     │   ├─> [Binary found + compatible?]
     │   │   │
     │   │   ├─> YES: CLIBridge.executeGoBinary()
     │   │   │   - Spawn Go process
     │   │   │   - Stream stdout/stderr
     │   │   │   - Track performance
     │   │   │   - Handle exit codes
     │   │   │
     │   │   └─> NO: FallbackHandler.executeTypeScript()
     │   │       - Use TypeScript implementation
     │   │       - Log fallback reason
     │   │       - Normalize output
     │   │
     │   └─> ErrorRecovery (if Go fails)
     │       - Detect transient vs permanent failures
     │       - Automatic retry (max 2 attempts)
     │       - Fallback to TypeScript
     │       - Report error metrics
     │
     └─> Output
         - Normalized JSON/text output
         - Performance metrics (debug mode)
         - Exit with appropriate code
```

### Components

#### 1. Binary Detector

**File**: `src/bridge/binary-detector.ts`

**Responsibilities**:
- Locate Go binary across multiple search paths
- Validate file existence and permissions
- Support custom binary paths via environment variables

**Search Priority**:
1. `RULEFY_BINARY_PATH` environment variable
2. Project directory: `./bin/rulefy-{platform}-{arch}`
3. User directory: `~/.rulefy/bin/rulefy-{platform}-{arch}`
4. System directory: `/usr/local/bin/rulefy-{platform}-{arch}`

**Platform Detection**:
```typescript
const platform = process.platform; // darwin, linux, win32
const arch = process.arch;         // x64, arm64
const binaryName = `rulefy-${platform}-${arch}${platform === 'win32' ? '.exe' : ''}`;
```

#### 2. Compatibility Check

**File**: `src/bridge/compatibility-check.ts`

**Responsibilities**:
- Validate binary version compatibility
- Test binary execution (--version check)
- Verify command support
- Detect ABI incompatibilities

**Version Compatibility**:
```
Bridge v0.2.0 compatible with:
- Go binary v0.2.x (exact minor match)
- Minimum binary version: v0.2.0
- Maximum binary version: v0.2.99
```

**Compatibility Tests**:
1. **Execution Test**: Can binary execute?
2. **Version Test**: Does version match expected range?
3. **Command Test**: Does binary support required commands?
4. **Performance Test**: Does binary complete in expected time?

#### 3. CLI Bridge

**File**: `src/bridge/cli-bridge.ts`

**Responsibilities**:
- Execute Go binary with proper argument passing
- Stream output in real-time
- Handle process lifecycle
- Track performance metrics

**Execution Flow**:
```typescript
async function executeGoBinary(command: string, args: string[]): Promise<number> {
  const binaryPath = await detector.findBinary();

  // Spawn Go process
  const proc = spawn(binaryPath, [command, ...args], {
    stdio: ['inherit', 'pipe', 'pipe'],
    env: { ...process.env, RULEFY_GO_MODE: 'true' }
  });

  // Stream output
  proc.stdout.pipe(process.stdout);
  proc.stderr.pipe(process.stderr);

  // Track performance
  const startTime = Date.now();
  const exitCode = await waitForExit(proc);
  const duration = Date.now() - startTime;

  performanceTracker.record({ command, duration, exitCode });

  return exitCode;
}
```

#### 4. Fallback Handler

**File**: `src/bridge/fallback-handler.ts`

**Responsibilities**:
- Execute TypeScript implementation when Go binary unavailable
- Normalize output format for consistency
- Log fallback reasons for debugging

**Fallback Triggers**:
- Binary not found
- Binary version incompatible
- Binary execution fails
- `RULEFY_USE_TYPESCRIPT=true` environment variable
- Platform not supported

**Fallback Flow**:
```typescript
if (!binaryAvailable || useTypeScriptOverride) {
  logger.debug('Using TypeScript fallback', { reason });
  return executeTypeScriptCommand(command, args);
}
```

#### 5. Performance Tracker

**File**: `src/bridge/performance-tracker.ts`

**Responsibilities**:
- Record execution metrics
- Compare Go vs TypeScript performance
- Report statistics in debug mode

**Metrics Tracked**:
- Execution time (start to exit)
- Memory usage (peak RSS)
- Success/failure rates
- Fallback frequency

**Debug Output** (`RULEFY_DEBUG=true`):
```
[Bridge] Binary detected: ~/.rulefy/bin/rulefy-darwin-arm64
[Bridge] Compatibility check: PASSED (v0.2.0)
[Bridge] Executing via Go binary
[Bridge] Command completed in 13ms (vs TypeScript avg: 674ms)
[Bridge] Performance improvement: 51.8x faster
```

#### 6. Cache Manager

**File**: `src/bridge/cache-manager.ts`

**Responsibilities**:
- Cache binary detection results
- Avoid repeated filesystem checks
- Invalidate on binary updates

**Caching Strategy**:
- Cache TTL: 5 minutes
- Cache key: `${platform}-${arch}-${binaryPath}`
- Invalidation triggers:
  - TTL expiration
  - Binary file modification
  - Version mismatch
  - Environment variable change

#### 7. Error Recovery

**File**: `src/bridge/error-recovery.ts`

**Responsibilities**:
- Classify errors (transient vs permanent)
- Implement retry logic
- Trigger fallback when appropriate

**Error Classification**:
- **Transient**: EBUSY, EAGAIN, ETXTBSY → Retry
- **Permanent**: ENOENT, EACCES, ENOEXEC → Fallback
- **Version**: Incompatible version → Fallback
- **Crash**: Exit code 139 (SIGSEGV) → Fallback + report

**Retry Logic**:
```typescript
let attempt = 0;
while (attempt < MAX_RETRIES) {
  try {
    return await executeGoBinary(command, args);
  } catch (err) {
    if (isTransient(err) && attempt < MAX_RETRIES - 1) {
      await sleep(RETRY_DELAY);
      attempt++;
      continue;
    }
    // Permanent error or max retries
    return fallbackHandler.execute(command, args);
  }
}
```

#### 8. Migration Helper

**File**: `src/bridge/migration-helper.ts`

**Responsibilities**:
- Assist users transitioning to Go binary
- Provide migration status information
- Generate migration reports

**Migration Commands**:
```bash
# Check migration status
rulefy --migration-status

# Test both implementations
rulefy --compare-implementations generate ./project

# Report performance comparison
rulefy --performance-report
```

### Configuration

#### Environment Variables

Control bridge behavior with these variables:

```bash
# Force TypeScript fallback
export RULEFY_USE_TYPESCRIPT=true

# Force Go binary (fail if unavailable)
export RULEFY_USE_GO=true

# Custom binary path
export RULEFY_BINARY_PATH=/custom/path/to/rulefy

# Enable debug logging
export RULEFY_DEBUG=true

# Skip binary download during install
export RULEFY_SKIP_BINARY_DOWNLOAD=true

# Cache TTL (seconds)
export RULEFY_CACHE_TTL=300
```

#### Bridge Configuration File

Optional configuration: `~/.rulefy/bridge-config.json`

```json
{
  "preferGoBinary": true,
  "fallbackEnabled": true,
  "retryAttempts": 2,
  "cacheTTL": 300,
  "performanceTracking": true,
  "binarySearchPaths": [
    "~/.rulefy/bin",
    "/usr/local/bin"
  ]
}
```

### Fallback Mechanisms

#### Automatic Fallback Triggers

1. **Binary Not Found**: No compatible binary detected
2. **Version Mismatch**: Binary version incompatible
3. **Execution Failure**: Binary fails to execute
4. **Crash**: Binary crashes or segfaults
5. **Timeout**: Binary exceeds execution timeout
6. **Platform Unsupported**: No binary for current platform

#### Manual Fallback

Users can explicitly request TypeScript implementation:

```bash
# Temporary
RULEFY_USE_TYPESCRIPT=true rulefy generate ./project

# Permanent (add to shell profile)
export RULEFY_USE_TYPESCRIPT=true
```

### Performance Characteristics

#### Bridge Overhead

| Operation | Overhead | Notes |
|-----------|----------|-------|
| **Binary detection** | ~2ms | Cached after first check |
| **Compatibility check** | ~5ms | Once per binary update |
| **Process spawn** | ~3ms | Native OS overhead |
| **Output streaming** | ~0.5ms | Negligible for most commands |
| **Total overhead** | **~10ms** | Amortized across command execution |

#### Overall Performance

```
TypeScript only:    674ms
Bridge + Go:        13ms + 10ms overhead = 23ms
Improvement:        29.3x faster (vs TypeScript)
```

**Bridge overhead is 10ms but saves 661ms - net gain of 651ms (99% improvement)**

### Binary Detection Logic

```typescript
// Simplified detection flow
async function detectBinary(): Promise<BinaryInfo | null> {
  // Check cache
  if (cache.has(cacheKey)) {
    return cache.get(cacheKey);
  }

  // Check environment override
  if (process.env.RULEFY_USE_TYPESCRIPT === 'true') {
    return null; // Force TypeScript
  }

  // Check custom path
  if (process.env.RULEFY_BINARY_PATH) {
    const binary = await validateBinary(process.env.RULEFY_BINARY_PATH);
    return cacheAndReturn(binary);
  }

  // Search standard locations
  const searchPaths = [
    path.join(process.cwd(), 'bin'),
    path.join(os.homedir(), '.rulefy', 'bin'),
    '/usr/local/bin'
  ];

  for (const dir of searchPaths) {
    const binaryPath = path.join(dir, getBinaryName());
    if (await fileExists(binaryPath)) {
      const binary = await validateBinary(binaryPath);
      if (binary) {
        return cacheAndReturn(binary);
      }
    }
  }

  return null; // Not found
}
```

### Testing Strategy

#### Bridge System Tests

**Unit Tests** (`src/bridge/__tests__/`):
- Binary detection logic
- Compatibility checking
- Cache management
- Error classification
- Fallback triggering

**Integration Tests**:
- Full command execution via Go
- Full command execution via TypeScript
- Fallback behavior under various conditions
- Performance tracking accuracy

**End-to-End Tests**:
- Complete workflows with Go binary
- Complete workflows with TypeScript
- Seamless switching between implementations

### Observability

#### Logging

```typescript
// Debug mode logging
if (process.env.RULEFY_DEBUG === 'true') {
  console.log('[Bridge] Binary path:', binaryPath);
  console.log('[Bridge] Compatibility:', compatible ? 'PASS' : 'FAIL');
  console.log('[Bridge] Execution time:', duration + 'ms');
  console.log('[Bridge] Using:', isGo ? 'Go' : 'TypeScript');
}
```

#### Metrics

The bridge tracks:
- Binary detection success rate
- Compatibility check failures
- Fallback frequency
- Performance comparisons
- Error rates by type

### Future Enhancements

#### Planned Features

1. **Automatic Binary Updates**: Check for newer binary versions
2. **Binary Verification**: SHA256 checksum validation
3. **Health Checks**: Periodic binary health monitoring
4. **Telemetry**: Optional usage analytics (opt-in)
5. **Multi-Binary Support**: Support multiple Go binary versions

#### Scalability Considerations

- **Concurrent Commands**: Bridge handles parallel rulefy invocations
- **Resource Limits**: Binary process inherits system resource limits
- **Cache Scaling**: In-memory cache with LRU eviction

---

## Layers

### 1. CLI Layer

**Location**: `cmd/rulefy/`

**Responsibilities**:
- Command-line interface definition
- Flag parsing and validation
- Container initialization
- Signal handling and graceful shutdown

**Key Files**:
- `main.go`: Root command and lifecycle
- `commands.go`: Subcommand definitions
- `container.go`: Dependency injection container
- `options.go`: Command option parsers

**Design**:
```go
// Root command with global flags
rootCmd := &cobra.Command{
    Use:   "rulefy",
    Short: "AI-powered Cursor rules generator",
    // ...
}

// Subcommands with lazy initialization
rootCmd.AddCommand(newGenerateCommand(container))
rootCmd.AddCommand(newCategorizeCommand(container))
// ...
```

---

### 2. Handler Layer

**Location**: `internal/handler/`

**Responsibilities**:
- Orchestrate service layer calls
- Transform CLI options to service requests
- Format service responses for CLI output
- Progress reporting and logging
- Error handling and user feedback

**Key Files**:
- `generate_handler.go`: Full pipeline orchestration
- `categorize_handler.go`: Categorization workflow
- `install_handler.go`: Installation coordination
- `prompt_handler.go`: Targeted rule generation
- `context.go`: Shared handler context

**Design Pattern**: Command Pattern

```go
type Handler interface {
    Execute(ctx HandlerContext, opts Options) error
}

type GenerateHandler struct {
    // Service dependencies injected
    repomixService  RepomixService
    tokenCounter    TokenCounter
    chunkerService  ChunkerService
    // ...
}

func (h *GenerateHandler) Execute(ctx HandlerContext, opts GenerateOptions) error {
    // 1. Validate options
    // 2. Coordinate services
    // 3. Report progress
    // 4. Handle errors
    // 5. Format output
}
```

---

### 3. Service Layer

**Location**: `internal/service/`

**Responsibilities**:
- Business logic implementation
- External API integration (Anthropic, Repomix)
- Complex workflows and orchestration
- Caching and optimization

**Modules**:

#### Analysis Services
```
service/analysis/
├── tokenizer.go           # Token counting
├── chunker.go             # Content chunking
├── keyword_extractor.go   # Keyword extraction
├── insight_extractor.go   # Pattern extraction
└── clustering.go          # Semantic clustering
```

**Pattern**: Strategy Pattern for different analysis strategies

#### Aggregation Services
```
service/aggregation/
├── aggregator.go          # Main aggregation logic
├── conflict_detector.go   # Conflict identification
├── example_collector.go   # Code example collection
└── markdown_builder.go    # Markdown formatting
```

**Pattern**: Builder Pattern for aggregation construction

#### LLM Services
```
service/llm/
├── anthropic.go           # API client
├── orchestrator.go        # Workflow orchestration
├── prompt_builder.go      # Prompt construction
├── cost_tracker.go        # Usage tracking
├── cache.go               # Response caching
├── rate_limiter.go        # Rate limiting
├── circuit_breaker.go     # Failure protection
└── retry.go               # Retry logic
```

**Pattern**: Decorator Pattern for middleware (rate limiting, caching, retries)

#### Targeting Services
```
service/targeting/
├── context_builder.go     # Context assembly
├── profile_matcher.go     # Relevance matching
└── critique.go            # Quality assessment
```

**Pattern**: Builder Pattern for context assembly

#### Install Services
```
service/install/
├── planner.go             # Installation planning
├── applier.go             # Plan execution
├── backup.go              # Backup management
└── collector.go           # Rule collection
```

**Pattern**: Strategy Pattern for installation strategies

---

### 4. Repository Layer

**Location**: `internal/repository/`

**Responsibilities**:
- Data persistence
- File system operations
- JSON serialization/deserialization
- Directory structure management

**Design Pattern**: Repository Pattern

```go
// Domain interface (defined with domain)
type ChunkRepository interface {
    Save(ctx context.Context, runID string, insights []ChunkInsight) error
    Load(ctx context.Context, runID string) ([]ChunkInsight, error)
    Delete(ctx context.Context, runID string) error
}

// Implementation (in repository layer)
type FilesystemChunkRepository struct {
    basePath string
}

func (r *FilesystemChunkRepository) Save(ctx context.Context, runID string, insights []ChunkInsight) error {
    // Serialize to JSON
    // Write to file system
}
```

**Modules**:
```
repository/filesystem/
├── file_repo.go           # Basic file operations
├── chunk_repo.go          # Chunk persistence
├── category_repo.go       # Category management
├── run_repo.go            # Run lifecycle
├── spec_repo.go           # Specification storage
└── aggregation_repo.go    # Aggregation artifacts
```

---

### 5. Domain Layer

**Location**: `internal/domain/`

**Responsibilities**:
- Core business entities
- Repository interfaces
- Business rules
- Pure functions (no I/O)

**No Dependencies**: Domain layer is the center of the architecture and has zero external dependencies.

**Key Types**:
```go
// Domain models
type ChunkInsight struct {
    ChunkID      string
    Summary      string
    Patterns     []string
    AntiPatterns []string
    // ...
}

type CategoryDefinition struct {
    ID          string
    Name        string
    Description string
    Insights    []string
    // ...
}

// Repository interfaces
type ChunkRepository interface {
    Save(ctx context.Context, runID string, insights []ChunkInsight) error
    Load(ctx context.Context, runID string) ([]ChunkInsight, error)
}
```

---

## Component Diagram

### Dependency Injection Container

```
┌─────────────────────────────────────────────────────────────────┐
│                        Container                                │
│                   (cmd/rulefy/container.go)                     │
│                                                                 │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │ Configuration                                           │   │
│  │  - Load from env, files                                 │   │
│  │  - Validate settings                                    │   │
│  └─────────────────────────────────────────────────────────┘   │
│                             │                                   │
│  ┌──────────────────────────▼──────────────────────────────┐   │
│  │ Repository Layer                                        │   │
│  │  - FileRepository                                       │   │
│  │  - ChunkRepository                                      │   │
│  │  - CategoryRepository                                   │   │
│  │  - RunRepository                                        │   │
│  │  - SpecRepository                                       │   │
│  │  - AggregationRepository                                │   │
│  └──────────────────────────┬──────────────────────────────┘   │
│                             │                                   │
│  ┌──────────────────────────▼──────────────────────────────┐   │
│  │ Service Layer                                           │   │
│  │  ┌─────────────────────────────────────────────────┐    │   │
│  │  │ Analysis Services                               │    │   │
│  │  │  - TokenCounter → Chunker → KeywordExtractor   │    │   │
│  │  │  - InsightExtractor → Clustering               │    │   │
│  │  └─────────────────────────────────────────────────┘    │   │
│  │  ┌─────────────────────────────────────────────────┐    │   │
│  │  │ Aggregation Services                            │    │   │
│  │  │  - Aggregator → ConflictDetector               │    │   │
│  │  │  - ExampleCollector → MarkdownBuilder          │    │   │
│  │  └─────────────────────────────────────────────────┘    │   │
│  │  ┌─────────────────────────────────────────────────┐    │   │
│  │  │ LLM Services                                    │    │   │
│  │  │  - AnthropicClient (with middleware)           │    │   │
│  │  │  - Orchestrator → PromptBuilder                │    │   │
│  │  │  - CostTracker                                 │    │   │
│  │  └─────────────────────────────────────────────────┘    │   │
│  │  ┌─────────────────────────────────────────────────┐    │   │
│  │  │ Targeting Services                              │    │   │
│  │  │  - ContextBuilder → ProfileMatcher             │    │   │
│  │  │  - CritiqueService                             │    │   │
│  │  └─────────────────────────────────────────────────┘    │   │
│  │  ┌─────────────────────────────────────────────────┐    │   │
│  │  │ Install Services                                │    │   │
│  │  │  - Planner → Applier → BackupManager           │    │   │
│  │  └─────────────────────────────────────────────────┘    │   │
│  └─────────────────────────────────────────────────────────┘   │
│                             │                                   │
│  ┌──────────────────────────▼──────────────────────────────┐   │
│  │ Handler Layer                                           │   │
│  │  - GenerateHandler                                      │   │
│  │  - CategorizeHandler                                    │   │
│  │  - InstallHandler                                       │   │
│  │  - PromptHandler                                        │   │
│  │  - SpecsHandler                                         │   │
│  │  - ReviewHandler                                        │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

**Container Lifecycle**:
1. Load configuration
2. Initialize repositories (filesystem-based)
3. Initialize services (with injected repositories)
4. Initialize handlers (with injected services)
5. Pass to CLI commands
6. Clean up on shutdown

---

## Data Flow

### Generate Command Flow

```
User: rulefy generate .
      │
      ▼
┌─────────────────────────────────────────────────────────┐
│ 1. CLI Parsing                                          │
│    - Parse path and flags                               │
│    - Create GenerateOptions                             │
└────────────┬────────────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────────────┐
│ 2. Handler Orchestration (GenerateHandler)             │
│    - Validate options                                   │
│    - Initialize run directory                           │
│    - Report progress                                    │
└────────────┬────────────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────────────┐
│ 3. Repository Packaging (RepomixService)               │
│    - Execute repomix CLI                                │
│    - Generate packaged.txt                              │
│    - Return content                                     │
└────────────┬────────────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────────────┐
│ 4. Chunking (ChunkerService)                           │
│    - Count total tokens                                 │
│    - Split into chunks (~100K tokens each)              │
│    - Preserve code boundaries                           │
│    - Save chunks to run directory                       │
└────────────┬────────────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────────────┐
│ 5. Analysis (per chunk)                                │
│    A. Extract keywords (KeywordExtractor)              │
│    B. Extract insights (InsightExtractor)              │
│    C. Calculate importance scores                       │
│    D. Save insight to ChunkRepository                   │
└────────────┬────────────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────────────┐
│ 6. Clustering (ClusteringService)                      │
│    - Load all insights                                  │
│    - Calculate similarity matrix                        │
│    - Perform hierarchical clustering                    │
│    - Label clusters                                     │
│    - Save clusters                                      │
└────────────┬────────────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────────────┐
│ 7. Aggregation (AggregatorService)                     │
│    - Generate overview                                  │
│    - Summarize each cluster                             │
│    - Detect conflicts (optional)                        │
│    - Collect examples (optional)                        │
│    - Build markdown (MarkdownBuilder)                   │
│    - Save to AggregationRepository                      │
└────────────┬────────────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────────────┐
│ 8. Categorization (LLMOrchestrator)                    │
│    A. Build categorization prompt (PromptBuilder)      │
│    B. Call LLM (AnthropicClient)                       │
│    C. Parse category definitions                        │
│    D. Assign insights to categories                     │
│    E. Save manifest (CategoryRepository)                │
└────────────┬────────────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────────────┐
│ 9. Rule Synthesis (per category)                       │
│    A. Build synthesis prompt (PromptBuilder)           │
│    B. Call LLM (AnthropicClient)                       │
│    C. Format as Cursor rule                             │
│    D. Save rule file (CategoryRepository)               │
└────────────┬────────────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────────────┐
│ 10. Charter Generation (LLMOrchestrator)               │
│    A. Assemble charter context                          │
│    B. Build charter prompt                              │
│    C. Call LLM                                          │
│    D. Save charter rule                                 │
└────────────┬────────────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────────────┐
│ 11. Finalization                                        │
│    - Update run manifest (RunRepository)                │
│    - Update "latest" symlink                            │
│    - Report summary to user                             │
│    - Track costs (CostTracker)                          │
└─────────────────────────────────────────────────────────┘
```

---

## Design Patterns

### 1. Clean Architecture

**Principle**: Dependencies point inward toward domain layer.

**Benefits**:
- Testable: Domain logic is pure and easily testable
- Flexible: Swap implementations without changing core logic
- Maintainable: Clear boundaries and responsibilities

**Example**:
```go
// Domain interface (defined in domain layer)
type ChunkRepository interface {
    Save(ctx context.Context, runID string, insights []ChunkInsight) error
}

// Implementation (in repository layer)
type FilesystemChunkRepository struct { ... }

// Service depends on interface, not implementation
type InsightExtractor struct {
    chunkRepo ChunkRepository  // Depends on interface
}
```

---

### 2. Dependency Injection

**Principle**: Explicitly inject all dependencies via constructors.

**Benefits**:
- Testable: Easy to mock dependencies
- Explicit: All dependencies visible
- Flexible: Easy to swap implementations

**Example**:
```go
// Constructor explicitly declares dependencies
func NewGenerateHandler(
    repomixService RepomixService,
    tokenCounter TokenCounter,
    chunkerService ChunkerService,
    // ... all dependencies
) *GenerateHandler {
    return &GenerateHandler{
        repomixService: repomixService,
        tokenCounter:   tokenCounter,
        chunkerService: chunkerService,
        // ...
    }
}

// Container manages dependency graph
func NewContainer(cfg *Config) (*Container, error) {
    // Repositories
    fileRepo := filesystem.NewFileRepository(cfg.OutputDir)
    chunkRepo := filesystem.NewChunkRepository(fileRepo)

    // Services
    tokenCounter := analysis.NewTokenCounter()
    chunker := analysis.NewChunkerService(tokenCounter)

    // Handlers
    generateHandler := handler.NewGenerateHandler(
        repomixService,
        tokenCounter,
        chunker,
        // ...
    )

    return &Container{
        GenerateHandler: generateHandler,
        // ...
    }
}
```

---

### 3. Repository Pattern

**Principle**: Abstract data persistence behind interfaces.

**Benefits**:
- Testable: Mock repositories in tests
- Flexible: Switch storage (filesystem → database)
- Isolated: Domain logic doesn't depend on storage details

**Example**:
```go
// Interface
type RunRepository interface {
    Create(ctx context.Context, runID string, metadata RunMetadata) error
    Get(ctx context.Context, runID string) (*Run, error)
    List(ctx context.Context) ([]Run, error)
}

// Filesystem implementation
type FilesystemRunRepository struct { ... }

// Could add database implementation
type PostgresRunRepository struct { ... }

// Service doesn't care about implementation
type GenerateHandler struct {
    runRepo RunRepository  // Works with any implementation
}
```

---

### 4. Strategy Pattern

**Used For**: Install strategies, chunking strategies

**Example**:
```go
// Strategy interface
type InstallStrategy interface {
    Install(ctx context.Context, plan *InstallPlan) error
}

// Concrete strategies
type MergeStrategy struct { ... }
type ReplaceStrategy struct { ... }
type SelectiveStrategy struct { ... }

// Context uses strategy
type InstallPlanner struct {
    strategy InstallStrategy
}

func (p *InstallPlanner) SetStrategy(strategy InstallStrategy) {
    p.strategy = strategy
}
```

---

### 5. Builder Pattern

**Used For**: Prompt construction, context assembly

**Example**:
```go
type PromptBuilder struct {
    systemPrompt string
    context      []string
    instructions []string
}

func (b *PromptBuilder) WithSystem(prompt string) *PromptBuilder {
    b.systemPrompt = prompt
    return b
}

func (b *PromptBuilder) WithContext(ctx string) *PromptBuilder {
    b.context = append(b.context, ctx)
    return b
}

func (b *PromptBuilder) Build() string {
    // Assemble final prompt
}

// Usage
prompt := NewPromptBuilder().
    WithSystem("You are an expert...").
    WithContext(aggregationSummary).
    WithContext(categoryGuidance).
    Build()
```

---

### 6. Decorator Pattern

**Used For**: LLM middleware (caching, rate limiting, retries)

**Example**:
```go
// Core interface
type LLMClient interface {
    Call(ctx context.Context, req LLMRequest) (*LLMResponse, error)
}

// Decorators
type CachingClient struct {
    client LLMClient
    cache  Cache
}

func (c *CachingClient) Call(ctx context.Context, req LLMRequest) (*LLMResponse, error) {
    // Check cache
    if cached, ok := c.cache.Get(req); ok {
        return cached, nil
    }

    // Call wrapped client
    resp, err := c.client.Call(ctx, req)
    if err == nil {
        c.cache.Set(req, resp)
    }
    return resp, err
}

// Chain decorators
client := NewAnthropicClient(apiKey)
client = NewRateLimitingClient(client, limiter)
client = NewRetryClient(client, retrier)
client = NewCachingClient(client, cache)
```

---

## Key Components

### Container

**Purpose**: Dependency injection container managing lifecycle.

**Responsibilities**:
- Load configuration
- Initialize all services and repositories
- Manage resource cleanup
- Provide centralized access to dependencies

**Lifecycle**:
```go
// Create
container, err := NewContainer(cfg)
if err != nil {
    return err
}

// Use
handler := container.GenerateHandler
err = handler.Execute(ctx, opts)

// Cleanup
defer container.Close()
```

---

### HandlerContext

**Purpose**: Shared context for handlers.

**Fields**:
```go
type HandlerContext struct {
    Context context.Context
    Config  *Config
    Verbose bool
    Out     io.Writer
    Err     io.Writer
}
```

**Usage**:
```go
hctx := handler.NewHandlerContext(ctx, cfg, verbose)
err := generateHandler.Execute(hctx, opts)
```

---

## Extension Points

### Adding a New Command

1. **Define command in `commands.go`**:
```go
func newMyCommand(container *Container) *cobra.Command {
    cmd := &cobra.Command{
        Use:   "mycommand",
        Short: "Description",
        RunE: func(cmd *cobra.Command, args []string) error {
            // Parse options
            opts, err := parseMyOptions(cmd, args)

            // Initialize container
            container, err := initializeContainer()
            defer container.Close()

            // Create handler
            h := handler.NewMyHandler(container.SomeService)

            // Execute
            hctx := handler.NewHandlerContext(cmd.Context(), container.Config, verbose)
            return h.Execute(hctx, opts)
        },
    }

    // Add flags
    return cmd
}
```

2. **Create handler in `internal/handler/`**:
```go
type MyHandler struct {
    someService SomeService
}

func (h *MyHandler) Execute(ctx HandlerContext, opts MyOptions) error {
    // Implementation
}
```

3. **Add to root command**:
```go
rootCmd.AddCommand(newMyCommand(containerPlaceholder))
```

---

### Adding a New Service

1. **Define interface in domain layer**:
```go
// internal/domain/service.go
type MyService interface {
    DoSomething(ctx context.Context, input Input) (*Output, error)
}
```

2. **Implement in service layer**:
```go
// internal/service/my/service.go
type myService struct {
    // Dependencies
    someRepo SomeRepository
}

func NewMyService(someRepo SomeRepository) MyService {
    return &myService{someRepo: someRepo}
}

func (s *myService) DoSomething(ctx context.Context, input Input) (*Output, error) {
    // Implementation
}
```

3. **Add to container**:
```go
myService := my.NewMyService(container.SomeRepo)
container.MyService = myService
```

4. **Inject into handlers**:
```go
handler := NewMyHandler(container.MyService)
```

---

### Adding a New Repository

1. **Define interface in domain**:
```go
// internal/domain/repository.go
type MyRepository interface {
    Save(ctx context.Context, data Data) error
    Load(ctx context.Context, id string) (*Data, error)
}
```

2. **Implement in repository layer**:
```go
// internal/repository/filesystem/my_repo.go
type FilesystemMyRepository struct {
    basePath string
}

func (r *FilesystemMyRepository) Save(ctx context.Context, data Data) error {
    // Serialize and save to filesystem
}
```

3. **Add to container**:
```go
myRepo := filesystem.NewMyRepository(cfg.BasePath)
container.MyRepo = myRepo
```

---

## Security Considerations

### API Key Management

- API keys loaded from environment variables
- Never logged or exposed in errors
- Validated on startup

### Input Validation

- All user inputs validated at handler layer
- Path traversal prevention in file operations
- Injection prevention in LLM prompts

### Resource Limits

- Token limits enforced
- Rate limiting for API calls
- Circuit breakers for failures
- Timeout protection

---

## Performance Considerations

### Caching

- LLM responses cached based on prompt hash
- 15-minute TTL for cache entries
- In-memory cache with LRU eviction

### Concurrency

- Chunk processing can be parallelized
- Context propagation for cancellation
- Graceful shutdown on signals

### Optimization

- Lazy initialization of services
- Streaming for large files
- Incremental processing where possible

---

## Testing Strategy

### Unit Tests

- Service layer: Mock dependencies
- Repository layer: In-memory implementations
- Handler layer: Mock services

### Integration Tests

- Full command execution with test fixtures
- Golden file testing for outputs
- CI/CD validation

### Benchmarks

- Token counting performance
- Chunking performance
- Caching effectiveness

---

## Future Architecture Considerations

### Potential Enhancements

1. **Database Backend**: Replace filesystem repositories with PostgreSQL
2. **Distributed Processing**: Process chunks in parallel across workers
3. **Plugin System**: Load custom analyzers and formatters
4. **Web UI**: Add HTTP server for browser-based interface
5. **Multi-LLM Support**: Abstract LLM client for multiple providers

### Scalability

Current architecture supports:
- Repositories up to 10M LOC
- Concurrent command execution
- Multiple runs per repository

For larger scale:
- Consider distributed queue for chunk processing
- Add database for faster querying
- Implement horizontal scaling

---

## References

- [User Guide](user-guide.md) - End-user documentation
- [API Reference](api-reference.md) - Service layer APIs
- [Development Guide](development.md) - Contributing guidelines
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html) - Robert C. Martin
