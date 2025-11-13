package pipeline

import "context"

// TODO: Complete implementation in Phase 2
// This file contains skeleton interfaces for pipeline stages.
// Full implementation will be done when building the pipeline orchestration.

// Stage represents a single stage in the processing pipeline.
// Each stage processes input data and produces output that can be consumed
// by the next stage in the pipeline.
type Stage interface {
	// Name returns the human-readable name of this stage for logging and debugging.
	Name() string

	// Process executes the stage's logic on the given input.
	// The input type is interface{} to support different stage types,
	// but concrete implementations should document expected input types.
	// Returns the output data or an error if processing fails.
	Process(ctx context.Context, input interface{}) (interface{}, error)

	// CanProcessConcurrently indicates whether this stage can process
	// multiple inputs concurrently. Some stages (like file I/O) may benefit
	// from concurrent processing, while others (like sequential aggregation) may not.
	CanProcessConcurrently() bool
}

// StageResult represents the result of a stage execution.
// This wrapper provides metadata about the execution in addition to the output.
type StageResult struct {
	StageName string
	Output    interface{}
	Error     error
	Metadata  map[string]interface{}
}

// PipelineStage is a concrete implementation helper that stages can embed.
// It provides default implementations of common functionality.
type PipelineStage struct {
	name        string
	concurrent  bool
}

// NewPipelineStage creates a new base stage with the given name and concurrency setting.
func NewPipelineStage(name string, concurrent bool) *PipelineStage {
	return &PipelineStage{
		name:       name,
		concurrent: concurrent,
	}
}

// Name returns the stage name.
func (s *PipelineStage) Name() string {
	return s.name
}

// CanProcessConcurrently returns whether this stage supports concurrent processing.
func (s *PipelineStage) CanProcessConcurrently() bool {
	return s.concurrent
}

// TODO: Define specific stage types:
// - ChunkExtractionStage
// - AggregationStage
// - CategorizationStage
// - RuleSynthesisStage
// - CharterGenerationStage
// - ValidationStage
