package domain

import (
	"fmt"
	"time"
)

// AggregatedCluster represents a group of related chunks that have been
// clustered together based on semantic similarity.
type AggregatedCluster struct {
	ID                   string             `json:"id"`
	Label                string             `json:"label"`
	Keywords             []string           `json:"keywords"`
	ChunkIDs             []int              `json:"chunkIds"`
	Synopsis             string             `json:"synopsis"`
	RepresentativePoints []string           `json:"representativePoints"`
	HighlightedPoints    []HighlightedPoint `json:"highlightedPoints"`
	Sources              []SourceExcerpt    `json:"sources"`
	CrossReferences      []string           `json:"crossReferences,omitempty"`
	CriticalCount        int                `json:"criticalCount,omitempty"`
	ConflictCount        int                `json:"conflictCount,omitempty"`
}

// Validate ensures the AggregatedCluster has all required fields and valid values.
func (a *AggregatedCluster) Validate() error {
	if a.ID == "" {
		return NewValidationError("ID", a.ID, ErrInvalidClusterID)
	}

	if a.Label == "" {
		return NewValidationError("Label", a.Label, ErrMissingClusterLabel)
	}

	if len(a.ChunkIDs) == 0 {
		return NewValidationError("ChunkIDs", a.ChunkIDs, fmt.Errorf("cluster must have at least one chunk: %w", ErrValidation))
	}

	// Validate ChunkIDs are non-negative
	for i, chunkID := range a.ChunkIDs {
		if chunkID < 0 {
			return NewValidationError("ChunkIDs", chunkID,
				fmt.Errorf("chunk ID at index %d must be non-negative: %w", i, ErrValidation))
		}
	}

	if len(a.Keywords) == 0 {
		return NewValidationError("Keywords", a.Keywords,
			fmt.Errorf("cluster must have at least one keyword: %w", ErrValidation))
	}

	if a.Synopsis == "" {
		return NewValidationError("Synopsis", a.Synopsis,
			fmt.Errorf("synopsis is required: %w", ErrValidation))
	}

	if len(a.Sources) != len(a.ChunkIDs) {
		return NewValidationError("Sources", a.Sources,
			fmt.Errorf("sources count (%d) must match chunk IDs count (%d): %w",
				len(a.Sources), len(a.ChunkIDs), ErrValidation))
	}

	if a.CriticalCount < 0 {
		return NewValidationError("CriticalCount", a.CriticalCount,
			fmt.Errorf("critical count cannot be negative: %w", ErrValidation))
	}

	if a.ConflictCount < 0 {
		return NewValidationError("ConflictCount", a.ConflictCount,
			fmt.Errorf("conflict count cannot be negative: %w", ErrValidation))
	}

	return nil
}

// HighlightedPoint represents a key point from a cluster with its importance.
type HighlightedPoint struct {
	Point      string `json:"point"`
	Importance string `json:"importance"` // "high", "medium", "low"
	ChunkID    int    `json:"chunkId"`
}

// SourceExcerpt represents a relevant excerpt from source material.
type SourceExcerpt struct {
	ChunkID int    `json:"chunkId"`
	File    string `json:"file"`
	Content string `json:"content"`
}

// ConflictInsight represents a detected conflict between chunks or concepts.
type ConflictInsight struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	ChunkIDs    []int    `json:"chunkIds"`
	Severity    string   `json:"severity"` // "critical", "high", "medium", "low"
	Resolution  string   `json:"resolution,omitempty"`
}

// Validate ensures the ConflictInsight has all required fields.
func (c *ConflictInsight) Validate() error {
	if c.ID == "" {
		return NewValidationError("ID", c.ID,
			fmt.Errorf("conflict ID is required: %w", ErrValidation))
	}

	if c.Description == "" {
		return NewValidationError("Description", c.Description,
			fmt.Errorf("conflict description is required: %w", ErrValidation))
	}

	if len(c.ChunkIDs) < 2 {
		return NewValidationError("ChunkIDs", c.ChunkIDs,
			fmt.Errorf("conflict must reference at least two chunks: %w", ErrValidation))
	}

	// Validate severity is one of the allowed values
	validSeverities := map[string]bool{
		"critical": true,
		"high":     true,
		"medium":   true,
		"low":      true,
	}

	if !validSeverities[c.Severity] {
		return NewValidationError("Severity", c.Severity,
			fmt.Errorf("severity must be one of: critical, high, medium, low: %w", ErrValidation))
	}

	return nil
}

// PreservedExample represents an example that should be preserved through aggregation.
type PreservedExample struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Code        string `json:"code,omitempty"`
	ChunkID     int    `json:"chunkId"`
}

// Validate ensures the PreservedExample has all required fields.
func (p *PreservedExample) Validate() error {
	if p.ID == "" {
		return NewValidationError("ID", p.ID,
			fmt.Errorf("example ID is required: %w", ErrValidation))
	}

	if p.Title == "" {
		return NewValidationError("Title", p.Title,
			fmt.Errorf("example title is required: %w", ErrValidation))
	}

	if p.ChunkID < 0 {
		return NewValidationError("ChunkID", p.ChunkID, ErrInvalidChunkID)
	}

	return nil
}

// AggregationStats contains statistics about the aggregation process.
type AggregationStats struct {
	TotalChunks    int `json:"totalChunks"`
	TotalClusters  int `json:"totalClusters"`
	RawSourceCount int `json:"rawSourceCount"`
	CriticalCount  int `json:"criticalCount"`
	ConflictCount  int `json:"conflictCount"`
}

// Validate ensures the AggregationStats has valid values.
func (s *AggregationStats) Validate() error {
	if s.TotalChunks < 0 {
		return NewValidationError("TotalChunks", s.TotalChunks,
			fmt.Errorf("total chunks cannot be negative: %w", ErrValidation))
	}

	if s.TotalClusters < 0 {
		return NewValidationError("TotalClusters", s.TotalClusters,
			fmt.Errorf("total clusters cannot be negative: %w", ErrValidation))
	}

	if s.RawSourceCount < 0 {
		return NewValidationError("RawSourceCount", s.RawSourceCount,
			fmt.Errorf("raw source count cannot be negative: %w", ErrValidation))
	}

	if s.CriticalCount < 0 {
		return NewValidationError("CriticalCount", s.CriticalCount,
			fmt.Errorf("critical count cannot be negative: %w", ErrValidation))
	}

	if s.ConflictCount < 0 {
		return NewValidationError("ConflictCount", s.ConflictCount,
			fmt.Errorf("conflict count cannot be negative: %w", ErrValidation))
	}

	return nil
}

// AggregatedSummary represents the complete aggregation result.
// This is the top-level artifact produced by the aggregation stage.
type AggregatedSummary struct {
	SummaryMarkdown string               `json:"summaryMarkdown"`
	Clusters        []AggregatedCluster  `json:"clusters"`
	Conflicts       []ConflictInsight    `json:"conflicts"`
	Examples        []PreservedExample   `json:"examples"`
	Stats           AggregationStats     `json:"stats"`
	GeneratedAt     time.Time            `json:"generatedAt,omitempty"`
}

// Validate ensures the AggregatedSummary has valid structure and content.
func (a *AggregatedSummary) Validate() error {
	if a.SummaryMarkdown == "" {
		return NewValidationError("SummaryMarkdown", a.SummaryMarkdown,
			fmt.Errorf("summary markdown is required: %w", ErrValidation))
	}

	if len(a.Clusters) == 0 {
		return NewValidationError("Clusters", a.Clusters, ErrEmptyClusters)
	}

	// Validate each cluster
	for i, cluster := range a.Clusters {
		if err := cluster.Validate(); err != nil {
			return fmt.Errorf("cluster %d validation failed: %w", i, err)
		}
	}

	// Validate each conflict
	for i, conflict := range a.Conflicts {
		if err := conflict.Validate(); err != nil {
			return fmt.Errorf("conflict %d validation failed: %w", i, err)
		}
	}

	// Validate each example
	for i, example := range a.Examples {
		if err := example.Validate(); err != nil {
			return fmt.Errorf("example %d validation failed: %w", i, err)
		}
	}

	// Validate stats
	if err := a.Stats.Validate(); err != nil {
		return fmt.Errorf("stats validation failed: %w", err)
	}

	// Verify stats match actual counts
	if a.Stats.TotalClusters != len(a.Clusters) {
		return NewValidationError("Stats.TotalClusters", a.Stats.TotalClusters,
			fmt.Errorf("stats total clusters (%d) does not match actual clusters count (%d): %w",
				a.Stats.TotalClusters, len(a.Clusters), ErrValidation))
	}

	if a.Stats.ConflictCount != len(a.Conflicts) {
		return NewValidationError("Stats.ConflictCount", a.Stats.ConflictCount,
			fmt.Errorf("stats conflict count (%d) does not match actual conflicts count (%d): %w",
				a.Stats.ConflictCount, len(a.Conflicts), ErrValidation))
	}

	return nil
}
