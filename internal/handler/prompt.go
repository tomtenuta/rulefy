package handler

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/repository/filesystem"
	"github.com/niklub/rulefy/internal/service/llm"
	"github.com/niklub/rulefy/internal/service/targeting"
)

// PromptHandler handles the prompt command for targeted rule generation
type PromptHandler struct {
	// Services from container
	contextBuilder  targeting.ContextBuilder
	profileMatcher  targeting.ProfileMatcher
	critiqueService targeting.CritiqueService
	orchestrator    llm.Orchestrator

	// Repositories
	runRepo         *filesystem.RunRepository
	aggregationRepo *filesystem.AggregationRepository
	categoryRepo    *filesystem.CategoryRepository
	specRepo        *filesystem.SpecRepository
	fileRepo        *filesystem.FileRepository

	// Configuration
	baseDir string
}

// NewPromptHandler creates a new prompt handler with injected dependencies
func NewPromptHandler(
	contextBuilder targeting.ContextBuilder,
	profileMatcher targeting.ProfileMatcher,
	critiqueService targeting.CritiqueService,
	orchestrator llm.Orchestrator,
	runRepo *filesystem.RunRepository,
	aggregationRepo *filesystem.AggregationRepository,
	categoryRepo *filesystem.CategoryRepository,
	specRepo *filesystem.SpecRepository,
	fileRepo *filesystem.FileRepository,
	baseDir string,
) *PromptHandler {
	return &PromptHandler{
		contextBuilder:  contextBuilder,
		profileMatcher:  profileMatcher,
		critiqueService: critiqueService,
		orchestrator:    orchestrator,
		runRepo:         runRepo,
		aggregationRepo: aggregationRepo,
		categoryRepo:    categoryRepo,
		specRepo:        specRepo,
		fileRepo:        fileRepo,
		baseDir:         baseDir,
	}
}

// Execute runs the prompt command with comprehensive context building
func (h *PromptHandler) Execute(hctx *HandlerContext, opts PromptOptions) error {
	reporter := hctx.Reporter

	// Print banner
	PrintBanner(reporter, "Generating targeted rule from request")

	// Validate options
	if err := h.validateOptions(&opts); err != nil {
		return fmt.Errorf("invalid options: %w", err)
	}

	// Stage 1: Load artifacts
	reporter.Start("Loading artifacts")
	artifacts, err := h.loadArtifacts(hctx.Ctx, opts)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("failed to load artifacts: %w", err)
	}
	reporter.Complete(fmt.Sprintf("Loaded %d artifact types", h.countLoadedArtifacts(artifacts)))

	// Stage 2: Build context
	reporter.Start("Building context")
	targetedContext, err := h.buildContext(hctx.Ctx, opts, artifacts)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("failed to build context: %w", err)
	}
	reporter.Complete(fmt.Sprintf("Built context with %d total tokens", targetedContext.TotalTokens))

	// Stage 3: Profile matching (optional)
	var matchedProfiles []targeting.MatchedProfile
	if opts.Repo != "" {
		reporter.Start("Matching category profiles")
		matchedProfiles, err = h.matchProfiles(hctx.Ctx, opts, artifacts)
		if err != nil {
			reporter.Warning(fmt.Sprintf("Profile matching failed: %v", err))
		} else {
			reporter.Complete(fmt.Sprintf("Matched %d profiles", len(matchedProfiles)))
		}
	}

	// Stage 4: Generate prompt
	reporter.Start("Generating targeted rule")
	if opts.DryRun {
		reporter.Info("Dry-run mode: skipping LLM call")
		h.displayDryRunSummary(reporter, targetedContext, matchedProfiles)
		reporter.Complete("Dry-run completed")
		return nil
	}

	if opts.PlanOnly {
		reporter.Info("Plan-only mode: showing context plan")
		h.displayPlan(reporter, targetedContext, matchedProfiles)
		reporter.Complete("Plan displayed")
		return nil
	}

	// Generate the rule using LLM orchestrator
	ruleResult, err := h.generateRule(hctx.Ctx, opts, targetedContext)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("failed to generate rule: %w", err)
	}
	reporter.Complete(fmt.Sprintf("Generated rule (cost: $%.4f)", ruleResult.Cost))

	// Stage 5: Output and critique (optional)
	reporter.Start("Processing output")

	// Write output
	outputPath, err := h.writeOutput(opts, ruleResult.Rule, artifacts.RunID)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("failed to write output: %w", err)
	}

	// Display output summary
	h.displayOutput(reporter, ruleResult, outputPath)

	// Run critique if enabled
	if opts.EnableCritique {
		reporter.Info("Running rule critique...")
		critique, err := h.runCritique(hctx.Ctx, opts, ruleResult.Rule, targetedContext)
		if err != nil {
			reporter.Warning(fmt.Sprintf("Critique failed: %v", err))
		} else {
			h.displayCritique(reporter, critique)
		}
	}

	reporter.Complete("Output processed successfully")

	return nil
}

// validateOptions validates the prompt options
func (h *PromptHandler) validateOptions(opts *PromptOptions) error {
	if opts.Request == "" {
		return fmt.Errorf("request is required")
	}

	if opts.MaxContextTokens <= 0 {
		opts.MaxContextTokens = 50000
	}

	if opts.MaxOutputTokens <= 0 {
		opts.MaxOutputTokens = 4096
	}

	if opts.MaxSegmentsPerType <= 0 {
		opts.MaxSegmentsPerType = 3
	}

	if opts.SpecMaxSegments <= 0 {
		opts.SpecMaxSegments = 2
	}

	if opts.Provider == "" {
		opts.Provider = "claude-opus-4-1-20250805"
	}

	return nil
}

// artifactBundle holds all loaded artifacts for context building
type artifactBundle struct {
	RunID            string
	AggregationPath  string
	Aggregation      *domain.AggregatedSummary
	CategoriesPath   string
	Categories       *domain.CategoryManifest
	CharterPath      string
	Charter          *domain.SpecManifest
	CursorRulesPath  string
	CursorRulesExist bool
	CursorRulesContent string
}

// loadArtifacts loads all available artifacts for context building
func (h *PromptHandler) loadArtifacts(ctx context.Context, opts PromptOptions) (*artifactBundle, error) {
	bundle := &artifactBundle{}

	// Resolve run (latest or specific ID)
	runID := opts.Run
	if runID == "" {
		latest, err := h.runRepo.GetLatestRunID(ctx, h.baseDir)
		if err != nil {
			return nil, fmt.Errorf("failed to get latest run: %w", err)
		}
		runID = latest
	}
	bundle.RunID = runID

	// Construct run path
	runPath := filepath.Join(h.baseDir, runID)

	// Load aggregation summary (optional)
	if !opts.NoAggregated {
		aggPath := filepath.Join(runPath, "aggregated", "summary.json")
		agg, err := h.aggregationRepo.LoadSummary(ctx, aggPath)
		if err == nil {
			bundle.AggregationPath = aggPath
			bundle.Aggregation = agg
		}
	}

	// Load categories (optional)
	if !opts.NoCategorized {
		catPath := filepath.Join(runPath, "categorized", "manifest.json")
		manifest, err := h.categoryRepo.LoadManifest(ctx, catPath)
		if err == nil {
			bundle.CategoriesPath = catPath
			bundle.Categories = manifest
		}
	}

	// Load charter (optional - check for charter in spec format)
	charterPath := filepath.Join(runPath, "charter", "manifest.json")
	if manifest, err := h.specRepo.LoadManifestOnly(ctx, charterPath); err == nil {
		bundle.CharterPath = charterPath
		bundle.Charter = manifest
	}

	// Load existing .cursorrules (optional)
	if opts.IncludeExistingRule {
		cursorRulesPath := ".cursorrules"
		if content, err := os.ReadFile(cursorRulesPath); err == nil {
			bundle.CursorRulesPath = cursorRulesPath
			bundle.CursorRulesExist = true
			bundle.CursorRulesContent = string(content)
		}
	}

	return bundle, nil
}

// buildContext builds comprehensive targeted context using ContextBuilder
func (h *PromptHandler) buildContext(ctx context.Context, opts PromptOptions, artifacts *artifactBundle) (*targeting.TargetedContext, error) {
	// Build targeting options
	targetingOpts := targeting.TargetedOpts{
		RunID:              artifacts.RunID,
		Request:            opts.Request,
		MaxAggregatedSegs:  opts.MaxSegmentsPerType,
		MaxCategorizedSegs: opts.MaxSegmentsPerType,
		MaxSpecSegs:        opts.SpecMaxSegments,
		TokenBudget:        opts.MaxContextTokens,
	}

	// Build targeted context
	targetedContext, err := h.contextBuilder.BuildTargetedContext(ctx, targetingOpts)
	if err != nil {
		return nil, fmt.Errorf("context builder failed: %w", err)
	}

	return targetedContext, nil
}

// matchProfiles matches request to category profiles for personalization
func (h *PromptHandler) matchProfiles(ctx context.Context, opts PromptOptions, artifacts *artifactBundle) ([]targeting.MatchedProfile, error) {
	if artifacts.Categories == nil || len(artifacts.Categories.Categories) == 0 {
		return nil, fmt.Errorf("no categories available for profile matching")
	}

	// Convert manifest entries to category definitions
	categoryDefs := make([]domain.CategoryDefinition, len(artifacts.Categories.Categories))
	for i, cat := range artifacts.Categories.Categories {
		categoryDefs[i] = domain.CategoryDefinition{
			ID:                cat.ID,
			Title:             cat.Title,
			Description:       cat.Description,
			Group:             cat.Group,
			KeyConcepts:       cat.KeyConcepts,
			RelatedCategories: []string{}, // Not stored in manifest
			RecommendedGlobs:  []string{}, // Not stored in manifest
		}
	}

	// Match profiles
	profiles, err := h.profileMatcher.MatchCategoryProfile(ctx, opts.Request, categoryDefs)
	if err != nil {
		return nil, fmt.Errorf("profile matching failed: %w", err)
	}

	return profiles, nil
}

// generateRule uses LLM orchestrator to generate the targeted rule
func (h *PromptHandler) generateRule(ctx context.Context, opts PromptOptions, targetedContext *targeting.TargetedContext) (*llm.TargetedRuleResult, error) {
	// Build context string from targeted context
	contextParts := []string{}

	// Add aggregated segments
	if len(targetedContext.AggregatedSegments) > 0 {
		contextParts = append(contextParts, "## Aggregated Insights\n")
		for _, seg := range targetedContext.AggregatedSegments {
			contextParts = append(contextParts, fmt.Sprintf("### %s (relevance: %.2f)\n%s\n", seg.Identifier, seg.RelevanceScore, seg.Content))
		}
	}

	// Add categorized segments
	if len(targetedContext.CategorizedSegments) > 0 {
		contextParts = append(contextParts, "## Categorized Rules\n")
		for _, seg := range targetedContext.CategorizedSegments {
			contextParts = append(contextParts, fmt.Sprintf("### %s (relevance: %.2f)\n%s\n", seg.Identifier, seg.RelevanceScore, seg.Content))
		}
	}

	// Add spec segments
	if len(targetedContext.SpecSegments) > 0 {
		contextParts = append(contextParts, "## Specification Guidance\n")
		for _, seg := range targetedContext.SpecSegments {
			contextParts = append(contextParts, fmt.Sprintf("### %s\n%s\n", seg.Identifier, seg.Content))
		}
	}

	// Add existing rule if present
	if targetedContext.ExistingRule != nil {
		contextParts = append(contextParts, fmt.Sprintf("## Existing Rule (category: %s, score: %.2f)\n%s\n",
			targetedContext.ExistingRule.CategoryID,
			targetedContext.ExistingRule.Score,
			targetedContext.ExistingRule.RuleContent))
	}

	// Build LLM options
	llmOpts := llm.TargetedRuleOpts{
		Request:        opts.Request,
		Context:        strings.Join(contextParts, "\n"),
		RelevantRules:  []string{},
		SpecSegments:   []string{},
		Model:          opts.Provider,
		MaxTokens:      opts.MaxOutputTokens,
		Temperature:    0.7,
	}

	// Call orchestrator
	result, err := h.orchestrator.RunTargetedRule(ctx, llmOpts)
	if err != nil {
		return nil, fmt.Errorf("LLM orchestrator failed: %w", err)
	}

	return result, nil
}

// runCritique runs critique on the generated rule
func (h *PromptHandler) runCritique(ctx context.Context, opts PromptOptions, ruleContent string, targetedContext *targeting.TargetedContext) (*targeting.CritiqueSummary, error) {
	// Build critique options
	critiqueOpts := targeting.CritiqueOpts{
		RuleContent:  ruleContent,
		CategoryID:   targetedContext.PrimaryCategoryID,
		Provider:     opts.Provider,
		SeedGuidance: nil, // Could be populated from matched profiles
		SpecContext:  targetedContext.SpecSegments,
	}

	// Run critique
	critique, err := h.critiqueService.Critique(ctx, critiqueOpts)
	if err != nil {
		return nil, fmt.Errorf("critique service failed: %w", err)
	}

	return critique, nil
}

// writeOutput writes the generated rule to output location
func (h *PromptHandler) writeOutput(opts PromptOptions, ruleContent string, runID string) (string, error) {
	var outputPath string

	if opts.Output != "" {
		outputPath = opts.Output
	} else {
		// Default to prompted directory in run
		outputPath = filepath.Join("rulefy_rules", runID, "prompted", "generated_rule.md")
	}

	// Ensure directory exists
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output directory: %w", err)
	}

	// Write rule content
	if err := os.WriteFile(outputPath, []byte(ruleContent), 0644); err != nil {
		return "", fmt.Errorf("failed to write output file: %w", err)
	}

	return outputPath, nil
}

// countLoadedArtifacts counts how many artifact types were loaded
func (h *PromptHandler) countLoadedArtifacts(artifacts *artifactBundle) int {
	count := 0
	if artifacts.Aggregation != nil {
		count++
	}
	if artifacts.Categories != nil {
		count++
	}
	if artifacts.Charter != nil {
		count++
	}
	if artifacts.CursorRulesExist {
		count++
	}
	return count
}

// displayDryRunSummary displays dry-run summary
func (h *PromptHandler) displayDryRunSummary(reporter ProgressReporter, ctx *targeting.TargetedContext, profiles []targeting.MatchedProfile) {
	reporter.Info(fmt.Sprintf("Request: %s", ctx.Request))
	reporter.Info(fmt.Sprintf("Aggregated segments: %d", len(ctx.AggregatedSegments)))
	reporter.Info(fmt.Sprintf("Categorized segments: %d", len(ctx.CategorizedSegments)))
	reporter.Info(fmt.Sprintf("Spec segments: %d", len(ctx.SpecSegments)))
	reporter.Info(fmt.Sprintf("Total tokens: %d", ctx.TotalTokens))

	if len(profiles) > 0 {
		reporter.Info(fmt.Sprintf("Matched profiles: %d", len(profiles)))
		for i, profile := range profiles {
			if i >= 3 {
				break
			}
			reporter.Info(fmt.Sprintf("  - %s (score: %.2f)", profile.Title, profile.Score))
		}
	}
}

// displayPlan displays the context plan
func (h *PromptHandler) displayPlan(reporter ProgressReporter, ctx *targeting.TargetedContext, profiles []targeting.MatchedProfile) {
	reporter.Info("\n=== Context Plan ===")
	reporter.Info(fmt.Sprintf("Request: %s", ctx.Request))
	reporter.Info(fmt.Sprintf("Run ID: %s", ctx.RunID))
	reporter.Info(fmt.Sprintf("Total tokens: %d", ctx.TotalTokens))

	if len(ctx.AggregatedSegments) > 0 {
		reporter.Info("\nAggregated Segments:")
		for _, seg := range ctx.AggregatedSegments {
			reporter.Info(fmt.Sprintf("  - %s (score: %.2f, tokens: %d)", seg.Identifier, seg.RelevanceScore, seg.TokenCount))
		}
	}

	if len(ctx.CategorizedSegments) > 0 {
		reporter.Info("\nCategorized Segments:")
		for _, seg := range ctx.CategorizedSegments {
			reporter.Info(fmt.Sprintf("  - %s (score: %.2f, tokens: %d)", seg.Identifier, seg.RelevanceScore, seg.TokenCount))
		}
	}

	if len(ctx.SpecSegments) > 0 {
		reporter.Info("\nSpec Segments:")
		for _, seg := range ctx.SpecSegments {
			reporter.Info(fmt.Sprintf("  - %s (score: %.2f, tokens: %d)", seg.Identifier, seg.RelevanceScore, seg.TokenCount))
		}
	}

	if ctx.ExistingRule != nil {
		reporter.Info(fmt.Sprintf("\nExisting Rule Candidate: %s (score: %.2f)", ctx.ExistingRule.CategoryID, ctx.ExistingRule.Score))
	}

	if len(profiles) > 0 {
		reporter.Info(fmt.Sprintf("\nMatched Profiles: %d", len(profiles)))
		for _, profile := range profiles {
			reporter.Info(fmt.Sprintf("  - %s: %s (score: %.2f)", profile.CategoryID, profile.Title, profile.Score))
		}
	}
}

// displayOutput displays the generated rule output
func (h *PromptHandler) displayOutput(reporter ProgressReporter, result *llm.TargetedRuleResult, outputPath string) {
	reporter.Info("\n=== Generated Rule ===")
	reporter.Info(fmt.Sprintf("Model: %s", result.Response.Model))
	reporter.Info(fmt.Sprintf("Tokens: %d input, %d output", result.InputTokens, result.OutputTokens))
	reporter.Info(fmt.Sprintf("Cost: $%.4f", result.Cost))
	reporter.Info(fmt.Sprintf("Duration: %s", result.Duration))
	reporter.Info(fmt.Sprintf("Output: %s", outputPath))

	// Display preview (first 500 chars)
	preview := result.Rule
	if len(preview) > 500 {
		preview = preview[:500] + "..."
	}
	reporter.Info(fmt.Sprintf("\nPreview:\n%s", preview))
}

// displayCritique displays critique results
func (h *PromptHandler) displayCritique(reporter ProgressReporter, critique *targeting.CritiqueSummary) {
	reporter.Info("\n=== Critique Results ===")
	reporter.Info(fmt.Sprintf("Outcome: %s", critique.Outcome))
	reporter.Info(fmt.Sprintf("Model: %s", critique.Model))
	reporter.Info(fmt.Sprintf("Cost: $%.4f", critique.CostUSD))

	if len(critique.Notes) > 0 {
		reporter.Info("\nNotes:")
		for _, note := range critique.Notes {
			reporter.Info(fmt.Sprintf("  - %s", note))
		}
	}

	if len(critique.Issues) > 0 {
		reporter.Info(fmt.Sprintf("\nIssues: %d", len(critique.Issues)))
		for _, issue := range critique.Issues {
			severity := strings.ToUpper(issue.Severity)
			reporter.Info(fmt.Sprintf("  [%s] %s", severity, issue.Message))
			if issue.Suggestion != "" {
				reporter.Info(fmt.Sprintf("    Suggestion: %s", issue.Suggestion))
			}
		}
	}

	// Show regeneration recommendation
	if targeting.ShouldRegenerate(critique) {
		reporter.Warning("Critique suggests regenerating the rule with improvements")
	}
}
