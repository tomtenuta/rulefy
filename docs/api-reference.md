# Rulefy API Reference

## Overview

This document describes the service layer APIs for programmatic use of Rulefy. The service layer follows clean architecture principles with clear separation of concerns.

## Table of Contents

1. [Analysis Services](#analysis-services)
2. [Aggregation Services](#aggregation-services)
3. [LLM Services](#llm-services)
4. [Targeting Services](#targeting-services)
5. [Install Services](#install-services)
6. [Repository Interfaces](#repository-interfaces)
7. [Domain Models](#domain-models)
8. [Configuration](#configuration)

---

## Analysis Services

### TokenCounter

Counts tokens in text using tiktoken encoding.

**Package**: `internal/service/analysis`

**Interface**:
```go
type TokenCounter interface {
    Count(ctx context.Context, text string) (int, error)
    CountWithModel(ctx context.Context, text string, model string) (int, error)
}
```

**Methods**:

- **Count**: Count tokens using default encoding (cl100k_base)
  - **Parameters**: `ctx context.Context`, `text string`
  - **Returns**: `int` (token count), `error`
  - **Example**:
    ```go
    count, err := tokenCounter.Count(ctx, "Hello, world!")
    if err != nil {
        return err
    }
    fmt.Printf("Tokens: %d\n", count)
    ```

- **CountWithModel**: Count tokens for specific model
  - **Parameters**: `ctx context.Context`, `text string`, `model string`
  - **Returns**: `int`, `error`

**Supported Encodings**:
- `cl100k_base` (GPT-4, Claude)
- `p50k_base` (GPT-3.5)
- `r50k_base` (GPT-3)

---

### ChunkerService

Splits large text into token-bounded chunks.

**Package**: `internal/service/analysis`

**Interface**:
```go
type ChunkerService interface {
    Chunk(ctx context.Context, content string, maxTokens int) ([]Chunk, error)
}

type Chunk struct {
    ID       string
    Content  string
    Tokens   int
    Sequence int
}
```

**Methods**:

- **Chunk**: Split content into chunks
  - **Parameters**: `ctx context.Context`, `content string`, `maxTokens int`
  - **Returns**: `[]Chunk`, `error`
  - **Behavior**:
    - Splits on paragraph boundaries when possible
    - Preserves code blocks
    - Adds overlap between chunks
    - Ensures no chunk exceeds maxTokens
  - **Example**:
    ```go
    chunks, err := chunker.Chunk(ctx, largeContent, 100000)
    if err != nil {
        return err
    }
    for _, chunk := range chunks {
        fmt.Printf("Chunk %d: %d tokens\n", chunk.Sequence, chunk.Tokens)
    }
    ```

**Chunking Strategy**:
1. Attempt paragraph-level splits
2. Fall back to sentence-level splits
3. Last resort: word-level splits
4. Add 10% overlap between chunks for context

---

### KeywordExtractor

Extracts meaningful keywords from text.

**Package**: `internal/service/analysis`

**Interface**:
```go
type KeywordExtractor interface {
    Extract(ctx context.Context, text string, maxKeywords int) ([]string, error)
}
```

**Methods**:

- **Extract**: Extract top keywords
  - **Parameters**: `ctx context.Context`, `text string`, `maxKeywords int`
  - **Returns**: `[]string`, `error`
  - **Algorithm**: TF-IDF with stop word removal
  - **Example**:
    ```go
    keywords, err := extractor.Extract(ctx, chunkContent, 10)
    if err != nil {
        return err
    }
    fmt.Printf("Keywords: %v\n", keywords)
    ```

**Stop Words**: Common words (the, is, at, etc.) are filtered

---

### InsightExtractor

Extracts structured insights from code chunks.

**Package**: `internal/service/analysis`

**Interface**:
```go
type InsightExtractor interface {
    Extract(ctx context.Context, chunk Chunk, keywords []string) (*ChunkInsight, error)
}

type ChunkInsight struct {
    ChunkID     string
    Summary     string
    Patterns    []string
    AntiPatterns []string
    Dependencies []string
    Keywords    []string
    Importance  float64
    Confidence  float64
}
```

**Methods**:

- **Extract**: Extract insights from chunk
  - **Parameters**: `ctx context.Context`, `chunk Chunk`, `keywords []string`
  - **Returns**: `*ChunkInsight`, `error`
  - **Process**:
    1. Analyze code patterns
    2. Identify anti-patterns
    3. Extract dependencies
    4. Calculate importance score
    5. Assess confidence level
  - **Example**:
    ```go
    insight, err := insightExtractor.Extract(ctx, chunk, keywords)
    if err != nil {
        return err
    }
    fmt.Printf("Summary: %s\n", insight.Summary)
    fmt.Printf("Patterns: %v\n", insight.Patterns)
    ```

**Scoring**:
- **Importance**: 0.0-1.0 (based on pattern frequency and complexity)
- **Confidence**: 0.0-1.0 (based on code clarity and completeness)

---

### ClusteringService

Clusters similar insights using semantic similarity.

**Package**: `internal/service/analysis`

**Interface**:
```go
type ClusteringService interface {
    Cluster(ctx context.Context, insights []ChunkInsight, threshold float64) ([]Cluster, error)
}

type Cluster struct {
    ID       string
    Insights []ChunkInsight
    Centroid []float64
    Label    string
}
```

**Methods**:

- **Cluster**: Group similar insights
  - **Parameters**: `ctx context.Context`, `insights []ChunkInsight`, `threshold float64`
  - **Returns**: `[]Cluster`, `error`
  - **Algorithm**: Hierarchical clustering with cosine similarity
  - **Threshold**: 0.0-1.0 (higher = more aggressive clustering)
  - **Example**:
    ```go
    clusters, err := clustering.Cluster(ctx, insights, 0.3)
    if err != nil {
        return err
    }
    for _, cluster := range clusters {
        fmt.Printf("Cluster %s: %d insights\n", cluster.Label, len(cluster.Insights))
    }
    ```

**Similarity Metrics**:
- Keyword overlap
- Pattern similarity
- Dependency matching
- Semantic embedding distance

---

## Aggregation Services

### AggregatorService

Aggregates and synthesizes insights across clusters.

**Package**: `internal/service/aggregation`

**Interface**:
```go
type AggregatorService interface {
    Aggregate(ctx context.Context, req AggregateRequest) (*AggregatedSummary, error)
}

type AggregateRequest struct {
    Insights          []ChunkInsight
    Clusters          []Cluster
    MaxTokens         int
    PreserveExamples  bool
    DetectConflicts   bool
}

type AggregatedSummary struct {
    Overview       string
    ClusterSummaries []ClusterSummary
    Conflicts      []Conflict
    Examples       []CodeExample
    TotalInsights  int
    TokenCount     int
}
```

**Methods**:

- **Aggregate**: Synthesize insights into summary
  - **Parameters**: `ctx context.Context`, `req AggregateRequest`
  - **Returns**: `*AggregatedSummary`, `error`
  - **Process**:
    1. Generate overview from all clusters
    2. Summarize each cluster
    3. Detect conflicting guidance (if enabled)
    4. Collect representative examples (if enabled)
    5. Format as markdown
  - **Example**:
    ```go
    req := AggregateRequest{
        Insights:         allInsights,
        Clusters:         clusters,
        MaxTokens:        5000,
        PreserveExamples: true,
        DetectConflicts:  true,
    }
    summary, err := aggregator.Aggregate(ctx, req)
    if err != nil {
        return err
    }
    fmt.Printf("Overview: %s\n", summary.Overview)
    ```

**Aggregation Output**:
- `summary.md`: Main aggregation document
- `clusters.json`: Programmatic cluster data
- `conflicts.md`: Conflicting guidance (if detected)
- `examples.md`: Code examples (if preserved)

---

### ConflictDetector

Identifies conflicting guidance across insights.

**Package**: `internal/service/aggregation`

**Interface**:
```go
type ConflictDetector interface {
    Detect(ctx context.Context, insights []ChunkInsight) ([]Conflict, error)
}

type Conflict struct {
    Type        string
    Description string
    Insights    []string // IDs
    Severity    string   // low, medium, high
}
```

**Methods**:

- **Detect**: Find conflicting patterns
  - **Parameters**: `ctx context.Context`, `insights []ChunkInsight`
  - **Returns**: `[]Conflict`, `error`
  - **Conflict Types**:
    - Pattern contradictions
    - Anti-pattern violations
    - Dependency conflicts
    - Style inconsistencies
  - **Example**:
    ```go
    conflicts, err := detector.Detect(ctx, insights)
    if err != nil {
        return err
    }
    for _, conflict := range conflicts {
        fmt.Printf("[%s] %s: %s\n", conflict.Severity, conflict.Type, conflict.Description)
    }
    ```

**Severity Levels**:
- **High**: Critical contradictions (e.g., "never use X" vs "always use X")
- **Medium**: Inconsistent practices
- **Low**: Style variations

---

### ExampleCollector

Collects representative code examples from insights.

**Package**: `internal/service/aggregation`

**Interface**:
```go
type ExampleCollector interface {
    Collect(ctx context.Context, insights []ChunkInsight, maxExamples int) ([]CodeExample, error)
}

type CodeExample struct {
    Pattern     string
    Code        string
    Language    string
    Source      string // Chunk ID
    Explanation string
}
```

**Methods**:

- **Collect**: Gather representative examples
  - **Parameters**: `ctx context.Context`, `insights []ChunkInsight`, `maxExamples int`
  - **Returns**: `[]CodeExample`, `error`
  - **Selection Criteria**:
    - High importance score
    - Clear pattern demonstration
    - Diverse pattern coverage
    - Readable and concise
  - **Example**:
    ```go
    examples, err := collector.Collect(ctx, insights, 10)
    if err != nil {
        return err
    }
    for _, ex := range examples {
        fmt.Printf("Pattern: %s\n%s\n", ex.Pattern, ex.Code)
    }
    ```

---

### MarkdownBuilder

Builds formatted markdown from aggregation data.

**Package**: `internal/service/aggregation`

**Interface**:
```go
type MarkdownBuilder interface {
    Build(ctx context.Context, summary *AggregatedSummary) (string, error)
}
```

**Methods**:

- **Build**: Generate markdown document
  - **Parameters**: `ctx context.Context`, `summary *AggregatedSummary`
  - **Returns**: `string`, `error`
  - **Format**:
    ```markdown
    # Aggregation Summary

    ## Overview
    [High-level synthesis]

    ## Clusters

    ### Cluster 1: [Label]
    [Summary]

    #### Key Insights
    - Insight 1
    - Insight 2

    <details>
    <summary>Source Excerpts (5)</summary>
    [Linked excerpts]
    </details>
    ```
  - **Example**:
    ```go
    markdown, err := builder.Build(ctx, summary)
    if err != nil {
        return err
    }
    os.WriteFile("summary.md", []byte(markdown), 0644)
    ```

---

## LLM Services

### AnthropicClient

Client for Anthropic Claude API.

**Package**: `internal/service/llm`

**Interface**:
```go
type LLMClient interface {
    Call(ctx context.Context, req LLMRequest) (*LLMResponse, error)
}

type LLMRequest struct {
    Model       string
    Messages    []Message
    MaxTokens   int
    Temperature float64
    SystemPrompt string
}

type LLMResponse struct {
    Content     string
    TokensUsed  int
    Model       string
    StopReason  string
}
```

**Methods**:

- **Call**: Make LLM API call
  - **Parameters**: `ctx context.Context`, `req LLMRequest`
  - **Returns**: `*LLMResponse`, `error`
  - **Features**:
    - Automatic retries with exponential backoff
    - Rate limiting
    - Circuit breaker for failures
    - Response caching
    - Cost tracking
  - **Example**:
    ```go
    req := LLMRequest{
        Model:     "claude-opus-4-1-20250805",
        Messages:  []Message{{Role: "user", Content: "Analyze this code..."}},
        MaxTokens: 4096,
    }
    resp, err := client.Call(ctx, req)
    if err != nil {
        return err
    }
    fmt.Printf("Response: %s\n", resp.Content)
    ```

**Supported Models**:
- `claude-opus-4-1-20250805` (most capable)
- `claude-sonnet-3-5` (balanced)
- `claude-haiku-3` (fast)

---

### PromptBuilder

Constructs prompts for LLM calls.

**Package**: `internal/service/llm`

**Interface**:
```go
type PromptBuilder interface {
    BuildCategorization(ctx context.Context, req CategorizationRequest) (string, error)
    BuildSynthesis(ctx context.Context, req SynthesisRequest) (string, error)
    BuildCharter(ctx context.Context, req CharterRequest) (string, error)
}
```

**Methods**:

- **BuildCategorization**: Prompt for category discovery
  - **Parameters**: `ctx context.Context`, `req CategorizationRequest`
  - **Returns**: `string`, `error`

- **BuildSynthesis**: Prompt for rule synthesis
  - **Parameters**: `ctx context.Context`, `req SynthesisRequest`
  - **Returns**: `string`, `error`

- **BuildCharter**: Prompt for charter generation
  - **Parameters**: `ctx context.Context`, `req CharterRequest`
  - **Returns**: `string`, `error`

**Example**:
```go
req := CategorizationRequest{
    Summary:        aggregatedSummary,
    MaxCategories:  10,
    SynthesisLevel: 8,
}
prompt, err := promptBuilder.BuildCategorization(ctx, req)
if err != nil {
    return err
}
```

---

### CostTracker

Tracks LLM API costs and usage.

**Package**: `internal/service/llm`

**Interface**:
```go
type CostTracker interface {
    Track(ctx context.Context, model string, tokensIn int, tokensOut int) error
    GetTotal(ctx context.Context) (float64, error)
    GetBreakdown(ctx context.Context) (map[string]CostBreakdown, error)
}

type CostBreakdown struct {
    Model      string
    Calls      int
    TokensIn   int
    TokensOut  int
    Cost       float64
}
```

**Methods**:

- **Track**: Record API call cost
- **GetTotal**: Get total cost across all calls
- **GetBreakdown**: Get per-model cost breakdown

**Example**:
```go
err := costTracker.Track(ctx, "claude-opus-4", 1000, 500)
if err != nil {
    return err
}

total, err := costTracker.GetTotal(ctx)
fmt.Printf("Total cost: $%.2f\n", total)
```

**Pricing** (as of 2025-01):
- Claude Opus: $15/M input, $75/M output
- Claude Sonnet: $3/M input, $15/M output
- Claude Haiku: $0.25/M input, $1.25/M output

---

### LLMOrchestrator

Orchestrates complex multi-LLM workflows.

**Package**: `internal/service/llm`

**Interface**:
```go
type LLMOrchestrator interface {
    Categorize(ctx context.Context, req CategorizationRequest) (*CategorizationResult, error)
    Synthesize(ctx context.Context, req SynthesisRequest) (*SynthesisResult, error)
    GenerateCharter(ctx context.Context, req CharterRequest) (*CharterResult, error)
}
```

**Methods**:

- **Categorize**: Discover and create categories
  - **Process**:
    1. Analyze aggregation for themes
    2. Discover natural categories
    3. Assign insights to categories
    4. Validate category coherence
  - **Example**:
    ```go
    req := CategorizationRequest{
        Summary:        summary,
        MaxCategories:  10,
        SynthesisLevel: 8,
    }
    result, err := orchestrator.Categorize(ctx, req)
    if err != nil {
        return err
    }
    ```

- **Synthesize**: Generate rules for category
  - **Process**:
    1. Build context from category insights
    2. Generate rule content
    3. Format as Cursor rule
    4. Validate structure
  - **Example**:
    ```go
    req := SynthesisRequest{
        Category: category,
        Insights: insights,
    }
    result, err := orchestrator.Synthesize(ctx, req)
    ```

- **GenerateCharter**: Create project charter
  - **Process**:
    1. Assemble cross-cutting themes
    2. Generate high-level guidance
    3. Format as charter rule
  - **Example**:
    ```go
    req := CharterRequest{
        Summary:    summary,
        Categories: categories,
    }
    result, err := orchestrator.GenerateCharter(ctx, req)
    ```

---

## Targeting Services

### ContextBuilder

Assembles context for targeted rule generation.

**Package**: `internal/service/targeting`

**Interface**:
```go
type ContextBuilder interface {
    BuildContext(ctx context.Context, req ContextRequest) (*PromptContext, error)
}

type ContextRequest struct {
    Request              string
    MaxTokens            int
    IncludeAggregated    bool
    IncludeCategorized   bool
    IncludeChunkSummaries bool
    CategoryPatterns     []string
    SpecIDs              []string
}

type PromptContext struct {
    Request     string
    Segments    []ContextSegment
    TokenCount  int
}

type ContextSegment struct {
    Type    string // aggregated, categorized, spec, chunk
    Content string
    Source  string
    Tokens  int
}
```

**Methods**:

- **BuildContext**: Assemble relevant context
  - **Parameters**: `ctx context.Context`, `req ContextRequest`
  - **Returns**: `*PromptContext`, `error`
  - **Process**:
    1. Parse user request
    2. Find relevant categories
    3. Load aggregation summary
    4. Include spec segments
    5. Prioritize and truncate to fit token budget
  - **Example**:
    ```go
    req := ContextRequest{
        Request:            "Add error handling",
        MaxTokens:          50000,
        IncludeAggregated:  true,
        IncludeCategorized: true,
        CategoryPatterns:   []string{"error-*", "resilience-*"},
    }
    context, err := contextBuilder.BuildContext(ctx, req)
    ```

**Token Management**:
- Prioritizes most relevant segments
- Truncates gracefully if over budget
- Preserves balance across source types

---

### ProfileMatcher

Matches user requests to relevant profiles and categories.

**Package**: `internal/service/targeting`

**Interface**:
```go
type ProfileMatcher interface {
    Match(ctx context.Context, request string, categories []Category) ([]CategoryMatch, error)
}

type CategoryMatch struct {
    Category  Category
    Score     float64
    Rationale string
}
```

**Methods**:

- **Match**: Find relevant categories
  - **Parameters**: `ctx context.Context`, `request string`, `categories []Category`
  - **Returns**: `[]CategoryMatch`, `error`
  - **Scoring**:
    - Keyword matching
    - Semantic similarity
    - Pattern relevance
  - **Example**:
    ```go
    matches, err := matcher.Match(ctx, "Add retry logic", categories)
    if err != nil {
        return err
    }
    for _, match := range matches {
        fmt.Printf("Category: %s (score: %.2f)\n", match.Category.Name, match.Score)
    }
    ```

**Matching Algorithm**:
1. Extract keywords from request
2. Compare against category keywords and patterns
3. Calculate relevance score
4. Rank and filter by threshold

---

### CritiqueService

Evaluates and improves generated rules.

**Package**: `internal/service/targeting`

**Interface**:
```go
type CritiqueService interface {
    Critique(ctx context.Context, rule string) (*CritiqueResult, error)
}

type CritiqueResult struct {
    Clarity       Score
    Specificity   Score
    Actionability Score
    Completeness  Score
    Consistency   Score
    Overall       Score
    Suggestions   []string
}

type Score struct {
    Value   int    // 0-100
    Comment string
}
```

**Methods**:

- **Critique**: Assess rule quality
  - **Parameters**: `ctx context.Context`, `rule string`
  - **Returns**: `*CritiqueResult`, `error`
  - **Evaluation Criteria**:
    - **Clarity**: Is it easy to understand?
    - **Specificity**: Is it concrete and detailed?
    - **Actionability**: Can developers act on it?
    - **Completeness**: Does it cover essential aspects?
    - **Consistency**: Does it align with best practices?
  - **Example**:
    ```go
    result, err := critiqueService.Critique(ctx, generatedRule)
    if err != nil {
        return err
    }
    fmt.Printf("Overall: %d/100\n", result.Overall.Value)
    for _, suggestion := range result.Suggestions {
        fmt.Printf("- %s\n", suggestion)
    }
    ```

---

## Install Services

### InstallPlanner

Plans rule installation strategy.

**Package**: `internal/service/install`

**Interface**:
```go
type InstallPlanner interface {
    Plan(ctx context.Context, req InstallRequest) (*InstallPlan, error)
}

type InstallRequest struct {
    RunID          string
    CursorDir      string
    Include        []string
    Exclude        []string
    CharterOnly    bool
    CategoriesOnly bool
    PruneStale     bool
}

type InstallPlan struct {
    Charter    *RuleInstallation
    Categories []RuleInstallation
    Removals   []string
}

type RuleInstallation struct {
    Source      string
    Destination string
    Action      string // install, update, skip
    Reason      string
}
```

**Methods**:

- **Plan**: Create installation plan
  - **Parameters**: `ctx context.Context`, `req InstallRequest`
  - **Returns**: `*InstallPlan`, `error`
  - **Example**:
    ```go
    req := InstallRequest{
        RunID:       "run-2025-11-14",
        CursorDir:   ".cursor/rules",
        PruneStale:  true,
    }
    plan, err := planner.Plan(ctx, req)
    ```

---

### RuleApplier

Applies installation plan.

**Package**: `internal/service/install`

**Interface**:
```go
type RuleApplier interface {
    Apply(ctx context.Context, plan *InstallPlan) error
}
```

**Methods**:

- **Apply**: Execute installation
  - **Parameters**: `ctx context.Context`, `plan *InstallPlan`
  - **Returns**: `error`
  - **Operations**:
    - Copy rule files
    - Update existing rules
    - Remove stale rules
    - Create directory structure
  - **Example**:
    ```go
    err := applier.Apply(ctx, plan)
    if err != nil {
        return fmt.Errorf("installation failed: %w", err)
    }
    ```

---

### BackupManager

Manages rule backups.

**Package**: `internal/service/install`

**Interface**:
```go
type BackupManager interface {
    Create(ctx context.Context, dir string) (string, error)
    Restore(ctx context.Context, backupPath string, dir string) error
    List(ctx context.Context, dir string) ([]BackupInfo, error)
}

type BackupInfo struct {
    Path      string
    Timestamp time.Time
    Size      int64
}
```

**Methods**:

- **Create**: Create backup
- **Restore**: Restore from backup
- **List**: List available backups

**Example**:
```go
backupPath, err := backupMgr.Create(ctx, ".cursor/rules")
if err != nil {
    return err
}
fmt.Printf("Backup created: %s\n", backupPath)
```

---

## Repository Interfaces

### ChunkRepository

Persists chunk insights.

**Package**: `internal/domain`

**Interface**:
```go
type ChunkRepository interface {
    Save(ctx context.Context, runID string, insights []ChunkInsight) error
    Load(ctx context.Context, runID string) ([]ChunkInsight, error)
    Delete(ctx context.Context, runID string) error
}
```

---

### CategoryRepository

Persists categorization results.

**Package**: `internal/domain`

**Interface**:
```go
type CategoryRepository interface {
    SaveManifest(ctx context.Context, runID string, manifest CategoryManifest) error
    LoadManifest(ctx context.Context, runID string) (*CategoryManifest, error)
    SaveRule(ctx context.Context, runID string, categoryID string, rule string) error
    LoadRule(ctx context.Context, runID string, categoryID string) (string, error)
    ListCategories(ctx context.Context, runID string) ([]string, error)
}

type CategoryManifest struct {
    RunID      string
    Categories []CategoryDefinition
    Timestamp  time.Time
}

type CategoryDefinition struct {
    ID          string
    Name        string
    Description string
    Insights    []string
    RuleFile    string
}
```

---

### RunRepository

Manages run lifecycle.

**Package**: `internal/domain`

**Interface**:
```go
type RunRepository interface {
    Create(ctx context.Context, runID string, metadata RunMetadata) error
    Get(ctx context.Context, runID string) (*Run, error)
    List(ctx context.Context) ([]Run, error)
    UpdateLatest(ctx context.Context, runID string) error
    GetLatest(ctx context.Context) (*Run, error)
    Delete(ctx context.Context, runID string) error
}

type Run struct {
    ID       string
    Metadata RunMetadata
    Status   string
    Created  time.Time
    Updated  time.Time
}

type RunMetadata struct {
    Description string
    Repository  string
    Chunks      int
    Categories  int
    HasCharter  bool
}
```

---

### SpecRepository

Manages specifications.

**Package**: `internal/domain`

**Interface**:
```go
type SpecRepository interface {
    SaveManifest(ctx context.Context, manifest SpecManifest) error
    LoadManifest(ctx context.Context) (*SpecManifest, error)
    SaveSegment(ctx context.Context, segment SpecSegment) error
    LoadSegment(ctx context.Context, id string) (*SpecSegment, error)
    ListSegments(ctx context.Context) ([]SpecSegment, error)
    DeleteSegment(ctx context.Context, id string) error
}

type SpecManifest struct {
    Version  string
    Segments []SpecSegmentMeta
}

type SpecSegment struct {
    ID          string
    Title       string
    Description string
    Tags        []string
    Content     string
}
```

---

### AggregationRepository

Persists aggregation artifacts.

**Package**: `internal/domain`

**Interface**:
```go
type AggregationRepository interface {
    SaveSummary(ctx context.Context, runID string, summary *AggregatedSummary) error
    LoadSummary(ctx context.Context, runID string) (*AggregatedSummary, error)
    SaveClusters(ctx context.Context, runID string, clusters []Cluster) error
    LoadClusters(ctx context.Context, runID string) ([]Cluster, error)
}
```

---

## Domain Models

### ChunkInsight

Represents insights extracted from code chunk.

```go
type ChunkInsight struct {
    ChunkID      string
    Summary      string
    Patterns     []string
    AntiPatterns []string
    Dependencies []string
    Keywords     []string
    Importance   float64
    Confidence   float64
    Embedding    []float64
}
```

---

### CategoryDefinition

Defines a rule category.

```go
type CategoryDefinition struct {
    ID          string
    Name        string
    Description string
    Insights    []string
    RuleFile    string
    Group       string
    Priority    int
}
```

---

### SpecSegment

Specification segment for rule generation.

```go
type SpecSegment struct {
    ID          string
    Title       string
    Description string
    Tags        []string
    Content     string
    Metadata    map[string]interface{}
}
```

---

### AggregatedSummary

Aggregation output.

```go
type AggregatedSummary struct {
    Overview         string
    ClusterSummaries []ClusterSummary
    Conflicts        []Conflict
    Examples         []CodeExample
    TotalInsights    int
    TokenCount       int
}

type ClusterSummary struct {
    Label      string
    Summary    string
    Insights   []string
    Importance float64
    Excerpts   []string
}
```

---

## Configuration

### Config Structure

```go
type Config struct {
    // API Keys
    AnthropicAPIKey string

    // LLM Settings
    Provider    string
    MaxTokens   int
    Temperature float64

    // Paths
    OutputDir string
    SpecsDir  string
    CursorDir string

    // Chunking
    ChunkSize  int
    ChunkDelay int

    // Aggregation
    AggregationThreshold float64
    ClusterSimilarity    float64
    MaxAggregationTokens int

    // Categorization
    SynthesisLevel   int
    MaxCategories    int
    MinCategorySize  int

    // Run Management
    KeepRuns bool
    MaxRuns  int
}
```

### Loading Configuration

```go
import "github.com/niklub/rulefy/internal/config"

// Load from environment and config files
cfg, err := config.Load()
if err != nil {
    return err
}

// Access settings
fmt.Printf("Provider: %s\n", cfg.Provider)
fmt.Printf("Output: %s\n", cfg.OutputDir)
```

### Validation Rules

- `AnthropicAPIKey`: Required for LLM calls
- `ChunkSize`: 10,000 - 200,000 tokens
- `AggregationThreshold`: 0.0 - 1.0
- `SynthesisLevel`: 1 - 10
- `MaxCategories`: 3 - 20

---

## Usage Examples

### Complete Analysis Pipeline

```go
package main

import (
    "context"
    "github.com/niklub/rulefy/internal/config"
    "github.com/niklub/rulefy/internal/service/analysis"
    "github.com/niklub/rulefy/internal/service/aggregation"
    "github.com/niklub/rulefy/internal/service/llm"
)

func main() {
    ctx := context.Background()
    cfg, _ := config.Load()

    // Initialize services
    tokenCounter := analysis.NewTokenCounter()
    chunker := analysis.NewChunkerService(tokenCounter)
    insightExtractor := analysis.NewInsightExtractor()
    clustering := analysis.NewClusteringService()
    aggregator := aggregation.NewAggregatorService()

    // Analyze repository
    content := loadRepositoryContent()
    chunks, _ := chunker.Chunk(ctx, content, cfg.ChunkSize)

    // Extract insights
    var insights []analysis.ChunkInsight
    for _, chunk := range chunks {
        insight, _ := insightExtractor.Extract(ctx, chunk, nil)
        insights = append(insights, *insight)
    }

    // Cluster insights
    clusters, _ := clustering.Cluster(ctx, insights, cfg.ClusterSimilarity)

    // Aggregate
    req := aggregation.AggregateRequest{
        Insights:         insights,
        Clusters:         clusters,
        MaxTokens:        cfg.MaxAggregationTokens,
        PreserveExamples: true,
        DetectConflicts:  true,
    }
    summary, _ := aggregator.Aggregate(ctx, req)

    // Generate rules with LLM
    llmClient := llm.NewAnthropicClient(cfg)
    orchestrator := llm.NewOrchestrator(llmClient)

    catReq := llm.CategorizationRequest{
        Summary:        summary,
        MaxCategories:  cfg.MaxCategories,
        SynthesisLevel: cfg.SynthesisLevel,
    }
    result, _ := orchestrator.Categorize(ctx, catReq)

    // Save results
    // ...
}
```

---

For more information, see:
- [User Guide](user-guide.md) - End-user documentation
- [Architecture](architecture.md) - System design
- [Development Guide](development.md) - Contributing
