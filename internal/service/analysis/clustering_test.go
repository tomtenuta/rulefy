package analysis

import (
	"context"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDefaultClusteringService(t *testing.T) {
	t.Parallel()

	service := NewDefaultClusteringService()
	require.NotNil(t, service)
}

func TestJaccardSimilarity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		setA     map[string]struct{}
		setB     map[string]struct{}
		expected float64
	}{
		{
			name:     "identical sets",
			setA:     makeSet("auth", "security", "token"),
			setB:     makeSet("auth", "security", "token"),
			expected: 1.0,
		},
		{
			name:     "no overlap",
			setA:     makeSet("auth", "security"),
			setB:     makeSet("database", "query"),
			expected: 0.0,
		},
		{
			name:     "partial overlap",
			setA:     makeSet("auth", "security", "token"),
			setB:     makeSet("auth", "token", "validation"),
			expected: 0.5, // intersection: 2, union: 4
		},
		{
			name:     "empty sets",
			setA:     makeSet(),
			setB:     makeSet(),
			expected: 1.0,
		},
		{
			name:     "one empty set",
			setA:     makeSet("auth"),
			setB:     makeSet(),
			expected: 0.0,
		},
		{
			name:     "subset relationship",
			setA:     makeSet("auth", "security"),
			setB:     makeSet("auth", "security", "token", "validation"),
			expected: 0.5, // intersection: 2, union: 4
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := jaccardSimilarity(tt.setA, tt.setB)
			assert.InDelta(t, tt.expected, result, 0.01)
		})
	}
}

func TestClusteringService_ClusterChunks_Empty(t *testing.T) {
	t.Parallel()

	service := NewDefaultClusteringService()
	ctx := context.Background()
	opts := ClusterOptions{SimilarityThreshold: 0.3}

	clusters, err := service.ClusterChunks(ctx, []*domain.ChunkInsight{}, opts)
	require.NoError(t, err)
	assert.Empty(t, clusters)
}

func TestClusteringService_ClusterChunks_SingleChunk(t *testing.T) {
	t.Parallel()

	service := NewDefaultClusteringService()
	ctx := context.Background()
	opts := ClusterOptions{SimilarityThreshold: 0.3}

	insights := []*domain.ChunkInsight{
		createTestInsight(0, "auth.md", []string{"authentication", "security"}, "Auth summary", []string{"Auth bullet"}),
	}

	clusters, err := service.ClusterChunks(ctx, insights, opts)
	require.NoError(t, err)
	require.Len(t, clusters, 1)

	assert.Equal(t, "cluster-1", clusters[0].ID)
	assert.Len(t, clusters[0].ChunkIDs, 1)
	assert.Contains(t, clusters[0].Keywords, "authentication")
}

func TestClusteringService_ClusterChunks_SimilarChunks(t *testing.T) {
	t.Parallel()

	service := NewDefaultClusteringService()
	ctx := context.Background()
	opts := ClusterOptions{SimilarityThreshold: 0.3}

	insights := []*domain.ChunkInsight{
		createTestInsight(0, "auth1.md", []string{"authentication", "security", "token"}, "Auth 1", []string{"Bullet 1"}),
		createTestInsight(1, "auth2.md", []string{"authentication", "security", "validation"}, "Auth 2", []string{"Bullet 2"}),
		createTestInsight(2, "auth3.md", []string{"authentication", "token", "jwt"}, "Auth 3", []string{"Bullet 3"}),
	}

	clusters, err := service.ClusterChunks(ctx, insights, opts)
	require.NoError(t, err)

	// All should cluster together (high similarity)
	assert.Len(t, clusters, 1)
	assert.Len(t, clusters[0].ChunkIDs, 3)
}

func TestClusteringService_ClusterChunks_DissimilarChunks(t *testing.T) {
	t.Parallel()

	service := NewDefaultClusteringService()
	ctx := context.Background()
	opts := ClusterOptions{SimilarityThreshold: 0.3}

	insights := []*domain.ChunkInsight{
		createTestInsight(0, "auth.md", []string{"authentication", "security", "token"}, "Auth", []string{"Auth bullet"}),
		createTestInsight(1, "db.md", []string{"database", "query", "schema"}, "DB", []string{"DB bullet"}),
		createTestInsight(2, "ui.md", []string{"interface", "component", "design"}, "UI", []string{"UI bullet"}),
	}

	clusters, err := service.ClusterChunks(ctx, insights, opts)
	require.NoError(t, err)

	// Should create separate clusters (no similarity)
	assert.Len(t, clusters, 3)
}

func TestClusteringService_ClusterChunks_MixedSimilarity(t *testing.T) {
	t.Parallel()

	service := NewDefaultClusteringService()
	ctx := context.Background()
	opts := ClusterOptions{SimilarityThreshold: 0.3} // Lower threshold to ensure clustering

	insights := []*domain.ChunkInsight{
		// Auth cluster
		createTestInsight(0, "auth1.md", []string{"authentication", "security", "token", "jwt"}, "Auth 1", []string{"B1"}),
		createTestInsight(1, "auth2.md", []string{"authentication", "security", "validation", "token"}, "Auth 2", []string{"B2"}),
		// DB cluster
		createTestInsight(2, "db1.md", []string{"database", "query", "schema", "table"}, "DB 1", []string{"B3"}),
		createTestInsight(3, "db2.md", []string{"database", "query", "index", "performance"}, "DB 2", []string{"B4"}),
		// Isolated
		createTestInsight(4, "other.md", []string{"testing", "coverage", "unit"}, "Other", []string{"B5"}),
	}

	clusters, err := service.ClusterChunks(ctx, insights, opts)
	require.NoError(t, err)

	// Should create 3-4 clusters depending on exact similarity scores
	assert.GreaterOrEqual(t, len(clusters), 3)
	assert.LessOrEqual(t, len(clusters), 4)

	// Verify all chunks are clustered
	totalChunks := 0
	for _, cluster := range clusters {
		totalChunks += len(cluster.ChunkIDs)
	}
	assert.Equal(t, 5, totalChunks)
}

func TestClusteringService_ClusterChunks_MaxClusterSize(t *testing.T) {
	t.Parallel()

	service := NewDefaultClusteringService()
	ctx := context.Background()
	opts := ClusterOptions{
		SimilarityThreshold: 0.3,
		MaxClusterSize:      2,
	}

	// Create 4 similar chunks
	insights := []*domain.ChunkInsight{
		createTestInsight(0, "f1.md", []string{"auth", "security"}, "S1", []string{"B1"}),
		createTestInsight(1, "f2.md", []string{"auth", "security"}, "S2", []string{"B2"}),
		createTestInsight(2, "f3.md", []string{"auth", "security"}, "S3", []string{"B3"}),
		createTestInsight(3, "f4.md", []string{"auth", "security"}, "S4", []string{"B4"}),
	}

	clusters, err := service.ClusterChunks(ctx, insights, opts)
	require.NoError(t, err)

	// Should create 2 clusters (max 2 per cluster)
	assert.Len(t, clusters, 2)

	for _, cluster := range clusters {
		assert.LessOrEqual(t, len(cluster.ChunkIDs), 2)
	}
}

func TestClusteringService_ClusterChunks_DefaultThreshold(t *testing.T) {
	t.Parallel()

	service := NewDefaultClusteringService()
	ctx := context.Background()
	opts := ClusterOptions{} // No threshold specified

	insights := []*domain.ChunkInsight{
		createTestInsight(0, "f1.md", []string{"auth"}, "S1", []string{"B1"}),
	}

	clusters, err := service.ClusterChunks(ctx, insights, opts)
	require.NoError(t, err)
	assert.NotEmpty(t, clusters)
}

func TestClusteringService_ClusterChunks_InvalidThreshold(t *testing.T) {
	t.Parallel()

	service := NewDefaultClusteringService()
	ctx := context.Background()

	tests := []struct {
		name      string
		threshold float64
	}{
		{"negative", -0.1},
		{"greater than 1", 1.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			opts := ClusterOptions{SimilarityThreshold: tt.threshold}
			insights := []*domain.ChunkInsight{
				createTestInsight(0, "f.md", []string{"auth"}, "S", []string{"B"}),
			}

			_, err := service.ClusterChunks(ctx, insights, opts)
			require.Error(t, err)
		})
	}
}

func TestClusteringService_ClusterChunks_ContextCancellation(t *testing.T) {
	t.Parallel()

	service := NewDefaultClusteringService()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	opts := ClusterOptions{SimilarityThreshold: 0.3}
	insights := []*domain.ChunkInsight{
		createTestInsight(0, "f.md", []string{"auth"}, "S", []string{"B"}),
	}

	_, err := service.ClusterChunks(ctx, insights, opts)
	require.Error(t, err)
}

func TestClusterBuilder_Build(t *testing.T) {
	t.Parallel()

	builder := newClusterBuilder(1)
	insight1 := createTestInsight(0, "f1.md", []string{"auth", "security"}, "Summary 1", []string{"Bullet 1", "Bullet 2"})
	insight2 := createTestInsight(1, "f2.md", []string{"auth", "token"}, "Summary 2", []string{"Bullet 3"})

	builder.addChunk(insight1)
	builder.addChunk(insight2)

	cluster := builder.build()

	assert.Equal(t, "cluster-1", cluster.ID)
	assert.Len(t, cluster.ChunkIDs, 2)
	assert.Equal(t, []int{0, 1}, cluster.ChunkIDs)
	assert.NotEmpty(t, cluster.Label)
	assert.NotEmpty(t, cluster.Keywords)
	assert.Equal(t, "Summary 1", cluster.Synopsis)
	assert.Len(t, cluster.RepresentativePoints, 3)
	assert.Len(t, cluster.Sources, 2)
}

func TestClusterBuilder_GetTopKeywords(t *testing.T) {
	t.Parallel()

	builder := newClusterBuilder(1)

	// Add insights with varying keyword frequencies
	builder.addChunk(createTestInsight(0, "f1.md", []string{"auth", "security", "token"}, "S", []string{"B"}))
	builder.addChunk(createTestInsight(1, "f2.md", []string{"auth", "security"}, "S", []string{"B"}))
	builder.addChunk(createTestInsight(2, "f3.md", []string{"auth"}, "S", []string{"B"}))

	keywords := builder.getTopKeywords(5)

	// "auth" appears 3 times, "security" 2 times, "token" 1 time
	assert.Equal(t, "auth", keywords[0])
	assert.Equal(t, "security", keywords[1])
	assert.Equal(t, "token", keywords[2])
}

func TestClusterBuilder_CreateLabel(t *testing.T) {
	t.Parallel()

	builder := newClusterBuilder(1)
	// Use keywords that will sort alphabetically for predictable results
	builder.addChunk(createTestInsight(0, "f.md", []string{"alpha", "bravo", "charlie", "delta"}, "S", []string{"B"}))

	keywords := builder.getTopKeywords(5)
	label := builder.createLabel(keywords)

	// Should capitalize and use top 3 (alphabetically sorted since same frequency)
	assert.Contains(t, label, "Alpha")
	assert.Contains(t, label, "Bravo")
	assert.Contains(t, label, "Charlie")
	assert.NotContains(t, label, "Delta") // 4th keyword not included
	assert.Contains(t, label, " / ") // Check separator
}

func TestCapitalizeFirst(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "Hello"},
		{"HELLO", "HELLO"},
		{"h", "H"},
		{"", ""},
		{"test-word", "Test-word"},
		{"123abc", "123abc"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			result := capitalizeFirst(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Benchmark clustering performance
func BenchmarkClusteringService_Small(b *testing.B) {
	service := NewDefaultClusteringService()
	ctx := context.Background()
	opts := ClusterOptions{SimilarityThreshold: 0.3}

	insights := make([]*domain.ChunkInsight, 10)
	for i := 0; i < 10; i++ {
		insights[i] = createTestInsight(i, "file.md", []string{"auth", "security"}, "Summary", []string{"Bullet"})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.ClusterChunks(ctx, insights, opts)
	}
}

func BenchmarkClusteringService_Medium(b *testing.B) {
	service := NewDefaultClusteringService()
	ctx := context.Background()
	opts := ClusterOptions{SimilarityThreshold: 0.3}

	insights := make([]*domain.ChunkInsight, 100)
	for i := 0; i < 100; i++ {
		keywords := []string{"auth", "security", "token", "validation"}
		if i%2 == 0 {
			keywords = []string{"database", "query", "schema", "table"}
		}
		insights[i] = createTestInsight(i, "file.md", keywords, "Summary", []string{"Bullet"})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.ClusterChunks(ctx, insights, opts)
	}
}

func BenchmarkJaccardSimilarity(b *testing.B) {
	setA := makeSet("auth", "security", "token", "validation", "jwt")
	setB := makeSet("auth", "security", "session", "cookie", "csrf")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = jaccardSimilarity(setA, setB)
	}
}

// Helper functions

func createTestInsight(chunkID int, sourceFile string, keywords []string, summary string, bulletPoints []string) *domain.ChunkInsight {
	return &domain.ChunkInsight{
		ChunkID:      chunkID,
		SourceFile:   sourceFile,
		Summary:      summary,
		BulletPoints: bulletPoints,
		Keywords:     keywords,
		ModifiedAt:   time.Now(),
	}
}

func makeSet(items ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		set[item] = struct{}{}
	}
	return set
}
