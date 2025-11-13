# Rulefy Go Migration Strategy

## Context & Objectives
- Retain existing feature set (chunk aggregation, categorized rules, targeted/spec-driven prompts) while rebuilding the execution engine in Go.
- Deliver a portable binary suitable for manual runs today and CI/daemon orchestration tomorrow.
- Preserve current run-manifest compatibility and rule artifacts so existing automation continues to operate during transition.
- Leverage Go strengths: concurrency, memory efficiency, binary distribution, static typing for large-scale pipeline orchestration.

## Architectural Principles
- **Clean Architecture**: `cmd/` entrypoints drive use-cases located under `internal/` packages, with interfaces exposing domain logic. Framework and IO code remain at the edges.
- **Interface-Driven Adapters**: Each stage (ingest, aggregate, synthesize, publish) is defined by a small interface; implementations register via constructors to enable mocking and future provider swaps.
- **Streaming Pipelines**: Git snapshots flow through channels with backpressure control; chunking, clustering, and prompt planning operate as independent goroutines coordinated by context cancellation.
- **Observability First**: Unified telemetry package exporting OpenTelemetry traces/metrics/logs; each stage records token counts, durations, cost estimates.
- **Compatibility Layer**: Preserve `.rules.mdc` output conventions and run-directory layout; TypeScript CLI reuses the Go binary through a thin wrapper until the rewrite reaches parity.

## Target Package Layout
```
rulefy/
  cmd/rulefy/
  internal/app/
    pipeline/
    orchestrator/
  internal/ingest/
    gitrepo/
    fsrepo/
  internal/analysis/
    chunker/
    embedder/
    cluster/
  internal/synthesis/
    llm/
    charter/
    targeted/
  internal/persistence/
    runstore/
    cache/
  internal/specs/
  internal/logging/
  pkg/api/
    proto/
    http/
```

## Phase Breakdown

### Phase 0 – Discovery & Alignment (1 week)
- **Deliverables**
  - Architectural Decision Records (ADRs) covering module boundaries, data contracts, and Go tooling stack.
  - Inventory of current TS components to preserve (CLI flags, manifest schema, spec registry semantics).
- **Key Tasks**
  - Extract sequence diagrams for `rulesGenerate.ts`, `aggregate.ts`, `targetedRuleGenerator.ts`.
  - Document chunk/insight data shape and prompt planning heuristics.
  - Define compatibility requirements for `rulefy_rules/run-*/**` directories.

### Phase 1 – Domain Modeling & Contracts (2 weeks)
- **Deliverables**
  - Go domain models mirroring `src/types.ts` (ChunkInsight, AggregatedCluster, etc.) with JSON tags for persistence compatibility.
  - Interface definitions for pipeline stages:
    - `ingest.RepositorySnapshotter`
    - `analysis.ChunkPlanner`
    - `analysis.ClusterEngine`
    - `synthesis.RuleGenerator`
    - `persistence.RunStore`
  - Protobuf schemas (or JSON schema) for manifest and prompt plan interchange.
- **Go Patterns Employed**
  - Use `type` aliases with validation constructors (e.g., `func NewChunkID(int) (ChunkID, error)`).
  - Provide immutable domain structs, only mutated via builder functions.
  - Employ generics for reusable pagination or filtering utilities.

### Phase 2 – Ingestion & Snapshot Cache (3 weeks)
- **Deliverables**
  - `ingest` package implementing concurrent file crawling using `errgroup` and Worker Pools.
  - Git integration leveraging `go-git` or `libgit2` bindings for diff detection and blame metadata.
  - Snapshot cache persisted via BadgerDB or SQLite with content-hash keys and per-run manifests.
- **Go Patterns Employed**
  - Channel-based pipelines: `filesCh → chunkTasksCh → persistCh` with context cancellation on error.
  - `sync.Pool` to reuse buffers during chunk formation.
  - `fsnotify` based listener for incremental re-runs (optional for later phases).
- **Risk Controls**
  - Feature flag to fall back to full re-ingest if cache invalidates.
  - Metrics for cache hit rate exported via OpenTelemetry meter.

### Phase 3 – Analysis & Aggregation Engine (3 weeks)
- **Deliverables**
  - Chunker translating snapshots to `ChunkInsight` objects; optional embeddings via third-party libraries or external vector service.
  - Clustering engine ported from `clustering.ts` leveraging Go’s `sort` and `math` packages with pluggable similarity strategies.
  - Aggregation orchestrator generating summary markdown, conflicts, examples identical to TS output.
- **Go Patterns Employed**
  - `pipeline.Orchestrator` uses functional options (`type Option func(*Config)`) for stage configuration.
  - Use generics for similarity scoring (e.g., `type Vector[T constraints.Float]`).
  - Concurrency-safe aggregator with `fan-in` pattern to merge highlights/conflicts.
- **Validation**
  - Golden tests comparing output markdown to TypeScript baseline (within tolerances).
  - Benchmarks for clustering throughput on small/medium/large repos.

### Phase 4 – LLM Orchestration & Cost Guardrails (3 weeks)
- **Deliverables**
  - `synthesis.llm` package abstracting Anthropic/OpenAI/local providers via `interface Client { Generate(ctx context.Context, req Request) (Response, error) }`.
  - Cost budget manager enforcing per-stage token ceilings, drawing from current TS heuristics.
  - Targeted rule workflow replicating spec-aware prompts with plan rendering and critique hooks.
- **Go Patterns Employed**
  - Middleware chain pattern for request/response interceptors (logging, cost counting, retries).
  - Circuit breaker using `github.com/sony/gobreaker` or custom state machine.
  - Context-driven cancellation to abort in-flight LLM calls when user stops the run.
- **Compatibility Work**
  - Preserve prompt manifest metadata (`specId`, `seedGuidance`, selected segments) for interop with existing UI.

### Phase 5 – Persistence & API Surface (2 weeks)
- **Deliverables**
  - Run manifest store writing JSON to `rulefy_rules/run-*/` plus optional SQLite index for quick queries.
  - HTTP/gRPC layer exposing pipeline operations (start run, check status, list runs) for future UI and CI integration.
  - CLI (`cmd/rulefy`) mirroring existing flags, delegating to orchestrator.
- **Go Patterns Employed**
  - Hexagonal architecture: CLI, HTTP, gRPC are adapters around core services.
  - Use Cobra/Viper for CLI parsing, `urfave/cli` optional; store configuration via functional options.
  - Apply DTO translators between domain models and API responses.

### Phase 6 – TypeScript Bridge & Migration (2 weeks)
- **Deliverables**
  - TypeScript wrappers invoking Go binary (via `child_process` or gRPC client) to ensure CLI continuity.
  - Compatibility layer for spec registry ingestion until Go implementation is fully adopted.
  - Migration runbook instructing contributors on toggling between TS and Go engines.
- **Key Tasks**
  - Write regression tests comparing old/new engine outputs for representative repos.
  - Update `README` / `CONTRIBUTING` with Go prerequisites, build instructions, and binary distribution steps.

### Phase 7 – Enhancements & Observability (ongoing)
- **Deliverables**
  - Real-time progress streaming via Server-Sent Events or WebSocket from orchestrator.
  - Token/cost dashboards leveraging Prometheus & Grafana.
  - Optional plugin system allowing custom post-processing (e.g., push to Cursor, PR annotations).

## Testing & Quality Strategy
- Unit tests per package using table-driven cases (`t.Run` subtests, `t.Parallel()` where applicable).
- Integration tests invoking full pipeline against fixture repositories (small/medium/large) with golden outputs.
- Benchmark suite (`go test -bench`) covering ingest throughput, clustering performance, LLM orchestration overhead.
- Linting & vetting via `golangci-lint`, `go vet`, `staticcheck`.
- CI pipeline running `go test -race` and collecting coverage reports; threshold >80% for new modules.

## Tooling & Dev Environment
- Go 1.23+, `just` or `mage` for build tasks.
- Task runners to compile binaries, run tests, and sync artifacts with TypeScript wrappers.
- Dockerfile to package CLI for reproducible runs and future distribution.

## Transition Milestones
- **Milestone 1**: Go binary replicates `rulefy aggregate` with equivalent artifacts.
- **Milestone 2**: Categorization end-to-end parity, including charter generation.
- **Milestone 3**: Targeted prompt workflow matches TS features (plan view, spec validation, critique).
- **Milestone 4**: TypeScript CLI delegates to Go engine by default; legacy path retained behind feature flag.
- **Milestone 5**: Hosted/CI ready with REST/gRPC surface and observability hooks.

## Risk Mitigation & Rollback Plan
- Maintain TS implementation until Go milestones reach parity; run nightly diff comparisons on sample repos.
- Keep run manifest versioning backward-compatible; store `engine: ts|go` metadata for traceability.
- If Go pipeline diverges, fallback to TS engine via CLI flag (`--engine ts`) while issues are resolved.
- Regular checkpoints (every sprint) to assess velocity vs. scope; adjust resourcing or reduce parallel features as needed.

---
This plan treats the Go rewrite as a disciplined evolution rather than a cold start, ensuring Rulefy’s existing value continues to grow while you adopt a long-term architecture tailored to high-performance, observable rule generation.
