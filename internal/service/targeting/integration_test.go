//go:build integration

package targeting

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/service/analysis"
	"github.com/niklub/rulefy/internal/service/llm"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Test 1: Context Builder Full Artifact Loading
func TestIntegration_ContextBuilder_FullArtifactLoading(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.Nop()

	// Create test fixtures
	mockCatRepo := &mockCategoryRepo{}
	mockAggRepo := &mockAggregationRepo{}
	mockSpecRepo := &mockSpecRepo{}
	tokenCounter := analysis.NewTiktokenCounter()

	// Setup aggregation summary
	aggregationSummary := &domain.AggregatedSummary{
		Clusters: []domain.AggregatedCluster{
			{
				ID:       "cluster-1",
				Label:    "Authentication patterns",
				Keywords: []string{"auth", "jwt", "security"},
				Synopsis: "JWT authentication and token management",
				RepresentativePoints: []string{
					"JWT tokens validated on all requests",
					"Refresh tokens rotated periodically",
				},
				ChunkIDs: []int{1, 3, 7, 12, 18, 22, 29, 35, 41, 47},
			},
			{
				ID:       "cluster-2",
				Label:    "Error handling",
				Keywords: []string{"error", "context", "wrap"},
				Synopsis: "Error wrapping and propagation patterns",
				RepresentativePoints: []string{
					"All errors wrapped with context",
					"Sentinel errors for common cases",
				},
				ChunkIDs: []int{2, 5, 9, 14, 21, 28, 33, 39},
			},
			{
				ID:       "cluster-3",
				Label:    "Database operations",
				Keywords: []string{"database", "transaction", "sql"},
				Synopsis: "Database access and transaction management",
				RepresentativePoints: []string{
					"Repository pattern for data access",
					"Transactions for multi-step operations",
				},
				ChunkIDs: []int{4, 8, 11, 16, 20, 25, 31, 36, 42, 48, 51, 54},
			},
		},
	}

	mockAggRepo.On("LoadSummary", mock.Anything, mock.Anything).Return(aggregationSummary, nil)

	// Setup category manifest
	categoryManifest := &domain.CategoryManifest{
		GeneratedAt: time.Now(),
		Categories: []domain.CategoryManifestEntry{
			{
				ID:          "authentication",
				Title:       "Authentication",
				Description: "Authentication and authorization patterns",
				Group:       "security",
				KeyConcepts: []string{"jwt", "oauth", "token", "auth"},
				RulePath:    "authentication.md",
			},
			{
				ID:          "error-handling",
				Title:       "Error Handling",
				Description: "Error wrapping and handling patterns",
				Group:       "best-practices",
				KeyConcepts: []string{"error", "wrap", "context"},
				RulePath:    "error-handling.md",
			},
			{
				ID:          "database",
				Title:       "Database Access",
				Description: "Database operations and transactions",
				Group:       "data",
				KeyConcepts: []string{"sql", "transaction", "repository"},
				RulePath:    "database.md",
			},
		},
	}

	mockCatRepo.On("LoadManifest", mock.Anything, mock.Anything).Return(categoryManifest, nil)

	// Setup categorized rules
	mockCatRepo.On("LoadRule", mock.Anything, mock.MatchedBy(func(path string) bool {
		return filepath.Base(path) == "authentication.md"
	})).Return(&domain.CategorizedRule{
		CategoryDefinition: domain.CategoryDefinition{
			ID:          "authentication",
			Title:       "Authentication",
			Description: "Authentication patterns",
			Group:       "security",
			KeyConcepts: []string{"jwt", "oauth", "token"},
		},
		RuleContent: "# Authentication\n\nAlways validate JWT tokens.",
		RulePath:    "authentication.md",
	}, nil)

	mockCatRepo.On("LoadRule", mock.Anything, mock.MatchedBy(func(path string) bool {
		return filepath.Base(path) == "error-handling.md"
	})).Return(&domain.CategorizedRule{
		CategoryDefinition: domain.CategoryDefinition{
			ID:          "error-handling",
			Title:       "Error Handling",
			Description: "Error handling patterns",
			Group:       "best-practices",
			KeyConcepts: []string{"error", "wrap", "context"},
		},
		RuleContent: "# Error Handling\n\nWrap all errors with context.",
		RulePath:    "error-handling.md",
	}, nil)

	mockCatRepo.On("LoadRule", mock.Anything, mock.MatchedBy(func(path string) bool {
		return filepath.Base(path) == "database.md"
	})).Return(&domain.CategorizedRule{
		CategoryDefinition: domain.CategoryDefinition{
			ID:          "database",
			Title:       "Database Access",
			Description: "Database patterns",
			Group:       "data",
			KeyConcepts: []string{"sql", "transaction"},
		},
		RuleContent: "# Database\n\nUse repository pattern.",
		RulePath:    "database.md",
	}, nil)

	// Setup spec repository
	mockSpecRepo.On("List", mock.Anything, mock.Anything).Return([]string{"go-best-practices"}, nil)
	mockSpecRepo.On("Load", mock.Anything, "go-best-practices", mock.Anything).Return(
		&domain.SpecManifest{
			SpecID:      "go-best-practices",
			Title:       "Go Best Practices",
			Description: "Best practices for Go development",
			Version:     "1.0",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			SegmentIDs:  []string{"error-handling", "context-usage"},
		},
		[]domain.SpecSegment{
			{
				SegmentID: "error-handling",
				Title:     "Error Handling",
				Content:   "Always wrap errors with context using fmt.Errorf with %w verb.",
				Order:     1,
			},
			{
				SegmentID: "context-usage",
				Title:     "Context Usage",
				Content:   "Pass context.Context as first parameter to all functions.",
				Order:     2,
			},
		},
		nil,
	)

	// Create context builder
	builder, err := NewContextBuilder(ContextBuilderConfig{
		CategoryRepo: mockCatRepo,
		AggRepo:      mockAggRepo,
		SpecRepo:     mockSpecRepo,
		TokenCounter: tokenCounter,
		Logger:       logger,
		BaseDir:      "/tmp/test",
		RegistryDir:  "/tmp/registry",
	})
	require.NoError(t, err)

	// Build targeted context
	opts := TargetedOpts{
		RunID:              "test-run-123",
		Request:            "How should I implement JWT authentication with proper error handling?",
		MaxAggregatedSegs:  2,
		MaxCategorizedSegs: 2,
		MaxSpecSegs:        2,
		TokenBudget:        50000,
	}

	result, err := builder.BuildTargetedContext(ctx, opts)

	// Verify results
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "test-run-123", result.RunID)
	assert.Len(t, result.AggregatedSegments, 2)
	assert.Len(t, result.CategorizedSegments, 2)
	assert.Len(t, result.SpecSegments, 2)

	// Verify relevance scoring worked
	assert.Greater(t, result.AggregatedSegments[0].RelevanceScore, 0.0)
	assert.Greater(t, result.CategorizedSegments[0].RelevanceScore, 0.0)

	// Verify primary category selected
	assert.NotEmpty(t, result.PrimaryCategoryID)

	// Check for authentication as top match
	hasAuth := false
	for _, seg := range result.CategorizedSegments {
		if seg.Identifier == "authentication" {
			hasAuth = true
			break
		}
	}
	assert.True(t, hasAuth, "Authentication should be in top segments")

	// Verify no missing artifacts
	assert.Empty(t, result.MissingArtifacts)

	// Verify token counting
	assert.Greater(t, result.TotalTokens, 0)
	assert.LessOrEqual(t, result.TotalTokens, opts.TokenBudget)
}

// Test 2: Profile Matcher Category Ranking
func TestIntegration_ProfileMatcher_CategoryRanking(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.Nop()

	matcher := NewProfileMatcher(logger)

	// Create diverse categories
	categories := []domain.CategoryDefinition{
		{
			ID:          "jwt-authentication",
			Title:       "JWT Authentication",
			Description: "JSON Web Token authentication and validation patterns",
			Group:       "security",
			KeyConcepts: []string{"jwt", "token", "authentication", "validation", "claims"},
		},
		{
			ID:          "oauth-integration",
			Title:       "OAuth Integration",
			Description: "OAuth 2.0 integration patterns and best practices",
			Group:       "security",
			KeyConcepts: []string{"oauth", "authorization", "token", "grant", "client"},
		},
		{
			ID:          "error-handling",
			Title:       "Error Handling",
			Description: "Error wrapping and propagation patterns",
			Group:       "best-practices",
			KeyConcepts: []string{"error", "wrap", "context", "sentinel"},
		},
		{
			ID:          "database-transactions",
			Title:       "Database Transactions",
			Description: "Transaction management and rollback patterns",
			Group:       "data",
			KeyConcepts: []string{"transaction", "database", "rollback", "commit"},
		},
		{
			ID:          "api-design",
			Title:       "API Design",
			Description: "RESTful API design principles",
			Group:       "architecture",
			KeyConcepts: []string{"rest", "api", "endpoint", "http", "design"},
		},
	}

	// Test 1: JWT-focused request
	profiles, err := matcher.MatchCategoryProfile(ctx, "How do I validate JWT tokens in my Go API?", categories)

	require.NoError(t, err)
	assert.NotEmpty(t, profiles)
	assert.Equal(t, "jwt-authentication", profiles[0].CategoryID)
	assert.Greater(t, profiles[0].Score, 0.6)
	assert.NotNil(t, profiles[0].Guidance)

	// Test 2: OAuth-focused request
	profiles, err = matcher.MatchCategoryProfile(ctx, "Implementing OAuth 2.0 authorization flow with client credentials", categories)

	require.NoError(t, err)
	assert.NotEmpty(t, profiles)
	assert.Equal(t, "oauth-integration", profiles[0].CategoryID)
	assert.Greater(t, profiles[0].Score, 0.5)

	// Test 3: Database-focused request
	profiles, err = matcher.MatchCategoryProfile(ctx, "Best practices for database transaction management and rollback handling", categories)

	require.NoError(t, err)
	assert.NotEmpty(t, profiles)
	assert.Equal(t, "database-transactions", profiles[0].CategoryID)

	// Test 4: Multi-concept request (should match multiple categories)
	profiles, err = matcher.MatchCategoryProfile(ctx, "JWT authentication with proper error handling", categories)

	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(profiles), 2)

	// Should include both jwt-authentication and error-handling
	hasJWT := false
	hasError := false
	for _, p := range profiles {
		if p.CategoryID == "jwt-authentication" {
			hasJWT = true
		}
		if p.CategoryID == "error-handling" {
			hasError = true
		}
	}
	assert.True(t, hasJWT, "Should match JWT authentication")
	assert.True(t, hasError, "Should match error handling")
}

// Test 3: Critique with Orchestrator
func TestIntegration_Critique_WithOrchestrator(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.Nop()

	// Load critique fixture
	fixtureData, err := os.ReadFile(filepath.Join("..", "..", "..", "test", "fixtures", "llm", "critique_response.json"))
	require.NoError(t, err)

	// Mock Anthropic client
	mockClient := &mockAnthropicClient{}
	mockClient.On("CreateMessage", mock.Anything, mock.Anything).Return(&llm.MessageResponse{
		ID:    "msg-critique-test",
		Type:  "message",
		Role:  "assistant",
		Model: "claude-3-5-sonnet-20241022",
		Content: []llm.ContentBlock{
			{Type: "text", Text: string(fixtureData)},
		},
		Usage: llm.Usage{
			InputTokens:  300,
			OutputTokens: 200,
		},
	}, nil)

	// Create orchestrator
	tokenCounter := analysis.NewTiktokenCounter()
	promptBuilder := llm.NewPromptBuilder("claude-3-5-sonnet-20241022", 4096, 0.3)

	orch, err := llm.NewOrchestrator(llm.OrchestratorConfig{
		Client:        mockClient,
		PromptBuilder: promptBuilder,
		CostTracker:   llm.NewCostTracker(1.00),
		TokenCounter:  tokenCounter,
		Logger:        logger,
		MaxTokens:     4096,
	})
	require.NoError(t, err)

	// Create critique service
	critiqueService, err := NewCritiqueService(CritiqueServiceConfig{
		Orchestrator: orch,
		Logger:       logger,
	})
	require.NoError(t, err)

	// Test rule content
	ruleContent := `---
id: context-propagation
title: Context Propagation
---

# Context Propagation

Always pass context.Context to goroutines.

## Good Example

` + "```go" + `
func Process(ctx context.Context) {
    go processItem(ctx, item)
}
` + "```" + `

## Bad Example

` + "```go" + `
func Process(ctx context.Context) {
    go processItem(item) // Missing context!
}
` + "```"

	// Run critique
	opts := CritiqueOpts{
		RuleContent: ruleContent,
		CategoryID:  "concurrency",
		Provider:    "anthropic",
		SeedGuidance: &SeedGuidance{
			KeyConcepts:       []string{"context", "goroutine", "cancellation"},
			RelatedCategories: []string{"error-handling"},
			RecommendedGlobs:  []string{"**/*.go"},
		},
		SpecContext: []ContextSegment{
			{
				Source:     "spec",
				Identifier: "go-best-practices:context",
				Content:    "Always propagate context for cancellation support",
			},
		},
	}

	summary, err := critiqueService.Critique(ctx, opts)

	// Verify critique results
	require.NoError(t, err)
	assert.NotNil(t, summary)
	assert.Equal(t, "pass", summary.Outcome)
	assert.NotEmpty(t, summary.Notes)
	assert.Equal(t, "claude-3-5-sonnet-20241022", summary.Model)
	assert.Equal(t, 500, summary.TokensUsed)
	assert.Greater(t, summary.CostUSD, 0.0)

	// Verify issues are parsed
	assert.NotEmpty(t, summary.Issues)
	for _, issue := range summary.Issues {
		assert.NotEmpty(t, issue.Severity)
		assert.NotEmpty(t, issue.Message)
	}

	// Test should regenerate logic
	shouldRegen := ShouldRegenerate(summary)
	assert.False(t, shouldRegen, "Pass outcome should not require regeneration")

	// Get improvement suggestions
	suggestions := GetImprovementSuggestions(summary)
	assert.NotEmpty(t, suggestions)
}

// Mock Anthropic client for integration tests
type mockAnthropicClient struct {
	mock.Mock
}

func (m *mockAnthropicClient) CreateMessage(ctx context.Context, req llm.MessageRequest) (*llm.MessageResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*llm.MessageResponse), args.Error(1)
}
