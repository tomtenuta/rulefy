package handler

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/repository/filesystem"
	"github.com/niklub/rulefy/internal/service/llm"
)

// CharterHandler handles the charter command
type CharterHandler struct {
	// Services
	orchestrator llm.Orchestrator

	// Repositories
	runRepo         *filesystem.RunRepository
	aggregationRepo *filesystem.AggregationRepository
	categoryRepo    *filesystem.CategoryRepository
}

// NewCharterHandler creates a new charter handler
func NewCharterHandler(
	orchestrator llm.Orchestrator,
	runRepo *filesystem.RunRepository,
	aggregationRepo *filesystem.AggregationRepository,
	categoryRepo *filesystem.CategoryRepository,
) *CharterHandler {
	return &CharterHandler{
		orchestrator:    orchestrator,
		runRepo:         runRepo,
		aggregationRepo: aggregationRepo,
		categoryRepo:    categoryRepo,
	}
}

// Execute runs the charter command
func (h *CharterHandler) Execute(hctx *HandlerContext, opts CharterOptions) error {
	reporter := hctx.Reporter

	// Print banner
	PrintBanner(reporter, "Generating project charter")

	// Validate options
	if err := ValidateCharterOptions(&opts); err != nil {
		return fmt.Errorf("invalid options: %w", err)
	}

	// 1. Resolve run
	reporter.Start("Stage 1/3: Resolving run")

	runID := opts.RunID
	if runID == "" || runID == "latest" {
		var err error
		runID, err = h.resolveLatestRun(hctx.Ctx)
		if err != nil {
			reporter.Fail(err)
			return fmt.Errorf("failed to resolve run: %w", err)
		}
	}

	reporter.Complete(fmt.Sprintf("Using run: %s", runID))

	// 2. Load artifacts
	reporter.Start("Stage 2/3: Loading artifacts")
	startTime := time.Now()

	// Get run manifest entry
	manifest, err := h.runRepo.LoadManifest(hctx.Ctx)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("failed to load manifest: %w", err)
	}

	var runEntry *domain.RunManifestEntry
	for i := range manifest.Runs {
		if manifest.Runs[i].RunID == runID {
			runEntry = &manifest.Runs[i]
			break
		}
	}

	if runEntry == nil {
		reporter.Fail(fmt.Errorf("run not found"))
		return fmt.Errorf("run %s not found in manifest", runID)
	}

	// Load aggregation summary if available and not skipped
	var aggregation *domain.AggregatedSummary
	if !opts.NoAggregated && runEntry.AggregationEnabled {
		summaryPath := filepath.Join(runEntry.OutputDir, "aggregation", "summary.json")
		aggregation, err = h.aggregationRepo.LoadSummary(hctx.Ctx, summaryPath)
		if err != nil {
			reporter.Warning(fmt.Sprintf("Failed to load aggregation: %v", err))
		}
	}

	// Load category manifest if available and not skipped
	var categoryManifest *domain.CategoryManifest
	if !opts.NoClusters && runEntry.CategoriesCount > 0 {
		manifestPath := filepath.Join(runEntry.OutputDir, "categorized", "manifest.json")
		categoryManifest, err = h.categoryRepo.LoadManifest(hctx.Ctx, manifestPath)
		if err != nil {
			reporter.Warning(fmt.Sprintf("Failed to load categories: %v", err))
		}
	}

	reporter.Complete(fmt.Sprintf("Loaded artifacts (%s)", FormatDuration(time.Since(startTime))))

	if aggregation == nil && categoryManifest == nil {
		reporter.Fail(fmt.Errorf("no artifacts found"))
		return fmt.Errorf("no artifacts found for charter generation")
	}

	// 3. Generate charter using LLM aggregation workflow
	reporter.Start("Stage 3/3: Generating charter with AI")
	startTime = time.Now()

	// Prepare cluster summaries
	var clusterSummaries []string
	if aggregation != nil {
		for _, cluster := range aggregation.Clusters {
			summary := fmt.Sprintf("Cluster: %s\nKeywords: %s\nSynopsis: %s",
				cluster.Label,
				strings.Join(cluster.Keywords, ", "),
				cluster.Synopsis)
			clusterSummaries = append(clusterSummaries, summary)

			// Limit clusters if requested
			if opts.MaxClusterHighlights > 0 && len(clusterSummaries) >= opts.MaxClusterHighlights {
				break
			}
		}
	}

	// Add category information
	var categorySummary string
	if categoryManifest != nil {
		categorySummary = h.buildCategorySummary(categoryManifest)
	}

	// Build aggregation summary for charter
	fullSummary := "# Project Charter\n\n"
	if aggregation != nil {
		fullSummary += fmt.Sprintf("## Aggregation Statistics\n\n")
		fullSummary += fmt.Sprintf("- Total Chunks: %d\n", aggregation.Stats.TotalChunks)
		fullSummary += fmt.Sprintf("- Total Clusters: %d\n", aggregation.Stats.TotalClusters)
		fullSummary += fmt.Sprintf("- Critical Count: %d\n", aggregation.Stats.CriticalCount)
		fullSummary += fmt.Sprintf("- Conflict Count: %d\n\n", aggregation.Stats.ConflictCount)
	}

	if categorySummary != "" {
		fullSummary += categorySummary
	}

	// Truncate if too long
	if opts.MaxSummaryChars > 0 && len(fullSummary) > opts.MaxSummaryChars {
		fullSummary = fullSummary[:opts.MaxSummaryChars] + "\n\n[Truncated...]"
	}

	aggregationOpts := llm.AggregationOpts{
		Clusters:    clusterSummaries,
		Summary:     fullSummary,
		Model:       opts.Provider,
		MaxTokens:   4096,
		Temperature: 0.7,
	}

	charterResult, err := h.orchestrator.RunAggregation(hctx.Ctx, aggregationOpts)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("charter generation failed: %w", err)
	}

	reporter.Complete(fmt.Sprintf("Charter generated (%s, cost: %s)",
		FormatDuration(time.Since(startTime)), FormatCost(charterResult.Cost)))

	// Persist charter
	if err := h.persistCharter(hctx.Ctx, runID, runEntry.OutputDir, charterResult, opts.Provider); err != nil {
		reporter.Fail(err)
		return fmt.Errorf("failed to persist charter: %w", err)
	}

	// Success
	PrintSuccess(reporter, "Charter generated successfully")

	return nil
}

// resolveLatestRun resolves the latest run ID from manifest
func (h *CharterHandler) resolveLatestRun(ctx context.Context) (string, error) {
	manifest, err := h.runRepo.LoadManifest(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to load manifest: %w", err)
	}

	if len(manifest.Runs) == 0 {
		return "", fmt.Errorf("no runs found in manifest")
	}

	return manifest.Runs[0].RunID, nil
}

// buildCategorySummary builds a text summary of categories
func (h *CharterHandler) buildCategorySummary(manifest *domain.CategoryManifest) string {
	summary := "## Categories\n\n"

	for i, cat := range manifest.Categories {
		summary += fmt.Sprintf("%d. **%s** (%s)\n", i+1, cat.Title, cat.Group)
		summary += fmt.Sprintf("   %s\n", cat.Description)
		if len(cat.KeyConcepts) > 0 {
			summary += fmt.Sprintf("   Key Concepts: %s\n", strings.Join(cat.KeyConcepts, ", "))
		}
		summary += "\n"
	}

	return summary
}

// persistCharter persists the charter rule to disk
func (h *CharterHandler) persistCharter(
	ctx context.Context,
	runID string,
	outputDir string,
	result *llm.AggregationResult,
	provider string,
) error {
	// Write charter file
	charterPath := filepath.Join(outputDir, "charter", "charter.md")

	// Charter content is in result.Summary
	// TODO: Actually write the charter file using a file repository
	// For now, we just update the manifest

	// Update run manifest
	manifest, err := h.runRepo.LoadManifest(ctx)
	if err != nil {
		return fmt.Errorf("failed to load manifest: %w", err)
	}

	// Find and update the run
	found := false
	for i := range manifest.Runs {
		if manifest.Runs[i].RunID == runID {
			manifest.Runs[i].CharterGenerated = true
			manifest.Runs[i].CharterProvider = provider
			manifest.Runs[i].CharterPath = charterPath
			manifest.Runs[i].CharterUpdatedAt = time.Now()
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("run %s not found in manifest", runID)
	}

	return h.runRepo.SaveManifest(ctx, manifest)
}
