package domain

import (
	"encoding/json"
	"errors"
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
		return NewValidationError("BaseRunDir", r.BaseRunDir, errors.New("base run directory cannot be empty"))
	}

	if r.AggregationDir == "" {
		return NewValidationError("AggregationDir", r.AggregationDir, errors.New("aggregation directory cannot be empty"))
	}

	if r.CategorizedDir == "" {
		return NewValidationError("CategorizedDir", r.CategorizedDir, errors.New("categorized directory cannot be empty"))
	}

	if r.ManifestsDir == "" {
		return NewValidationError("ManifestsDir", r.ManifestsDir, errors.New("manifests directory cannot be empty"))
	}

	if r.CharterDir == "" {
		return NewValidationError("CharterDir", r.CharterDir, errors.New("charter directory cannot be empty"))
	}

	if r.PromptedDir == "" {
		return NewValidationError("PromptedDir", r.PromptedDir, errors.New("prompted directory cannot be empty"))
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
func (p *PromptedRuleSummary) MarshalJSON() ([]byte, error) {
	type Alias PromptedRuleSummary

	temp := &struct {
		GeneratedAt string `json:"generatedAt"`
		*Alias
	}{
		Alias: (*Alias)(p),
	}

	// Format timestamp as ISO 8601 with milliseconds
	temp.GeneratedAt = p.GeneratedAt.UTC().Format("2006-01-02T15:04:05.000Z07:00")

	return json.Marshal(temp)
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
		return NewValidationError("CreatedAt", r.CreatedAt, errors.New("created at timestamp cannot be zero"))
	}

	if r.ChunkCount < 0 {
		return NewValidationError("ChunkCount", r.ChunkCount, errors.New("chunk count cannot be negative"))
	}

	if r.CategoriesCount < 0 {
		return NewValidationError("CategoriesCount", r.CategoriesCount, errors.New("categories count cannot be negative"))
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
		return NewValidationError("Options", r.Options, errors.New("options map cannot be nil"))
	}

	return nil
}

// MarshalJSON customizes JSON marshaling to format timestamps as ISO 8601 with milliseconds.
func (r *RunManifestEntry) MarshalJSON() ([]byte, error) {
	type Alias RunManifestEntry

	temp := &struct {
		CreatedAt        string `json:"createdAt"`
		CharterUpdatedAt string `json:"charterUpdatedAt,omitempty"`
		LastInstalledAt  string `json:"lastInstalledAt,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(r),
	}

	// Format CreatedAt as ISO 8601 with milliseconds and Z suffix
	temp.CreatedAt = r.CreatedAt.UTC().Format("2006-01-02T15:04:05.000Z07:00")

	// Format optional timestamps if not zero
	if !r.CharterUpdatedAt.IsZero() {
		temp.CharterUpdatedAt = r.CharterUpdatedAt.UTC().Format("2006-01-02T15:04:05.000Z07:00")
	}

	if !r.LastInstalledAt.IsZero() {
		temp.LastInstalledAt = r.LastInstalledAt.UTC().Format("2006-01-02T15:04:05.000Z07:00")
	}

	return json.Marshal(temp)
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
		return NewValidationError("Runs", rm.Runs, errors.New("manifest must contain at least one run"))
	}

	// Validate each run entry
	seen := make(map[string]bool)
	for i, run := range rm.Runs {
		if err := run.Validate(); err != nil {
			return fmt.Errorf("runs[%d]: %w", i, err)
		}

		// Check for duplicate run IDs
		if seen[run.RunID] {
			return NewValidationError(fmt.Sprintf("Runs[%d]", i), run.RunID, fmt.Errorf("duplicate run ID: %s", run.RunID))
		}
		seen[run.RunID] = true
	}

	return nil
}
