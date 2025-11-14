package handler

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/repository/filesystem"
	"github.com/niklub/rulefy/internal/service/analysis"
	"github.com/niklub/rulefy/internal/service/aggregation"
	"github.com/niklub/rulefy/internal/service/ingestion"
)

// GenerateHandler handles the generate command
type GenerateHandler struct {
	// Services from container
	repomixService    ingestion.RepomixService
	tokenCounter      analysis.TokenCounter
	chunkerService    analysis.ChunkerService
	keywordExtractor  analysis.KeywordExtractor
	insightExtractor  analysis.InsightExtractor
	clusteringService analysis.ClusteringService
	aggregatorService aggregation.AggregatorService

	// Repositories
	runRepo      *filesystem.RunRepository
	chunkRepo    *filesystem.ChunkRepository
	categoryRepo *filesystem.CategoryRepository
}

// NewGenerateHandler creates a new generate handler
func NewGenerateHandler(
	repomix ingestion.RepomixService,
	tokenCounter analysis.TokenCounter,
	chunker analysis.ChunkerService,
	keywordExtractor analysis.KeywordExtractor,
	insightExtractor analysis.InsightExtractor,
	clustering analysis.ClusteringService,
	aggregator aggregation.AggregatorService,
	runRepo *filesystem.RunRepository,
	chunkRepo *filesystem.ChunkRepository,
	categoryRepo *filesystem.CategoryRepository,
) *GenerateHandler {
	return &GenerateHandler{
		repomixService:    repomix,
		tokenCounter:      tokenCounter,
		chunkerService:    chunker,
		keywordExtractor:  keywordExtractor,
		insightExtractor:  insightExtractor,
		clusteringService: clustering,
		aggregatorService: aggregator,
		runRepo:           runRepo,
		chunkRepo:         chunkRepo,
		categoryRepo:      categoryRepo,
	}
}

// Execute runs the generate command
func (h *GenerateHandler) Execute(hctx *HandlerContext, opts GenerateOptions) error {
	reporter := hctx.Reporter

	// Print banner
	PrintBanner(reporter, "Generating Cursor rules")

	// Validate options
	if err := ValidateGenerateOptions(&opts); err != nil {
		return fmt.Errorf("invalid options: %w", err)
	}

	// 1. Initialize run
	reporter.Start("Stage 1/6: Initializing run")
	startTime := time.Now()

	runID := h.generateRunID()
	runPaths, err := h.initializeRun(hctx.Ctx, runID, opts.Path)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("failed to initialize run: %w", err)
	}

	reporter.Complete(fmt.Sprintf("Run initialized: %s (%s)", runID, FormatDuration(time.Since(startTime))))

	// 2. Execute repomix (if not skipped)
	var repomixOutput string

	if !opts.NoChunks {
		reporter.Start("Stage 2/6: Converting repository to text with repomix")
		startTime = time.Now()

		repomixOpts := ingestion.RepomixOptions{
			RepositoryPath: opts.Path,
			Include:        opts.Include,
			Ignore:         opts.Exclude,
		}

		// Add remote if specified
		if opts.Remote != "" {
			repomixOpts.Remote = &ingestion.RemoteRepo{
				URL: opts.Remote,
			}
		}

		repomixResult, err := h.repomixService.Process(hctx.Ctx, repomixOpts)
		if err != nil {
			reporter.Fail(err)
			return fmt.Errorf("repomix failed: %w", err)
		}

		repomixOutput = repomixResult.Content

		// Get file size
		fileSize := len(repomixOutput)
		reporter.Complete(fmt.Sprintf("Repository converted (%s, %s)",
			FormatFileSize(int64(fileSize)), FormatDuration(time.Since(startTime))))
	} else {
		reporter.Info("Skipping repomix (--no-chunks specified)")
		// Load existing chunks would go here
		repomixOutput = ""
	}

	if opts.DryRun {
		reporter.Info("Dry-run mode: stopping before analysis")
		return nil
	}

	// 3. Chunk content
	reporter.Start("Stage 3/6: Chunking content")
	startTime = time.Now()

	chunkOpts := analysis.ChunkOptions{
		ChunkSize:    opts.ChunkSize,
		ChunkOverlap: 0,
	}

	chunkResults, err := h.chunkerService.ChunkText(hctx.Ctx, repomixOutput, chunkOpts)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("chunking failed: %w", err)
	}

	// Collect chunks from channel
	var chunks []analysis.ChunkResult
	for chunk := range chunkResults {
		if chunk.Error != nil {
			reporter.Warning(fmt.Sprintf("Chunk error: %v", chunk.Error))
			continue
		}
		chunks = append(chunks, chunk)

		if opts.ChunkDelay > 0 {
			time.Sleep(time.Duration(opts.ChunkDelay) * time.Millisecond)
		}
	}

	chunkCount := len(chunks)
	reporter.Complete(fmt.Sprintf("Created %d chunks (%s)", chunkCount, FormatDuration(time.Since(startTime))))

	// 4. Extract insights from chunks
	reporter.Start("Stage 4/6: Extracting insights")
	startTime = time.Now()

	var insights []*domain.ChunkInsight

	for i, chunk := range chunks {
		if hctx.Verbose {
			reporter.Update(fmt.Sprintf("Processing chunk %d/%d", i+1, chunkCount))
		}

		insight, err := h.insightExtractor.ExtractFromContent(hctx.Ctx, chunk.Content, i, "")
		if err != nil {
			reporter.Warning(fmt.Sprintf("Failed to extract insight from chunk %d: %v", i, err))
			continue
		}

		insights = append(insights, insight)
	}

	reporter.Complete(fmt.Sprintf("Extracted %d insights (%s)", len(insights), FormatDuration(time.Since(startTime))))

	// Save insights to chunk repository
	if err := h.saveInsights(hctx.Ctx, runPaths.BaseRunDir, insights); err != nil {
		reporter.Warning(fmt.Sprintf("Failed to save insights: %v", err))
	}

	// 5. Aggregate insights (if threshold met)
	var aggregationResult *domain.AggregatedSummary

	if len(insights) >= 10 {
		reporter.Start("Stage 5/6: Aggregating insights")
		startTime = time.Now()

		aggregateOpts := aggregation.AggregateOptions{
			ChunkThreshold:    10,
			MaxOutputTokens:   opts.MaxAggregationTokens,
			PreserveExamples:  !opts.NoPreserveExamples,
			ConflictDetection: !opts.NoDetectConflicts,
			ClusterSimilarity: opts.ClusterSimilarity,
			IncludeRawSources: true,
		}

		aggregationResult, err = h.aggregatorService.AggregateInsights(hctx.Ctx, insights, aggregateOpts)
		if err != nil {
			reporter.Warning(fmt.Sprintf("Aggregation failed: %v", err))
		} else {
			reporter.Complete(fmt.Sprintf("Aggregated into %d clusters (%s)",
				len(aggregationResult.Clusters), FormatDuration(time.Since(startTime))))
		}
	} else {
		reporter.Info(fmt.Sprintf("Skipping aggregation (only %d insights, need 10+)", len(insights)))
	}

	if opts.SummaryOnly {
		reporter.Info("Summary-only mode: stopping before categorization")
		return h.persistArtifacts(hctx.Ctx, runID, runPaths, insights, aggregationResult)
	}

	// 6. Categorize and synthesize rules (AI step - for now, just complete pipeline)
	reporter.Start("Stage 6/6: Pipeline complete")
	startTime = time.Now()

	// Full LLM categorization will be implemented in categorize handler
	reporter.Complete(fmt.Sprintf("Pipeline complete (%s)", FormatDuration(time.Since(startTime))))

	// Persist artifacts
	if err := h.persistArtifacts(hctx.Ctx, runID, runPaths, insights, aggregationResult); err != nil {
		reporter.Fail(err)
		return fmt.Errorf("failed to persist artifacts: %w", err)
	}

	// Success message
	PrintSuccess(reporter, fmt.Sprintf("Rules generated in %s", runPaths.BaseRunDir))

	return nil
}

// generateRunID generates a unique run ID with timestamp
func (h *GenerateHandler) generateRunID() string {
	now := time.Now().UTC()
	return fmt.Sprintf("run-%s", now.Format("2006-01-02T15-04-05-000Z"))
}

// initializeRun creates the run directory structure
func (h *GenerateHandler) initializeRun(ctx context.Context, runID, repoPath string) (*domain.RunPaths, error) {
	// Create run paths
	baseRunDir := filepath.Join("rulefy_rules", runID)
	runPaths := &domain.RunPaths{
		RunID:          runID,
		BaseRunDir:     baseRunDir,
		AggregationDir: filepath.Join(baseRunDir, "aggregation"),
		CategorizedDir: filepath.Join(baseRunDir, "categorized"),
		ManifestsDir:   filepath.Join(baseRunDir, "manifests"),
		CharterDir:     filepath.Join(baseRunDir, "charter"),
		PromptedDir:    filepath.Join(baseRunDir, "prompted"),
	}

	if err := runPaths.Validate(); err != nil {
		return nil, fmt.Errorf("invalid run paths: %w", err)
	}

	return runPaths, nil
}

// saveInsights persists insights to chunk repository
func (h *GenerateHandler) saveInsights(ctx context.Context, sourceDir string, insights []*domain.ChunkInsight) error {
	for _, insight := range insights {
		// filesystem.ChunkRepository.Save requires the directory parameter
		if err := h.chunkRepo.Save(ctx, insight, sourceDir); err != nil {
			return fmt.Errorf("failed to save insight %d: %w", insight.ChunkID, err)
		}
	}
	return nil
}

// persistArtifacts persists run artifacts to disk
func (h *GenerateHandler) persistArtifacts(
	ctx context.Context,
	runID string,
	runPaths *domain.RunPaths,
	insights []*domain.ChunkInsight,
	aggregation *domain.AggregatedSummary,
) error {
	// Create run manifest entry
	manifestEntry := &domain.RunManifestEntry{
		RunID:              runID,
		CreatedAt:          time.Now(),
		ChunkCount:         len(insights),
		CategoriesCount:    0,
		AggregationEnabled: aggregation != nil,
		OutputDir:          runPaths.BaseRunDir,
		Options:            make(map[string]interface{}),
	}

	if aggregation != nil {
		manifestEntry.RawSourceCount = aggregation.Stats.RawSourceCount
		manifestEntry.CriticalCount = aggregation.Stats.CriticalCount
		manifestEntry.ConflictCount = aggregation.Stats.ConflictCount
	}

	// Add run to manifest
	if err := h.runRepo.AddRun(ctx, manifestEntry); err != nil {
		return fmt.Errorf("failed to add run to manifest: %w", err)
	}

	return nil
}
