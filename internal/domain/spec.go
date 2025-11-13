package domain

import (
	"fmt"
	"time"
)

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
func (s *SpecManifest) Validate() error {
	if s.SpecID == "" {
		return NewValidationError("SpecID", s.SpecID, ErrInvalidSpecID)
	}

	if s.Title == "" {
		return NewValidationError("Title", s.Title, ErrMissingSpecTitle)
	}

	if s.Description == "" {
		return NewValidationError("Description", s.Description,
			fmt.Errorf("spec description is required"))
	}

	if s.Version == "" {
		return NewValidationError("Version", s.Version,
			fmt.Errorf("spec version is required"))
	}

	if len(s.SegmentIDs) == 0 {
		return NewValidationError("SegmentIDs", s.SegmentIDs, ErrEmptySpecSegments)
	}

	if s.CreatedAt.IsZero() {
		return NewValidationError("CreatedAt", s.CreatedAt,
			fmt.Errorf("created timestamp is required"))
	}

	if s.UpdatedAt.IsZero() {
		return NewValidationError("UpdatedAt", s.UpdatedAt,
			fmt.Errorf("updated timestamp is required"))
	}

	if s.UpdatedAt.Before(s.CreatedAt) {
		return NewValidationError("UpdatedAt", s.UpdatedAt,
			fmt.Errorf("updated timestamp cannot be before created timestamp"))
	}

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
func (s *SpecSegment) Validate() error {
	if s.SegmentID == "" {
		return NewValidationError("SegmentID", s.SegmentID,
			fmt.Errorf("segment ID is required"))
	}

	if s.Title == "" {
		return NewValidationError("Title", s.Title,
			fmt.Errorf("segment title is required"))
	}

	if s.Content == "" {
		return NewValidationError("Content", s.Content,
			fmt.Errorf("segment content is required"))
	}

	if s.Order < 0 {
		return NewValidationError("Order", s.Order,
			fmt.Errorf("segment order cannot be negative"))
	}

	return nil
}

// SpecRegistry represents the complete registry of specifications.
type SpecRegistry struct {
	Specs       []SpecManifest `json:"specs"`
	LastUpdated time.Time      `json:"lastUpdated"`
}

// Validate ensures the SpecRegistry has valid structure.
func (s *SpecRegistry) Validate() error {
	// Track spec IDs to detect duplicates
	specIDs := make(map[string]bool)

	// Validate each spec manifest
	for i, spec := range s.Specs {
		if err := spec.Validate(); err != nil {
			return fmt.Errorf("spec %d validation failed: %w", i, err)
		}

		// Check for duplicate spec IDs
		if specIDs[spec.SpecID] {
			return NewValidationError("Specs", spec.SpecID,
				fmt.Errorf("duplicate spec ID found: %s", spec.SpecID))
		}
		specIDs[spec.SpecID] = true
	}

	return nil
}
