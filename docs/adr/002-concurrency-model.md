# ADR 002: Concurrency Model and Pipeline Architecture

**Status:** Accepted

**Date:** 2025-11-13

**Context:** Rulify migrates from TypeScript to Go

---

## Context

Rulify processes repositories through multiple computational stages:

1. **Repository Ingestion:** File scanning, repomix packaging
2. **Chunking:** Split content into token-sized chunks
3. **Analysis:** Extract insights, keywords from each chunk (parallelizable)
4. **Clustering:** Group insights by similarity
5. **Aggregation:** LLM synthesis of clusters
6. **Categorization:** AI category generation
7. **Rule Synthesis:** Per-category rule generation (parallelizable)

The TypeScript implementation processes these stages sequentially with synchronous LLM calls. This leaves significant performance on the table:

- **Chunk processing** could run in parallel (with rate limiting)
- **Rule synthesis** for multiple categories could run concurrently
- **File I/O** operations could be async and batched
- **LLM calls** could use streaming responses

Go's concurrency primitives (goroutines, channels, context) enable efficient parallel processing while controlling resource usage. We need a concurrency model that:

- **Maximizes throughput** without overwhelming external APIs
- **Controls resource usage** (memory, file handles, API tokens)
- **Enables graceful cancellation** when users interrupt
- **Simplifies error handling** across concurrent operations

---

## Decision

We will adopt a **channel-based streaming pipeline architecture** with the following patterns:

### 1. Pipeline Pattern

Each stage is a function that:
- Accepts input channel(s)
- Returns output channel(s)
- Runs workers in goroutines
- Propagates context for cancellation

**Example:**
```go
// Stage processes input and produces output
type Stage[In, Out any] interface {
    Process(ctx context.Context, input <-chan In) <-chan Out
}

// ChunkStage chunks repository content
func ChunkStage(ctx context.Context, content <-chan string, chunkSize int) <-chan Chunk {
    out := make(chan Chunk)

    go func() {
        defer close(out)

        for c := range content {
            chunks := chunkContent(c, chunkSize)
            for _, chunk := range chunks {
                select {
                case out <- chunk:
                case <-ctx.Done():
                    return
                }
            }
        }
    }()

    return out
}
```

---

### 2. Fan-Out/Fan-In Pattern

For parallelizable work (e.g., chunk analysis, rule synthesis):

**Fan-Out:** Distribute work across multiple workers

```go
// FanOut distributes work from input channel to N workers
func FanOut[T any](ctx context.Context, input <-chan T, workerFunc func(context.Context, T) error, numWorkers int) error {
    g, ctx := errgroup.WithContext(ctx)
    g.SetLimit(numWorkers) // Control concurrency

    for item := range input {
        item := item // Capture loop variable

        g.Go(func() error {
            return workerFunc(ctx, item)
        })
    }

    return g.Wait()
}
```

**Fan-In:** Collect results from multiple workers

```go
// FanIn merges multiple result channels into one
func FanIn[T any](ctx context.Context, channels ...<-chan T) <-chan T {
    out := make(chan T)

    var wg sync.WaitGroup
    wg.Add(len(channels))

    for _, ch := range channels {
        ch := ch
        go func() {
            defer wg.Done()
            for item := range ch {
                select {
                case out <- item:
                case <-ctx.Done():
                    return
                }
            }
        }()
    }

    go func() {
        wg.Wait()
        close(out)
    }()

    return out
}
```

---

### 3. Worker Pool Pattern

For rate-limited operations (LLM calls):

```go
// WorkerPool manages concurrent workers with backpressure
type WorkerPool[In, Out any] struct {
    workers int
    process func(context.Context, In) (Out, error)
}

// Process items through worker pool
func (p *WorkerPool[In, Out]) Process(ctx context.Context, input <-chan In) (<-chan Result[Out], <-chan error) {
    results := make(chan Result[Out])
    errors := make(chan error, 1)

    g, ctx := errgroup.WithContext(ctx)
    g.SetLimit(p.workers)

    go func() {
        defer close(results)

        for item := range input {
            item := item

            g.Go(func() error {
                result, err := p.process(ctx, item)
                if err != nil {
                    return err
                }

                select {
                case results <- Result[Out]{Value: result}:
                case <-ctx.Done():
                    return ctx.Err()
                }

                return nil
            })
        }

        if err := g.Wait(); err != nil {
            errors <- err
        }
        close(errors)
    }()

    return results, errors
}
```

---

### 4. Buffered Channels with Backpressure

Prevent memory exhaustion from unbounded queues:

```go
// Create buffered channel based on expected throughput
chunkCh := make(chan Chunk, 100) // Buffer up to 100 chunks

// Producer respects backpressure
select {
case chunkCh <- chunk:
    // Sent successfully
case <-ctx.Done():
    return ctx.Err()
case <-time.After(5 * time.Second):
    return fmt.Errorf("channel blocked for too long")
}
```

---

### 5. Context Propagation

All concurrent operations respect context cancellation:

```go
// Top-level context with cancellation
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

// Handle OS signals for graceful shutdown
sigCh := make(chan os.Signal, 1)
signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

go func() {
    <-sigCh
    log.Info("Received interrupt, canceling operations...")
    cancel()
}()

// All stages check context
for chunk := range chunkCh {
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
        // Process chunk
    }
}
```

---

### 6. errgroup for Coordinated Error Handling

Use `golang.org/x/sync/errgroup` for managing goroutine lifecycles:

```go
import "golang.org/x/sync/errgroup"

func ProcessChunksConcurrently(ctx context.Context, chunks []Chunk, analyzer Analyzer) error {
    g, ctx := errgroup.WithContext(ctx)
    g.SetLimit(5) // Max 5 concurrent workers

    for _, chunk := range chunks {
        chunk := chunk // Capture loop variable

        g.Go(func() error {
            return analyzer.Analyze(ctx, chunk)
        })
    }

    // Wait for all goroutines, return first error
    return g.Wait()
}
```

---

## Concrete Pipeline Example: Aggregate Command

```go
func RunAggregatePipeline(ctx context.Context, config AggregateConfig) (*AggregatedSummary, error) {
    // Stage 1: Load chunks (single producer)
    chunkCh := loadChunks(ctx, config.ChunksDir)

    // Stage 2: Extract insights (parallel workers)
    insightCh := extractInsights(ctx, chunkCh, config.Workers)

    // Stage 3: Collect all insights
    insights, err := collectInsights(ctx, insightCh)
    if err != nil {
        return nil, fmt.Errorf("collecting insights: %w", err)
    }

    // Stage 4: Cluster (single-threaded, needs all data)
    clusters := clusterInsights(ctx, insights, config.SimilarityThreshold)

    // Stage 5: Aggregate via LLM (single call)
    summary, err := aggregateViaLLM(ctx, clusters, config.LLMClient)
    if err != nil {
        return nil, fmt.Errorf("LLM aggregation: %w", err)
    }

    return summary, nil
}

// Stage implementations
func loadChunks(ctx context.Context, dir string) <-chan Chunk {
    out := make(chan Chunk)

    go func() {
        defer close(out)

        files, _ := os.ReadDir(dir)
        for _, file := range files {
            if !strings.HasSuffix(file.Name(), ".md") {
                continue
            }

            chunk, err := readChunkFile(filepath.Join(dir, file.Name()))
            if err != nil {
                continue
            }

            select {
            case out <- chunk:
            case <-ctx.Done():
                return
            }
        }
    }()

    return out
}

func extractInsights(ctx context.Context, chunks <-chan Chunk, workers int) <-chan *domain.ChunkInsight {
    out := make(chan *domain.ChunkInsight)

    var wg sync.WaitGroup
    for i := 0; i < workers; i++ {
        wg.Add(1)

        go func() {
            defer wg.Done()

            for chunk := range chunks {
                insight := extractInsightFromChunk(chunk)

                select {
                case out <- insight:
                case <-ctx.Done():
                    return
                }
            }
        }()
    }

    go func() {
        wg.Wait()
        close(out)
    }()

    return out
}

func collectInsights(ctx context.Context, insights <-chan *domain.ChunkInsight) ([]*domain.ChunkInsight, error) {
    var result []*domain.ChunkInsight

    for insight := range insights {
        select {
        case <-ctx.Done():
            return nil, ctx.Err()
        default:
            result = append(result, insight)
        }
    }

    return result, nil
}
```

---

## Concurrency Guidelines

### When to Use Goroutines

**Use goroutines for:**
- I/O-bound operations (file reads, API calls)
- Independent parallel work (chunk processing, rule synthesis)
- Background tasks (cleanup, monitoring)

**Don't use goroutines for:**
- CPU-bound work on small datasets (overhead > benefit)
- Operations requiring strict ordering
- Trivial operations (< 1ms)

### Channel Sizing

**Unbuffered (0):**
- Strong synchronization needed
- Producer and consumer run at same rate

**Small buffer (10-100):**
- Smooth out minor rate differences
- Limited memory usage

**Large buffer (1000+):**
- High-throughput batch processing
- Risk of memory exhaustion

**Rule of Thumb:** Start unbuffered, add buffer only if profiling shows blocking.

### Worker Pool Sizing

**I/O-bound:** N = 2 × CPU cores (or more for network I/O)

**CPU-bound:** N = CPU cores

**Rate-limited (LLM APIs):** N = Rate limit / Request latency

Example for Anthropic API:
- Rate limit: 50 requests/minute
- Request latency: 5 seconds
- Workers: 50 / (60 / 5) = ~4 workers

---

## Resource Limits

### Memory Management

```go
// Use sync.Pool for frequently allocated objects
var chunkPool = sync.Pool{
    New: func() interface{} {
        return &Chunk{}
    },
}

func processChunk(data []byte) {
    chunk := chunkPool.Get().(*Chunk)
    defer chunkPool.Put(chunk)

    // Use chunk
}
```

### Semaphore for Limited Resources

```go
import "golang.org/x/sync/semaphore"

// Limit concurrent file handles
sem := semaphore.NewWeighted(100)

func readFile(ctx context.Context, path string) error {
    if err := sem.Acquire(ctx, 1); err != nil {
        return err
    }
    defer sem.Release(1)

    // Read file
    return nil
}
```

---

## Observability Integration

All concurrent stages include OpenTelemetry tracing:

```go
func ProcessStage(ctx context.Context, input <-chan Item) <-chan Result {
    ctx, span := tracer.Start(ctx, "ProcessStage")
    defer span.End()

    out := make(chan Result)

    go func() {
        defer close(out)

        var processed int64
        for item := range input {
            // Create child span for each item
            _, itemSpan := tracer.Start(ctx, "ProcessItem")

            result := processItem(item)

            itemSpan.End()

            atomic.AddInt64(&processed, 1)

            select {
            case out <- result:
            case <-ctx.Done():
                span.RecordError(ctx.Err())
                return
            }
        }

        span.SetAttributes(attribute.Int64("items.processed", processed))
    }()

    return out
}
```

---

## Consequences

### Positive

1. **Performance**
   - 2-3x faster processing through parallelization
   - Efficient resource utilization
   - Streaming reduces memory footprint

2. **Responsiveness**
   - Graceful cancellation on Ctrl+C
   - Progressive results (stream output as available)
   - Timeout support per operation

3. **Scalability**
   - Easy to adjust worker counts
   - Backpressure prevents overload
   - Ready for distributed execution

4. **Reliability**
   - Isolated failures (one goroutine error doesn't crash others)
   - Clear error propagation via errgroup
   - Resource cleanup via defer

### Negative

1. **Complexity**
   - More complex than sequential code
   - Harder to debug (race conditions, deadlocks)
   - Requires understanding of goroutines and channels

2. **Testing Challenges**
   - Non-deterministic execution order
   - Race detection needed (`go test -race`)
   - Harder to write deterministic tests

3. **Debugging**
   - Stack traces from multiple goroutines
   - Timing-dependent bugs
   - Requires profiling and tracing tools

### Mitigations

- **Complexity:** Encapsulate concurrency in pipeline package
- **Testing:** Use table-driven tests, `-race` flag, integration tests
- **Debugging:** Comprehensive tracing, structured logging with goroutine IDs

---

## Validation Criteria

- [ ] All pipeline stages respect context cancellation
- [ ] No goroutine leaks (verified with pprof)
- [ ] No race conditions (`go test -race` passes)
- [ ] Backpressure prevents memory exhaustion
- [ ] Worker pools respect rate limits
- [ ] Graceful shutdown completes in < 5 seconds

---

## Related Decisions

- ADR 001: Module Boundaries (services use this concurrency model)
- ADR 004: Observability (tracing concurrent operations)

---

## References

- "Concurrency in Go" by Katherine Cox-Buday (2017)
- Go Concurrency Patterns: https://go.dev/blog/pipelines
- errgroup package: https://pkg.go.dev/golang.org/x/sync/errgroup
- Context package: https://pkg.go.dev/context
