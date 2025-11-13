# ADR 003: Error Handling Strategy

**Status:** Accepted

**Date:** 2025-11-13

**Context:** Rulify migrates from TypeScript to Go

---

## Context

Rulify encounters errors from multiple sources:

1. **File System:** Missing files, permission errors, disk full
2. **External APIs:** Anthropic API errors, rate limits, network failures
3. **User Input:** Invalid flags, malformed configs, missing required args
4. **Parsing:** Invalid JSON, malformed markdown, bad YAML frontmatter
5. **Validation:** Domain rule violations, inconsistent state
6. **Business Logic:** Conflicting operations, insufficient data

The TypeScript implementation uses basic `throw new Error()` with string messages. This makes it difficult to:

- Distinguish between error types programmatically
- Provide actionable guidance to users
- Retry transient errors
- Log detailed errors while showing generic messages to users
- Maintain error context through the call stack

Go's error handling requires explicit checks (`if err != nil`), which can be verbose but makes error paths visible. We need a strategy that:

- **Distinguishes error types** for appropriate handling
- **Preserves context** through error wrapping
- **Guides users** with actionable messages
- **Enables debugging** with detailed internal logs
- **Supports retries** for transient failures

---

## Decision

We will implement a **layered error handling strategy** with custom error types, explicit wrapping, and context preservation.

### 1. Custom Error Types for Domain Errors

Define sentinel errors and custom error types in domain layer:

```go
package domain

import "errors"

// Sentinel errors for common domain violations
var (
    ErrInvalidChunkID        = errors.New("chunk ID must be non-negative")
    ErrMissingSummary        = errors.New("chunk summary is required")
    ErrMissingSourceFile     = errors.New("source file path is required")
    ErrRunNotFound           = errors.New("run not found")
    ErrRunNotApproved        = errors.New("run is not approved")
    ErrDuplicateCategory     = errors.New("duplicate category ID")
    ErrInsufficientInsights  = errors.New("insufficient insights for categorization")
)

// Custom error types for structured information
type ValidationError struct {
    Field   string
    Value   interface{}
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed for %s: %s (value: %v)", e.Field, e.Message, e.Value)
}

type RateLimitError struct {
    RetryAfter time.Duration
    Provider   string
}

func (e *RateLimitError) Error() string {
    return fmt.Sprintf("%s rate limit exceeded, retry after %v", e.Provider, e.RetryAfter)
}

func (e *RateLimitError) IsRetryable() bool {
    return true
}

type APIError struct {
    StatusCode int
    Provider   string
    Message    string
    Retryable  bool
}

func (e *APIError) Error() string {
    return fmt.Sprintf("%s API error (status %d): %s", e.Provider, e.StatusCode, e.Message)
}

func (e *APIError) IsRetryable() bool {
    return e.Retryable
}
```

---

### 2. Error Wrapping with Context

Always wrap errors with contextual information using `fmt.Errorf` with `%w`:

```go
// Good: Wrap with context
func (r *ChunkRepository) Load(ctx context.Context, chunkID int) (*ChunkInsight, error) {
    filePath := r.chunkPath(chunkID)

    data, err := os.ReadFile(filePath)
    if err != nil {
        return nil, fmt.Errorf("reading chunk %d from %s: %w", chunkID, filePath, err)
    }

    var chunk ChunkInsight
    if err := json.Unmarshal(data, &chunk); err != nil {
        return nil, fmt.Errorf("parsing chunk %d: %w", chunkID, err)
    }

    if err := chunk.Validate(); err != nil {
        return nil, fmt.Errorf("invalid chunk %d: %w", chunkID, err)
    }

    return &chunk, nil
}

// Bad: Losing context
func (r *ChunkRepository) Load(ctx context.Context, chunkID int) (*ChunkInsight, error) {
    data, err := os.ReadFile(r.chunkPath(chunkID))
    if err != nil {
        return nil, err // Lost: which chunk? which file?
    }
    // ...
}
```

---

### 3. Error Checking Patterns

**Never ignore errors:**

```go
// Good: Explicit error handling
data, err := os.ReadFile(path)
if err != nil {
    return fmt.Errorf("reading file: %w", err)
}

// Bad: Ignoring error
data, _ := os.ReadFile(path)
```

**Check specific errors with errors.Is:**

```go
import "errors"

insight, err := chunkRepo.Load(ctx, chunkID)
if err != nil {
    if errors.Is(err, os.ErrNotExist) {
        return fmt.Errorf("chunk file not found: %w", err)
    }
    return fmt.Errorf("failed to load chunk: %w", err)
}
```

**Check error types with errors.As:**

```go
import "errors"

_, err := llmClient.Generate(ctx, prompt)
if err != nil {
    var rateLimitErr *RateLimitError
    if errors.As(err, &rateLimitErr) {
        log.Warn().Dur("retry_after", rateLimitErr.RetryAfter).Msg("Rate limited")
        time.Sleep(rateLimitErr.RetryAfter)
        // Retry
    }
    return err
}
```

---

### 4. Error Handling at Layer Boundaries

**Service Layer:**
- Catches repository errors
- Wraps with business context
- Returns domain errors or wrapped errors

```go
func (s *AggregationService) Aggregate(ctx context.Context, runID string) (*AggregatedSummary, error) {
    insights, err := s.chunkRepo.LoadAll(ctx, runID)
    if err != nil {
        return nil, fmt.Errorf("loading insights for run %s: %w", runID, err)
    }

    if len(insights) < s.config.MinInsights {
        return nil, fmt.Errorf("%w: got %d, need %d", ErrInsufficientInsights, len(insights), s.config.MinInsights)
    }

    // Business logic...
    return summary, nil
}
```

**Handler Layer:**
- Catches service errors
- Logs detailed errors
- Returns user-friendly messages

```go
func (h *AggregateHandler) Handle(cmd *cobra.Command, args []string) error {
    runID := args[0]

    summary, err := h.aggregator.Aggregate(cmd.Context(), runID)
    if err != nil {
        // Log detailed error
        h.logger.Error().Err(err).Str("run_id", runID).Msg("Aggregation failed")

        // Return user-friendly error
        if errors.Is(err, domain.ErrInsufficientInsights) {
            return fmt.Errorf("not enough insights to aggregate (need at least %d)", h.config.MinInsights)
        }

        if errors.Is(err, os.ErrNotExist) {
            return fmt.Errorf("run %s not found", runID)
        }

        return fmt.Errorf("aggregation failed: %w", err)
    }

    fmt.Printf("✓ Aggregated %d insights\n", len(summary.Clusters))
    return nil
}
```

---

### 5. Retryable Errors

Define interface for retryable errors:

```go
// Retryable indicates an error that may succeed on retry
type Retryable interface {
    error
    IsRetryable() bool
}

// RetryableError wraps an error with retry semantics
type RetryableError struct {
    Err        error
    MaxRetries int
    Delay      time.Duration
}

func (e *RetryableError) Error() string {
    return e.Err.Error()
}

func (e *RetryableError) Unwrap() error {
    return e.Err
}

func (e *RetryableError) IsRetryable() bool {
    return true
}

// Retry function with exponential backoff
func Retry(ctx context.Context, maxRetries int, fn func() error) error {
    var err error

    for i := 0; i < maxRetries; i++ {
        err = fn()
        if err == nil {
            return nil
        }

        var retryable Retryable
        if !errors.As(err, &retryable) || !retryable.IsRetryable() {
            return err
        }

        delay := time.Duration(math.Pow(2, float64(i))) * time.Second

        select {
        case <-time.After(delay):
            // Continue to next retry
        case <-ctx.Done():
            return ctx.Err()
        }
    }

    return fmt.Errorf("max retries exceeded: %w", err)
}
```

**Usage:**

```go
err := Retry(ctx, 3, func() error {
    return llmClient.Generate(ctx, prompt)
})
```

---

### 6. Validation Errors

Collect multiple validation errors:

```go
// ValidationErrors aggregates multiple validation failures
type ValidationErrors struct {
    Errors []error
}

func (e *ValidationErrors) Error() string {
    if len(e.Errors) == 0 {
        return "no validation errors"
    }

    if len(e.Errors) == 1 {
        return e.Errors[0].Error()
    }

    var buf strings.Builder
    buf.WriteString(fmt.Sprintf("%d validation errors:\n", len(e.Errors)))
    for i, err := range e.Errors {
        buf.WriteString(fmt.Sprintf("  %d. %s\n", i+1, err.Error()))
    }
    return buf.String()
}

func (e *ValidationErrors) Add(err error) {
    if err != nil {
        e.Errors = append(e.Errors, err)
    }
}

func (e *ValidationErrors) HasErrors() bool {
    return len(e.Errors) > 0
}

// Usage
func (c *CategoryDefinition) Validate() error {
    var errs ValidationErrors

    if c.ID == "" {
        errs.Add(fmt.Errorf("category ID is required"))
    }

    if c.Title == "" {
        errs.Add(fmt.Errorf("category title is required"))
    }

    if len(c.KeyConcepts) == 0 {
        errs.Add(fmt.Errorf("at least one key concept is required"))
    }

    if errs.HasErrors() {
        return &errs
    }

    return nil
}
```

---

### 7. Panic Recovery

Use recovery middleware for handlers:

```go
func RecoveryMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if rec := recover(); rec != nil {
                // Log panic with stack trace
                stack := debug.Stack()
                log.Error().
                    Interface("panic", rec).
                    Bytes("stack", stack).
                    Msg("Recovered from panic")

                // Return 500 to user
                http.Error(w, "Internal server error", http.StatusInternalServerError)
            }
        }()

        next.ServeHTTP(w, r)
    })
}
```

For CLI, panic at top level should be caught:

```go
func main() {
    defer func() {
        if rec := recover(); rec != nil {
            fmt.Fprintf(os.Stderr, "Fatal error: %v\n", rec)
            debug.PrintStack()
            os.Exit(2)
        }
    }()

    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
}
```

---

### 8. Error Logging

**Structured logging with error context:**

```go
import "github.com/rs/zerolog/log"

// Log with error and context
log.Error().
    Err(err).
    Str("run_id", runID).
    Int("chunk_count", len(chunks)).
    Msg("Aggregation failed")

// Log with stack trace for unexpected errors
if err != nil {
    log.Error().
        Err(err).
        Stack().
        Msg("Unexpected error")
}
```

**Trace correlation:**

```go
import "go.opentelemetry.io/otel/trace"

// Include trace ID in logs
span := trace.SpanFromContext(ctx)
traceID := span.SpanContext().TraceID().String()

log.Error().
    Err(err).
    Str("trace_id", traceID).
    Msg("Error occurred")
```

---

## Error Message Guidelines

### For Users (CLI Output)

**Good:**
- "Run 'run-20251113-143000' not found. Use 'rulefy review --list' to see available runs."
- "Not enough insights to aggregate. Found 3, need at least 10."
- "API rate limit exceeded. Waiting 60 seconds before retry..."

**Bad:**
- "error: failed to load run" (too vague)
- "os.PathError: no such file or directory" (internal detail)
- "panic: runtime error: index out of range" (internal error)

### For Logs (Internal)

**Good:**
- "failed to load insights for run run-20251113-143000: reading chunk 5 from /path/to/chunk_5.json: open /path/to/chunk_5.json: no such file or directory"

**Bad:**
- "error occurred" (no context)

---

## Consequences

### Positive

1. **Clear Error Semantics**
   - Easy to distinguish error types
   - Clear retry vs non-retry errors
   - Validation errors are aggregated

2. **Better Debugging**
   - Full error chains with `%w` wrapping
   - Context preserved through layers
   - Stack traces for unexpected errors

3. **User Experience**
   - Actionable error messages
   - Helpful suggestions
   - Progress preserved on retry

4. **Operational Excellence**
   - Structured logs for analysis
   - Trace correlation for debugging
   - Metrics on error rates by type

### Negative

1. **Verbosity**
   - More lines of error handling code
   - Repetitive error checking

2. **Learning Curve**
   - Team must learn error wrapping patterns
   - Understanding error.Is vs errors.As

3. **Boilerplate**
   - Similar error handling patterns repeated

### Mitigations

- **Verbosity:** Accept as Go idiom, use linters to enforce patterns
- **Learning Curve:** Provide templates and examples
- **Boilerplate:** Extract common patterns into helpers

---

## Validation Criteria

- [ ] All errors are wrapped with context
- [ ] Sentinel errors used for common cases
- [ ] Custom types for structured errors
- [ ] No ignored errors (`_`)
- [ ] User-facing errors are actionable
- [ ] Internal errors logged with full context
- [ ] Retryable errors properly identified
- [ ] Panic recovery in all handlers

---

## Related Decisions

- ADR 001: Module Boundaries (error handling per layer)
- ADR 004: Observability (error logging and tracing)

---

## References

- "Error Handling in Go" - Rob Pike: https://go.dev/blog/errors-are-values
- "Working with Errors in Go 1.13" - https://go.dev/blog/go1.13-errors
- "Don't just check errors, handle them gracefully" - Dave Cheney
