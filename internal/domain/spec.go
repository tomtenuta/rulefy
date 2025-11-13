package domain

import "time"

// TODO: Complete implementation in Phase 1 finalization
// This file contains skeleton types for specification registry domain models.
// Full validation logic and methods will be implemented when spec
// service implementation begins.

// SpecManifest represents the metadata for a registered specification.
// Specifications are reusable templates that can be applied during prompt generation.
type SpecManifest struct {
	SpecID      string    `json:"specId"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Version     string    `json:"version"`
	Author      string    `json:"author,omitempty"`
	Tags        []string  `json:"tags,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	SegmentIDs  []string  `json:"segmentIds"`
}

// Validate ensures the SpecManifest has all required fields and valid values.
// TODO: Implement full validation logic
func (s *SpecManifest) Validate() error {
	// Placeholder - implement validation:
	// - SpecID cannot be empty
	// - Title cannot be empty
	// - Description cannot be empty
	// - Version cannot be empty
	// - SegmentIDs must have at least one ID
	// - Timestamps must be valid
	return nil
}

// SpecSegment represents a single segment of a specification.
// Segments allow specs to be broken down into reusable, composable parts.
type SpecSegment struct {
	SegmentID   string            `json:"segmentId"`
	Title       string            `json:"title"`
	Content     string            `json:"content"`
	Order       int               `json:"order"`
	Variables   map[string]string `json:"variables,omitempty"`
	Conditional bool              `json:"conditional,omitempty"`
}

// Validate ensures the SpecSegment has all required fields.
// TODO: Implement full validation logic
func (s *SpecSegment) Validate() error {
	// Placeholder - implement validation:
	// - SegmentID cannot be empty
	// - Title cannot be empty
	// - Content cannot be empty
	// - Order must be non-negative
	return nil
}

// SpecRegistry represents the complete registry of specifications.
type SpecRegistry struct {
	Specs       []SpecManifest `json:"specs"`
	LastUpdated time.Time      `json:"lastUpdated"`
}

// Validate ensures the SpecRegistry has valid structure.
// TODO: Implement full validation logic
func (s *SpecRegistry) Validate() error {
	// Placeholder - implement validation:
	// - Each spec must be valid
	// - No duplicate spec IDs
	return nil
}
