# ADR 004: OpenTelemetry Observability Strategy

**Status:** Accepted

**Date:** 2025-11-13

**Context:** Rulify migrates from TypeScript to Go

---

## Context

Rulify is a CLI tool that may run:
- **Locally:** Developer workstations for one-off rule generation
- **CI/CD:** Automated pipelines generating rules on commits
- **Daemon mode (future):** Long-running service for continuous generation

As the tool matures, we need visibility into:

1. **Performance:** Where is time spent? (repomix, LLM calls, clustering)
2. **Cost:** How many tokens consumed per stage?
3. **Errors:** Which operations fail and why?
4. **Resource Usage:** Memory, CPU, file handles
5. **User Behavior:** Which commands are used most? Which flags?

The TypeScript implementation has minimal observability:
- Console logs with colored output
- Progress bars for user feedback
- Cost estimation before processing

This is insufficient for:
- Diagnosing production issues in CI/CD
- Optimizing performance bottlenecks
- Tracking costs across teams
- Understanding usage patterns

We need comprehensive observability that:
- **Traces distributed operations** (repomix → chunking → LLM → aggregation)
- **Tracks metrics** (latency, throughput, error rates, costs)
- **Provides structured logs** with trace correlation
- **Works in all environments** (local, CI, daemon)
- **Integrates with standard tools** (Jaeger, Prometheus, Grafana)

---

## Decision

We will adopt **OpenTelemetry** for comprehensive observability with three pillars: traces, metrics, and logs.

### 1. Traces - Distributed Operation Visibility

**Instrumentation Strategy:**
- Create span per CLI command
- Create spans for each pipeline stage
- Create spans for external calls (LLM, file I/O)
- Propagate context through all layers

**Example:**

```go
package service

import (
    "context"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/codes"
    "go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("rulefy.service.aggregation")

// Aggregate creates a trace spanning the entire operation
func (s *AggregationService) Aggregate(ctx context.Context, runID string, opts AggregationOptions) (*AggregatedSummary, error) {
    ctx, span := tracer.Start(ctx, "AggregationService.Aggregate")
    defer span.End()

    // Add attributes to span
    span.SetAttributes(
        attribute.String("run.id", runID),
        attribute.Float64("cluster.similarity", opts.SimilarityThreshold),
        attribute.Int("max.tokens", opts.MaxTokens),
    )

    // Load insights with child span
    insights, err := s.loadInsights(ctx, runID)
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, "failed to load insights")
        return nil, fmt.Errorf("loading insights: %w", err)
    }

    span.SetAttributes(attribute.Int("insights.count", len(insights)))

    // Cluster with child span
    clusters := s.clusterInsights(ctx, insights, opts.SimilarityThreshold)

    span.SetAttributes(attribute.Int("clusters.count", len(clusters)))

    // LLM aggregation with child span
    summary, err := s.aggregateViaLLM(ctx, clusters, opts)
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, "LLM aggregation failed")
        return nil, fmt.Errorf("LLM aggregation: %w", err)
    }

    span.SetStatus(codes.Ok, "aggregation completed")
    return summary, nil
}

func (s *AggregationService) loadInsights(ctx context.Context, runID string) ([]*domain.ChunkInsight, error) {
    ctx, span := tracer.Start(ctx, "AggregationService.loadInsights")
    defer span.End()

    insights, err := s.chunkRepo.LoadAll(ctx, runID)
    if err != nil {
        span.RecordError(err)
        return nil, err
    }

    span.SetAttributes(attribute.Int("insights.loaded", len(insights)))
    return insights, nil
}
```

**Span Naming Convention:**
- Format: `<package>.<struct>.<method>` for methods
- Format: `<stage>.<operation>` for pipeline stages
- Examples: `service.aggregation.Aggregate`, `llm.anthropic.Generate`, `repository.filesystem.LoadAll`

**Span Attributes:**
- Input parameters: `run.id`, `chunk.id`, `similarity.threshold`
- Counts: `insights.count`, `clusters.count`, `categories.count`
- Sizes: `input.tokens`, `output.tokens`, `file.size`
- Status: `error.type`, `retry.attempt`

---

### 2. Metrics - Quantitative Performance Data

**Metrics Strategy:**
- Counters for events (requests, errors, retries)
- Histograms for distributions (latency, token counts, costs)
- Gauges for current state (active workers, queue depth)

**Example:**

```go
package service

import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/metric"
)

var (
    meter = otel.Meter("rulefy.service.llm")

    // Counters
    llmRequestsTotal, _  = meter.Int64Counter("llm.requests.total", metric.WithDescription("Total LLM requests"))
    llmErrorsTotal, _    = meter.Int64Counter("llm.errors.total", metric.WithDescription("Total LLM errors"))
    llmTokensTotal, _    = meter.Int64Counter("llm.tokens.total", metric.WithDescription("Total tokens consumed"))

    // Histograms
    llmLatency, _        = meter.Float64Histogram("llm.latency", metric.WithDescription("LLM request latency in seconds"), metric.WithUnit("s"))
    llmCost, _           = meter.Float64Histogram("llm.cost", metric.WithDescription("LLM request cost in USD"), metric.WithUnit("USD"))

    // Gauges
    activeWorkers, _     = meter.Int64ObservableGauge("llm.workers.active", metric.WithDescription("Currently active LLM workers"))
)

// Generate calls LLM and records metrics
func (c *AnthropicClient) Generate(ctx context.Context, prompt Prompt) (Response, error) {
    start := time.Now()

    // Increment request counter
    llmRequestsTotal.Add(ctx, 1,
        metric.WithAttributes(
            attribute.String("provider", "anthropic"),
            attribute.String("model", prompt.Model),
        ),
    )

    response, err := c.callAPI(ctx, prompt)

    // Record latency
    duration := time.Since(start).Seconds()
    llmLatency.Record(ctx, duration,
        metric.WithAttributes(
            attribute.String("provider", "anthropic"),
            attribute.String("model", prompt.Model),
            attribute.Bool("success", err == nil),
        ),
    )

    if err != nil {
        // Increment error counter
        llmErrorsTotal.Add(ctx, 1,
            metric.WithAttributes(
                attribute.String("provider", "anthropic"),
                attribute.String("error.type", errorType(err)),
            ),
        )
        return Response{}, err
    }

    // Record token usage
    llmTokensTotal.Add(ctx, int64(response.InputTokens+response.OutputTokens),
        metric.WithAttributes(
            attribute.String("provider", "anthropic"),
            attribute.String("direction", "total"),
        ),
    )

    // Record cost
    cost := c.calculateCost(response.InputTokens, response.OutputTokens, prompt.Model)
    llmCost.Record(ctx, cost,
        metric.WithAttributes(
            attribute.String("provider", "anthropic"),
            attribute.String("model", prompt.Model),
        ),
    )

    return response, nil
}
```

**Metric Naming Convention:**
- Format: `<component>.<metric>.<unit>`
- Examples: `llm.requests.total`, `llm.latency`, `repository.reads.total`

**Standard Metrics:**

| Metric | Type | Description |
|--------|------|-------------|
| `command.executions.total` | Counter | Total command invocations |
| `command.duration` | Histogram | Command execution time |
| `command.errors.total` | Counter | Command errors by type |
| `llm.requests.total` | Counter | LLM API requests |
| `llm.tokens.total` | Counter | Tokens consumed (input/output) |
| `llm.cost` | Histogram | Request cost in USD |
| `llm.latency` | Histogram | Request latency |
| `repository.reads.total` | Counter | File read operations |
| `repository.writes.total` | Counter | File write operations |
| `clustering.insights.total` | Counter | Insights clustered |
| `clustering.duration` | Histogram | Clustering time |

---

### 3. Logs - Structured Event Records

**Logging Strategy:**
- Structured logging with zerolog
- Correlation with trace IDs
- Leveled logging (DEBUG, INFO, WARN, ERROR)
- No sensitive data (API keys, tokens, PII)

**Example:**

```go
package service

import (
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
    "go.opentelemetry.io/otel/trace"
)

// Aggregate logs structured events with trace correlation
func (s *AggregationService) Aggregate(ctx context.Context, runID string, opts AggregationOptions) (*AggregatedSummary, error) {
    // Extract trace ID from context
    span := trace.SpanFromContext(ctx)
    traceID := span.SpanContext().TraceID().String()

    logger := log.With().
        Str("trace_id", traceID).
        Str("run_id", runID).
        Logger()

    logger.Info().
        Float64("similarity", opts.SimilarityThreshold).
        Int("max_tokens", opts.MaxTokens).
        Msg("Starting aggregation")

    insights, err := s.loadInsights(ctx, runID)
    if err != nil {
        logger.Error().Err(err).Msg("Failed to load insights")
        return nil, fmt.Errorf("loading insights: %w", err)
    }

    logger.Debug().Int("count", len(insights)).Msg("Loaded insights")

    clusters := s.clusterInsights(ctx, insights, opts.SimilarityThreshold)

    logger.Info().
        Int("clusters", len(clusters)).
        Int("insights", len(insights)).
        Msg("Clustering complete")

    summary, err := s.aggregateViaLLM(ctx, clusters, opts)
    if err != nil {
        logger.Error().
            Err(err).
            Int("clusters", len(clusters)).
            Msg("LLM aggregation failed")
        return nil, fmt.Errorf("LLM aggregation: %w", err)
    }

    logger.Info().
        Int("total_chunks", summary.Stats.TotalChunks).
        Int("total_clusters", summary.Stats.TotalClusters).
        Int("conflicts", summary.Stats.ConflictCount).
        Msg("Aggregation completed successfully")

    return summary, nil
}
```

**Log Levels:**

| Level | Use Case |
|-------|----------|
| DEBUG | Detailed diagnostic info (verbose, off by default) |
| INFO | Normal operations, milestones |
| WARN | Recoverable issues, degraded performance |
| ERROR | Operation failures |

**Standard Log Fields:**
- `trace_id`: Trace ID for correlation
- `span_id`: Span ID for correlation
- `run_id`: Run identifier
- `chunk_id`: Chunk identifier
- `category_id`: Category identifier
- `provider`: LLM provider
- `model`: LLM model
- `latency_ms`: Operation latency
- `error`: Error message

---

### 4. OpenTelemetry Setup

**Initialization:**

```go
package middleware

import (
    "context"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
    "go.opentelemetry.io/otel/exporters/prometheus"
    "go.opentelemetry.io/otel/sdk/metric"
    "go.opentelemetry.io/otel/sdk/resource"
    "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

// InitTelemetry sets up OpenTelemetry providers
func InitTelemetry(ctx context.Context, serviceName, version string) (func(), error) {
    // Create resource
    res, err := resource.New(ctx,
        resource.WithAttributes(
            semconv.ServiceName(serviceName),
            semconv.ServiceVersion(version),
        ),
    )
    if err != nil {
        return nil, fmt.Errorf("creating resource: %w", err)
    }

    // Setup trace provider
    traceExporter, err := otlptracegrpc.New(ctx,
        otlptracegrpc.WithEndpoint("localhost:4317"),
        otlptracegrpc.WithInsecure(),
    )
    if err != nil {
        return nil, fmt.Errorf("creating trace exporter: %w", err)
    }

    traceProvider := trace.NewTracerProvider(
        trace.WithResource(res),
        trace.WithBatcher(traceExporter),
    )
    otel.SetTracerProvider(traceProvider)

    // Setup metric provider
    metricExporter, err := prometheus.New()
    if err != nil {
        return nil, fmt.Errorf("creating metric exporter: %w", err)
    }

    metricProvider := metric.NewMeterProvider(
        metric.WithResource(res),
        metric.WithReader(metricExporter),
    )
    otel.SetMeterProvider(metricProvider)

    // Return cleanup function
    cleanup := func() {
        _ = traceProvider.Shutdown(ctx)
        _ = metricProvider.Shutdown(ctx)
    }

    return cleanup, nil
}
```

**CLI Integration:**

```go
func main() {
    ctx := context.Background()

    // Initialize telemetry
    cleanup, err := middleware.InitTelemetry(ctx, "rulefy", version)
    if err != nil {
        log.Fatal().Err(err).Msg("Failed to initialize telemetry")
    }
    defer cleanup()

    // Execute command
    if err := rootCmd.ExecuteContext(ctx); err != nil {
        log.Error().Err(err).Msg("Command failed")
        os.Exit(1)
    }
}
```

---

### 5. Configuration

**Environment Variables:**

| Variable | Default | Description |
|----------|---------|-------------|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317` | OTLP collector endpoint |
| `OTEL_SERVICE_NAME` | `rulefy` | Service name |
| `OTEL_LOG_LEVEL` | `info` | Minimum log level |
| `OTEL_TRACES_SAMPLER` | `always_on` | Trace sampling strategy |
| `OTEL_METRICS_EXPORT_INTERVAL` | `60s` | Metric export interval |

**Config File:**

```yaml
# configs/otel.yaml
telemetry:
  enabled: true
  traces:
    enabled: true
    exporter: otlp
    endpoint: localhost:4317
    sampler: always_on
  metrics:
    enabled: true
    exporter: prometheus
    port: 9090
  logs:
    level: info
    format: json
```

---

### 6. Local Development Setup

**Docker Compose for Local Observability Stack:**

```yaml
# docker-compose.otel.yaml
version: '3.8'

services:
  jaeger:
    image: jaegertracing/all-in-one:latest
    ports:
      - "16686:16686"  # Jaeger UI
      - "4317:4317"    # OTLP gRPC receiver
      - "4318:4318"    # OTLP HTTP receiver
    environment:
      - COLLECTOR_OTLP_ENABLED=true

  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9090:9090"
    volumes:
      - ./configs/prometheus.yml:/etc/prometheus/prometheus.yml
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'

  grafana:
    image: grafana/grafana:latest
    ports:
      - "3000:3000"
    environment:
      - GF_AUTH_ANONYMOUS_ENABLED=true
      - GF_AUTH_ANONYMOUS_ORG_ROLE=Admin
    volumes:
      - ./configs/grafana/dashboards:/etc/grafana/provisioning/dashboards
      - ./configs/grafana/datasources:/etc/grafana/provisioning/datasources
```

**Start observability stack:**
```bash
docker-compose -f docker-compose.otel.yaml up -d
```

**Access:**
- Jaeger UI: http://localhost:16686
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000

---

### 7. Dashboard Examples

**Prometheus Query Examples:**

```promql
# Request rate by command
rate(command_executions_total[5m])

# Error rate by command
rate(command_errors_total[5m]) / rate(command_executions_total[5m])

# p95 latency by command
histogram_quantile(0.95, rate(command_duration_bucket[5m]))

# Total tokens consumed per hour
sum(increase(llm_tokens_total[1h]))

# Cost per command
sum by (command) (llm_cost)
```

**Grafana Dashboard Panels:**
- Command execution rate (time series)
- Command error rate (time series)
- Command latency (heatmap)
- LLM cost per hour (bar chart)
- Token consumption by model (pie chart)
- Active workers (gauge)

---

## Consequences

### Positive

1. **Production Visibility**
   - Full request tracing across all operations
   - Performance bottleneck identification
   - Cost tracking per command/user/model

2. **Debugging**
   - Trace correlation in logs
   - Error context preservation
   - Distributed operation visualization

3. **Optimization**
   - Data-driven performance improvements
   - Resource usage monitoring
   - Capacity planning

4. **Vendor Neutral**
   - OpenTelemetry standard protocol
   - Easy to switch backends (Jaeger → Tempo, Prometheus → Datadog)

### Negative

1. **Overhead**
   - ~10ms per request for telemetry
   - Memory for buffering spans/metrics
   - Network traffic to collectors

2. **Complexity**
   - Additional infrastructure (Jaeger, Prometheus, Grafana)
   - Learning curve for team
   - Configuration management

3. **Storage**
   - Traces and metrics consume disk space
   - Retention policies needed

### Mitigations

- **Overhead:** Sampling for high-volume operations, async export
- **Complexity:** Docker Compose for local setup, clear documentation
- **Storage:** Retention policies (7 days traces, 30 days metrics)

---

## Validation Criteria

- [ ] All CLI commands emit traces
- [ ] All LLM calls instrumented with tokens and cost
- [ ] All errors logged with trace correlation
- [ ] Metrics exported to Prometheus
- [ ] Traces exported to Jaeger
- [ ] Dashboards created for key metrics
- [ ] Telemetry overhead < 5% of execution time

---

## Related Decisions

- ADR 001: Module Boundaries (observability per layer)
- ADR 002: Concurrency Model (tracing concurrent operations)
- ADR 003: Error Handling (error logging and metrics)

---

## References

- OpenTelemetry Go SDK: https://pkg.go.dev/go.opentelemetry.io/otel
- zerolog: https://github.com/rs/zerolog
- Jaeger: https://www.jaegertracing.io/
- Prometheus: https://prometheus.io/
