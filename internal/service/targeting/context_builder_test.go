package targeting

import (
	"context"
	"testing"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/service/analysis"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Mock repositories

type mockCategoryRepo struct {
	mock.Mock
}

func (m *mockCategoryRepo) SaveManifest(ctx context.Context, manifest *domain.CategoryManifest, outputPath string) error {
	args := m.Called(ctx, manifest, outputPath)
	return args.Error(0)
}

func (m *mockCategoryRepo) LoadManifest(ctx context.Context, manifestPath string) (*domain.CategoryManifest, error) {
	args := m.Called(ctx, manifestPath)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.CategoryManifest), args.Error(1)
}

func (m *mockCategoryRepo) SaveRule(ctx context.Context, rule *domain.CategorizedRule, outputDir string) error {
	args := m.Called(ctx, rule, outputDir)
	return args.Error(0)
}

func (m *mockCategoryRepo) LoadRule(ctx context.Context, rulePath string) (*domain.CategorizedRule, error) {
	args := m.Called(ctx, rulePath)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.CategorizedRule), args.Error(1)
}

func (m *mockCategoryRepo) ListRules(ctx context.Context, categorizedDir string) ([]string, error) {
	args := m.Called(ctx, categorizedDir)
	return args.Get(0).([]string), args.Error(1)
}

type mockAggregationRepo struct {
	mock.Mock
}

func (m *mockAggregationRepo) SaveSummary(ctx context.Context, summary *domain.AggregatedSummary, outputDir string) error {
	args := m.Called(ctx, summary, outputDir)
	return args.Error(0)
}

func (m *mockAggregationRepo) LoadSummary(ctx context.Context, summaryPath string) (*domain.AggregatedSummary, error) {
	args := m.Called(ctx, summaryPath)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AggregatedSummary), args.Error(1)
}

func (m *mockAggregationRepo) SaveClusters(ctx context.Context, clusters []domain.AggregatedCluster, outputDir string) error {
	args := m.Called(ctx, clusters, outputDir)
	return args.Error(0)
}

func (m *mockAggregationRepo) LoadClusters(ctx context.Context, clustersPath string) ([]domain.AggregatedCluster, error) {
	args := m.Called(ctx, clustersPath)
	return args.Get(0).([]domain.AggregatedCluster), args.Error(1)
}

func (m *mockAggregationRepo) SaveStats(ctx context.Context, stats map[string]interface{}, outputDir string) error {
	args := m.Called(ctx, stats, outputDir)
	return args.Error(0)
}

type mockSpecRepo struct {
	mock.Mock
}

func (m *mockSpecRepo) Register(ctx context.Context, manifest *domain.SpecManifest, segments []domain.SpecSegment, registryDir string) error {
	args := m.Called(ctx, manifest, segments, registryDir)
	return args.Error(0)
}

func (m *mockSpecRepo) Load(ctx context.Context, specID string, registryDir string) (*domain.SpecManifest, []domain.SpecSegment, error) {
	args := m.Called(ctx, specID, registryDir)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	return args.Get(0).(*domain.SpecManifest), args.Get(1).([]domain.SpecSegment), args.Error(2)
}

func (m *mockSpecRepo) List(ctx context.Context, registryDir string) ([]string, error) {
	args := m.Called(ctx, registryDir)
	return args.Get(0).([]string), args.Error(1)
}

func (m *mockSpecRepo) Delete(ctx context.Context, specID string, registryDir string) error {
	args := m.Called(ctx, specID, registryDir)
	return args.Error(0)
}

func (m *mockSpecRepo) Update(ctx context.Context, specID string, manifest *domain.SpecManifest, segments []domain.SpecSegment, registryDir string) error {
	args := m.Called(ctx, specID, manifest, segments, registryDir)
	return args.Error(0)
}

func TestNewContextBuilder(t *testing.T) {
	t.Run("creates builder with valid config", func(t *testing.T) {
		mockCatRepo := &mockCategoryRepo{}
		mockAggRepo := &mockAggregationRepo{}
		tokenCounter := analysis.NewTiktokenCounter()
		logger := zerolog.Nop()

		builder, err := NewContextBuilder(ContextBuilderConfig{
			CategoryRepo: mockCatRepo,
			AggRepo:      mockAggRepo,
			TokenCounter: tokenCounter,
			Logger:       logger,
			BaseDir:      "/tmp/test",
		})

		require.NoError(t, err)
		assert.NotNil(t, builder)
	})

	t.Run("returns error when category repo missing", func(t *testing.T) {
		mockAggRepo := &mockAggregationRepo{}
		tokenCounter := analysis.NewTiktokenCounter()
		logger := zerolog.Nop()

		_, err := NewContextBuilder(ContextBuilderConfig{
			AggRepo:      mockAggRepo,
			TokenCounter: tokenCounter,
			Logger:       logger,
			BaseDir:      "/tmp/test",
		})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "category repository")
	})

	t.Run("returns error when aggregation repo missing", func(t *testing.T) {
		mockCatRepo := &mockCategoryRepo{}
		tokenCounter := analysis.NewTiktokenCounter()
		logger := zerolog.Nop()

		_, err := NewContextBuilder(ContextBuilderConfig{
			CategoryRepo: mockCatRepo,
			TokenCounter: tokenCounter,
			Logger:       logger,
			BaseDir:      "/tmp/test",
		})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "aggregation repository")
	})

	t.Run("returns error when token counter missing", func(t *testing.T) {
		mockCatRepo := &mockCategoryRepo{}
		mockAggRepo := &mockAggregationRepo{}
		logger := zerolog.Nop()

		_, err := NewContextBuilder(ContextBuilderConfig{
			CategoryRepo: mockCatRepo,
			AggRepo:      mockAggRepo,
			Logger:       logger,
			BaseDir:      "/tmp/test",
		})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "token counter")
	})

	t.Run("returns error when base dir missing", func(t *testing.T) {
		mockCatRepo := &mockCategoryRepo{}
		mockAggRepo := &mockAggregationRepo{}
		tokenCounter := analysis.NewTiktokenCounter()
		logger := zerolog.Nop()

		_, err := NewContextBuilder(ContextBuilderConfig{
			CategoryRepo: mockCatRepo,
			AggRepo:      mockAggRepo,
			TokenCounter: tokenCounter,
			Logger:       logger,
		})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "base directory")
	})
}

func TestBuildTargetedContext(t *testing.T) {
	t.Run("builds context with aggregated and categorized segments", func(t *testing.T) {
		mockCatRepo := &mockCategoryRepo{}
		mockAggRepo := &mockAggregationRepo{}
		tokenCounter := analysis.NewTiktokenCounter()
		logger := zerolog.Nop()

		// Setup mocks
		mockAggRepo.On("LoadSummary", mock.Anything, mock.Anything).Return(&domain.AggregatedSummary{
			Clusters: []domain.AggregatedCluster{
				{
					ID:       "cluster-1",
					Label:    "Authentication patterns",
					Keywords: []string{"auth", "login", "jwt"},
					Synopsis: "Authentication and authorization patterns",
					RepresentativePoints: []string{
						"Use JWT for authentication",
						"Validate tokens on every request",
					},
					ChunkIDs: []int{1, 3, 7, 12, 15},
				},
				{
					ID:       "cluster-2",
					Label:    "Error handling",
					Keywords: []string{"error", "exception", "handling"},
					Synopsis: "Error handling best practices",
					RepresentativePoints: []string{
						"Always wrap errors with context",
					},
					ChunkIDs: []int{2, 5, 9},
				},
			},
		}, nil)

		mockCatRepo.On("LoadManifest", mock.Anything, mock.Anything).Return(&domain.CategoryManifest{
			Categories: []domain.CategoryManifestEntry{
				{
					ID:          "authentication",
					Title:       "Authentication",
					Description: "Authentication patterns",
					Group:       "security",
					KeyConcepts: []string{"auth", "jwt", "token"},
					RulePath:    "authentication.md",
				},
			},
		}, nil)

		mockCatRepo.On("LoadRule", mock.Anything, mock.Anything).Return(&domain.CategorizedRule{
			CategoryDefinition: domain.CategoryDefinition{
				ID:          "authentication",
				Title:       "Authentication",
				Description: "Authentication patterns",
				Group:       "security",
				KeyConcepts: []string{"auth", "jwt", "token"},
			},
			RuleContent: "# Authentication Rule\n\nAlways use JWT tokens.",
			RulePath:    "authentication.md",
		}, nil)

		builder, err := NewContextBuilder(ContextBuilderConfig{
			CategoryRepo: mockCatRepo,
			AggRepo:      mockAggRepo,
			TokenCounter: tokenCounter,
			Logger:       logger,
			BaseDir:      "/tmp/test",
		})
		require.NoError(t, err)

		ctx := context.Background()
		opts := TargetedOpts{
			RunID:              "test-run",
			Request:            "How should I implement authentication using JWT tokens?",
			MaxAggregatedSegs:  2,
			MaxCategorizedSegs: 1,
			TokenBudget:        50000,
		}

		result, err := builder.BuildTargetedContext(ctx, opts)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "test-run", result.RunID)
		assert.Equal(t, opts.Request, result.Request)
		assert.Len(t, result.AggregatedSegments, 2)
		assert.Len(t, result.CategorizedSegments, 1)
		assert.NotEmpty(t, result.PrimaryCategoryID)
	})

	t.Run("handles missing artifacts gracefully", func(t *testing.T) {
		mockCatRepo := &mockCategoryRepo{}
		mockAggRepo := &mockAggregationRepo{}
		tokenCounter := analysis.NewTiktokenCounter()
		logger := zerolog.Nop()

		// Setup mocks to return errors
		mockAggRepo.On("LoadSummary", mock.Anything, mock.Anything).Return(nil, assert.AnError)
		mockCatRepo.On("LoadManifest", mock.Anything, mock.Anything).Return(nil, assert.AnError)

		builder, err := NewContextBuilder(ContextBuilderConfig{
			CategoryRepo: mockCatRepo,
			AggRepo:      mockAggRepo,
			TokenCounter: tokenCounter,
			Logger:       logger,
			BaseDir:      "/tmp/test",
		})
		require.NoError(t, err)

		ctx := context.Background()
		opts := TargetedOpts{
			RunID:   "test-run",
			Request: "Test request",
		}

		result, err := builder.BuildTargetedContext(ctx, opts)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, result.MissingArtifacts, "aggregation")
		assert.Contains(t, result.MissingArtifacts, "categorized")
	})
}

func TestTokenizeRequest(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]int
	}{
		{
			name:  "simple text",
			input: "hello world",
			expected: map[string]int{
				"hello": 1,
				"world": 1,
			},
		},
		{
			name:  "with punctuation",
			input: "Hello, world! How are you?",
			expected: map[string]int{
				"hello": 1,
				"world": 1,
				"how":   1,
				"are":   1,
				"you":   1,
			},
		},
		{
			name:  "repeated words",
			input: "test test test",
			expected: map[string]int{
				"test": 3,
			},
		},
		{
			name:     "short words filtered",
			input:    "a an in on",
			expected: map[string]int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tokenizeRequest(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestComputeRelevanceScore(t *testing.T) {
	tests := []struct {
		name          string
		content       string
		requestTokens map[string]int
		minScore      float64
	}{
		{
			name:    "exact match",
			content: "authentication jwt token security",
			requestTokens: map[string]int{
				"authentication": 1,
				"jwt":            1,
				"token":          1,
			},
			minScore: 0.99,
		},
		{
			name:    "partial match",
			content: "authentication patterns for web applications",
			requestTokens: map[string]int{
				"authentication": 1,
				"jwt":            1,
				"token":          1,
			},
			minScore: 0.3,
		},
		{
			name:    "no match",
			content: "error handling patterns",
			requestTokens: map[string]int{
				"authentication": 1,
				"jwt":            1,
			},
			minScore: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := computeRelevanceScore(tt.content, tt.requestTokens)
			assert.GreaterOrEqual(t, score, tt.minScore)
		})
	}
}

func TestSelectTopSegments(t *testing.T) {
	segments := []ContextSegment{
		{Identifier: "seg1", RelevanceScore: 0.9},
		{Identifier: "seg2", RelevanceScore: 0.5},
		{Identifier: "seg3", RelevanceScore: 0.8},
		{Identifier: "seg4", RelevanceScore: 0.3},
	}

	t.Run("selects top N segments", func(t *testing.T) {
		result := selectTopSegments(segments, 2)

		assert.Len(t, result, 2)
		assert.Equal(t, "seg1", result[0].Identifier)
		assert.Equal(t, "seg3", result[1].Identifier)
	})

	t.Run("returns all segments when limit exceeds count", func(t *testing.T) {
		result := selectTopSegments(segments, 10)

		assert.Len(t, result, 4)
	})

	t.Run("handles empty segments", func(t *testing.T) {
		result := selectTopSegments([]ContextSegment{}, 5)

		assert.Empty(t, result)
	})
}
