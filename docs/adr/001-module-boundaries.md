# ADR 001: Module Boundaries and Clean Architecture

**Status:** Accepted

**Date:** 2025-11-13

**Context:** Rulify migrates from TypeScript to Go

---

## Context

Rulify processes repositories through multiple distinct stages:

1. **Ingestion** - Repository packaging via repomix, file scanning
2. **Analysis** - Chunking, insight extraction, keyword analysis
3. **Aggregation** - Clustering, conflict detection, synthesis
4. **Categorization** - AI-driven category generation
5. **Synthesis** - Rule file generation per category
6. **Targeting** - Prompt-driven rule generation with context selection
7. **Persistence** - File I/O, manifest management, run tracking
8. **Installation** - Artifact deployment to `.cursor/rules`

The TypeScript implementation mixes concerns: commands contain business logic, services perform I/O, and data models are scattered across files. As we migrate to Go, we need clear boundaries between these stages to enable:

- **Testability**: Each layer testable in isolation
- **Parallelism**: Concurrent processing of independent stages
- **Maintainability**: Clear ownership and responsibility
- **Extensibility**: Easy addition of new providers, formats, workflows

Clean Architecture provides a proven pattern for organizing code by responsibility, with dependencies pointing inward toward the domain.

---

## Decision

We will adopt **Clean Architecture** with the following four layers:

### Layer 1: Domain (`internal/domain/`)

**Purpose:** Pure business logic and entities. No external dependencies.

**Contents:**
- Domain models (structs): `ChunkInsight`, `Category`, `AggregatedSummary`, `RunManifest`
- Domain interfaces: Repository interfaces defined here, implemented elsewhere
- Domain errors: Custom error types for business rule violations
- Validation logic: Pure functions validating domain invariants

**Rules:**
- ZERO dependencies on external packages (except stdlib)
- ZERO I/O operations
- Immutable structs preferred
- Validation via constructor functions or methods
- Interfaces defined by consumers (dependency inversion)

**Example:**
```go
package domain

// ChunkInsight is a domain entity
type ChunkInsight struct {
    ChunkID         int
    SourceFile      string
    Summary         string
    BulletPoints    []string
    Keywords        []string
    RawContent      string
    ImportanceScore float64
}

// Validate ensures the insight is well-formed
func (c *ChunkInsight) Validate() error {
    if c.ChunkID < 0 {
        return ErrInvalidChunkID
    }
    if c.Summary == "" {
        return ErrMissingSummary
    }
    return nil
}

// ChunkRepository is defined in domain (dependency inversion)
type ChunkRepository interface {
    Save(ctx context.Context, chunk *ChunkInsight) error
    Load(ctx context.Context, chunkID int, sourceDir string) (*ChunkInsight, error)
    LoadAll(ctx context.Context, sourceDir string) ([]*ChunkInsight, error)
}
```

---

### Layer 2: Service (`internal/service/`)

**Purpose:** Use case orchestration and business workflows.

**Contents:**
- Workflow coordinators: Orchestrate multi-step processes
- Business logic: Algorithms for clustering, matching, scoring
- LLM orchestration: Prompt building, response parsing
- Context builders: Targeted context selection
- Transformation logic: Convert between domain types

**Rules:**
- Depends on domain layer (uses domain types and interfaces)
- Receives dependencies via constructor injection
- Does NOT perform I/O directly (delegates to repositories)
- Returns domain types or errors
- Context-aware: Accepts `context.Context` for cancellation

**Example:**
```go
package aggregation

import (
    "context"
    "github.com/niklub/rulefy/internal/domain"
)

// Aggregator orchestrates the aggregation workflow
type Aggregator struct {
    clusterEngine ClusterEngine
    llmClient     domain.LLMClient
    chunkRepo     domain.ChunkRepository
    logger        *zap.Logger
}

// NewAggregator creates an aggregator with injected dependencies
func NewAggregator(
    clusterEngine ClusterEngine,
    llmClient domain.LLMClient,
    chunkRepo domain.ChunkRepository,
    logger *zap.Logger,
) *Aggregator {
    return &Aggregator{
        clusterEngine: clusterEngine,
        llmClient:     llmClient,
        chunkRepo:     chunkRepo,
        logger:        logger,
    }
}

// Aggregate clusters insights and generates synthesis
func (a *Aggregator) Aggregate(ctx context.Context, insights []*domain.ChunkInsight, opts AggregationOptions) (*domain.AggregatedSummary, error) {
    // Business logic here, no direct I/O
    clusters := a.clusterEngine.Cluster(ctx, insights, opts.SimilarityThreshold)

    prompt := a.buildAggregationPrompt(clusters, opts)

    response, err := a.llmClient.Generate(ctx, prompt)
    if err != nil {
        return nil, fmt.Errorf("LLM generation failed: %w", err)
    }

    return a.parseAggregatedSummary(response), nil
}
```

---

### Layer 3: Repository (`internal/repository/`)

**Purpose:** Infrastructure - data access implementations.

**Contents:**
- File system repositories: Implement domain repository interfaces
- Cache implementations: In-memory, Redis, etc.
- External API clients: Anthropic, OpenAI, etc.
- Persistence logic: File writing, JSON serialization

**Rules:**
- Implements domain repository interfaces
- Depends on domain for interface contracts
- Handles I/O errors and retries
- Thread-safe implementations
- Does NOT contain business logic

**Example:**
```go
package filesystem

import (
    "context"
    "encoding/json"
    "github.com/niklub/rulefy/internal/domain"
    "os"
    "path/filepath"
)

// ChunkRepository implements domain.ChunkRepository for file system
type ChunkRepository struct {
    baseDir string
}

// NewChunkRepository creates a file system chunk repository
func NewChunkRepository(baseDir string) *ChunkRepository {
    return &ChunkRepository{baseDir: baseDir}
}

// Save persists a chunk insight to disk
func (r *ChunkRepository) Save(ctx context.Context, chunk *domain.ChunkInsight) error {
    if err := chunk.Validate(); err != nil {
        return fmt.Errorf("invalid chunk: %w", err)
    }

    filePath := filepath.Join(r.baseDir, fmt.Sprintf("chunk_%d.json", chunk.ChunkID))

    data, err := json.MarshalIndent(chunk, "", "  ")
    if err != nil {
        return fmt.Errorf("marshaling chunk: %w", err)
    }

    if err := os.WriteFile(filePath, data, 0644); err != nil {
        return fmt.Errorf("writing chunk file: %w", err)
    }

    return nil
}

// Load retrieves a chunk insight from disk
func (r *ChunkRepository) Load(ctx context.Context, chunkID int, sourceDir string) (*domain.ChunkInsight, error) {
    filePath := filepath.Join(sourceDir, fmt.Sprintf("chunk_%d.json", chunkID))

    data, err := os.ReadFile(filePath)
    if err != nil {
        return nil, fmt.Errorf("reading chunk file: %w", err)
    }

    var chunk domain.ChunkInsight
    if err := json.Unmarshal(data, &chunk); err != nil {
        return nil, fmt.Errorf("unmarshaling chunk: %w", err)
    }

    return &chunk, nil
}
```

---

### Layer 4: Handler (`internal/handler/`)

**Purpose:** Transport layer - CLI command handlers.

**Contents:**
- CLI command implementations
- Flag parsing and validation
- User interaction (prompts, confirmations)
- Output formatting (progress bars, colored text)
- Coordination of service calls

**Rules:**
- Depends on service layer for business logic
- Thin adapters: minimal logic, mostly delegation
- Handles user I/O (stdin, stdout, stderr)
- Translates between CLI flags and domain types
- Error presentation to users

**Example:**
```go
package handler

import (
    "context"
    "fmt"
    "github.com/niklub/rulefy/internal/service/aggregation"
    "github.com/spf13/cobra"
)

// AggregateHandler handles the aggregate command
type AggregateHandler struct {
    aggregator *aggregation.Aggregator
    chunkRepo  domain.ChunkRepository
}

// NewAggregateHandler creates a handler with injected dependencies
func NewAggregateHandler(
    aggregator *aggregation.Aggregator,
    chunkRepo domain.ChunkRepository,
) *AggregateHandler {
    return &AggregateHandler{
        aggregator: aggregator,
        chunkRepo:  chunkRepo,
    }
}

// Handle processes the aggregate command
func (h *AggregateHandler) Handle(cmd *cobra.Command, args []string) error {
    ctx := cmd.Context()

    // Parse flags
    chunksDir, _ := cmd.Flags().GetString("chunks-dir")
    similarity, _ := cmd.Flags().GetFloat64("cluster-similarity")

    // Validate input
    if chunksDir == "" {
        return fmt.Errorf("chunks directory required")
    }

    // Load insights
    insights, err := h.chunkRepo.LoadAll(ctx, chunksDir)
    if err != nil {
        return fmt.Errorf("loading insights: %w", err)
    }

    // Delegate to service
    opts := aggregation.AggregationOptions{
        SimilarityThreshold: similarity,
    }

    summary, err := h.aggregator.Aggregate(ctx, insights, opts)
    if err != nil {
        return fmt.Errorf("aggregation failed: %w", err)
    }

    // Output to user
    fmt.Printf("✓ Aggregated %d insights into %d clusters\n", len(insights), len(summary.Clusters))

    return nil
}
```

---

## Dependency Flow

```
Handler → Service → Domain ← Repository
```

- Handlers depend on Services
- Services depend on Domain interfaces
- Repositories implement Domain interfaces
- Domain depends on NOTHING (except stdlib)

**Dependency Inversion Principle:** Abstractions (interfaces) are owned by high-level modules (domain), not low-level modules (repository).

---

## Module Organization

```
internal/
  domain/                   # Layer 1: Pure domain
    chunk.go
    category.go
    interfaces.go           # Repository interfaces
    errors.go

  service/                  # Layer 2: Use cases
    aggregation/
      aggregator.go
      cluster_engine.go
    categorization/
      categorizer.go
    targeting/
      context_builder.go

  repository/               # Layer 3: Infrastructure
    filesystem/
      chunk_repo.go         # Implements domain.ChunkRepository
      category_repo.go
    anthropic/
      llm_client.go         # Implements domain.LLMClient

  handler/                  # Layer 4: Transport
    aggregate.go
    categorize.go
    prompt.go
```

---

## Consequences

### Positive

1. **Testability**
   - Domain logic testable with zero mocks
   - Services testable with interface mocks
   - Each layer tested independently

2. **Maintainability**
   - Clear ownership: domain = business rules, service = workflows, repository = I/O
   - Easy to locate code by responsibility
   - Reduced cognitive load

3. **Flexibility**
   - Easy to swap implementations (file system → S3, Anthropic → OpenAI)
   - Easy to add new transport layers (gRPC, HTTP)
   - Business logic independent of infrastructure

4. **Parallelism**
   - Services can be safely called concurrently
   - No hidden shared state
   - Explicit dependencies

### Negative

1. **Boilerplate**
   - More files and interfaces
   - Dependency injection setup required
   - Adapter code between layers

2. **Learning Curve**
   - Team must understand Clean Architecture
   - Requires discipline to maintain boundaries

3. **Initial Overhead**
   - Takes longer to set up initially
   - More upfront design needed

### Mitigations

- **Boilerplate:** Use code generation for repository implementations
- **Learning Curve:** Create templates and examples for common patterns
- **Overhead:** Accept this as investment in long-term maintainability

---

## Validation

We will validate this decision by:

1. **Review:** All new packages must clearly belong to one layer
2. **Linting:** Custom linter rules to prevent layer violations
3. **Testing:** Measure test coverage per layer (target: >80% for domain and service)
4. **Metrics:** Track coupling metrics between layers

---

## Related Decisions

- ADR 002: Concurrency Model (builds on this layering)
- ADR 003: Error Handling (uses domain errors defined here)
- ADR 004: Observability (instrumenting each layer)

---

## References

- Robert C. Martin, "Clean Architecture" (2017)
- Alistair Cockburn, "Hexagonal Architecture" (2005)
- Go Standard Project Layout: https://github.com/golang-standards/project-layout
