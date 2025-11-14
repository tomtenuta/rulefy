package domain

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// RunPaths contains all directory paths for a specific run.
// These paths are used to organize run artifacts in a consistent structure.
type RunPaths struct {
	RunID          string `json:"runId"`
	BaseRunDir     string `json:"baseRunDir"`
	AggregationDir string `json:"aggregationDir"`
	CategorizedDir string `json:"categorizedDir"`
	ManifestsDir   string `json:"manifestsDir"`
	CharterDir     string `json:"charterDir"`
	PromptedDir    string `json:"promptedDir"`
}

// Validate ensures all required paths are set and the run ID is valid.
func (r *RunPaths) Validate() error {
	if r.RunID == "" {
		return NewValidationError("RunID", r.RunID, ErrInvalidRunID)
	}

	// Validate run ID format: run-YYYYMMDD-HHMMSS
	if !strings.HasPrefix(r.RunID, "run-") {
		return NewValidationError("RunID", r.RunID, fmt.Errorf("must start with 'run-': %w", ErrValidation))
	}

	if r.BaseRunDir == "" {
		return NewValidationError("BaseRunDir", r.BaseRunDir, fmt.Errorf("base run directory cannot be empty: %w", ErrValidation))
	}

	if r.AggregationDir == "" {
		return NewValidationError("AggregationDir", r.AggregationDir, fmt.Errorf("aggregation directory cannot be empty: %w", ErrValidation))
	}

	if r.CategorizedDir == "" {
		return NewValidationError("CategorizedDir", r.CategorizedDir, fmt.Errorf("categorized directory cannot be empty: %w", ErrValidation))
	}

	if r.ManifestsDir == "" {
		return NewValidationError("ManifestsDir", r.ManifestsDir, fmt.Errorf("manifests directory cannot be empty: %w", ErrValidation))
	}

	if r.CharterDir == "" {
		return NewValidationError("CharterDir", r.CharterDir, fmt.Errorf("charter directory cannot be empty: %w", ErrValidation))
	}

	if r.PromptedDir == "" {
		return NewValidationError("PromptedDir", r.PromptedDir, fmt.Errorf("prompted directory cannot be empty: %w", ErrValidation))
	}

	return nil
}

// PromptedRuleSummary represents a summary of a prompted rule in the run manifest.
// This is embedded in RunManifestEntry.
type PromptedRuleSummary struct {
	RuleID       string    `json:"ruleId"`
	GeneratedAt  time.Time `json:"generatedAt"`
	CategoryID   string    `json:"categoryId,omitempty"`
	TargetPath   string    `json:"targetPath"`
	Provider     string    `json:"provider"`
	TokensUsed   int       `json:"tokensUsed,omitempty"`
}

// MarshalJSON customizes JSON marshaling to format GeneratedAt as ISO 8601.
// Uses value receiver to ensure it's called when marshaling both values and pointers.
func (p PromptedRuleSummary) MarshalJSON() ([]byte, error) {
	// Format timestamp as ISO 8601 with milliseconds (always show .000 even if zero)
	ts := p.GeneratedAt.UTC()
	generatedAt := fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d.%03dZ",
		ts.Year(), int(ts.Month()), ts.Day(),
		ts.Hour(), ts.Minute(), ts.Second(),
		ts.Nanosecond()/1_000_000)

	return json.Marshal(&struct {
		RuleID      string `json:"ruleId"`
		GeneratedAt string `json:"generatedAt"`
		CategoryID  string `json:"categoryId,omitempty"`
		TargetPath  string `json:"targetPath"`
		Provider    string `json:"provider"`
		TokensUsed  int    `json:"tokensUsed,omitempty"`
	}{
		RuleID:      p.RuleID,
		GeneratedAt: generatedAt,
		CategoryID:  p.CategoryID,
		TargetPath:  p.TargetPath,
		Provider:    p.Provider,
		TokensUsed:  p.TokensUsed,
	})
}

// UnmarshalJSON customizes JSON unmarshaling to parse ISO 8601 timestamps.
func (p *PromptedRuleSummary) UnmarshalJSON(data []byte) error {
	type Alias PromptedRuleSummary

	temp := &struct {
		GeneratedAt string `json:"generatedAt"`
		*Alias
	}{
		Alias: (*Alias)(p),
	}

	if err := json.Unmarshal(data, temp); err != nil {
		return err
	}

	// Parse ISO 8601 timestamp
	if temp.GeneratedAt != "" {
		t, err := time.Parse(time.RFC3339, temp.GeneratedAt)
		if err != nil {
			return fmt.Errorf("invalid generatedAt timestamp: %w", err)
		}
		p.GeneratedAt = t
	}

	return nil
}

// RunManifestEntry represents a single run's metadata in the runs manifest.
// This matches the TypeScript RunManifestEntry interface exactly.
type RunManifestEntry struct {
	RunID              string                 `json:"runId"`
	CreatedAt          time.Time              `json:"createdAt"`
	ChunkCount         int                    `json:"chunkCount"`
	CategoriesCount    int                    `json:"categoriesCount"`
	RawSourceCount     int                    `json:"rawSourceCount,omitempty"`
	CriticalCount      int                    `json:"criticalCount,omitempty"`
	ConflictCount      int                    `json:"conflictCount,omitempty"`
	ReviewStatus       string                 `json:"reviewStatus,omitempty"`
	Notes              []string               `json:"notes,omitempty"`
	OutputDir          string                 `json:"outputDir"`
	AggregationEnabled bool                   `json:"aggregationEnabled"`
	Options            map[string]interface{} `json:"options"`
	CharterGenerated   bool                   `json:"charterGenerated,omitempty"`
	CharterPath        string                 `json:"charterPath,omitempty"`
	CharterProvider    string                 `json:"charterProvider,omitempty"`
	CharterUpdatedAt   time.Time              `json:"charterUpdatedAt,omitempty"`
	LastInstalledAt    time.Time              `json:"lastInstalledAt,omitempty"`
	PromptedRules      []PromptedRuleSummary  `json:"promptedRules,omitempty"`
}

// Validate ensures the RunManifestEntry has all required fields and valid values.
func (r *RunManifestEntry) Validate() error {
	if r.RunID == "" {
		return NewValidationError("RunID", r.RunID, ErrInvalidRunID)
	}

	// Validate run ID format: run-YYYYMMDD-HHMMSS
	if !strings.HasPrefix(r.RunID, "run-") {
		return NewValidationError("RunID", r.RunID, fmt.Errorf("must start with 'run-': %w", ErrValidation))
	}

	if r.CreatedAt.IsZero() {
		return NewValidationError("CreatedAt", r.CreatedAt, fmt.Errorf("created at timestamp cannot be zero: %w", ErrValidation))
	}

	if r.ChunkCount < 0 {
		return NewValidationError("ChunkCount", r.ChunkCount, fmt.Errorf("chunk count cannot be negative: %w", ErrValidation))
	}

	if r.CategoriesCount < 0 {
		return NewValidationError("CategoriesCount", r.CategoriesCount, fmt.Errorf("categories count cannot be negative: %w", ErrValidation))
	}

	if r.OutputDir == "" {
		return NewValidationError("OutputDir", r.OutputDir, ErrMissingOutputDir)
	}

	// Validate review status if provided
	if r.ReviewStatus != "" && r.ReviewStatus != "pending" && r.ReviewStatus != "approved" {
		return NewValidationError("ReviewStatus", r.ReviewStatus, ErrInvalidRunStatus)
	}

	// Options is required but can be empty
	if r.Options == nil {
		return NewValidationError("Options", r.Options, fmt.Errorf("options map cannot be nil: %w", ErrValidation))
	}

	return nil
}

// MarshalJSON customizes JSON marshaling to format timestamps as ISO 8601 with milliseconds.
// Uses value receiver to ensure it's called when marshaling both values and pointers.
func (r RunManifestEntry) MarshalJSON() ([]byte, error) {
	// Format CreatedAt as ISO 8601 with milliseconds (always show .000 even if zero)
	ts := r.CreatedAt.UTC()
	createdAt := fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d.%03dZ",
		ts.Year(), int(ts.Month()), ts.Day(),
		ts.Hour(), ts.Minute(), ts.Second(),
		ts.Nanosecond()/1_000_000)

	// Prepare optional timestamps
	var charterUpdatedAt *string
	if !r.CharterUpdatedAt.IsZero() {
		ts := r.CharterUpdatedAt.UTC()
		formatted := fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d.%03dZ",
			ts.Year(), int(ts.Month()), ts.Day(),
			ts.Hour(), ts.Minute(), ts.Second(),
			ts.Nanosecond()/1_000_000)
		charterUpdatedAt = &formatted
	}

	var lastInstalledAt *string
	if !r.LastInstalledAt.IsZero() {
		ts := r.LastInstalledAt.UTC()
		formatted := fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d.%03dZ",
			ts.Year(), int(ts.Month()), ts.Day(),
			ts.Hour(), ts.Minute(), ts.Second(),
			ts.Nanosecond()/1_000_000)
		lastInstalledAt = &formatted
	}

	return json.Marshal(&struct {
		RunID              string                 `json:"runId"`
		CreatedAt          string                 `json:"createdAt"`
		ChunkCount         int                    `json:"chunkCount"`
		CategoriesCount    int                    `json:"categoriesCount"`
		RawSourceCount     int                    `json:"rawSourceCount,omitempty"`
		CriticalCount      int                    `json:"criticalCount,omitempty"`
		ConflictCount      int                    `json:"conflictCount,omitempty"`
		ReviewStatus       string                 `json:"reviewStatus,omitempty"`
		Notes              []string               `json:"notes,omitempty"`
		OutputDir          string                 `json:"outputDir"`
		AggregationEnabled bool                   `json:"aggregationEnabled"`
		Options            map[string]interface{} `json:"options"`
		CharterGenerated   bool                   `json:"charterGenerated,omitempty"`
		CharterPath        string                 `json:"charterPath,omitempty"`
		CharterProvider    string                 `json:"charterProvider,omitempty"`
		CharterUpdatedAt   *string                `json:"charterUpdatedAt,omitempty"`
		LastInstalledAt    *string                `json:"lastInstalledAt,omitempty"`
		PromptedRules      []PromptedRuleSummary  `json:"promptedRules,omitempty"`
	}{
		RunID:              r.RunID,
		CreatedAt:          createdAt,
		ChunkCount:         r.ChunkCount,
		CategoriesCount:    r.CategoriesCount,
		RawSourceCount:     r.RawSourceCount,
		CriticalCount:      r.CriticalCount,
		ConflictCount:      r.ConflictCount,
		ReviewStatus:       r.ReviewStatus,
		Notes:              r.Notes,
		OutputDir:          r.OutputDir,
		AggregationEnabled: r.AggregationEnabled,
		Options:            r.Options,
		CharterGenerated:   r.CharterGenerated,
		CharterPath:        r.CharterPath,
		CharterProvider:    r.CharterProvider,
		CharterUpdatedAt:   charterUpdatedAt,
		LastInstalledAt:    lastInstalledAt,
		PromptedRules:      r.PromptedRules,
	})
}

// UnmarshalJSON customizes JSON unmarshaling to parse ISO 8601 timestamps.
func (r *RunManifestEntry) UnmarshalJSON(data []byte) error {
	type Alias RunManifestEntry

	temp := &struct {
		CreatedAt        string `json:"createdAt"`
		CharterUpdatedAt string `json:"charterUpdatedAt,omitempty"`
		LastInstalledAt  string `json:"lastInstalledAt,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(r),
	}

	if err := json.Unmarshal(data, temp); err != nil {
		return err
	}

	// Parse CreatedAt (required)
	if temp.CreatedAt != "" {
		t, err := time.Parse(time.RFC3339, temp.CreatedAt)
		if err != nil {
			return fmt.Errorf("invalid createdAt timestamp: %w", err)
		}
		r.CreatedAt = t
	}

	// Parse CharterUpdatedAt (optional)
	if temp.CharterUpdatedAt != "" {
		t, err := time.Parse(time.RFC3339, temp.CharterUpdatedAt)
		if err != nil {
			return fmt.Errorf("invalid charterUpdatedAt timestamp: %w", err)
		}
		r.CharterUpdatedAt = t
	}

	// Parse LastInstalledAt (optional)
	if temp.LastInstalledAt != "" {
		t, err := time.Parse(time.RFC3339, temp.LastInstalledAt)
		if err != nil {
			return fmt.Errorf("invalid lastInstalledAt timestamp: %w", err)
		}
		r.LastInstalledAt = t
	}

	return nil
}

// RunManifest represents the runs.json manifest file containing all runs metadata.
type RunManifest struct {
	Runs []RunManifestEntry `json:"runs"`
}

// Validate ensures the RunManifest has valid structure and entries.
func (rm *RunManifest) Validate() error {
	if len(rm.Runs) == 0 {
		return NewValidationError("Runs", rm.Runs, fmt.Errorf("manifest must contain at least one run: %w", ErrValidation))
	}

	// Validate each run entry
	seen := make(map[string]bool)
	for i, run := range rm.Runs {
		if err := run.Validate(); err != nil {
			return fmt.Errorf("runs[%d]: %w", i, err)
		}

		// Check for duplicate run IDs
		if seen[run.RunID] {
			return NewValidationError(fmt.Sprintf("Runs[%d]", i), run.RunID, fmt.Errorf("duplicate run ID %s: %w", run.RunID, ErrValidation))
		}
		seen[run.RunID] = true
	}

	return nil
}
