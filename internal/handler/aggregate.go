package handler

import (
	"context"
	"fmt"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/repository/filesystem"
	"github.com/niklub/rulefy/internal/service/aggregation"
)

// AggregateHandler handles the aggregate command
type AggregateHandler struct {
	// Services
	aggregatorService aggregation.AggregatorService

	// Repositories
	runRepo   *filesystem.RunRepository
	chunkRepo *filesystem.ChunkRepository
}

// NewAggregateHandler creates a new aggregate handler
func NewAggregateHandler(
	aggregator aggregation.AggregatorService,
	runRepo *filesystem.RunRepository,
	chunkRepo *filesystem.ChunkRepository,
) *AggregateHandler {
	return &AggregateHandler{
		aggregatorService: aggregator,
		runRepo:           runRepo,
		chunkRepo:         chunkRepo,
	}
}

// Execute runs the aggregate command
func (h *AggregateHandler) Execute(hctx *HandlerContext, opts AggregateOptions) error {
	reporter := hctx.Reporter

	// Print banner
	PrintBanner(reporter, "Aggregating insights")

	// Validate options
	if err := ValidateAggregateOptions(&opts); err != nil {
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

	// 2. Load chunks
	reporter.Start("Stage 2/3: Loading chunks")
	startTime := time.Now()

	// Get run manifest entry to find output directory
	manifest, err := h.runRepo.LoadManifest(hctx.Ctx)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("failed to load manifest: %w", err)
	}

	var sourceDir string
	for _, run := range manifest.Runs {
		if run.RunID == runID {
			sourceDir = run.OutputDir
			break
		}
	}

	if sourceDir == "" {
		reporter.Fail(fmt.Errorf("run not found in manifest"))
		return fmt.Errorf("run %s not found in manifest", runID)
	}

	insights, err := h.chunkRepo.LoadAll(hctx.Ctx, sourceDir)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("failed to load chunks: %w", err)
	}

	reporter.Complete(fmt.Sprintf("Loaded %d chunks (%s)", len(insights), FormatDuration(time.Since(startTime))))

	if len(insights) < 10 {
		reporter.Warning(fmt.Sprintf("Only %d insights found, aggregation may not be meaningful", len(insights)))
	}

	// 3. Perform aggregation
	reporter.Start("Stage 3/3: Clustering and aggregating")
	startTime = time.Now()

	aggregateOpts := aggregation.AggregateOptions{
		ChunkThreshold:    10,
		MaxOutputTokens:   opts.MaxAggregationTokens,
		PreserveExamples:  !opts.NoPreserveExamples,
		ConflictDetection: !opts.NoDetectConflicts,
		ClusterSimilarity: opts.AggregationThreshold,
		IncludeRawSources: true,
	}

	result, err := h.aggregatorService.AggregateInsights(hctx.Ctx, insights, aggregateOpts)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("aggregation failed: %w", err)
	}

	reporter.Complete(fmt.Sprintf("Created %d clusters with %d conflicts (%s)",
		len(result.Clusters), len(result.Conflicts), FormatDuration(time.Since(startTime))))

	// Display stats
	reporter.Info("Statistics:")
	reporter.Info(fmt.Sprintf("  - Total chunks: %d", result.Stats.TotalChunks))
	reporter.Info(fmt.Sprintf("  - Total clusters: %d", result.Stats.TotalClusters))
	reporter.Info(fmt.Sprintf("  - Critical insights: %d", result.Stats.CriticalCount))
	reporter.Info(fmt.Sprintf("  - Conflicts detected: %d", result.Stats.ConflictCount))

	// Update run manifest with aggregation stats
	if err := h.updateRunWithAggregation(hctx.Ctx, runID, result); err != nil {
		reporter.Warning(fmt.Sprintf("Failed to update manifest: %v", err))
	}

	// Success
	PrintSuccess(reporter, fmt.Sprintf("Aggregation complete for run %s", runID))

	return nil
}

// resolveLatestRun resolves the latest run ID from manifest
func (h *AggregateHandler) resolveLatestRun(ctx context.Context) (string, error) {
	manifest, err := h.runRepo.LoadManifest(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to load manifest: %w", err)
	}

	if len(manifest.Runs) == 0 {
		return "", fmt.Errorf("no runs found in manifest")
	}

	// Return most recent run (first in list)
	return manifest.Runs[0].RunID, nil
}

// updateRunWithAggregation updates the run manifest entry with aggregation stats
func (h *AggregateHandler) updateRunWithAggregation(
	ctx context.Context,
	runID string,
	result *domain.AggregatedSummary,
) error {
	// Load manifest
	manifest, err := h.runRepo.LoadManifest(ctx)
	if err != nil {
		return fmt.Errorf("failed to load manifest: %w", err)
	}

	// Find and update the run
	found := false
	for i := range manifest.Runs {
		if manifest.Runs[i].RunID == runID {
			manifest.Runs[i].RawSourceCount = result.Stats.RawSourceCount
			manifest.Runs[i].CriticalCount = result.Stats.CriticalCount
			manifest.Runs[i].ConflictCount = result.Stats.ConflictCount
			manifest.Runs[i].AggregationEnabled = true
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("run %s not found in manifest", runID)
	}

	// Save manifest
	return h.runRepo.SaveManifest(ctx, manifest)
}
