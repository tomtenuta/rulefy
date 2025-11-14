package aggregation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/service/analysis"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Mock implementations for testing
type mockClusterer struct {
	clusters []*domain.AggregatedCluster
	err      error
}

func (m *mockClusterer) ClusterChunks(_ context.Context, _ []*domain.ChunkInsight, _ analysis.ClusterOptions) ([]*domain.AggregatedCluster, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.clusters, nil
}

type mockConflictDetector struct {
	conflicts []*domain.ConflictInsight
	err       error
}

func (m *mockConflictDetector) DetectFromText(_ context.Context, _ string, _ []*domain.AggregatedCluster) ([]*domain.ConflictInsight, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.conflicts, nil
}

func (m *mockConflictDetector) DetectFromTags(_ context.Context, _ []*domain.AggregatedCluster) ([]*domain.ConflictInsight, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.conflicts, nil
}

func (m *mockConflictDetector) MergeConflicts(conflicts1, conflicts2 []*domain.ConflictInsight) []*domain.ConflictInsight {
	return append(conflicts1, conflicts2...)
}

type mockExampleCollector struct {
	examples []*domain.PreservedExample
	err      error
}

func (m *mockExampleCollector) CollectExamples(_ context.Context, _ []*domain.AggregatedCluster) ([]*domain.PreservedExample, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.examples, nil
}

type mockMarkdownBuilder struct {
	markdown string
	err      error
}

func (m *mockMarkdownBuilder) BuildHybridMarkdown(
	_ context.Context,
	_ string,
	_ []*domain.AggregatedCluster,
	_ []*domain.ConflictInsight,
	_ []*domain.PreservedExample,
	_ bool,
) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	return m.markdown, nil
}

func TestNewDefaultAggregator(t *testing.T) {
	t.Parallel()

	clusterer := &mockClusterer{}
	detector := &mockConflictDetector{}
	collector := &mockExampleCollector{}
	builder := &mockMarkdownBuilder{}

	aggregator := NewDefaultAggregator(clusterer, detector, collector, builder)

	assert.NotNil(t, aggregator)
	assert.Equal(t, clusterer, aggregator.clusterer)
	assert.Equal(t, detector, aggregator.conflictDetector)
	assert.Equal(t, collector, aggregator.exampleCollector)
	assert.Equal(t, builder, aggregator.markdownBuilder)
}

func TestShouldAggregate(t *testing.T) {
	t.Parallel()

	aggregator := NewDefaultAggregator(
		&mockClusterer{},
		&mockConflictDetector{},
		&mockExampleCollector{},
		&mockMarkdownBuilder{},
	)

	tests := []struct {
		name           string
		insights       []*domain.ChunkInsight
		threshold      int
		expectedResult bool
	}{
		{
			name:           "Empty insights",
			insights:       []*domain.ChunkInsight{},
			threshold:      5,
			expectedResult: false,
		},
		{
			name:           "Below threshold",
			insights:       createTestInsights(3),
			threshold:      5,
			expectedResult: false,
		},
		{
			name:           "Equal to threshold",
			insights:       createTestInsights(5),
			threshold:      5,
			expectedResult: true,
		},
		{
			name:           "Above threshold",
			insights:       createTestInsights(10),
			threshold:      5,
			expectedResult: true,
		},
		{
			name:           "Zero threshold",
			insights:       createTestInsights(1),
			threshold:      0,
			expectedResult: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			opts := AggregateOptions{
				ChunkThreshold: tt.threshold,
			}

			result := aggregator.ShouldAggregate(context.Background(), tt.insights, opts)
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}

func TestShouldAggregate_CancelledContext(t *testing.T) {
	t.Parallel()

	aggregator := NewDefaultAggregator(
		&mockClusterer{},
		&mockConflictDetector{},
		&mockExampleCollector{},
		&mockMarkdownBuilder{},
	)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	opts := AggregateOptions{ChunkThreshold: 5}
	result := aggregator.ShouldAggregate(ctx, createTestInsights(10), opts)

	assert.False(t, result)
}

func TestAggregateInsights_Success(t *testing.T) {
	t.Parallel()

	mockClusters := []*domain.AggregatedCluster{
		createTestCluster("cluster-1", []int{1, 2}),
		createTestCluster("cluster-2", []int{3, 4}),
	}

	mockConflicts := []*domain.ConflictInsight{
		{ID: "conflict-1", Description: "Test conflict", ChunkIDs: []int{1, 2}, Severity: "medium"},
	}

	mockExamples := []*domain.PreservedExample{
		{ID: "example-1", Title: "Test Example", ChunkID: 1},
	}

	aggregator := NewDefaultAggregator(
		&mockClusterer{clusters: mockClusters},
		&mockConflictDetector{conflicts: mockConflicts},
		&mockExampleCollector{examples: mockExamples},
		&mockMarkdownBuilder{markdown: "# Test Markdown"},
	)

	insights := createTestInsights(4)
	opts := AggregateOptions{
		ChunkThreshold:    2,
		PreserveExamples:  true,
		ConflictDetection: true,
		ClusterSimilarity: 0.3,
		IncludeRawSources: true,
	}

	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

	require.NoError(t, err)
	assert.NotNil(t, summary)
	assert.Equal(t, "# Test Markdown", summary.SummaryMarkdown)
	assert.Len(t, summary.Clusters, 2)
	assert.Len(t, summary.Conflicts, 1)
	assert.Len(t, summary.Examples, 1)
	assert.Equal(t, 4, summary.Stats.TotalChunks)
	assert.Equal(t, 2, summary.Stats.TotalClusters)
	assert.Equal(t, 1, summary.Stats.ConflictCount)
	assert.False(t, summary.GeneratedAt.IsZero())
}

func TestAggregateInsights_NoInsights(t *testing.T) {
	t.Parallel()

	aggregator := NewDefaultAggregator(
		&mockClusterer{},
		&mockConflictDetector{},
		&mockExampleCollector{},
		&mockMarkdownBuilder{},
	)

	opts := AggregateOptions{}
	summary, err := aggregator.AggregateInsights(context.Background(), []*domain.ChunkInsight{}, opts)

	assert.Error(t, err)
	assert.Nil(t, summary)
	assert.Contains(t, err.Error(), "no insights to aggregate")
}

func TestAggregateInsights_ClusteringError(t *testing.T) {
	t.Parallel()

	aggregator := NewDefaultAggregator(
		&mockClusterer{err: errors.New("clustering failed")},
		&mockConflictDetector{},
		&mockExampleCollector{},
		&mockMarkdownBuilder{},
	)

	insights := createTestInsights(3)
	opts := AggregateOptions{}

	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

	assert.Error(t, err)
	assert.Nil(t, summary)
	assert.Contains(t, err.Error(), "clustering failed")
}

func TestAggregateInsights_NoClustersProduced(t *testing.T) {
	t.Parallel()

	aggregator := NewDefaultAggregator(
		&mockClusterer{clusters: []*domain.AggregatedCluster{}},
		&mockConflictDetector{},
		&mockExampleCollector{},
		&mockMarkdownBuilder{},
	)

	insights := createTestInsights(3)
	opts := AggregateOptions{}

	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

	assert.Error(t, err)
	assert.Nil(t, summary)
	assert.Contains(t, err.Error(), "clustering produced no clusters")
}

func TestAggregateInsights_ConflictDetectionError(t *testing.T) {
	t.Parallel()

	mockClusters := []*domain.AggregatedCluster{
		createTestCluster("cluster-1", []int{1, 2}),
	}

	aggregator := NewDefaultAggregator(
		&mockClusterer{clusters: mockClusters},
		&mockConflictDetector{err: errors.New("conflict detection failed")},
		&mockExampleCollector{},
		&mockMarkdownBuilder{},
	)

	insights := createTestInsights(3)
	opts := AggregateOptions{ConflictDetection: true}

	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

	assert.Error(t, err)
	assert.Nil(t, summary)
	assert.Contains(t, err.Error(), "conflict detection failed")
}

func TestAggregateInsights_ExampleCollectionError(t *testing.T) {
	t.Parallel()

	mockClusters := []*domain.AggregatedCluster{
		createTestCluster("cluster-1", []int{1, 2}),
	}

	aggregator := NewDefaultAggregator(
		&mockClusterer{clusters: mockClusters},
		&mockConflictDetector{},
		&mockExampleCollector{err: errors.New("example collection failed")},
		&mockMarkdownBuilder{},
	)

	insights := createTestInsights(3)
	opts := AggregateOptions{PreserveExamples: true}

	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

	assert.Error(t, err)
	assert.Nil(t, summary)
	assert.Contains(t, err.Error(), "example collection failed")
}

func TestAggregateInsights_MarkdownBuildingError(t *testing.T) {
	t.Parallel()

	mockClusters := []*domain.AggregatedCluster{
		createTestCluster("cluster-1", []int{1, 2}),
	}

	aggregator := NewDefaultAggregator(
		&mockClusterer{clusters: mockClusters},
		&mockConflictDetector{},
		&mockExampleCollector{},
		&mockMarkdownBuilder{err: errors.New("markdown building failed")},
	)

	insights := createTestInsights(3)
	opts := AggregateOptions{}

	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

	assert.Error(t, err)
	assert.Nil(t, summary)
	assert.Contains(t, err.Error(), "markdown building failed")
}

func TestAggregateInsights_WithoutConflictDetection(t *testing.T) {
	t.Parallel()

	mockClusters := []*domain.AggregatedCluster{
		createTestCluster("cluster-1", []int{1, 2}),
	}

	aggregator := NewDefaultAggregator(
		&mockClusterer{clusters: mockClusters},
		&mockConflictDetector{conflicts: []*domain.ConflictInsight{{ID: "conflict-1", Description: "Test", ChunkIDs: []int{1, 2}, Severity: "medium"}}},
		&mockExampleCollector{},
		&mockMarkdownBuilder{markdown: "# Test"},
	)

	insights := createTestInsights(3)
	opts := AggregateOptions{ConflictDetection: false}

	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

	require.NoError(t, err)
	assert.NotNil(t, summary)
	assert.Len(t, summary.Conflicts, 0)
}

func TestAggregateInsights_WithoutExamples(t *testing.T) {
	t.Parallel()

	mockClusters := []*domain.AggregatedCluster{
		createTestCluster("cluster-1", []int{1, 2}),
	}

	aggregator := NewDefaultAggregator(
		&mockClusterer{clusters: mockClusters},
		&mockConflictDetector{},
		&mockExampleCollector{examples: []*domain.PreservedExample{{ID: "example-1", Title: "Test", ChunkID: 1}}},
		&mockMarkdownBuilder{markdown: "# Test"},
	)

	insights := createTestInsights(3)
	opts := AggregateOptions{PreserveExamples: false}

	summary, err := aggregator.AggregateInsights(context.Background(), insights, opts)

	require.NoError(t, err)
	assert.NotNil(t, summary)
	assert.Len(t, summary.Examples, 0)
}

func TestAggregateInsights_CancelledContext(t *testing.T) {
	t.Parallel()

	aggregator := NewDefaultAggregator(
		&mockClusterer{},
		&mockConflictDetector{},
		&mockExampleCollector{},
		&mockMarkdownBuilder{},
	)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	insights := createTestInsights(3)
	opts := AggregateOptions{}

	summary, err := aggregator.AggregateInsights(ctx, insights, opts)

	assert.Error(t, err)
	assert.Nil(t, summary)
}

func TestCalculateStats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name              string
		clusters          []*domain.AggregatedCluster
		conflicts         []*domain.ConflictInsight
		expectedChunks    int
		expectedClusters  int
		expectedSources   int
		expectedCritical  int
		expectedConflicts int
	}{
		{
			name:              "Empty clusters",
			clusters:          []*domain.AggregatedCluster{},
			conflicts:         []*domain.ConflictInsight{},
			expectedChunks:    0,
			expectedClusters:  0,
			expectedSources:   0,
			expectedCritical:  0,
			expectedConflicts: 0,
		},
		{
			name: "Single cluster",
			clusters: []*domain.AggregatedCluster{
				createTestCluster("cluster-1", []int{1, 2, 3}),
			},
			conflicts:         []*domain.ConflictInsight{},
			expectedChunks:    3,
			expectedClusters:  1,
			expectedSources:   3,
			expectedCritical:  0,
			expectedConflicts: 0,
		},
		{
			name: "Multiple clusters with duplicates",
			clusters: []*domain.AggregatedCluster{
				createTestCluster("cluster-1", []int{1, 2}),
				createTestCluster("cluster-2", []int{2, 3}),
			},
			conflicts:         []*domain.ConflictInsight{{ID: "c1", Description: "Test", ChunkIDs: []int{1, 2}, Severity: "medium"}},
			expectedChunks:    3, // 1, 2, 3 (deduplicated)
			expectedClusters:  2,
			expectedSources:   4,
			expectedCritical:  0,
			expectedConflicts: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			stats := calculateStats(tt.clusters, tt.conflicts)

			assert.Equal(t, tt.expectedChunks, stats.TotalChunks)
			assert.Equal(t, tt.expectedClusters, stats.TotalClusters)
			assert.Equal(t, tt.expectedSources, stats.RawSourceCount)
			assert.Equal(t, tt.expectedConflicts, stats.ConflictCount)
		})
	}
}

// Helper functions

func createTestInsights(count int) []*domain.ChunkInsight {
	insights := make([]*domain.ChunkInsight, count)
	for i := 0; i < count; i++ {
		insights[i] = &domain.ChunkInsight{
			ChunkID:      i + 1,
			SourceFile:   "test.go",
			Summary:      "Test summary",
			BulletPoints: []string{"Point 1", "Point 2"},
			Keywords:     []string{"test", "keyword"},
			ModifiedAt:   time.Now(),
		}
	}
	return insights
}

func createTestCluster(id string, chunkIDs []int) *domain.AggregatedCluster {
	sources := make([]domain.SourceExcerpt, len(chunkIDs))
	for i, chunkID := range chunkIDs {
		sources[i] = domain.SourceExcerpt{
			ChunkID: chunkID,
			File:    "test.go",
			Content: "Test content",
		}
	}

	return &domain.AggregatedCluster{
		ID:       id,
		Label:    "Test Cluster",
		Keywords: []string{"test"},
		ChunkIDs: chunkIDs,
		Synopsis: "Test synopsis",
		RepresentativePoints: []string{"Point 1", "Point 2"},
		HighlightedPoints: []domain.HighlightedPoint{
			{Point: "Test point", Importance: "high", ChunkID: chunkIDs[0]},
		},
		Sources:       sources,
		CriticalCount: 0,
		ConflictCount: 0,
	}
}
