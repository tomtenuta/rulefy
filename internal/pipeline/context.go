package pipeline

import (
	"context"
	"sync"

	"github.com/niklub/rulefy/internal/domain"
)

// TODO: Complete implementation in Phase 2
// This file contains skeleton types for pipeline execution context.
// Full implementation will be done when building the pipeline orchestration.

// ExecutionContext holds state and configuration for a pipeline execution.
// This context is passed through all stages and accumulates artifacts.
type ExecutionContext struct {
	// RunID uniquely identifies this pipeline execution
	RunID string

	// Paths contains all directory paths for this run
	Paths *domain.RunPaths

	// Config holds pipeline configuration options
	Config map[string]interface{}

	// Artifacts stores intermediate and final outputs from each stage
	Artifacts map[string]interface{}

	// Errors collects non-fatal errors encountered during execution
	Errors []error

	// Context is the Go context for cancellation and timeouts
	Context context.Context

	// mu protects concurrent access to shared state
	mu sync.RWMutex
}

// NewExecutionContext creates a new pipeline execution context.
func NewExecutionContext(ctx context.Context, runID string, paths *domain.RunPaths, config map[string]interface{}) *ExecutionContext {
	return &ExecutionContext{
		RunID:     runID,
		Paths:     paths,
		Config:    config,
		Artifacts: make(map[string]interface{}),
		Errors:    make([]error, 0),
		Context:   ctx,
	}
}

// SetArtifact stores an artifact from a stage execution.
// Thread-safe for concurrent stage execution.
func (e *ExecutionContext) SetArtifact(key string, value interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Artifacts[key] = value
}

// GetArtifact retrieves an artifact by key.
// Returns nil if the artifact doesn't exist.
// Thread-safe for concurrent stage execution.
func (e *ExecutionContext) GetArtifact(key string) interface{} {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.Artifacts[key]
}

// AddError adds a non-fatal error to the context.
// Thread-safe for concurrent stage execution.
func (e *ExecutionContext) AddError(err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Errors = append(e.Errors, err)
}

// GetErrors returns all errors collected during execution.
func (e *ExecutionContext) GetErrors() []error {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return append([]error{}, e.Errors...)
}

// TODO: Add methods for:
// - Progress tracking
// - Stage timing/metrics
// - Resource cleanup
// - Rollback support
