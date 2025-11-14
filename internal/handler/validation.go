package handler

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ValidateGenerateOptions validates generate command options
func ValidateGenerateOptions(opts *GenerateOptions) error {
	// Validate path
	if opts.Path == "" {
		return fmt.Errorf("path is required")
	}

	absPath, err := filepath.Abs(opts.Path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}
	opts.Path = absPath

	// Validate provider
	if err := validateProvider(opts.Provider); err != nil {
		return err
	}

	// Validate chunk size
	if opts.ChunkSize <= 0 {
		return fmt.Errorf("chunk-size must be positive (got: %d)", opts.ChunkSize)
	}

	// Validate aggregation threshold
	if opts.AggregationThreshold < 0.0 || opts.AggregationThreshold > 1.0 {
		return fmt.Errorf("aggregation-threshold must be between 0.0 and 1.0 (got: %.2f)", opts.AggregationThreshold)
	}

	// Validate cluster similarity
	if opts.ClusterSimilarity < 0.0 || opts.ClusterSimilarity > 1.0 {
		return fmt.Errorf("cluster-similarity must be between 0.0 and 1.0 (got: %.2f)", opts.ClusterSimilarity)
	}

	// Validate max aggregation tokens
	if opts.MaxAggregationTokens <= 0 {
		return fmt.Errorf("max-aggregation-tokens must be positive (got: %d)", opts.MaxAggregationTokens)
	}

	return nil
}

// ValidateCategorizeOptions validates categorize command options
func ValidateCategorizeOptions(opts *CategorizeOptions) error {
	// Validate run ID
	if err := validateRunID(opts.RunID); err != nil {
		return err
	}

	// Validate provider
	if err := validateProvider(opts.Provider); err != nil {
		return err
	}

	// Validate synthesis level
	if opts.SynthesisLevel <= 0 {
		return fmt.Errorf("synthesis-level must be positive (got: %d)", opts.SynthesisLevel)
	}

	// Validate max categories
	if opts.MaxCategories <= 0 {
		return fmt.Errorf("max-categories must be positive (got: %d)", opts.MaxCategories)
	}

	// Validate min category size
	if opts.MinCategorySize <= 0 {
		return fmt.Errorf("min-category-size must be positive (got: %d)", opts.MinCategorySize)
	}

	return nil
}

// ValidateAggregateOptions validates aggregate command options
func ValidateAggregateOptions(opts *AggregateOptions) error {
	// Validate run ID
	if err := validateRunID(opts.RunID); err != nil {
		return err
	}

	// Validate thresholds
	if opts.AggregationThreshold < 0.0 || opts.AggregationThreshold > 1.0 {
		return fmt.Errorf("aggregation-threshold must be between 0.0 and 1.0 (got: %.2f)", opts.AggregationThreshold)
	}

	return nil
}

// ValidateCharterOptions validates charter command options
func ValidateCharterOptions(opts *CharterOptions) error {
	// Validate run ID
	if err := validateRunID(opts.RunID); err != nil {
		return err
	}

	// Validate provider
	if err := validateProvider(opts.Provider); err != nil {
		return err
	}

	// Validate max summary chars
	if opts.MaxSummaryChars <= 0 {
		return fmt.Errorf("max-summary-chars must be positive (got: %d)", opts.MaxSummaryChars)
	}

	return nil
}

// ValidateInstallOptions validates install command options
func ValidateInstallOptions(opts *InstallOptions) error {
	// Validate cursor dir
	if opts.CursorDir == "" {
		return fmt.Errorf("cursor-dir is required")
	}

	// Validate runs dir
	if opts.RunsDir == "" {
		return fmt.Errorf("runs-dir is required")
	}

	// Validate run ID
	if err := validateRunID(opts.RunID); err != nil {
		return err
	}

	// Validate conflicting flags
	if opts.CharterOnly && opts.CategoriesOnly {
		return fmt.Errorf("cannot use both --charter-only and --categories-only")
	}

	return nil
}

// ValidatePromptOptions validates prompt command options
func ValidatePromptOptions(opts *PromptOptions) error {
	// Validate request
	if opts.Request == "" {
		return fmt.Errorf("request is required")
	}

	// Validate provider
	if err := validateProvider(opts.Provider); err != nil {
		return err
	}

	// Validate run ID
	if err := validateRunID(opts.Run); err != nil {
		return err
	}

	// Validate token budgets
	if opts.MaxContextTokens <= 0 {
		return fmt.Errorf("max-context-tokens must be positive (got: %d)", opts.MaxContextTokens)
	}

	if opts.MaxOutputTokens <= 0 {
		return fmt.Errorf("max-output-tokens must be positive (got: %d)", opts.MaxOutputTokens)
	}

	// Validate conflicting force flags
	forceCount := 0
	if opts.ForceNew {
		forceCount++
	}
	if opts.ForceCreate {
		forceCount++
	}
	if opts.ForceUpdate {
		forceCount++
	}

	if forceCount > 1 {
		return fmt.Errorf("cannot use multiple force flags (--force-new, --force-create, --force-update)")
	}

	return nil
}

// ValidateSpecsOptions validates specs command options
func ValidateSpecsOptions(opts *SpecsOptions) error {
	switch opts.Subcommand {
	case "register":
		// Validate doc path
		if opts.DocPath == "" {
			return fmt.Errorf("doc-path is required for register")
		}

		// Validate ID
		if opts.ID == "" {
			return fmt.Errorf("--id is required")
		}

		// Validate title
		if opts.Title == "" {
			return fmt.Errorf("--title is required")
		}

		// Validate doc type
		validDocTypes := map[string]bool{
			"markdown": true,
			"json":     true,
		}

		if !validDocTypes[opts.DocType] {
			return fmt.Errorf("invalid doc-type: %s (valid: markdown, json)", opts.DocType)
		}

	default:
		return fmt.Errorf("unknown subcommand: %s", opts.Subcommand)
	}

	return nil
}

// ValidateReviewOptions validates review command options
func ValidateReviewOptions(opts *ReviewOptions) error {
	// At least one action required
	if !opts.List && opts.Show == "" && opts.Note == "" && opts.Status == "" {
		return fmt.Errorf("no action specified (use --list, --show, --note, or --status)")
	}

	// Validate run ID if needed
	if opts.Show != "" {
		if err := validateRunID(opts.Show); err != nil {
			return err
		}
	}

	// Validate status
	if opts.Status != "" {
		validStatuses := map[string]bool{
			"pending":  true,
			"approved": true,
		}

		if !validStatuses[opts.Status] {
			return fmt.Errorf("invalid status: %s (valid: pending, approved)", opts.Status)
		}
	}

	return nil
}

// Helper functions

func validateProvider(provider string) error {
	validProviders := map[string]bool{
		"claude-opus-4-1-20250805":   true,
		"claude-sonnet-4-20250514":   true,
		"claude-3-7-sonnet-latest":   true,
		"claude-3-5-sonnet-20241022": true,
	}

	if !validProviders[provider] {
		return fmt.Errorf("invalid provider: %s", provider)
	}

	return nil
}

func validateRunID(runID string) error {
	if runID == "" || runID == "latest" {
		return nil
	}

	if !strings.HasPrefix(runID, "run-") {
		return fmt.Errorf("invalid run ID format: must start with 'run-' (got: %s)", runID)
	}

	if len(runID) < 20 {
		return fmt.Errorf("invalid run ID format: too short (got: %s)", runID)
	}

	return nil
}
