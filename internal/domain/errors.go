package domain

import (
	"errors"
	"fmt"
)

// Domain-level errors represent business rule violations or invalid states.
// These errors should be checked and handled appropriately by calling code.
var (
	// Generic validation error - base error for all validation failures
	ErrValidation = errors.New("validation failed")

	// Chunk-related errors - all wrap ErrValidation
	ErrInvalidChunkID         = fmt.Errorf("invalid chunk ID: must be non-negative: %w", ErrValidation)
	ErrMissingSourceFile      = fmt.Errorf("missing source file: cannot be empty: %w", ErrValidation)
	ErrMissingSummary         = fmt.Errorf("missing summary: cannot be empty: %w", ErrValidation)
	ErrInvalidImportanceScore = fmt.Errorf("invalid importance score: must be between 0 and 1: %w", ErrValidation)

	// Category-related errors - all wrap ErrValidation
	ErrInvalidCategoryID    = fmt.Errorf("invalid category ID: cannot be empty: %w", ErrValidation)
	ErrMissingCategoryTitle = fmt.Errorf("missing category title: cannot be empty: %w", ErrValidation)
	ErrMissingCategoryGroup = fmt.Errorf("missing category group: cannot be empty: %w", ErrValidation)
	ErrEmptyInsightIDs      = fmt.Errorf("empty insight IDs: category must have at least one insight: %w", ErrValidation)
	ErrInvalidGlobPattern   = fmt.Errorf("invalid glob pattern: %w", ErrValidation)

	// Run-related errors - all wrap ErrValidation
	ErrInvalidRunID     = fmt.Errorf("invalid run ID: cannot be empty: %w", ErrValidation)
	ErrRunNotFound      = errors.New("run not found")                                                  // Not a validation error
	ErrInvalidRunStatus = fmt.Errorf("invalid run status: %w", ErrValidation)
	ErrMissingOutputDir = fmt.Errorf("missing output directory: cannot be empty: %w", ErrValidation)

	// Spec-related errors - all wrap ErrValidation
	ErrInvalidSpecID     = fmt.Errorf("invalid spec ID: cannot be empty: %w", ErrValidation)
	ErrMissingSpecTitle  = fmt.Errorf("missing spec title: cannot be empty: %w", ErrValidation)
	ErrEmptySpecSegments = fmt.Errorf("empty spec segments: spec must have at least one segment: %w", ErrValidation)

	// Aggregation-related errors - all wrap ErrValidation
	ErrEmptyClusters       = fmt.Errorf("empty clusters: aggregation must have at least one cluster: %w", ErrValidation)
	ErrInvalidClusterID    = fmt.Errorf("invalid cluster ID: must be non-negative: %w", ErrValidation)
	ErrMissingClusterLabel = fmt.Errorf("missing cluster label: cannot be empty: %w", ErrValidation)

	// Prompt-related errors - all wrap ErrValidation
	ErrInvalidContextType   = fmt.Errorf("invalid context type: %w", ErrValidation)
	ErrMissingPromptRequest = fmt.Errorf("missing prompt request: cannot be empty: %w", ErrValidation)
	ErrEmptyContextSources  = fmt.Errorf("empty context sources: must have at least one source: %w", ErrValidation)

	// LLM-related errors - operational failures that don't wrap ErrValidation
	ErrRateLimitExceeded   = errors.New("rate limit exceeded")
	ErrCostCeilingExceeded = errors.New("cost ceiling exceeded")
	ErrCircuitBreakerOpen  = errors.New("circuit breaker open")
	ErrInvalidPrompt       = fmt.Errorf("invalid prompt: %w", ErrValidation)
	ErrLLMTimeout          = errors.New("LLM request timeout")
	ErrLLMAPIError         = errors.New("LLM API error")
	ErrInvalidModel        = fmt.Errorf("invalid model: %w", ErrValidation)
)

// ValidationError represents a failed validation with context about which field failed.
// It wraps an underlying error and provides the field name and value that caused the failure.
type ValidationError struct {
	Field string
	Value interface{}
	Err   error
}

// NewValidationError creates a new ValidationError with the given field, value, and underlying error.
func NewValidationError(field string, value interface{}, err error) *ValidationError {
	return &ValidationError{
		Field: field,
		Value: value,
		Err:   err,
	}
}

// Error implements the error interface, providing a formatted error message.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for field %q (value: %v): %v", e.Field, e.Value, e.Err)
}

// Unwrap returns the underlying error, enabling error wrapping chains.
func (e *ValidationError) Unwrap() error {
	return e.Err
}

// Is enables error comparison using errors.Is.
func (e *ValidationError) Is(target error) bool {
	t, ok := target.(*ValidationError)
	if !ok {
		return false
	}
	return e.Field == t.Field && errors.Is(e.Err, t.Err)
}

// NotFoundError represents an entity that could not be found.
type NotFoundError struct {
	EntityType string
	ID         string
}

// NewNotFoundError creates a new NotFoundError for the given entity type and ID.
func NewNotFoundError(entityType, id string) *NotFoundError {
	return &NotFoundError{
		EntityType: entityType,
		ID:         id,
	}
}

// Error implements the error interface.
func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s not found: %s", e.EntityType, e.ID)
}

// Is enables error comparison using errors.Is.
func (e *NotFoundError) Is(target error) bool {
	t, ok := target.(*NotFoundError)
	if !ok {
		return false
	}
	return e.EntityType == t.EntityType
}

// ConflictError represents a conflict in business rules or state.
type ConflictError struct {
	Message string
	Details map[string]interface{}
}

// NewConflictError creates a new ConflictError with the given message.
func NewConflictError(message string) *ConflictError {
	return &ConflictError{
		Message: message,
		Details: make(map[string]interface{}),
	}
}

// WithDetail adds a detail to the conflict error and returns the error for chaining.
func (e *ConflictError) WithDetail(key string, value interface{}) *ConflictError {
	e.Details[key] = value
	return e
}

// Error implements the error interface.
func (e *ConflictError) Error() string {
	if len(e.Details) == 0 {
		return fmt.Sprintf("conflict: %s", e.Message)
	}
	return fmt.Sprintf("conflict: %s (details: %v)", e.Message, e.Details)
}
