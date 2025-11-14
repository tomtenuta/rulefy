//go:build integration

package aggregation

import (
	"context"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/service/analysis"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAggregationPipeline_EndToEnd verifies the complete aggregation flow.
func TestAggregationPipeline_EndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Create real services (not mocks)
	clusterer := analysis.NewDefaultClusteringService()
	conflictDetector := NewDualSourceDetector()
	exampleCollector := NewCodeExampleCollector()
	markdownBuilder := NewHybridMarkdownBuilder()
	aggregator := NewDefaultAggregator(clusterer, conflictDetector, exampleCollector, markdownBuilder)

	// Create realistic insights
	insights := []*domain.ChunkInsight{
		{
			ChunkID:    1,
			SourceFile: "auth.go",
			Summary:    "Authentication service implementation with JWT tokens",
			BulletPoints: []string{
				"Implements JWT token generation",
				"Validates user credentials",
				"```go\nfunc GenerateToken(user User) string {}\n```",
			},
			Keywords:   []string{"auth", "jwt", "security"},
			ModifiedAt: time.Now(),
		},
		{
			ChunkID:    2,
			SourceFile: "auth_test.go",
			Summary:    "Authentication tests with example usage",
			BulletPoints: []string{
				"Tests token generation",
				"Example: Using the auth service",
			},
			Keywords:   []string{"auth", "test", "jwt"},
			ModifiedAt: time.Now(),
		},
		{
			ChunkID:    3,
			SourceFile: "database.go",
			Summary:    "Database connection pool with security configuration",
			BulletPoints: []string{
				"Manages connection pool",
				"Warning: encryption not enabled by default",
			},
			Keywords:   []string{"database", "security", "connection"},
			ModifiedAt: time.Now(),
		},
		{
			ChunkID:    4,
			SourceFile: "cache.go",
			Summary:    "Redis cache implementation for session storage",
			BulletPoints: []string{
				"Implements Redis client",
				"Handles session caching",
			},
			Keywords:   []string{"cache", "redis", "session"},
			ModifiedAt: time.Now(),
		},
		{
			ChunkID:    5,
			SourceFile: "api.go",
			Summary:    "REST API handlers for authentication endpoints",
			BulletPoints: []string{
				"Handles login requests",
				"Returns JWT tokens",
			},
			Keywords:   []string{"api", "auth", "rest"},
			ModifiedAt: time.Now(),
		},
	}

	opts := AggregateOptions{
		ChunkThreshold:    3,
		PreserveExamples:  true,
		ConflictDetection: true,
		ClusterSimilarity: 0.3,
		IncludeRawSources: true,
	}

	// Run aggregation
	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

	// Verify results
	require.NoError(t, err)
	assert.NotNil(t, summary)

	// Check markdown output
	assert.NotEmpty(t, summary.SummaryMarkdown)
	assert.Contains(t, summary.SummaryMarkdown, "Aggregated Repository Analysis")

	// Check clusters
	assert.Greater(t, len(summary.Clusters), 0, "Should create at least one cluster")
	for _, cluster := range summary.Clusters {
		assert.NotEmpty(t, cluster.ID)
		assert.NotEmpty(t, cluster.Label)
		assert.NotEmpty(t, cluster.Keywords)
		assert.NotEmpty(t, cluster.ChunkIDs)
		assert.NotEmpty(t, cluster.Synopsis)
	}

	// Check statistics
	assert.Equal(t, 5, summary.Stats.TotalChunks)
	assert.Equal(t, len(summary.Clusters), summary.Stats.TotalClusters)
	assert.GreaterOrEqual(t, summary.Stats.RawSourceCount, 1)

	// Check generated timestamp
	assert.False(t, summary.GeneratedAt.IsZero())
	assert.WithinDuration(t, time.Now(), summary.GeneratedAt, 5*time.Second)
}

// TestAggregationPipeline_WithoutConflicts tests aggregation without conflict detection.
func TestAggregationPipeline_WithoutConflicts(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	clusterer := analysis.NewDefaultClusteringService()
	conflictDetector := NewDualSourceDetector()
	exampleCollector := NewCodeExampleCollector()
	markdownBuilder := NewHybridMarkdownBuilder()
	aggregator := NewDefaultAggregator(clusterer, conflictDetector, exampleCollector, markdownBuilder)

	insights := createLargeInsightSet(10)

	opts := AggregateOptions{
		ChunkThreshold:    5,
		PreserveExamples:  false,
		ConflictDetection: false, // Disabled
		ClusterSimilarity: 0.3,
		IncludeRawSources: false,
	}

	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

	require.NoError(t, err)
	assert.NotNil(t, summary)
	assert.Len(t, summary.Conflicts, 0, "Should have no conflicts when detection is disabled")
	assert.NotContains(t, summary.SummaryMarkdown, "⚠️ Conflict Summary")
}

// TestAggregationPipeline_WithoutExamples tests aggregation without example collection.
func TestAggregationPipeline_WithoutExamples(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	clusterer := analysis.NewDefaultClusteringService()
	conflictDetector := NewDualSourceDetector()
	exampleCollector := NewCodeExampleCollector()
	markdownBuilder := NewHybridMarkdownBuilder()
	aggregator := NewDefaultAggregator(clusterer, conflictDetector, exampleCollector, markdownBuilder)

	insights := createLargeInsightSet(8)

	opts := AggregateOptions{
		ChunkThreshold:    5,
		PreserveExamples:  false, // Disabled
		ConflictDetection: true,
		ClusterSimilarity: 0.3,
		IncludeRawSources: false,
	}

	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

	require.NoError(t, err)
	assert.NotNil(t, summary)
	assert.Len(t, summary.Examples, 0, "Should have no examples when collection is disabled")
	assert.NotContains(t, summary.SummaryMarkdown, "💡 Example Snippets")
}

// TestAggregationPipeline_BelowThreshold tests that aggregation respects threshold.
func TestAggregationPipeline_BelowThreshold(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	clusterer := analysis.NewDefaultClusteringService()
	conflictDetector := NewDualSourceDetector()
	exampleCollector := NewCodeExampleCollector()
	markdownBuilder := NewHybridMarkdownBuilder()
	aggregator := NewDefaultAggregator(clusterer, conflictDetector, exampleCollector, markdownBuilder)

	insights := createLargeInsightSet(3)

	opts := AggregateOptions{
		ChunkThreshold:    10, // Higher than insight count
		PreserveExamples:  true,
		ConflictDetection: true,
		ClusterSimilarity: 0.3,
		IncludeRawSources: true,
	}

	// Check if should aggregate
	shouldAggregate := aggregator.ShouldAggregate(context.Background(), insights, opts)
	assert.False(t, shouldAggregate, "Should not aggregate when below threshold")

	// But aggregation should still work if forced
	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)
	require.NoError(t, err)
	assert.NotNil(t, summary)
}

// TestAggregationPipeline_VariousClusterSizes tests clustering with different similarity thresholds.
func TestAggregationPipeline_VariousClusterSizes(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	clusterer := analysis.NewDefaultClusteringService()
	conflictDetector := NewDualSourceDetector()
	exampleCollector := NewCodeExampleCollector()
	markdownBuilder := NewHybridMarkdownBuilder()
	aggregator := NewDefaultAggregator(clusterer, conflictDetector, exampleCollector, markdownBuilder)

	insights := createDiverseInsightSet()

	tests := []struct {
		name              string
		similarity        float64
		expectedMinClusters int
		expectedMaxClusters int
	}{
		{
			name:                "Low similarity (many clusters)",
			similarity:          0.7,
			expectedMinClusters: 8,
			expectedMaxClusters: 10,
		},
		{
			name:                "Medium similarity (moderate clusters)",
			similarity:          0.3,
			expectedMinClusters: 3,
			expectedMaxClusters: 7,
		},
		{
			name:                "High similarity (few clusters)",
			similarity:          0.1,
			expectedMinClusters: 1,
			expectedMaxClusters: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := AggregateOptions{
				ChunkThreshold:    5,
				PreserveExamples:  true,
				ConflictDetection: true,
				ClusterSimilarity: tt.similarity,
				IncludeRawSources: true,
			}

			summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

			require.NoError(t, err)
			assert.NotNil(t, summary)

			clusterCount := len(summary.Clusters)
			assert.GreaterOrEqual(t, clusterCount, tt.expectedMinClusters,
				"Expected at least %d clusters, got %d", tt.expectedMinClusters, clusterCount)
			assert.LessOrEqual(t, clusterCount, tt.expectedMaxClusters,
				"Expected at most %d clusters, got %d", tt.expectedMaxClusters, clusterCount)
		})
	}
}

// Helper functions for integration tests

func createLargeInsightSet(count int) []*domain.ChunkInsight {
	insights := make([]*domain.ChunkInsight, count)
	topics := []struct {
		keywords []string
		file     string
	}{
		{[]string{"auth", "security", "jwt"}, "auth.go"},
		{[]string{"database", "sql", "connection"}, "db.go"},
		{[]string{"cache", "redis", "memory"}, "cache.go"},
		{[]string{"api", "rest", "http"}, "api.go"},
	}

	for i := 0; i < count; i++ {
		topic := topics[i%len(topics)]
		insights[i] = &domain.ChunkInsight{
			ChunkID:    i + 1,
			SourceFile: topic.file,
			Summary:    "Summary for chunk",
			BulletPoints: []string{
				"Point 1",
				"Point 2",
			},
			Keywords:   topic.keywords,
			ModifiedAt: time.Now(),
		}
	}

	return insights
}

func createDiverseInsightSet() []*domain.ChunkInsight {
	return []*domain.ChunkInsight{
		{
			ChunkID:      1,
			SourceFile:   "auth.go",
			Summary:      "Auth implementation",
			BulletPoints: []string{"JWT tokens", "User validation"},
			Keywords:     []string{"auth", "jwt", "security"},
			ModifiedAt:   time.Now(),
		},
		{
			ChunkID:      2,
			SourceFile:   "auth_middleware.go",
			Summary:      "Auth middleware",
			BulletPoints: []string{"Token validation", "Request auth"},
			Keywords:     []string{"auth", "middleware", "security"},
			ModifiedAt:   time.Now(),
		},
		{
			ChunkID:      3,
			SourceFile:   "database.go",
			Summary:      "Database layer",
			BulletPoints: []string{"Connection pool", "Query execution"},
			Keywords:     []string{"database", "sql", "postgres"},
			ModifiedAt:   time.Now(),
		},
		{
			ChunkID:      4,
			SourceFile:   "repository.go",
			Summary:      "Data repository",
			BulletPoints: []string{"CRUD operations", "Transactions"},
			Keywords:     []string{"database", "repository", "crud"},
			ModifiedAt:   time.Now(),
		},
		{
			ChunkID:      5,
			SourceFile:   "cache.go",
			Summary:      "Cache implementation",
			BulletPoints: []string{"Redis client", "Cache operations"},
			Keywords:     []string{"cache", "redis", "memory"},
			ModifiedAt:   time.Now(),
		},
		{
			ChunkID:      6,
			SourceFile:   "session.go",
			Summary:      "Session management",
			BulletPoints: []string{"Session storage", "Cache usage"},
			Keywords:     []string{"session", "cache", "redis"},
			ModifiedAt:   time.Now(),
		},
		{
			ChunkID:      7,
			SourceFile:   "api.go",
			Summary:      "API handlers",
			BulletPoints: []string{"REST endpoints", "HTTP handlers"},
			Keywords:     []string{"api", "rest", "http"},
			ModifiedAt:   time.Now(),
		},
		{
			ChunkID:      8,
			SourceFile:   "routes.go",
			Summary:      "API routing",
			BulletPoints: []string{"Route definitions", "Middleware chain"},
			Keywords:     []string{"api", "routes", "http"},
			ModifiedAt:   time.Now(),
		},
		{
			ChunkID:      9,
			SourceFile:   "logger.go",
			Summary:      "Logging utilities",
			BulletPoints: []string{"Structured logging", "Log levels"},
			Keywords:     []string{"logging", "observability", "monitoring"},
			ModifiedAt:   time.Now(),
		},
		{
			ChunkID:      10,
			SourceFile:   "metrics.go",
			Summary:      "Metrics collection",
			BulletPoints: []string{"Prometheus metrics", "Performance tracking"},
			Keywords:     []string{"metrics", "observability", "prometheus"},
			ModifiedAt:   time.Now(),
		},
	}
}
