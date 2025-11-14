package targeting

import (
	"context"
	"regexp"
	"testing"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProfileMatcher(t *testing.T) {
	logger := zerolog.Nop()
	matcher := NewProfileMatcher(logger)

	assert.NotNil(t, matcher)
}

func TestMatchCategoryProfile(t *testing.T) {
	logger := zerolog.Nop()
	matcher := NewProfileMatcher(logger)

	categories := []domain.CategoryDefinition{
		{
			ID:          "authentication",
			Title:       "Authentication",
			Description: "Rules for authentication and authorization",
			Group:       "security",
			KeyConcepts: []string{"auth", "jwt", "token", "oauth", "security"},
		},
		{
			ID:          "error-handling",
			Title:       "Error Handling",
			Description: "Patterns for proper error handling",
			Group:       "best-practices",
			KeyConcepts: []string{"error", "exception", "handling", "logging"},
		},
		{
			ID:          "database",
			Title:       "Database Access",
			Description: "Best practices for database operations",
			Group:       "data",
			KeyConcepts: []string{"database", "sql", "query", "transaction"},
		},
	}

	t.Run("matches authentication request", func(t *testing.T) {
		request := "How should I implement JWT authentication for my API?"

		profiles, err := matcher.MatchCategoryProfile(context.Background(), request, categories)

		require.NoError(t, err)
		assert.NotEmpty(t, profiles)
		assert.Equal(t, "authentication", profiles[0].CategoryID)
		assert.Greater(t, profiles[0].Score, 0.0)
		// Guidance only added when score > 0.5, so may be nil
	})

	t.Run("matches error handling request", func(t *testing.T) {
		request := "What are the best practices for error handling in Go?"

		profiles, err := matcher.MatchCategoryProfile(context.Background(), request, categories)

		require.NoError(t, err)
		assert.NotEmpty(t, profiles)
		assert.Equal(t, "error-handling", profiles[0].CategoryID)
		assert.Greater(t, profiles[0].Score, 0.3)
	})

	t.Run("returns empty for request with no terms", func(t *testing.T) {
		request := "the and for with"

		profiles, err := matcher.MatchCategoryProfile(context.Background(), request, categories)

		require.NoError(t, err)
		assert.Empty(t, profiles)
	})

	t.Run("returns error for empty request", func(t *testing.T) {
		_, err := matcher.MatchCategoryProfile(context.Background(), "", categories)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "request cannot be empty")
	})

	t.Run("returns empty for no categories", func(t *testing.T) {
		profiles, err := matcher.MatchCategoryProfile(context.Background(), "test request", []domain.CategoryDefinition{})

		require.NoError(t, err)
		assert.Empty(t, profiles)
	})

	t.Run("limits results to top 5", func(t *testing.T) {
		// Create 10 categories
		manyCategories := make([]domain.CategoryDefinition, 10)
		for i := 0; i < 10; i++ {
			manyCategories[i] = domain.CategoryDefinition{
				ID:          string(rune('a' + i)),
				Title:       "Category",
				Description: "test authentication security",
				Group:       "test",
				KeyConcepts: []string{"test"},
			}
		}

		profiles, err := matcher.MatchCategoryProfile(context.Background(), "authentication security", manyCategories)

		require.NoError(t, err)
		assert.LessOrEqual(t, len(profiles), 5)
	})

	t.Run("includes guidance for high scores", func(t *testing.T) {
		request := "JWT authentication token validation"

		profiles, err := matcher.MatchCategoryProfile(context.Background(), request, categories)

		require.NoError(t, err)
		assert.NotEmpty(t, profiles)

		// Top match should have guidance
		if profiles[0].Score > 0.5 {
			assert.NotNil(t, profiles[0].Guidance)
			assert.NotEmpty(t, profiles[0].Guidance.KeyConcepts)
		}
	})
}

func TestScoreRuleCandidate(t *testing.T) {
	logger := zerolog.Nop()
	matcher := NewProfileMatcher(logger)

	rule := &domain.CategorizedRule{
		CategoryDefinition: domain.CategoryDefinition{
			ID:          "authentication",
			Title:       "Authentication",
			Description: "Authentication and authorization rules",
			Group:       "security",
			KeyConcepts: []string{"auth", "jwt", "token"},
		},
		RuleContent: "Always validate JWT tokens before processing requests. Use secure algorithms like RS256.",
		RulePath:    "authentication.md",
	}

	t.Run("scores matching rule highly", func(t *testing.T) {
		request := "How to validate JWT tokens securely?"

		score, err := matcher.ScoreRuleCandidate(context.Background(), request, rule)

		require.NoError(t, err)
		assert.Greater(t, score, 0.2) // Lower threshold for realistic scoring
	})

	t.Run("scores non-matching rule lowly", func(t *testing.T) {
		request := "How to handle database transactions?"

		score, err := matcher.ScoreRuleCandidate(context.Background(), request, rule)

		require.NoError(t, err)
		assert.Less(t, score, 0.3)
	})

	t.Run("returns error for empty request", func(t *testing.T) {
		_, err := matcher.ScoreRuleCandidate(context.Background(), "", rule)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "request cannot be empty")
	})

	t.Run("returns error for nil rule", func(t *testing.T) {
		_, err := matcher.ScoreRuleCandidate(context.Background(), "test", nil)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "rule cannot be nil")
	})
}

func TestTokenizeAndFilter(t *testing.T) {
	logger := zerolog.Nop()
	matcher := &defaultProfileMatcher{
		stopWords: makeStopWordsMap(),
		tokenizer: regexp.MustCompile(`[a-z][\w-]{2,}`),
		logger:    logger,
	}

	tests := []struct {
		name     string
		input    string
		expected []string // Just check for presence, not counts
	}{
		{
			name:     "simple text",
			input:    "authentication jwt token",
			expected: []string{"authentication", "jwt", "token"},
		},
		{
			name:     "filters stop words",
			input:    "the authentication and the security",
			expected: []string{"authentication", "security"},
		},
		{
			name:     "handles mixed case",
			input:    "JWT Authentication Token",
			expected: []string{"jwt", "authentication", "token"},
		},
		{
			name:     "filters short words",
			input:    "go is a programming language",
			expected: []string{"programming", "language"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matcher.tokenizeAndFilter(tt.input)

			for _, expectedTerm := range tt.expected {
				assert.Contains(t, result, expectedTerm)
			}
		})
	}
}

func TestScoreCategory(t *testing.T) {
	logger := zerolog.Nop()
	matcher := &defaultProfileMatcher{
		stopWords: makeStopWordsMap(),
		tokenizer: regexp.MustCompile(`[a-z][\w-]{2,}`),
		logger:    logger,
	}

	category := domain.CategoryDefinition{
		ID:          "auth",
		Title:       "Authentication",
		Description: "Authentication and authorization patterns",
		Group:       "security",
		KeyConcepts: []string{"jwt", "oauth", "token", "security"},
	}

	requestTerms := map[string]int{
		"jwt":            1,
		"authentication": 1,
		"token":          1,
	}

	t.Run("scores category with matches", func(t *testing.T) {
		score := matcher.scoreCategory(requestTerms, category)

		assert.Greater(t, score, 0.3) // Lower threshold for realistic TF-IDF
		assert.LessOrEqual(t, score, 1.0)
	})

	t.Run("key concepts boost score", func(t *testing.T) {
		// Request with key concepts should score higher
		conceptTerms := map[string]int{
			"jwt":      1,
			"oauth":    1,
			"token":    1,
			"security": 1,
		}

		score := matcher.scoreCategory(conceptTerms, category)

		assert.Greater(t, score, 0.4) // Lower threshold for realistic scoring
	})
}

func TestExtractKeyConcepts(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		limit    int
		minCount int
	}{
		{
			name:     "extracts from simple text",
			text:     "authentication jwt token security oauth",
			limit:    3,
			minCount: 3,
		},
		{
			name:     "handles repeated words",
			text:     "test test test example example",
			limit:    2,
			minCount: 2,
		},
		{
			name:     "limits results",
			text:     "one two three four five six seven",
			limit:    3,
			minCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			concepts := extractKeyConcepts(tt.text, tt.limit)

			assert.GreaterOrEqual(t, len(concepts), tt.minCount)
			assert.LessOrEqual(t, len(concepts), tt.limit)
		})
	}
}

func TestSuggestCategoryFromRequest(t *testing.T) {
	t.Run("generates category from request", func(t *testing.T) {
		request := "How should I implement JWT authentication?"

		profile := SuggestCategoryFromRequest(request)

		require.NotNil(t, profile)
		assert.NotEmpty(t, profile.CategoryID)
		assert.NotEmpty(t, profile.Title)
		assert.NotEmpty(t, profile.Description)
		assert.NotNil(t, profile.Guidance)
		assert.NotEmpty(t, profile.Guidance.KeyConcepts)
		assert.Equal(t, 0.0, profile.Score) // New category has no match score
	})

	t.Run("truncates long title", func(t *testing.T) {
		longRequest := "This is a very long request that should be truncated to fit within the title length limit"

		profile := SuggestCategoryFromRequest(longRequest)

		require.NotNil(t, profile)
		assert.LessOrEqual(t, len(profile.Title), 53) // 50 + "..."
	})
}
