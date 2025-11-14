package targeting

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/rs/zerolog"
)

// ProfileMatcher matches user requests to category profiles using TF-IDF-like scoring.
type ProfileMatcher interface {
	// MatchCategoryProfile finds the best matching categories for a request.
	MatchCategoryProfile(ctx context.Context, request string, categories []domain.CategoryDefinition) ([]MatchedProfile, error)

	// ScoreRuleCandidate scores how well a rule matches a request.
	ScoreRuleCandidate(ctx context.Context, request string, rule *domain.CategorizedRule) (float64, error)
}

// MatchedProfile represents a category matched to a request with scoring.
type MatchedProfile struct {
	CategoryID  string
	Title       string
	Description string
	Score       float64 // 0.0-1.0
	Guidance    *SeedGuidance
}

// SeedGuidance provides contextual guidance for rule generation.
type SeedGuidance struct {
	KeyConcepts       []string
	RelatedCategories []string
	RecommendedGlobs  []string
}

// defaultProfileMatcher implements ProfileMatcher with TF-IDF scoring.
type defaultProfileMatcher struct {
	stopWords map[string]bool
	tokenizer *regexp.Regexp
	logger    zerolog.Logger
}

// NewProfileMatcher creates a new ProfileMatcher with default stop words.
func NewProfileMatcher(logger zerolog.Logger) ProfileMatcher {
	return &defaultProfileMatcher{
		stopWords: makeStopWordsMap(),
		tokenizer: regexp.MustCompile(`[a-z][\w-]{2,}`),
		logger:    logger,
	}
}

// MatchCategoryProfile finds categories that best match the request.
func (pm *defaultProfileMatcher) MatchCategoryProfile(ctx context.Context, request string, categories []domain.CategoryDefinition) ([]MatchedProfile, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled: %w", err)
	}

	if request == "" {
		return nil, fmt.Errorf("request cannot be empty")
	}

	if len(categories) == 0 {
		return []MatchedProfile{}, nil
	}

	// Tokenize and filter request
	requestTerms := pm.tokenizeAndFilter(request)
	if len(requestTerms) == 0 {
		pm.logger.Warn().Msg("request produced no valid terms after filtering")
		return []MatchedProfile{}, nil
	}

	pm.logger.Debug().
		Int("term_count", len(requestTerms)).
		Str("request", request).
		Msg("tokenized request for matching")

	// Score each category
	profiles := make([]MatchedProfile, 0, len(categories))

	for _, cat := range categories {
		score := pm.scoreCategory(requestTerms, cat)

		profile := MatchedProfile{
			CategoryID:  cat.ID,
			Title:       cat.Title,
			Description: cat.Description,
			Score:       score,
		}

		// Add guidance for high-scoring matches
		if score > 0.5 {
			profile.Guidance = &SeedGuidance{
				KeyConcepts:       cat.KeyConcepts,
				RelatedCategories: cat.RelatedCategories,
				RecommendedGlobs:  cat.RecommendedGlobs,
			}
		}

		profiles = append(profiles, profile)
	}

	// Sort by score (descending)
	sort.Slice(profiles, func(i, j int) bool {
		return profiles[i].Score > profiles[j].Score
	})

	// Return top 5
	if len(profiles) > 5 {
		profiles = profiles[:5]
	}

	pm.logger.Info().
		Int("matched_count", len(profiles)).
		Float64("top_score", profiles[0].Score).
		Str("top_category", profiles[0].CategoryID).
		Msg("matched category profiles")

	return profiles, nil
}

// ScoreRuleCandidate scores how well a categorized rule matches a request.
func (pm *defaultProfileMatcher) ScoreRuleCandidate(ctx context.Context, request string, rule *domain.CategorizedRule) (float64, error) {
	if err := ctx.Err(); err != nil {
		return 0.0, fmt.Errorf("context cancelled: %w", err)
	}

	if request == "" {
		return 0.0, fmt.Errorf("request cannot be empty")
	}

	if rule == nil {
		return 0.0, fmt.Errorf("rule cannot be nil")
	}

	// Tokenize request
	requestTerms := pm.tokenizeAndFilter(request)
	if len(requestTerms) == 0 {
		return 0.0, nil
	}

	// Score category definition
	categoryScore := pm.scoreCategory(requestTerms, rule.CategoryDefinition)

	// Score rule content
	ruleTerms := pm.tokenizeAndFilter(rule.RuleContent)
	contentScore := pm.computeTermOverlap(requestTerms, ruleTerms)

	// Weighted average: 60% category, 40% content
	finalScore := (categoryScore * 0.6) + (contentScore * 0.4)

	pm.logger.Debug().
		Str("category", rule.ID).
		Float64("category_score", categoryScore).
		Float64("content_score", contentScore).
		Float64("final_score", finalScore).
		Msg("scored rule candidate")

	return finalScore, nil
}

// scoreCategory calculates a TF-IDF-like score for a category.
func (pm *defaultProfileMatcher) scoreCategory(requestTerms map[string]int, cat domain.CategoryDefinition) float64 {
	// Tokenize category fields
	titleTerms := pm.tokenizeAndFilter(cat.Title)
	descTerms := pm.tokenizeAndFilter(cat.Description)
	conceptTerms := pm.tokenizeAndFilter(strings.Join(cat.KeyConcepts, " "))

	// Calculate weighted matches
	titleMatches := pm.computeTermOverlap(requestTerms, titleTerms)
	descMatches := pm.computeTermOverlap(requestTerms, descTerms)
	conceptMatches := pm.computeTermOverlap(requestTerms, conceptTerms)

	// Weighted score: title=3x, concepts=4x, description=2x
	score := (titleMatches * 3.0) + (conceptMatches * 4.0) + (descMatches * 2.0)

	// Normalize to 0-1 range (max possible score is 9 for perfect match in all fields)
	normalized := score / 9.0

	// Clamp to 0-1
	if normalized > 1.0 {
		normalized = 1.0
	}
	if normalized < 0.0 {
		normalized = 0.0
	}

	return normalized
}

// computeTermOverlap calculates the overlap between two term sets.
func (pm *defaultProfileMatcher) computeTermOverlap(requestTerms, targetTerms map[string]int) float64 {
	if len(requestTerms) == 0 {
		return 0.0
	}

	matches := 0
	for term := range requestTerms {
		if _, found := targetTerms[term]; found {
			matches++
		}
	}

	// Return ratio of matched terms to total request terms
	return float64(matches) / float64(len(requestTerms))
}

// tokenizeAndFilter converts text to a term frequency map, filtering stop words.
func (pm *defaultProfileMatcher) tokenizeAndFilter(text string) map[string]int {
	terms := make(map[string]int)

	// Convert to lowercase for matching
	lowerText := strings.ToLower(text)

	// Find all tokens
	matches := pm.tokenizer.FindAllString(lowerText, -1)

	for _, match := range matches {
		// Skip stop words
		if pm.stopWords[match] {
			continue
		}

		terms[match]++
	}

	return terms
}

// makeStopWordsMap returns a map of common stop words.
func makeStopWordsMap() map[string]bool {
	words := []string{
		"the", "and", "for", "with", "that", "from", "this", "into",
		"when", "using", "used", "each", "such", "must", "should",
		"could", "would", "while", "where", "through", "also", "very",
		"more", "than", "have", "their", "about", "your", "those",
		"these", "which", "being", "ensure", "ensures", "make",
		"provides", "providing", "support", "supports", "across",
		"there", "can", "will", "what", "been", "some", "other",
	}

	stopWordMap := make(map[string]bool, len(words))
	for _, word := range words {
		stopWordMap[word] = true
	}

	return stopWordMap
}

// Helper function to extract key concepts from text.
func extractKeyConcepts(text string, limit int) []string {
	// Simple extraction based on frequency
	matcher := &defaultProfileMatcher{
		stopWords: makeStopWordsMap(),
		tokenizer: regexp.MustCompile(`[a-z][\w-]{2,}`),
		logger:    zerolog.Nop(),
	}

	terms := matcher.tokenizeAndFilter(text)

	// Convert to slice for sorting
	type termCount struct {
		term  string
		count int
	}

	counts := make([]termCount, 0, len(terms))
	for term, count := range terms {
		counts = append(counts, termCount{term, count})
	}

	// Sort by count (descending)
	sort.Slice(counts, func(i, j int) bool {
		return counts[i].count > counts[j].count
	})

	// Take top N
	maxConcepts := limit
	if maxConcepts > len(counts) {
		maxConcepts = len(counts)
	}

	concepts := make([]string, maxConcepts)
	for i := 0; i < maxConcepts; i++ {
		concepts[i] = counts[i].term
	}

	return concepts
}

// SuggestCategoryFromRequest suggests a new category based on a request.
// This is useful when no existing categories match well.
func SuggestCategoryFromRequest(request string) *MatchedProfile {
	concepts := extractKeyConcepts(request, 5)

	// Generate a simple ID from the first concept
	categoryID := strings.ToLower(concepts[0])
	categoryID = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(categoryID, "-")
	categoryID = strings.Trim(categoryID, "-")

	// Generate title from request (first 50 chars)
	title := request
	if len(title) > 50 {
		title = title[:50] + "..."
	}

	return &MatchedProfile{
		CategoryID:  categoryID,
		Title:       title,
		Description: fmt.Sprintf("Generated category for: %s", request),
		Score:       0.0, // New category, no match score
		Guidance: &SeedGuidance{
			KeyConcepts:       concepts,
			RelatedCategories: []string{},
			RecommendedGlobs:  []string{}, // Could be inferred from request context
		},
	}
}
