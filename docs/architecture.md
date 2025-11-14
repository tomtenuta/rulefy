# Rulefy Architecture

## Overview

Rulefy is built following **Clean Architecture** principles with clear separation between layers and explicit dependency injection. The system is designed for maintainability, testability, and extensibility.

## Table of Contents

1. [System Architecture](#system-architecture)
2. [Layers](#layers)
3. [Component Diagram](#component-diagram)
4. [Data Flow](#data-flow)
5. [Design Patterns](#design-patterns)
6. [Key Components](#key-components)
7. [Extension Points](#extension-points)

---

## System Architecture

### High-Level Overview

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
