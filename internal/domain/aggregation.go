package domain

import "time"

// TODO: Complete implementation in Phase 1 finalization
// This file contains skeleton types for aggregation domain models.
// Full validation logic and methods will be implemented when aggregation
// service implementation begins.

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
// TODO: Implement full validation logic
func (a *AggregatedCluster) Validate() error {
	// Placeholder - implement validation:
	// - ID cannot be empty
	// - Label cannot be empty
	// - ChunkIDs must have at least one ID
	// - ChunkIDs must be non-negative
	// - Counts must be non-negative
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
// TODO: Implement full validation logic
func (c *ConflictInsight) Validate() error {
	// Placeholder - implement validation:
	// - ID cannot be empty
	// - Description cannot be empty
	// - ChunkIDs must have at least two IDs (conflict requires multiple sources)
	// - Severity must be valid value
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

// AggregationStats contains statistics about the aggregation process.
type AggregationStats struct {
	TotalChunks    int `json:"totalChunks"`
	TotalClusters  int `json:"totalClusters"`
	RawSourceCount int `json:"rawSourceCount"`
	CriticalCount  int `json:"criticalCount"`
	ConflictCount  int `json:"conflictCount"`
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
// TODO: Implement full validation logic
func (a *AggregatedSummary) Validate() error {
	// Placeholder - implement validation:
	// - SummaryMarkdown cannot be empty
	// - Clusters must have at least one cluster
	// - Each cluster must be valid
	// - Each conflict must be valid
	// - Stats must match cluster/conflict counts
	return nil
}
