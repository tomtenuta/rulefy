// Package domain contains the core business entities and value objects for Rulify.
// This package defines the domain model that is independent of external concerns
// like databases, APIs, or presentation layers.
package domain

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ChunkInsight represents the analyzed content from a single chunk of a repository.
// It contains the summary, bullet points, keywords, and metadata extracted by LLM analysis.
type ChunkInsight struct {
	ChunkID         int       `json:"chunkId"`
	SourceFile      string    `json:"sourceFile"`
	SourcePath      string    `json:"sourcePath,omitempty"`
	Summary         string    `json:"summary"`
	BulletPoints    []string  `json:"bulletPoints"`
	Keywords        []string  `json:"keywords"`
	RawContent      string    `json:"rawContent"`
	ModifiedAt      time.Time `json:"modifiedAt,omitempty"`
	ImportanceScore float64   `json:"importanceScore,omitempty"`
}

// Validate checks if the ChunkInsight has all required fields populated correctly.
// It returns an error if any validation rule is violated.
func (c *ChunkInsight) Validate() error {
	if c.ChunkID < 0 {
		return NewValidationError("ChunkID", c.ChunkID, ErrInvalidChunkID)
	}

	if strings.TrimSpace(c.SourceFile) == "" {
		return NewValidationError("SourceFile", c.SourceFile, ErrMissingSourceFile)
	}

	if strings.TrimSpace(c.Summary) == "" {
		return NewValidationError("Summary", c.Summary, ErrMissingSummary)
	}

	if c.ImportanceScore < 0 || c.ImportanceScore > 1 {
		return NewValidationError("ImportanceScore", c.ImportanceScore, ErrInvalidImportanceScore)
	}

	return nil
}

// CalculateImportanceScore computes a heuristic importance score based on the chunk's characteristics.
// The score ranges from 0 to 1, with higher values indicating more important chunks.
func (c *ChunkInsight) CalculateImportanceScore() float64 {
	score := 0.0

	// Base score from keyword count (normalized to 0-0.4)
	keywordCount := len(c.Keywords)
	if keywordCount > 0 {
		score += min(float64(keywordCount)/10.0, 0.4)
	}

	// Score from bullet point count (normalized to 0-0.4)
	bulletCount := len(c.BulletPoints)
	if bulletCount > 0 {
		score += min(float64(bulletCount)/10.0, 0.4)
	}

	// Score from summary length (normalized to 0-0.2)
	summaryLength := len(c.Summary)
	if summaryLength > 0 {
		score += min(float64(summaryLength)/1000.0, 0.2)
	}

	c.ImportanceScore = min(score, 1.0)
	return c.ImportanceScore
}

// MarshalJSON implements custom JSON marshaling to ensure consistent timestamp formatting.
func (c *ChunkInsight) MarshalJSON() ([]byte, error)  {
	type Alias ChunkInsight

	aux := &struct {
		ModifiedAt string `json:"modifiedAt,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(c),
	}

	if !c.ModifiedAt.IsZero() {
		aux.ModifiedAt = c.ModifiedAt.Format(time.RFC3339)
	}

	return json.Marshal(aux)
}

// UnmarshalJSON implements custom JSON unmarshaling to handle timestamp parsing.
func (c *ChunkInsight) UnmarshalJSON(data []byte) error {
	type Alias ChunkInsight

	aux := &struct {
		ModifiedAt string `json:"modifiedAt,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(c),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("failed to unmarshal ChunkInsight: %w", err)
	}

	if aux.ModifiedAt != "" {
		t, err := time.Parse(time.RFC3339, aux.ModifiedAt)
		if err != nil {
			return fmt.Errorf("failed to parse modifiedAt timestamp: %w", err)
		}
		c.ModifiedAt = t
	}

	return nil
}

// HasKeyword checks if the chunk contains the specified keyword (case-insensitive).
func (c *ChunkInsight) HasKeyword(keyword string) bool {
	normalizedKeyword := strings.ToLower(strings.TrimSpace(keyword))
	for _, k := range c.Keywords {
		if strings.ToLower(k) == normalizedKeyword {
			return true
		}
	}
	return false
}

// KeywordSet returns a set of unique, normalized keywords.
func (c *ChunkInsight) KeywordSet() map[string]struct{} {
	set := make(map[string]struct{}, len(c.Keywords))
	for _, keyword := range c.Keywords {
		normalized := strings.ToLower(strings.TrimSpace(keyword))
		if normalized != "" {
			set[normalized] = struct{}{}
		}
	}
	return set
}
