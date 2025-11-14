package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/repository/filesystem"
	"github.com/niklub/rulefy/internal/service/aggregation"
	"github.com/niklub/rulefy/internal/service/llm"
)

// CategorizeHandler handles the categorize command
type CategorizeHandler struct {
	// Services
	aggregatorService aggregation.AggregatorService
	orchestrator      llm.Orchestrator

	// Repositories
	runRepo      *filesystem.RunRepository
	chunkRepo    *filesystem.ChunkRepository
	categoryRepo *filesystem.CategoryRepository
}

// NewCategorizeHandler creates a new categorize handler
func NewCategorizeHandler(
	aggregator aggregation.AggregatorService,
	orchestrator llm.Orchestrator,
	runRepo *filesystem.RunRepository,
	chunkRepo *filesystem.ChunkRepository,
	categoryRepo *filesystem.CategoryRepository,
) *CategorizeHandler {
	return &CategorizeHandler{
		aggregatorService: aggregator,
		orchestrator:      orchestrator,
		runRepo:           runRepo,
		chunkRepo:         chunkRepo,
		categoryRepo:      categoryRepo,
	}
}

// Execute runs the categorize command
func (h *CategorizeHandler) Execute(hctx *HandlerContext, opts CategorizeOptions) error {
	reporter := hctx.Reporter

	// Print banner
	PrintBanner(reporter, "Categorizing and synthesizing rules")

	// Validate options
	if err := ValidateCategorizeOptions(&opts); err != nil {
		return fmt.Errorf("invalid options: %w", err)
	}

	// 1. Resolve run
	reporter.Start("Stage 1/5: Resolving run")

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

	// 2. Load insights
	reporter.Start("Stage 2/5: Loading insights")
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
		return fmt.Errorf("failed to load insights: %w", err)
	}

	reporter.Complete(fmt.Sprintf("Loaded %d insights (%s)", len(insights), FormatDuration(time.Since(startTime))))

	// 3. Aggregate if needed
	var aggregationResult *domain.AggregatedSummary

	if len(insights) >= 10 {
		reporter.Start("Stage 3/5: Aggregating insights")
		startTime = time.Now()

		aggregateOpts := aggregation.AggregateOptions{
			ChunkThreshold:    10,
			MaxOutputTokens:   opts.MaxAggregationTokens,
			PreserveExamples:  !opts.NoPreserveExamples,
			ConflictDetection: !opts.NoDetectConflicts,
			ClusterSimilarity: opts.AggregationThreshold,
			IncludeRawSources: true,
		}

		aggregationResult, err = h.aggregatorService.AggregateInsights(hctx.Ctx, insights, aggregateOpts)
		if err != nil {
			reporter.Warning(fmt.Sprintf("Aggregation failed: %v", err))
		} else {
			reporter.Complete(fmt.Sprintf("Created %d clusters (%s)",
				len(aggregationResult.Clusters), FormatDuration(time.Since(startTime))))
		}
	} else {
		reporter.Info("Skipping aggregation (< 10 insights)")
	}

	if opts.SummaryOnly {
		reporter.Info("Summary-only mode: stopping before categorization")
		return nil
	}

	// 4. AI Categorization
	reporter.Start("Stage 4/5: Categorizing with AI")
	startTime = time.Now()

	// Prepare insight summaries for categorization
	insightSummaries := make([]string, len(insights))
	for i, insight := range insights {
		summary := fmt.Sprintf("Insight %d: %s (Keywords: %s)",
			insight.ChunkID,
			insight.Summary,
			formatKeywords(insight.Keywords))
		insightSummaries[i] = summary
	}

	categorizeOpts := llm.CategorizationOpts{
		Insights:     insightSummaries,
		ExistingCats: []string{},
		Model:        opts.Provider,
		MaxTokens:    4096,
		Temperature:  0.7,
	}

	categorizationResult, err := h.orchestrator.RunCategorization(hctx.Ctx, categorizeOpts)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("categorization failed: %w", err)
	}

	// Parse categories from JSON response
	var categories []domain.CategoryDefinition
	if err := json.Unmarshal([]byte(categorizationResult.Categories), &categories); err != nil {
		// If parsing fails, use a simple fallback
		reporter.Warning("Failed to parse categories, using fallback")
		categories = h.createFallbackCategories(insights, opts.MaxCategories)
	}

	reporter.Complete(fmt.Sprintf("Created %d categories (%s, cost: %s)",
		len(categories), FormatDuration(time.Since(startTime)), FormatCost(categorizationResult.Cost)))

	// Display category summary
	reporter.Info("Categories created:")
	for i, cat := range categories {
		reporter.Info(fmt.Sprintf("  %d. %s (%d insights)", i+1, cat.Title, len(cat.InsightIDs)))
	}

	// 5. Synthesize rules for each category
	reporter.Start("Stage 5/5: Synthesizing rules")
	startTime = time.Now()

	var rules []*domain.CategorizedRule
	var totalCost float64
	totalCost += categorizationResult.Cost

	for i, category := range categories {
		if hctx.Verbose {
			reporter.Update(fmt.Sprintf("Synthesizing rule %d/%d: %s", i+1, len(categories), category.Title))
		}

		// Get insights for this category
		categoryInsights := make([]string, 0, len(category.InsightIDs))
		for _, insightID := range category.InsightIDs {
			if insightID >= 0 && insightID < len(insights) {
				categoryInsights = append(categoryInsights, insights[insightID].Summary)
			}
		}

		synthesisOpts := llm.SynthesisOpts{
			Category:    category.Title,
			Insights:    categoryInsights,
			Examples:    []string{},
			Model:       opts.Provider,
			MaxTokens:   4096,
			Temperature: 0.7,
		}

		synthesisResult, err := h.orchestrator.RunSynthesis(hctx.Ctx, synthesisOpts)
		if err != nil {
			reporter.Warning(fmt.Sprintf("Failed to synthesize rule for %s: %v", category.Title, err))
			continue
		}

		totalCost += synthesisResult.Cost

		rule := &domain.CategorizedRule{
			CategoryDefinition: category,
			RuleContent:        synthesisResult.Rules,
			RulePath:           fmt.Sprintf("%s.md", category.ID),
		}

		rules = append(rules, rule)
	}

	reporter.Complete(fmt.Sprintf("Synthesized %d rules (%s, total cost: %s)",
		len(rules), FormatDuration(time.Since(startTime)), FormatCost(totalCost)))

	// Persist categories and rules
	if err := h.persistCategories(hctx.Ctx, runID, sourceDir, categories, rules); err != nil {
		reporter.Fail(err)
		return fmt.Errorf("failed to persist categories: %w", err)
	}

	// Success
	PrintSuccess(reporter, fmt.Sprintf("Categorization complete: %d categories, %d rules", len(categories), len(rules)))

	return nil
}

// resolveLatestRun resolves the latest run ID from manifest
func (h *CategorizeHandler) resolveLatestRun(ctx context.Context) (string, error) {
	manifest, err := h.runRepo.LoadManifest(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to load manifest: %w", err)
	}

	if len(manifest.Runs) == 0 {
		return "", fmt.Errorf("no runs found in manifest")
	}

	return manifest.Runs[0].RunID, nil
}

// createFallbackCategories creates simple fallback categories when AI categorization fails
func (h *CategorizeHandler) createFallbackCategories(insights []*domain.ChunkInsight, maxCategories int) []domain.CategoryDefinition {
	// Group by primary keyword
	keywordGroups := make(map[string][]int)

	for _, insight := range insights {
		if len(insight.Keywords) > 0 {
			primaryKeyword := insight.Keywords[0]
			keywordGroups[primaryKeyword] = append(keywordGroups[primaryKeyword], insight.ChunkID)
		}
	}

	// Create categories
	categories := make([]domain.CategoryDefinition, 0, maxCategories)
	for keyword, insightIDs := range keywordGroups {
		if len(categories) >= maxCategories {
			break
		}

		category := domain.CategoryDefinition{
			ID:          fmt.Sprintf("category-%d", len(categories)+1),
			Title:       keyword,
			Description: fmt.Sprintf("Insights related to %s", keyword),
			Group:       "General",
			KeyConcepts: []string{keyword},
			InsightIDs:  insightIDs,
		}

		categories = append(categories, category)
	}

	return categories
}

// persistCategories persists categories and rules to disk
func (h *CategorizeHandler) persistCategories(
	ctx context.Context,
	runID string,
	outputDir string,
	categories []domain.CategoryDefinition,
	rules []*domain.CategorizedRule,
) error {
	// Create category manifest entries
	manifestEntries := make([]domain.CategoryManifestEntry, len(categories))
	for i, category := range categories {
		manifestEntries[i].FromDefinition(&category, fmt.Sprintf("%s.md", category.ID))
	}

	// Create manifest
	manifest := &domain.CategoryManifest{
		GeneratedAt: time.Now(),
		Categories:  manifestEntries,
	}

	// Save manifest
	manifestPath := fmt.Sprintf("%s/categorized/manifest.json", outputDir)
	if err := h.categoryRepo.SaveManifest(ctx, manifest, manifestPath); err != nil {
		return fmt.Errorf("failed to save manifest: %w", err)
	}

	// Save rules
	categorizedDir := fmt.Sprintf("%s/categorized", outputDir)
	for _, rule := range rules {
		if err := h.categoryRepo.SaveRule(ctx, rule, categorizedDir); err != nil {
			return fmt.Errorf("failed to save rule %s: %w", rule.ID, err)
		}
	}

	// Update run manifest
	runManifest, err := h.runRepo.LoadManifest(ctx)
	if err != nil {
		return fmt.Errorf("failed to load manifest: %w", err)
	}

	// Find and update the run
	found := false
	for i := range runManifest.Runs {
		if runManifest.Runs[i].RunID == runID {
			runManifest.Runs[i].CategoriesCount = len(categories)
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("run %s not found in manifest", runID)
	}

	return h.runRepo.SaveManifest(ctx, runManifest)
}

// formatKeywords formats keywords as comma-separated string
func formatKeywords(keywords []string) string {
	if len(keywords) == 0 {
		return "none"
	}
	result := ""
	for i, kw := range keywords {
		if i > 0 {
			result += ", "
		}
		result += kw
		if i >= 4 { // Limit to first 5 keywords
			break
		}
	}
	return result
}
