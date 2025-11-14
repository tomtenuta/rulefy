package filesystem

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestAggregationRepository_SaveSummary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		summary     *domain.AggregatedSummary
		wantErr     bool
		errContains string
	}{
		{
			name: "valid summary with complete data",
			summary: &domain.AggregatedSummary{
				SummaryMarkdown: "# Aggregated Summary\n\nThis is a test summary.",
				Clusters: []domain.AggregatedCluster{
					{
						ID:       "cluster-1",
						Label:    "Authentication",
						Keywords: []string{"auth", "security"},
						ChunkIDs: []int{1, 2, 3},
						Synopsis: "Authentication patterns",
						RepresentativePoints: []string{
							"Use JWT for stateless auth",
							"Implement OAuth2 for third-party",
						},
						HighlightedPoints: []domain.HighlightedPoint{
							{Point: "JWT best practices", Importance: "high", ChunkID: 1},
						},
						Sources: []domain.SourceExcerpt{
							{ChunkID: 1, File: "auth.go", Content: "JWT implementation"},
							{ChunkID: 2, File: "oauth.go", Content: "OAuth flow"},
							{ChunkID: 3, File: "middleware.go", Content: "Auth middleware"},
						},
					},
				},
				Conflicts: []domain.ConflictInsight{
					{
						ID:          "conflict-1",
						Description: "JWT vs Session storage",
						ChunkIDs:    []int{1, 2},
						Severity:    "medium",
						Resolution:  "Prefer JWT for API, sessions for web",
					},
				},
				Examples: []domain.PreservedExample{
					{
						ID:          "example-1",
						Title:       "JWT Implementation",
						Description: "Complete JWT auth example",
						Code:        "func GenerateJWT() string { ... }",
						ChunkID:     1,
					},
				},
				Stats: domain.AggregationStats{
					TotalChunks:    10,
					TotalClusters:  1,
					RawSourceCount: 5,
					CriticalCount:  2,
					ConflictCount:  1,
				},
				GeneratedAt: time.Now(),
			},
			wantErr: false,
		},
		{
			name: "valid summary with minimal data",
			summary: &domain.AggregatedSummary{
				SummaryMarkdown: "# Simple Summary",
				Clusters: []domain.AggregatedCluster{
					{
						ID:       "cluster-1",
						Label:    "Test",
						Keywords: []string{"test"},
						ChunkIDs: []int{1},
						Synopsis: "Test synopsis",
						Sources: []domain.SourceExcerpt{
							{ChunkID: 1, File: "test.go", Content: "test"},
						},
					},
				},
				Conflicts: []domain.ConflictInsight{},
				Examples:  []domain.PreservedExample{},
				Stats: domain.AggregationStats{
					TotalChunks:   1,
					TotalClusters: 1,
				},
			},
			wantErr: false,
		},
		{
			name: "invalid summary - empty markdown",
			summary: &domain.AggregatedSummary{
				SummaryMarkdown: "",
				Clusters: []domain.AggregatedCluster{
					{
						ID:       "cluster-1",
						Label:    "Test",
						Keywords: []string{"test"},
						ChunkIDs: []int{1},
						Synopsis: "Test",
						Sources: []domain.SourceExcerpt{
							{ChunkID: 1, File: "test.go", Content: "test"},
						},
					},
				},
				Stats: domain.AggregationStats{TotalClusters: 1},
			},
			wantErr:     true,
			errContains: "summary markdown is required",
		},
		{
			name: "invalid summary - no clusters",
			summary: &domain.AggregatedSummary{
				SummaryMarkdown: "# Summary",
				Clusters:        []domain.AggregatedCluster{},
				Stats:           domain.AggregationStats{},
			},
			wantErr:     true,
			errContains: "validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewAggregationRepository(fileRepo, logger)

			tmpDir := t.TempDir()

			// Execute
			err := repo.SaveSummary(ctx, tt.summary, tmpDir)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)

			// Verify markdown file exists
			mdPath := filepath.Join(tmpDir, "aggregated-summary.md")
			mdData, err := os.ReadFile(mdPath)
			require.NoError(t, err)
			assert.Equal(t, tt.summary.SummaryMarkdown, string(mdData))

			// Verify JSON file exists
			jsonPath := filepath.Join(tmpDir, "aggregated-summary.json")
			jsonData, err := os.ReadFile(jsonPath)
			require.NoError(t, err)

			var loaded domain.AggregatedSummary
			err = json.Unmarshal(jsonData, &loaded)
			require.NoError(t, err)

			// Verify content
			assert.Equal(t, tt.summary.SummaryMarkdown, loaded.SummaryMarkdown)
			assert.Equal(t, len(tt.summary.Clusters), len(loaded.Clusters))

			// Verify trailing newline
			assert.True(t, strings.HasSuffix(string(jsonData), "\n"))
		})
	}
}

func TestAggregationRepository_LoadSummary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setup       func(t *testing.T, path string)
		wantErr     bool
		errContains string
		verifySummary func(t *testing.T, summary *domain.AggregatedSummary)
	}{
		{
			name: "load valid summary",
			setup: func(t *testing.T, path string) {
				summary := &domain.AggregatedSummary{
					SummaryMarkdown: "# Test Summary",
					Clusters: []domain.AggregatedCluster{
						{
							ID:       "cluster-1",
							Label:    "Test Cluster",
							Keywords: []string{"test"},
							ChunkIDs: []int{1, 2},
							Synopsis: "Test synopsis",
							Sources: []domain.SourceExcerpt{
								{ChunkID: 1, File: "test1.go", Content: "content1"},
								{ChunkID: 2, File: "test2.go", Content: "content2"},
							},
						},
					},
					Conflicts: []domain.ConflictInsight{},
					Examples:  []domain.PreservedExample{},
					Stats: domain.AggregationStats{
						TotalChunks:   2,
						TotalClusters: 1,
					},
				}

				data, err := json.MarshalIndent(summary, "", "  ")
				require.NoError(t, err)

				err = os.WriteFile(path, data, 0644)
				require.NoError(t, err)
			},
			wantErr: false,
			verifySummary: func(t *testing.T, summary *domain.AggregatedSummary) {
				assert.Equal(t, "# Test Summary", summary.SummaryMarkdown)
				assert.Len(t, summary.Clusters, 1)
				assert.Equal(t, "cluster-1", summary.Clusters[0].ID)
				assert.Equal(t, 2, summary.Stats.TotalChunks)
			},
		},
		{
			name: "file does not exist",
			setup: func(t *testing.T, path string) {
				// Don't create file
			},
			wantErr:     true,
			errContains: "file not found",
		},
		{
			name: "invalid JSON",
			setup: func(t *testing.T, path string) {
				err := os.WriteFile(path, []byte("invalid json{"), 0644)
				require.NoError(t, err)
			},
			wantErr:     true,
			errContains: "unmarshaling summary",
		},
		{
			name: "invalid summary data",
			setup: func(t *testing.T, path string) {
				data := []byte(`{"summaryMarkdown": "", "clusters": [], "stats": {}}`)
				err := os.WriteFile(path, data, 0644)
				require.NoError(t, err)
			},
			wantErr:     true,
			errContains: "validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewAggregationRepository(fileRepo, logger)

			tmpDir := t.TempDir()
			summaryPath := filepath.Join(tmpDir, "aggregated-summary.json")

			tt.setup(t, summaryPath)

			// Execute
			summary, err := repo.LoadSummary(ctx, summaryPath)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, summary)

			if tt.verifySummary != nil {
				tt.verifySummary(t, summary)
			}
		})
	}
}

func TestAggregationRepository_SaveClusters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		clusters    []domain.AggregatedCluster
		wantErr     bool
		errContains string
	}{
		{
			name: "save valid clusters",
			clusters: []domain.AggregatedCluster{
				{
					ID:       "cluster-1",
					Label:    "Authentication",
					Keywords: []string{"auth"},
					ChunkIDs: []int{1, 2},
					Synopsis: "Auth patterns",
					Sources: []domain.SourceExcerpt{
						{ChunkID: 1, File: "auth.go", Content: "auth code"},
						{ChunkID: 2, File: "jwt.go", Content: "jwt code"},
					},
				},
				{
					ID:       "cluster-2",
					Label:    "Database",
					Keywords: []string{"db", "sql"},
					ChunkIDs: []int{3},
					Synopsis: "DB patterns",
					Sources: []domain.SourceExcerpt{
						{ChunkID: 3, File: "db.go", Content: "db code"},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid cluster - missing ID",
			clusters: []domain.AggregatedCluster{
				{
					Label:    "No ID",
					Keywords: []string{"test"},
					ChunkIDs: []int{1},
					Synopsis: "Test",
					Sources: []domain.SourceExcerpt{
						{ChunkID: 1, File: "test.go", Content: "test"},
					},
				},
			},
			wantErr:     true,
			errContains: "cluster 0 validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewAggregationRepository(fileRepo, logger)

			tmpDir := t.TempDir()

			// Execute
			err := repo.SaveClusters(ctx, tt.clusters, tmpDir)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)

			// Verify file exists
			clustersPath := filepath.Join(tmpDir, "clusters.json")
			data, err := os.ReadFile(clustersPath)
			require.NoError(t, err)

			var loaded []domain.AggregatedCluster
			err = json.Unmarshal(data, &loaded)
			require.NoError(t, err)

			assert.Equal(t, len(tt.clusters), len(loaded))

			// Verify trailing newline
			assert.True(t, strings.HasSuffix(string(data), "\n"))
		})
	}
}

func TestAggregationRepository_LoadClusters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		setup          func(t *testing.T, path string)
		wantErr        bool
		errContains    string
		verifyClusters func(t *testing.T, clusters []domain.AggregatedCluster)
	}{
		{
			name: "load valid clusters",
			setup: func(t *testing.T, path string) {
				clusters := []domain.AggregatedCluster{
					{
						ID:       "cluster-1",
						Label:    "Test Cluster",
						Keywords: []string{"test"},
						ChunkIDs: []int{1},
						Synopsis: "Test",
						Sources: []domain.SourceExcerpt{
							{ChunkID: 1, File: "test.go", Content: "test"},
						},
					},
				}

				data, err := json.MarshalIndent(clusters, "", "  ")
				require.NoError(t, err)

				err = os.WriteFile(path, data, 0644)
				require.NoError(t, err)
			},
			wantErr: false,
			verifyClusters: func(t *testing.T, clusters []domain.AggregatedCluster) {
				assert.Len(t, clusters, 1)
				assert.Equal(t, "cluster-1", clusters[0].ID)
				assert.Equal(t, "Test Cluster", clusters[0].Label)
			},
		},
		{
			name: "file does not exist",
			setup: func(t *testing.T, path string) {
				// Don't create file
			},
			wantErr:     true,
			errContains: "file not found",
		},
		{
			name: "invalid JSON",
			setup: func(t *testing.T, path string) {
				err := os.WriteFile(path, []byte("invalid json["), 0644)
				require.NoError(t, err)
			},
			wantErr:     true,
			errContains: "unmarshaling clusters",
		},
		{
			name: "invalid cluster data",
			setup: func(t *testing.T, path string) {
				data := []byte(`[{"id": "test", "label": "Test"}]`)
				err := os.WriteFile(path, data, 0644)
				require.NoError(t, err)
			},
			wantErr:     true,
			errContains: "validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewAggregationRepository(fileRepo, logger)

			tmpDir := t.TempDir()
			clustersPath := filepath.Join(tmpDir, "clusters.json")

			tt.setup(t, clustersPath)

			// Execute
			clusters, err := repo.LoadClusters(ctx, clustersPath)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, clusters)

			if tt.verifyClusters != nil {
				tt.verifyClusters(t, clusters)
			}
		})
	}
}

func TestAggregationRepository_SaveStats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		stats map[string]interface{}
	}{
		{
			name: "save stats with various types",
			stats: map[string]interface{}{
				"totalChunks":    100,
				"totalClusters":  10,
				"avgClusterSize": 10.5,
				"timestamp":      "2024-01-01T00:00:00Z",
				"processed":      true,
			},
		},
		{
			name:  "save empty stats",
			stats: map[string]interface{}{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewAggregationRepository(fileRepo, logger)

			tmpDir := t.TempDir()

			// Execute
			err := repo.SaveStats(ctx, tt.stats, tmpDir)

			// Assert
			require.NoError(t, err)

			// Verify file exists
			statsPath := filepath.Join(tmpDir, "aggregation-stats.json")
			data, err := os.ReadFile(statsPath)
			require.NoError(t, err)

			var loaded map[string]interface{}
			err = json.Unmarshal(data, &loaded)
			require.NoError(t, err)

			assert.Equal(t, len(tt.stats), len(loaded))

			// Verify trailing newline
			assert.True(t, strings.HasSuffix(string(data), "\n"))
		})
	}
}

func TestAggregationRepository_RoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zap.NewNop()
	fileRepo := NewFileRepository(logger)
	repo := NewAggregationRepository(fileRepo, logger)

	tmpDir := t.TempDir()

	// Create summary
	originalSummary := &domain.AggregatedSummary{
		SummaryMarkdown: "# Comprehensive Summary\n\nThis is a complete aggregation.",
		Clusters: []domain.AggregatedCluster{
			{
				ID:       "cluster-1",
				Label:    "Authentication",
				Keywords: []string{"auth", "security", "jwt"},
				ChunkIDs: []int{1, 2, 3},
				Synopsis: "Authentication and authorization patterns",
				RepresentativePoints: []string{
					"Use JWT for stateless authentication",
					"Implement role-based access control",
				},
				HighlightedPoints: []domain.HighlightedPoint{
					{Point: "JWT signing with HS256", Importance: "high", ChunkID: 1},
					{Point: "Token refresh mechanism", Importance: "medium", ChunkID: 2},
				},
				Sources: []domain.SourceExcerpt{
					{ChunkID: 1, File: "auth/jwt.go", Content: "JWT implementation"},
					{ChunkID: 2, File: "auth/middleware.go", Content: "Auth middleware"},
					{ChunkID: 3, File: "auth/rbac.go", Content: "RBAC logic"},
				},
				CrossReferences: []string{"cluster-2"},
				CriticalCount:   1,
			},
			{
				ID:       "cluster-2",
				Label:    "Database",
				Keywords: []string{"database", "sql", "postgres"},
				ChunkIDs: []int{4, 5},
				Synopsis: "Database access patterns",
				Sources: []domain.SourceExcerpt{
					{ChunkID: 4, File: "db/connection.go", Content: "DB setup"},
					{ChunkID: 5, File: "db/queries.go", Content: "Query helpers"},
				},
			},
		},
		Conflicts: []domain.ConflictInsight{
			{
				ID:          "conflict-1",
				Description: "JWT vs Session storage debate",
				ChunkIDs:    []int{1, 2},
				Severity:    "medium",
				Resolution:  "Use JWT for API, sessions for web apps",
			},
		},
		Examples: []domain.PreservedExample{
			{
				ID:          "example-1",
				Title:       "JWT Generation",
				Description: "Example of generating JWT tokens",
				Code:        "func GenerateJWT(userID string) (string, error) { ... }",
				ChunkID:     1,
			},
		},
		Stats: domain.AggregationStats{
			TotalChunks:    5,
			TotalClusters:  2,
			RawSourceCount: 10,
			CriticalCount:  1,
			ConflictCount:  1,
		},
		GeneratedAt: time.Now().Truncate(time.Second),
	}

	// Save summary
	err := repo.SaveSummary(ctx, originalSummary, tmpDir)
	require.NoError(t, err)

	// Save clusters separately
	err = repo.SaveClusters(ctx, originalSummary.Clusters, tmpDir)
	require.NoError(t, err)

	// Save stats
	statsMap := map[string]interface{}{
		"totalChunks":   originalSummary.Stats.TotalChunks,
		"totalClusters": originalSummary.Stats.TotalClusters,
		"conflictCount": originalSummary.Stats.ConflictCount,
	}
	err = repo.SaveStats(ctx, statsMap, tmpDir)
	require.NoError(t, err)

	// Load summary
	summaryPath := filepath.Join(tmpDir, "aggregated-summary.json")
	loadedSummary, err := repo.LoadSummary(ctx, summaryPath)
	require.NoError(t, err)

	// Verify summary
	assert.Equal(t, originalSummary.SummaryMarkdown, loadedSummary.SummaryMarkdown)
	assert.Equal(t, len(originalSummary.Clusters), len(loadedSummary.Clusters))
	assert.Equal(t, originalSummary.Clusters[0].ID, loadedSummary.Clusters[0].ID)
	assert.Equal(t, originalSummary.Clusters[0].Keywords, loadedSummary.Clusters[0].Keywords)
	assert.Equal(t, len(originalSummary.Conflicts), len(loadedSummary.Conflicts))
	assert.Equal(t, len(originalSummary.Examples), len(loadedSummary.Examples))
	assert.Equal(t, originalSummary.Stats, loadedSummary.Stats)

	// Load clusters
	clustersPath := filepath.Join(tmpDir, "clusters.json")
	loadedClusters, err := repo.LoadClusters(ctx, clustersPath)
	require.NoError(t, err)

	// Verify clusters
	assert.Len(t, loadedClusters, 2)
	assert.Equal(t, originalSummary.Clusters[0].ID, loadedClusters[0].ID)
	assert.Equal(t, originalSummary.Clusters[0].Label, loadedClusters[0].Label)

	// Verify markdown file exists
	mdPath := filepath.Join(tmpDir, "aggregated-summary.md")
	mdData, err := os.ReadFile(mdPath)
	require.NoError(t, err)
	assert.Equal(t, originalSummary.SummaryMarkdown, string(mdData))
}
