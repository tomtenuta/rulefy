// Package targeting provides services for targeted rule generation based on user requests.
// It includes context building, profile matching, and critique functionality.
package targeting

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/service/analysis"
	"github.com/rs/zerolog"
)

// ContextBuilder builds targeted context for rule generation by selecting relevant artifacts.
type ContextBuilder interface {
	// BuildTargetedContext creates a context by loading and ranking relevant artifacts.
	BuildTargetedContext(ctx context.Context, opts TargetedOpts) (*TargetedContext, error)
}

// TargetedOpts holds options for building targeted context.
type TargetedOpts struct {
	RunID              string
	Request            string
	MaxAggregatedSegs  int // Default: 3
	MaxCategorizedSegs int // Default: 3
	MaxSpecSegs        int // Default: 2
	TokenBudget        int // Default: 50000
}

// TargetedContext represents the assembled context for targeted rule generation.
type TargetedContext struct {
	RunID               string
	Request             string
	AggregatedSegments  []ContextSegment
	CategorizedSegments []ContextSegment
	SpecSegments        []ContextSegment
	ExistingRule        *ExistingRuleCandidate
	PrimaryCategoryID   string
	MissingArtifacts    []string
	TotalTokens         int
}

// ContextSegment represents a single segment of context with relevance scoring.
type ContextSegment struct {
	Source         string  // "aggregation", "categorized", "spec"
	Identifier     string  // Category ID, spec ID, etc.
	Content        string
	RelevanceScore float64
	TokenCount     int
}

// ExistingRuleCandidate represents a highly relevant existing rule.
type ExistingRuleCandidate struct {
	CategoryID  string
	RuleContent string
	FilePath    string
	Score       float64
}

// defaultContextBuilder implements ContextBuilder with repository dependencies.
type defaultContextBuilder struct {
	chunkRepo    domain.ChunkRepository
	categoryRepo domain.CategoryRepository
	specRepo     domain.SpecRepository
	aggRepo      domain.AggregationRepository
	tokenCounter analysis.TokenCounter
	logger       zerolog.Logger

	// Base paths
	baseDir      string
	registryDir  string
}

// ContextBuilderConfig holds configuration for creating a context builder.
type ContextBuilderConfig struct {
	ChunkRepo    domain.ChunkRepository
	CategoryRepo domain.CategoryRepository
	SpecRepo     domain.SpecRepository
	AggRepo      domain.AggregationRepository
	TokenCounter analysis.TokenCounter
	Logger       zerolog.Logger
	BaseDir      string
	RegistryDir  string
}

// NewContextBuilder creates a new ContextBuilder with injected dependencies.
func NewContextBuilder(config ContextBuilderConfig) (ContextBuilder, error) {
	if config.CategoryRepo == nil {
		return nil, fmt.Errorf("category repository is required")
	}
	if config.AggRepo == nil {
		return nil, fmt.Errorf("aggregation repository is required")
	}
	if config.TokenCounter == nil {
		return nil, fmt.Errorf("token counter is required")
	}
	if config.BaseDir == "" {
		return nil, fmt.Errorf("base directory is required")
	}

	return &defaultContextBuilder{
		chunkRepo:    config.ChunkRepo,
		categoryRepo: config.CategoryRepo,
		specRepo:     config.SpecRepo,
		aggRepo:      config.AggRepo,
		tokenCounter: config.TokenCounter,
		logger:       config.Logger,
		baseDir:      config.BaseDir,
		registryDir:  config.RegistryDir,
	}, nil
}

// BuildTargetedContext builds a complete context by loading and ranking artifacts.
func (cb *defaultContextBuilder) BuildTargetedContext(ctx context.Context, opts TargetedOpts) (*TargetedContext, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled: %w", err)
	}

	// Apply defaults
	if opts.MaxAggregatedSegs <= 0 {
		opts.MaxAggregatedSegs = 3
	}
	if opts.MaxCategorizedSegs <= 0 {
		opts.MaxCategorizedSegs = 3
	}
	if opts.MaxSpecSegs <= 0 {
		opts.MaxSpecSegs = 2
	}
	if opts.TokenBudget <= 0 {
		opts.TokenBudget = 50000
	}

	cb.logger.Info().
		Str("run_id", opts.RunID).
		Str("request", opts.Request).
		Msg("building targeted context")

	// Create result
	result := &TargetedContext{
		RunID:               opts.RunID,
		Request:             opts.Request,
		AggregatedSegments:  []ContextSegment{},
		CategorizedSegments: []ContextSegment{},
		SpecSegments:        []ContextSegment{},
		MissingArtifacts:    []string{},
	}

	// Tokenize request for relevance scoring
	requestTokens := tokenizeRequest(opts.Request)

	// 1. Load aggregation segments
	aggSegments, err := cb.loadAggregationSegments(ctx, opts.RunID, requestTokens)
	if err != nil {
		cb.logger.Warn().Err(err).Msg("failed to load aggregation segments")
		result.MissingArtifacts = append(result.MissingArtifacts, "aggregation")
	} else {
		result.AggregatedSegments = selectTopSegments(aggSegments, opts.MaxAggregatedSegs)
	}

	// 2. Load categorized rule segments
	catSegments, existingRule, err := cb.loadCategorizedSegments(ctx, opts.RunID, requestTokens)
	if err != nil {
		cb.logger.Warn().Err(err).Msg("failed to load categorized segments")
		result.MissingArtifacts = append(result.MissingArtifacts, "categorized")
	} else {
		result.CategorizedSegments = selectTopSegments(catSegments, opts.MaxCategorizedSegs)

		// Check for existing rule candidate
		if existingRule != nil && existingRule.Score > 0.7 {
			result.ExistingRule = existingRule
			result.PrimaryCategoryID = existingRule.CategoryID
		} else if len(result.CategorizedSegments) > 0 {
			// Use top category as primary
			result.PrimaryCategoryID = result.CategorizedSegments[0].Identifier
		}
	}

	// 3. Load spec segments (if spec repo available)
	if cb.specRepo != nil && cb.registryDir != "" {
		specSegments, err := cb.loadSpecSegments(ctx, requestTokens)
		if err != nil {
			cb.logger.Warn().Err(err).Msg("failed to load spec segments")
			result.MissingArtifacts = append(result.MissingArtifacts, "specs")
		} else {
			result.SpecSegments = selectTopSegments(specSegments, opts.MaxSpecSegs)
		}
	}

	// 4. Count tokens and enforce budget
	totalTokens := 0
	for i := range result.AggregatedSegments {
		count, _ := cb.tokenCounter.CountTokens(ctx, result.AggregatedSegments[i].Content)
		result.AggregatedSegments[i].TokenCount = count
		totalTokens += count
	}
	for i := range result.CategorizedSegments {
		count, _ := cb.tokenCounter.CountTokens(ctx, result.CategorizedSegments[i].Content)
		result.CategorizedSegments[i].TokenCount = count
		totalTokens += count
	}
	for i := range result.SpecSegments {
		count, _ := cb.tokenCounter.CountTokens(ctx, result.SpecSegments[i].Content)
		result.SpecSegments[i].TokenCount = count
		totalTokens += count
	}

	// Truncate if exceeds budget
	if totalTokens > opts.TokenBudget {
		cb.logger.Warn().
			Int("total_tokens", totalTokens).
			Int("budget", opts.TokenBudget).
			Msg("truncating context to fit token budget")
		result = cb.truncateContext(result, opts.TokenBudget)
	}

	result.TotalTokens = totalTokens

	cb.logger.Info().
		Int("aggregated_segments", len(result.AggregatedSegments)).
		Int("categorized_segments", len(result.CategorizedSegments)).
		Int("spec_segments", len(result.SpecSegments)).
		Int("total_tokens", result.TotalTokens).
		Bool("has_existing_rule", result.ExistingRule != nil).
		Msg("targeted context built")

	return result, nil
}

// loadAggregationSegments loads and scores aggregation summary clusters.
func (cb *defaultContextBuilder) loadAggregationSegments(ctx context.Context, runID string, requestTokens map[string]int) ([]ContextSegment, error) {
	summaryPath := filepath.Join(cb.baseDir, runID, "aggregated", "summary.json")

	summary, err := cb.aggRepo.LoadSummary(ctx, summaryPath)
	if err != nil {
		return nil, fmt.Errorf("loading aggregation summary: %w", err)
	}

	segments := make([]ContextSegment, 0, len(summary.Clusters))
	for _, cluster := range summary.Clusters {
		content := formatClusterContent(cluster)
		score := computeRelevanceScore(content, requestTokens)

		segments = append(segments, ContextSegment{
			Source:         "aggregation",
			Identifier:     fmt.Sprintf("cluster-%s", cluster.ID),
			Content:        content,
			RelevanceScore: score,
		})
	}

	return segments, nil
}

// loadCategorizedSegments loads and scores categorized rules.
func (cb *defaultContextBuilder) loadCategorizedSegments(ctx context.Context, runID string, requestTokens map[string]int) ([]ContextSegment, *ExistingRuleCandidate, error) {
	manifestPath := filepath.Join(cb.baseDir, runID, "categorized", "manifest.json")

	manifest, err := cb.categoryRepo.LoadManifest(ctx, manifestPath)
	if err != nil {
		return nil, nil, fmt.Errorf("loading category manifest: %w", err)
	}

	segments := make([]ContextSegment, 0, len(manifest.Categories))
	var bestCandidate *ExistingRuleCandidate

	categorizedDir := filepath.Join(cb.baseDir, runID, "categorized")

	for _, cat := range manifest.Categories {
		rulePath := filepath.Join(categorizedDir, cat.RulePath)

		rule, err := cb.categoryRepo.LoadRule(ctx, rulePath)
		if err != nil {
			cb.logger.Warn().Str("path", rulePath).Err(err).Msg("failed to load rule")
			continue
		}

		// Build content from category and rule
		content := formatCategoryContent(cat, rule.RuleContent)
		score := computeRelevanceScore(content, requestTokens)

		// Boost score for key concepts match
		for _, concept := range cat.KeyConcepts {
			if _, found := requestTokens[strings.ToLower(concept)]; found {
				score += 0.1 // Boost for each matching key concept
			}
		}

		segments = append(segments, ContextSegment{
			Source:         "categorized",
			Identifier:     cat.ID,
			Content:        content,
			RelevanceScore: score,
		})

		// Track best candidate for existing rule
		if bestCandidate == nil || score > bestCandidate.Score {
			bestCandidate = &ExistingRuleCandidate{
				CategoryID:  cat.ID,
				RuleContent: rule.RuleContent,
				FilePath:    rulePath,
				Score:       score,
			}
		}
	}

	return segments, bestCandidate, nil
}

// loadSpecSegments loads and scores specification segments.
func (cb *defaultContextBuilder) loadSpecSegments(ctx context.Context, requestTokens map[string]int) ([]ContextSegment, error) {
	specIDs, err := cb.specRepo.List(ctx, cb.registryDir)
	if err != nil {
		return nil, fmt.Errorf("listing specs: %w", err)
	}

	segments := make([]ContextSegment, 0)

	for _, specID := range specIDs {
		manifest, specSegments, err := cb.specRepo.Load(ctx, specID, cb.registryDir)
		if err != nil {
			cb.logger.Warn().Str("spec_id", specID).Err(err).Msg("failed to load spec")
			continue
		}

		for _, segment := range specSegments {
			content := formatSpecContent(manifest, segment)
			score := computeRelevanceScore(content, requestTokens)

			segments = append(segments, ContextSegment{
				Source:         "spec",
				Identifier:     fmt.Sprintf("%s:%s", specID, segment.SegmentID),
				Content:        content,
				RelevanceScore: score,
			})
		}
	}

	return segments, nil
}

// truncateContext removes segments to fit within token budget.
func (cb *defaultContextBuilder) truncateContext(ctx *TargetedContext, budget int) *TargetedContext {
	currentTokens := ctx.TotalTokens

	// Truncate in reverse priority order: specs, then categorized, then aggregated
	for currentTokens > budget && len(ctx.SpecSegments) > 0 {
		// Remove lowest scoring spec segment
		ctx.SpecSegments = ctx.SpecSegments[:len(ctx.SpecSegments)-1]
		currentTokens = recountTokens(ctx)
	}

	for currentTokens > budget && len(ctx.CategorizedSegments) > 1 {
		// Keep at least 1 categorized segment
		ctx.CategorizedSegments = ctx.CategorizedSegments[:len(ctx.CategorizedSegments)-1]
		currentTokens = recountTokens(ctx)
	}

	for currentTokens > budget && len(ctx.AggregatedSegments) > 1 {
		// Keep at least 1 aggregated segment
		ctx.AggregatedSegments = ctx.AggregatedSegments[:len(ctx.AggregatedSegments)-1]
		currentTokens = recountTokens(ctx)
	}

	ctx.TotalTokens = currentTokens
	return ctx
}

// Helper functions

// tokenizeRequest converts request text into normalized token map with frequencies.
func tokenizeRequest(text string) map[string]int {
	tokens := make(map[string]int)
	words := strings.Fields(strings.ToLower(text))

	for _, word := range words {
		// Clean word (remove punctuation)
		cleaned := strings.Trim(word, ".,;:!?()[]{}\"'")
		if len(cleaned) > 2 { // Skip very short words
			tokens[cleaned]++
		}
	}

	return tokens
}

// computeRelevanceScore calculates TF-IDF-like relevance score.
func computeRelevanceScore(content string, requestTokens map[string]int) float64 {
	if len(requestTokens) == 0 {
		return 0.0
	}

	contentLower := strings.ToLower(content)
	matches := 0

	for token := range requestTokens {
		if strings.Contains(contentLower, token) {
			matches++
		}
	}

	// Normalize by request token count
	return float64(matches) / float64(len(requestTokens))
}

// selectTopSegments sorts segments by score and returns top N.
func selectTopSegments(segments []ContextSegment, limit int) []ContextSegment {
	if len(segments) == 0 {
		return []ContextSegment{}
	}

	// Sort by relevance score (descending)
	sort.Slice(segments, func(i, j int) bool {
		return segments[i].RelevanceScore > segments[j].RelevanceScore
	})

	if len(segments) <= limit {
		return segments
	}

	return segments[:limit]
}

// formatClusterContent formats an aggregation cluster as text.
func formatClusterContent(cluster domain.AggregatedCluster) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Label: %s\n", cluster.Label))
	sb.WriteString(fmt.Sprintf("Keywords: %s\n", strings.Join(cluster.Keywords, ", ")))
	sb.WriteString(fmt.Sprintf("Synopsis: %s\n", cluster.Synopsis))
	sb.WriteString(fmt.Sprintf("Chunk Count: %d\n", len(cluster.ChunkIDs)))

	if len(cluster.RepresentativePoints) > 0 {
		sb.WriteString("\nRepresentative Points:\n")
		for _, point := range cluster.RepresentativePoints {
			sb.WriteString(fmt.Sprintf("- %s\n", point))
		}
	}

	return sb.String()
}

// formatCategoryContent formats a category and rule as text.
func formatCategoryContent(cat domain.CategoryManifestEntry, ruleContent string) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Category: %s\n", cat.Title))
	sb.WriteString(fmt.Sprintf("Description: %s\n", cat.Description))
	sb.WriteString(fmt.Sprintf("Group: %s\n", cat.Group))

	if len(cat.KeyConcepts) > 0 {
		sb.WriteString(fmt.Sprintf("Key Concepts: %s\n", strings.Join(cat.KeyConcepts, ", ")))
	}

	sb.WriteString(fmt.Sprintf("\nRule Content:\n%s\n", ruleContent))

	return sb.String()
}

// formatSpecContent formats a spec segment as text.
func formatSpecContent(manifest *domain.SpecManifest, segment domain.SpecSegment) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Spec: %s\n", manifest.Title))
	sb.WriteString(fmt.Sprintf("Segment: %s\n", segment.Title))
	sb.WriteString(fmt.Sprintf("\n%s\n", segment.Content))

	return sb.String()
}

// recountTokens recalculates total tokens in context.
func recountTokens(ctx *TargetedContext) int {
	total := 0

	for _, seg := range ctx.AggregatedSegments {
		total += seg.TokenCount
	}
	for _, seg := range ctx.CategorizedSegments {
		total += seg.TokenCount
	}
	for _, seg := range ctx.SpecSegments {
		total += seg.TokenCount
	}

	return total
}
