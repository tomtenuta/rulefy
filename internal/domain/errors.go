package domain

import (
	"errors"
	"fmt"
)

// Domain-level errors represent business rule violations or invalid states.
// These errors should be checked and handled appropriately by calling code.
var (
	// Generic validation error
	ErrValidation              = errors.New("validation failed")

	// Chunk-related errors
	ErrInvalidChunkID          = errors.New("invalid chunk ID: must be non-negative")
	ErrMissingSourceFile       = errors.New("missing source file: cannot be empty")
	ErrMissingSummary          = errors.New("missing summary: cannot be empty")
	ErrInvalidImportanceScore  = errors.New("invalid importance score: must be between 0 and 1")

	// Category-related errors
	ErrInvalidCategoryID       = errors.New("invalid category ID: cannot be empty")
	ErrMissingCategoryTitle    = errors.New("missing category title: cannot be empty")
	ErrMissingCategoryGroup    = errors.New("missing category group: cannot be empty")
	ErrEmptyInsightIDs         = errors.New("empty insight IDs: category must have at least one insight")
	ErrInvalidGlobPattern      = errors.New("invalid glob pattern")

	// Run-related errors
	ErrInvalidRunID            = errors.New("invalid run ID: cannot be empty")
	ErrRunNotFound             = errors.New("run not found")
	ErrInvalidRunStatus        = errors.New("invalid run status")
	ErrMissingOutputDir        = errors.New("missing output directory: cannot be empty")

	// Spec-related errors
	ErrInvalidSpecID           = errors.New("invalid spec ID: cannot be empty")
	ErrMissingSpecTitle        = errors.New("missing spec title: cannot be empty")
	ErrEmptySpecSegments       = errors.New("empty spec segments: spec must have at least one segment")

	// Aggregation-related errors
	ErrEmptyClusters           = errors.New("empty clusters: aggregation must have at least one cluster")
	ErrInvalidClusterID        = errors.New("invalid cluster ID: must be non-negative")
	ErrMissingClusterLabel     = errors.New("missing cluster label: cannot be empty")

	// Prompt-related errors
	ErrInvalidContextType      = errors.New("invalid context type")
	ErrMissingPromptRequest    = errors.New("missing prompt request: cannot be empty")
	ErrEmptyContextSources     = errors.New("empty context sources: must have at least one source")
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
