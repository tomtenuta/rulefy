# Implementation Plan: Rulefy Architecture Pivot Assessment

## Prerequisites
- [ ] Current run artifacts cataloged for reference
- [ ] Anthropic mock provider configured for testing
- [ ] Baseline performance metrics recorded (chunk counts, duration, cost)

## Phase 1: Foundation (Estimated: 3-4 hours)
- [ ] TASK-001: Map baseline workflow and data contracts
  - Acceptance: Sequence diagram covering CLI entry through targeted rule output
  - Complexity: M
  - Dependencies: None
- [ ] TASK-002: Validate infrastructure assumptions with stakeholders
  - Acceptance: Decision log capturing scope, cost ceiling, deployment targets
  - Complexity: S
  - Dependencies: TASK-001

## Phase 2: Core Implementation (Estimated: 6-8 hours)
- [ ] TASK-003: Extract domain services from CLI orchestration layer
  - Acceptance: New domain module exposes side-effect free interfaces for repo ingestion, aggregation, synthesis
  - Complexity: L
  - Dependencies: TASK-001
  - Parallelizable with: TASK-004
- [ ] TASK-004: Introduce pipeline orchestrator with plugin interface
  - Acceptance: Orchestrator executes ingest→analyze→synthesize stages with configurable adapters
  - Complexity: L
  - Dependencies: TASK-001
  - Parallelizable with: TASK-003

## Phase 3: Incremental Processing (Estimated: 6-8 hours)
- [ ] TASK-005: Implement repository snapshot cache and diff strategy
  - Acceptance: Subsequent runs reuse unchanged chunks and emit delta manifests
  - Complexity: L
  - Dependencies: TASK-003, TASK-004
- [ ] TASK-006: Add scheduler integration and CI-friendly CLI entry
  - Acceptance: Cron-friendly command with dry-run preview and JSON status output
  - Complexity: M
  - Dependencies: TASK-004, TASK-005

## Phase 4: Intelligence Enhancements (Estimated: 5-7 hours)
- [ ] TASK-007: Embed insight metadata for targeted prompts
  - Acceptance: Vector index available with query API feeding targeted prompt context builder
  - Complexity: L
  - Dependencies: TASK-005
- [ ] TASK-008: Implement cost-aware orchestration rules
  - Acceptance: Token budget heuristics configurable per stage with rollback thresholds
  - Complexity: M
  - Dependencies: TASK-007

## Validation Checklist
- [ ] Unit and integration tests cover core pipeline surfaces (>80% coverage on new modules)
- [ ] Dry-run mode verified across small/medium/large repositories
- [ ] Token and cost telemetry exported for analysis
- [ ] Run manifest schema documented and versioned
