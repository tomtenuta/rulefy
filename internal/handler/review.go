package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/fatih/color"
	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/repository/filesystem"
	"github.com/niklub/rulefy/internal/service/targeting"
)

// ReviewHandler evaluates effectiveness of generated rules using critique service.
type ReviewHandler struct {
	runRepo         *filesystem.RunRepository
	categoryRepo    *filesystem.CategoryRepository
	specRepo        *filesystem.SpecRepository
	fileRepo        *filesystem.FileRepository
	critiqueService targeting.CritiqueService
}

// NewReviewHandler creates a new review handler.
func NewReviewHandler(
	runRepo *filesystem.RunRepository,
	categoryRepo *filesystem.CategoryRepository,
	specRepo *filesystem.SpecRepository,
	fileRepo *filesystem.FileRepository,
	critiqueService targeting.CritiqueService,
) *ReviewHandler {
	return &ReviewHandler{
		runRepo:         runRepo,
		categoryRepo:    categoryRepo,
		specRepo:        specRepo,
		fileRepo:        fileRepo,
		critiqueService: critiqueService,
	}
}

// ReviewArtifacts holds all artifacts to review.
type ReviewArtifacts struct {
	RunID              string
	CategorizedRules   []domain.CategorizedRule
	CharterContent     string
	InstalledRules     string
	SourceDescription  string
}

// ReviewContext holds structured context for critique.
type ReviewContext struct {
	Rules       []ReviewRule
	TotalRules  int
	Categories  []string
}

// ReviewRule represents a single rule to review.
type ReviewRule struct {
	ID          string
	Source      string // "categorized", "charter", "installed"
	Category    string
	Content     string
	KeyConcepts []string
}

// ReviewResults holds critique results for all rules.
type ReviewResults struct {
	TotalReviewed   int
	AverageScores   ScoreMetrics
	PerRuleResults  []RuleReview
	TopIssues       []string
	Recommendations []string
}

// ScoreMetrics holds aggregate quality scores.
type ScoreMetrics struct {
	Clarity       float64
	Specificity   float64
	Actionability float64
	Overall       float64
}

// RuleReview holds critique results for a single rule.
type RuleReview struct {
	RuleID      string
	Source      string
	Category    string
	Outcome     string // "pass", "review", "fail"
	Scores      ScoreMetrics
	Issues      []targeting.CritiqueIssue
	Notes       []string
}

// Execute runs the review command.
func (h *ReviewHandler) Execute(hctx *HandlerContext, opts ReviewOptions) error {
	reporter := hctx.Reporter

	PrintBanner(reporter, "Reviewing rule effectiveness")

	// Validate options
	if err := ValidateReviewOptions(&opts); err != nil {
		return fmt.Errorf("invalid options: %w", err)
	}

	// Handle list subcommand
	if opts.List {
		return h.handleList(hctx, opts)
	}

	// Handle show subcommand
	if opts.Show != "" {
		return h.handleShow(hctx, opts)
	}

	// Stage 1: Load artifacts
	reporter.Start("Stage 1/4: Loading artifacts")
	artifacts, err := h.loadArtifacts(hctx.Ctx, hctx.Config.OutputDir, opts)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("loading artifacts: %w", err)
	}
	reporter.Complete(fmt.Sprintf("Loaded artifacts from run: %s", artifacts.RunID))

	// Stage 2: Build review context
	reporter.Start("Stage 2/4: Building review context")
	reviewCtx, err := h.buildReviewContext(artifacts)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("building context: %w", err)
	}
	reporter.Complete(fmt.Sprintf("Prepared %d rules for review", reviewCtx.TotalRules))

	// Stage 3: Run critique
	reporter.Start("Stage 3/4: Running critique")
	results, err := h.runCritique(hctx.Ctx, reviewCtx, reporter)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("running critique: %w", err)
	}
	reporter.Complete(fmt.Sprintf("Reviewed %d rules", results.TotalReviewed))

	// Stage 4: Display results
	reporter.Start("Stage 4/4: Generating report")
	if err := h.displayResults(reporter, results, opts); err != nil {
		reporter.Fail(err)
		return fmt.Errorf("displaying results: %w", err)
	}

	return nil
}

// loadArtifacts loads all artifacts to review.
func (h *ReviewHandler) loadArtifacts(ctx context.Context, runsDir string, opts ReviewOptions) (*ReviewArtifacts, error) {
	artifacts := &ReviewArtifacts{}

	// Resolve run ID (latest or specific)
	runID := opts.RunID
	if runID == "" {
		latestID, err := h.runRepo.GetLatestRunID(ctx, runsDir)
		if err != nil {
			return nil, fmt.Errorf("getting latest run: %w", err)
		}
		runID = latestID
	}
	artifacts.RunID = runID

	// Load categorized rules if available
	categorizedDir := filepath.Join(runsDir, runID, "categorized")
	exists, err := h.fileRepo.Exists(ctx, categorizedDir)
	if err != nil {
		return nil, fmt.Errorf("checking categorized directory: %w", err)
	}

	if exists {
		rulePaths, err := h.categoryRepo.ListRules(ctx, categorizedDir)
		if err != nil {
			return nil, fmt.Errorf("listing categorized rules: %w", err)
		}
		
		var rules []domain.CategorizedRule
		for _, rulePath := range rulePaths {
			rule, err := h.categoryRepo.LoadRule(ctx, rulePath)
			if err != nil {
				continue
			}
			rules = append(rules, *rule)
		}
		
		artifacts.CategorizedRules = rules
		artifacts.SourceDescription = "categorized rules"
	}

	// Load charter if requested
	charterPath := filepath.Join(runsDir, runID, "charter.md")
	exists, err = h.fileRepo.Exists(ctx, charterPath)
	if err != nil {
		return nil, fmt.Errorf("checking charter: %w", err)
	}

	if exists && opts.Note == "charter" {
		data, err := h.fileRepo.ReadFile(ctx, charterPath)
		if err != nil {
			return nil, fmt.Errorf("reading charter: %w", err)
		}
		artifacts.CharterContent = string(data)
		artifacts.SourceDescription = "charter"
	}

	// Load installed rules if requested
	if opts.Status == "installed" {
		cursorRulesPath := filepath.Join(".cursorrules")
		exists, err = h.fileRepo.Exists(ctx, cursorRulesPath)
		if err != nil {
			return nil, fmt.Errorf("checking .cursorrules: %w", err)
		}

		if exists {
			data, err := h.fileRepo.ReadFile(ctx, cursorRulesPath)
			if err != nil {
				return nil, fmt.Errorf("reading .cursorrules: %w", err)
			}
			artifacts.InstalledRules = string(data)
			artifacts.SourceDescription = "installed rules"
		}
	}

	return artifacts, nil
}

// buildReviewContext builds structured review context from artifacts.
func (h *ReviewHandler) buildReviewContext(artifacts *ReviewArtifacts) (*ReviewContext, error) {
	ctx := &ReviewContext{
		Rules:      []ReviewRule{},
		Categories: []string{},
	}

	// Extract categorized rules
	categorySet := make(map[string]bool)
	for _, catRule := range artifacts.CategorizedRules {
		rule := ReviewRule{
			ID:          catRule.ID,
			Source:      "categorized",
			Category:    catRule.Title,
			Content:     catRule.RuleContent,
			KeyConcepts: catRule.KeyConcepts,
		}
		ctx.Rules = append(ctx.Rules, rule)
		categorySet[catRule.Group] = true
	}

	// Extract charter as single rule
	if artifacts.CharterContent != "" {
		rule := ReviewRule{
			ID:       "charter",
			Source:   "charter",
			Category: "charter",
			Content:  artifacts.CharterContent,
		}
		ctx.Rules = append(ctx.Rules, rule)
	}

	// Extract installed rules
	if artifacts.InstalledRules != "" {
		rule := ReviewRule{
			ID:       "installed",
			Source:   "installed",
			Category: "installed",
			Content:  artifacts.InstalledRules,
		}
		ctx.Rules = append(ctx.Rules, rule)
	}

	// Build category list
	for cat := range categorySet {
		ctx.Categories = append(ctx.Categories, cat)
	}
	sort.Strings(ctx.Categories)

	ctx.TotalRules = len(ctx.Rules)

	return ctx, nil
}

// runCritique runs critique on all rules in context.
func (h *ReviewHandler) runCritique(ctx context.Context, reviewCtx *ReviewContext, reporter ProgressReporter) (*ReviewResults, error) {
	results := &ReviewResults{
		TotalReviewed:  0,
		PerRuleResults: []RuleReview{},
		TopIssues:      []string{},
		Recommendations: []string{},
	}

	// Track aggregate scores
	var totalClarity, totalSpecificity, totalActionability float64

	// Critique each rule
	for i, rule := range reviewCtx.Rules {
		reporter.Update(fmt.Sprintf("Reviewing rule %d/%d: %s", i+1, reviewCtx.TotalRules, rule.ID))

		// Build critique options
		critiqueOpts := targeting.CritiqueOpts{
			RuleContent: rule.Content,
			CategoryID:  rule.Category,
			Provider:    "", // Use default
			SeedGuidance: &targeting.SeedGuidance{
				KeyConcepts: rule.KeyConcepts,
			},
			SpecContext: []targeting.ContextSegment{},
		}

		// Run critique
		summary, err := h.critiqueService.Critique(ctx, critiqueOpts)
		if err != nil {
			reporter.Warning(fmt.Sprintf("Critique failed for rule %s: %v", rule.ID, err))
			continue
		}

		// Calculate scores from issues and outcome
		scores := h.calculateScores(summary)
		
		// Accumulate for averages
		totalClarity += scores.Clarity
		totalSpecificity += scores.Specificity
		totalActionability += scores.Actionability

		// Store result
		ruleReview := RuleReview{
			RuleID:   rule.ID,
			Source:   rule.Source,
			Category: rule.Category,
			Outcome:  summary.Outcome,
			Scores:   scores,
			Issues:   summary.Issues,
			Notes:    summary.Notes,
		}
		results.PerRuleResults = append(results.PerRuleResults, ruleReview)
		results.TotalReviewed++
	}

	// Calculate averages
	if results.TotalReviewed > 0 {
		count := float64(results.TotalReviewed)
		results.AverageScores.Clarity = totalClarity / count
		results.AverageScores.Specificity = totalSpecificity / count
		results.AverageScores.Actionability = totalActionability / count
		results.AverageScores.Overall = (results.AverageScores.Clarity + 
			results.AverageScores.Specificity + 
			results.AverageScores.Actionability) / 3.0
	}

	// Extract top issues
	results.TopIssues = h.extractTopIssues(results.PerRuleResults)
	results.Recommendations = h.generateRecommendations(results)

	return results, nil
}

// calculateScores derives quality scores from critique summary.
func (h *ReviewHandler) calculateScores(summary *targeting.CritiqueSummary) ScoreMetrics {
	// Base scores from outcome
	baseScore := 0.5
	switch summary.Outcome {
	case "pass":
		baseScore = 0.9
	case "review":
		baseScore = 0.6
	case "fail":
		baseScore = 0.3
	}

	// Adjust based on issue severity
	errorPenalty := 0.0
	warningPenalty := 0.0
	for _, issue := range summary.Issues {
		switch issue.Severity {
		case "error":
			errorPenalty += 0.1
		case "warning":
			warningPenalty += 0.05
		}
	}

	// Calculate individual scores with penalties
	clarity := baseScore - (errorPenalty * 0.5) - (warningPenalty * 0.3)
	specificity := baseScore - (errorPenalty * 0.6) - (warningPenalty * 0.4)
	actionability := baseScore - (errorPenalty * 0.7) - (warningPenalty * 0.5)

	// Clamp scores to [0, 1]
	clamp := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}

	return ScoreMetrics{
		Clarity:       clamp(clarity),
		Specificity:   clamp(specificity),
		Actionability: clamp(actionability),
		Overall:       clamp((clarity + specificity + actionability) / 3.0),
	}
}

// extractTopIssues extracts most common issues across all reviews.
func (h *ReviewHandler) extractTopIssues(reviews []RuleReview) []string {
	issueFreq := make(map[string]int)

	for _, review := range reviews {
		for _, issue := range review.Issues {
			if issue.Severity == "error" || issue.Severity == "warning" {
				issueFreq[issue.Message]++
			}
		}
	}

	// Sort by frequency
	type issueCount struct {
		message string
		count   int
	}
	var issues []issueCount
	for msg, count := range issueFreq {
		issues = append(issues, issueCount{msg, count})
	}
	sort.Slice(issues, func(i, j int) bool {
		return issues[i].count > issues[j].count
	})

	// Take top 5
	topIssues := []string{}
	for i := 0; i < len(issues) && i < 5; i++ {
		topIssues = append(topIssues, fmt.Sprintf("%s (×%d)", issues[i].message, issues[i].count))
	}

	return topIssues
}

// generateRecommendations generates actionable recommendations.
func (h *ReviewHandler) generateRecommendations(results *ReviewResults) []string {
	recommendations := []string{}

	// Based on average scores
	if results.AverageScores.Clarity < 0.6 {
		recommendations = append(recommendations, "Improve rule clarity by simplifying language and adding examples")
	}
	if results.AverageScores.Specificity < 0.6 {
		recommendations = append(recommendations, "Increase specificity by adding concrete constraints and patterns")
	}
	if results.AverageScores.Actionability < 0.6 {
		recommendations = append(recommendations, "Make rules more actionable with clear do's and don'ts")
	}

	// Based on failure rate
	failCount := 0
	for _, review := range results.PerRuleResults {
		if review.Outcome == "fail" {
			failCount++
		}
	}
	if failCount > results.TotalReviewed/4 {
		recommendations = append(recommendations, fmt.Sprintf("Review failed rules (%d/%d) for potential regeneration", failCount, results.TotalReviewed))
	}

	// Generic recommendations if none specific
	if len(recommendations) == 0 {
		recommendations = append(recommendations, "Rules are performing well - consider periodic reviews")
	}

	return recommendations
}

// displayResults displays critique results with formatting.
func (h *ReviewHandler) displayResults(reporter ProgressReporter, results *ReviewResults, opts ReviewOptions) error {
	cyan := color.New(color.FgCyan, color.Bold)
	green := color.New(color.FgGreen)
	yellow := color.New(color.FgYellow)
	red := color.New(color.FgRed)
	gray := color.New(color.FgHiBlack)

	reporter.Complete("Report generated")

	// Display summary
	fmt.Println()
	cyan.Println("Review Summary:")
	fmt.Println()

	fmt.Printf("Total rules reviewed: %d\n", results.TotalReviewed)
	fmt.Println()

	gray.Println("Average Scores:")
	h.displayScore("Clarity", results.AverageScores.Clarity)
	h.displayScore("Specificity", results.AverageScores.Specificity)
	h.displayScore("Actionability", results.AverageScores.Actionability)
	h.displayScore("Overall", results.AverageScores.Overall)
	fmt.Println()

	// Effectiveness rating
	rating := "Needs Improvement"
	ratingColor := red
	if results.AverageScores.Overall >= 0.8 {
		rating = "Excellent"
		ratingColor = green
	} else if results.AverageScores.Overall >= 0.6 {
		rating = "Good"
		ratingColor = yellow
	}

	gray.Print("Effectiveness Rating: ")
	ratingColor.Println(rating)
	fmt.Println()

	// Display top issues
	if len(results.TopIssues) > 0 {
		cyan.Println("Top Issues:")
		for _, issue := range results.TopIssues {
			yellow.Printf("  • %s\n", issue)
		}
		fmt.Println()
	}

	// Display recommendations
	if len(results.Recommendations) > 0 {
		cyan.Println("Recommendations:")
		for _, rec := range results.Recommendations {
			green.Printf("  → %s\n", rec)
		}
		fmt.Println()
	}

	// Optionally save report to file
	if opts.Output != "" {
		if err := h.saveReport(results, opts.Output); err != nil {
			reporter.Warning(fmt.Sprintf("Failed to save report: %v", err))
		} else {
			reporter.Complete(fmt.Sprintf("Report saved to: %s", opts.Output))
		}
	}

	return nil
}

// displayScore displays a single score with color coding.
func (h *ReviewHandler) displayScore(label string, score float64) {
	var scoreColor *color.Color
	if score >= 0.8 {
		scoreColor = color.New(color.FgGreen)
	} else if score >= 0.6 {
		scoreColor = color.New(color.FgYellow)
	} else {
		scoreColor = color.New(color.FgRed)
	}

	fmt.Printf("  %-15s: ", label)
	scoreColor.Printf("%.1f%%\n", score*100)
}

// saveReport saves review results to file.
func (h *ReviewHandler) saveReport(results *ReviewResults, outputPath string) error {
	// Determine format from extension
	ext := strings.ToLower(filepath.Ext(outputPath))

	switch ext {
	case ".json":
		return h.saveJSONReport(results, outputPath)
	case ".md":
		return h.saveMarkdownReport(results, outputPath)
	default:
		return fmt.Errorf("unsupported output format: %s (use .json or .md)", ext)
	}
}

// saveJSONReport saves results as JSON.
func (h *ReviewHandler) saveJSONReport(results *ReviewResults, outputPath string) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling results: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	return nil
}

// saveMarkdownReport saves results as markdown.
func (h *ReviewHandler) saveMarkdownReport(results *ReviewResults, outputPath string) error {
	var sb strings.Builder

	sb.WriteString("# Rule Review Report\n\n")
	sb.WriteString(fmt.Sprintf("**Total Reviewed:** %d\n\n", results.TotalReviewed))

	sb.WriteString("## Average Scores\n\n")
	sb.WriteString(fmt.Sprintf("- **Clarity:** %.1f%%\n", results.AverageScores.Clarity*100))
	sb.WriteString(fmt.Sprintf("- **Specificity:** %.1f%%\n", results.AverageScores.Specificity*100))
	sb.WriteString(fmt.Sprintf("- **Actionability:** %.1f%%\n", results.AverageScores.Actionability*100))
	sb.WriteString(fmt.Sprintf("- **Overall:** %.1f%%\n\n", results.AverageScores.Overall*100))

	if len(results.TopIssues) > 0 {
		sb.WriteString("## Top Issues\n\n")
		for _, issue := range results.TopIssues {
			sb.WriteString(fmt.Sprintf("- %s\n", issue))
		}
		sb.WriteString("\n")
	}

	if len(results.Recommendations) > 0 {
		sb.WriteString("## Recommendations\n\n")
		for _, rec := range results.Recommendations {
			sb.WriteString(fmt.Sprintf("- %s\n", rec))
		}
		sb.WriteString("\n")
	}

	if err := os.WriteFile(outputPath, []byte(sb.String()), 0644); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	return nil
}

// handleList lists available review runs.
func (h *ReviewHandler) handleList(hctx *HandlerContext, opts ReviewOptions) error {
	reporter := hctx.Reporter
	ctx := hctx.Ctx

	PrintBanner(reporter, "Listing review runs")

	reporter.Start("Loading runs")

	runIDs, err := h.runRepo.ListRuns(ctx)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("listing runs: %w", err)
	}

	reporter.Complete(fmt.Sprintf("Found %d runs", len(runIDs)))

	// Display runs
	fmt.Println()
	cyan := color.New(color.FgCyan, color.Bold)
	cyan.Println("Available Runs:")
	fmt.Println()

	gray := color.New(color.FgHiBlack)
	gray.Printf("%-30s\n", "Run ID")
	gray.Printf("%s\n", strings.Repeat("-", 30))

	for _, runID := range runIDs {
		fmt.Printf("%-30s\n", runID)
	}

	return nil
}

// handleShow shows details of a specific run.
func (h *ReviewHandler) handleShow(hctx *HandlerContext, opts ReviewOptions) error {
	reporter := hctx.Reporter
	ctx := hctx.Ctx

	PrintBanner(reporter, fmt.Sprintf("Showing run: %s", opts.Show))

	reporter.Start("Loading run")

	run, err := h.runRepo.GetRun(ctx, opts.Show)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("loading run: %w", err)
	}

	reporter.Complete("Run loaded")

	// Display run details
	fmt.Println()
	cyan := color.New(color.FgCyan, color.Bold)
	green := color.New(color.FgGreen)
	gray := color.New(color.FgHiBlack)

	cyan.Println("Run Details:")
	fmt.Println()

	gray.Print("ID: ")
	green.Println(run.RunID)

	gray.Print("Status: ")
	green.Println(run.ReviewStatus)

	gray.Print("Output Dir: ")
	green.Println(run.OutputDir)

	gray.Print("Created At: ")
	green.Println(run.CreatedAt.Format("2006-01-02 15:04:05"))

	return nil
}

// ValidateReviewOptions validates review command options.
