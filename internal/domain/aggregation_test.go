package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAggregatedCluster_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cluster AggregatedCluster
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid cluster with all fields",
			cluster: AggregatedCluster{
				ID:       "cluster-1",
				Label:    "Authentication Patterns",
				Keywords: []string{"auth", "security", "jwt"},
				ChunkIDs: []int{1, 2, 3},
				Synopsis: "Authentication implementation patterns across the codebase",
				RepresentativePoints: []string{
					"JWT token validation",
					"OAuth2 integration",
				},
				HighlightedPoints: []HighlightedPoint{
					{Point: "Token expiration handling", Importance: "high", ChunkID: 1},
				},
				Sources: []SourceExcerpt{
					{ChunkID: 1, File: "auth.go", Content: "func ValidateToken()"},
					{ChunkID: 2, File: "oauth.go", Content: "func HandleOAuth()"},
					{ChunkID: 3, File: "middleware.go", Content: "func AuthMiddleware()"},
				},
				CrossReferences: []string{"cluster-2"},
				CriticalCount:   2,
				ConflictCount:   0,
			},
			wantErr: false,
		},
		{
			name: "valid cluster with minimal fields",
			cluster: AggregatedCluster{
				ID:       "cluster-2",
				Label:    "Database Access",
				Keywords: []string{"database"},
				ChunkIDs: []int{5},
				Synopsis: "Database operations",
				Sources: []SourceExcerpt{
					{ChunkID: 5, File: "db.go", Content: "func Query()"},
				},
			},
			wantErr: false,
		},
		{
			name: "missing ID",
			cluster: AggregatedCluster{
				Label:    "Test Cluster",
				Keywords: []string{"test"},
				ChunkIDs: []int{1},
				Synopsis: "Test",
				Sources:  []SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
			},
			wantErr: true,
			errMsg:  "cluster ID",
		},
		{
			name: "missing label",
			cluster: AggregatedCluster{
				ID:       "cluster-1",
				Keywords: []string{"test"},
				ChunkIDs: []int{1},
				Synopsis: "Test",
				Sources:  []SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
			},
			wantErr: true,
			errMsg:  "cluster label",
		},
		{
			name: "empty chunk IDs",
			cluster: AggregatedCluster{
				ID:       "cluster-1",
				Label:    "Test",
				Keywords: []string{"test"},
				ChunkIDs: []int{},
				Synopsis: "Test",
			},
			wantErr: true,
			errMsg:  "at least one chunk",
		},
		{
			name: "negative chunk ID",
			cluster: AggregatedCluster{
				ID:       "cluster-1",
				Label:    "Test",
				Keywords: []string{"test"},
				ChunkIDs: []int{1, -2, 3},
				Synopsis: "Test",
				Sources:  []SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
			},
			wantErr: true,
			errMsg:  "non-negative",
		},
		{
			name: "empty keywords",
			cluster: AggregatedCluster{
				ID:       "cluster-1",
				Label:    "Test",
				Keywords: []string{},
				ChunkIDs: []int{1},
				Synopsis: "Test",
				Sources:  []SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
			},
			wantErr: true,
			errMsg:  "at least one keyword",
		},
		{
			name: "missing synopsis",
			cluster: AggregatedCluster{
				ID:       "cluster-1",
				Label:    "Test",
				Keywords: []string{"test"},
				ChunkIDs: []int{1},
				Synopsis: "",
				Sources:  []SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
			},
			wantErr: true,
			errMsg:  "synopsis",
		},
		{
			name: "sources count mismatch",
			cluster: AggregatedCluster{
				ID:       "cluster-1",
				Label:    "Test",
				Keywords: []string{"test"},
				ChunkIDs: []int{1, 2, 3},
				Synopsis: "Test",
				Sources: []SourceExcerpt{
					{ChunkID: 1, File: "test.go", Content: "test"},
				},
			},
			wantErr: true,
			errMsg:  "sources count",
		},
		{
			name: "negative critical count",
			cluster: AggregatedCluster{
				ID:           "cluster-1",
				Label:        "Test",
				Keywords:     []string{"test"},
				ChunkIDs:     []int{1},
				Synopsis:     "Test",
				Sources:      []SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
				CriticalCount: -1,
			},
			wantErr: true,
			errMsg:  "critical count",
		},
		{
			name: "negative conflict count",
			cluster: AggregatedCluster{
				ID:           "cluster-1",
				Label:        "Test",
				Keywords:     []string{"test"},
				ChunkIDs:     []int{1},
				Synopsis:     "Test",
				Sources:      []SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
				ConflictCount: -1,
			},
			wantErr: true,
			errMsg:  "conflict count",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.cluster.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestConflictInsight_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		conflict ConflictInsight
		wantErr  bool
		errMsg   string
	}{
		{
			name: "valid conflict with all fields",
			conflict: ConflictInsight{
				ID:          "conflict-1",
				Description: "Conflicting error handling patterns",
				ChunkIDs:    []int{1, 2},
				Severity:    "high",
				Resolution:  "Standardize on pattern from chunk 1",
			},
			wantErr: false,
		},
		{
			name: "valid conflict with minimal fields",
			conflict: ConflictInsight{
				ID:          "conflict-2",
				Description: "Database connection pooling differences",
				ChunkIDs:    []int{3, 4, 5},
				Severity:    "medium",
			},
			wantErr: false,
		},
		{
			name: "missing ID",
			conflict: ConflictInsight{
				Description: "Test conflict",
				ChunkIDs:    []int{1, 2},
				Severity:    "low",
			},
			wantErr: true,
			errMsg:  "conflict ID",
		},
		{
			name: "missing description",
			conflict: ConflictInsight{
				ID:       "conflict-1",
				ChunkIDs: []int{1, 2},
				Severity: "low",
			},
			wantErr: true,
			errMsg:  "description",
		},
		{
			name: "insufficient chunk IDs",
			conflict: ConflictInsight{
				ID:          "conflict-1",
				Description: "Test",
				ChunkIDs:    []int{1},
				Severity:    "low",
			},
			wantErr: true,
			errMsg:  "at least two chunks",
		},
		{
			name: "empty chunk IDs",
			conflict: ConflictInsight{
				ID:          "conflict-1",
				Description: "Test",
				ChunkIDs:    []int{},
				Severity:    "low",
			},
			wantErr: true,
			errMsg:  "at least two chunks",
		},
		{
			name: "invalid severity",
			conflict: ConflictInsight{
				ID:          "conflict-1",
				Description: "Test",
				ChunkIDs:    []int{1, 2},
				Severity:    "extreme",
			},
			wantErr: true,
			errMsg:  "severity must be one of",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.conflict.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestPreservedExample_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		example PreservedExample
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid example with code",
			example: PreservedExample{
				ID:          "example-1",
				Title:       "JWT Token Validation",
				Description: "Example of validating JWT tokens",
				Code:        "func ValidateToken(token string) error { ... }",
				ChunkID:     1,
			},
			wantErr: false,
		},
		{
			name: "valid example without code",
			example: PreservedExample{
				ID:          "example-2",
				Title:       "Error Handling Pattern",
				Description: "Standard error handling approach",
				ChunkID:     5,
			},
			wantErr: false,
		},
		{
			name: "missing ID",
			example: PreservedExample{
				Title:       "Test",
				Description: "Test",
				ChunkID:     1,
			},
			wantErr: true,
			errMsg:  "example ID",
		},
		{
			name: "missing title",
			example: PreservedExample{
				ID:          "example-1",
				Description: "Test",
				ChunkID:     1,
			},
			wantErr: true,
			errMsg:  "title",
		},
		{
			name: "negative chunk ID",
			example: PreservedExample{
				ID:          "example-1",
				Title:       "Test",
				Description: "Test",
				ChunkID:     -1,
			},
			wantErr: true,
			errMsg:  "chunk ID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.example.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestAggregationStats_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		stats   AggregationStats
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid stats",
			stats: AggregationStats{
				TotalChunks:    100,
				TotalClusters:  10,
				RawSourceCount: 250,
				CriticalCount:  5,
				ConflictCount:  2,
			},
			wantErr: false,
		},
		{
			name: "valid stats with zeros",
			stats: AggregationStats{
				TotalChunks:    0,
				TotalClusters:  0,
				RawSourceCount: 0,
				CriticalCount:  0,
				ConflictCount:  0,
			},
			wantErr: false,
		},
		{
			name: "negative total chunks",
			stats: AggregationStats{
				TotalChunks:    -1,
				TotalClusters:  10,
				RawSourceCount: 100,
			},
			wantErr: true,
			errMsg:  "total chunks",
		},
		{
			name: "negative total clusters",
			stats: AggregationStats{
				TotalChunks:    100,
				TotalClusters:  -1,
				RawSourceCount: 100,
			},
			wantErr: true,
			errMsg:  "total clusters",
		},
		{
			name: "negative raw source count",
			stats: AggregationStats{
				TotalChunks:    100,
				TotalClusters:  10,
				RawSourceCount: -1,
			},
			wantErr: true,
			errMsg:  "raw source count",
		},
		{
			name: "negative critical count",
			stats: AggregationStats{
				TotalChunks:    100,
				TotalClusters:  10,
				RawSourceCount: 100,
				CriticalCount:  -1,
			},
			wantErr: true,
			errMsg:  "critical count",
		},
		{
			name: "negative conflict count",
			stats: AggregationStats{
				TotalChunks:    100,
				TotalClusters:  10,
				RawSourceCount: 100,
				ConflictCount:  -1,
			},
			wantErr: true,
			errMsg:  "conflict count",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.stats.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestAggregatedSummary_Validate(t *testing.T) {
	t.Parallel()

	validCluster := AggregatedCluster{
		ID:       "cluster-1",
		Label:    "Test Cluster",
		Keywords: []string{"test"},
		ChunkIDs: []int{1},
		Synopsis: "Test synopsis",
		Sources: []SourceExcerpt{
			{ChunkID: 1, File: "test.go", Content: "test"},
		},
	}

	validConflict := ConflictInsight{
		ID:          "conflict-1",
		Description: "Test conflict",
		ChunkIDs:    []int{1, 2},
		Severity:    "medium",
	}

	validExample := PreservedExample{
		ID:          "example-1",
		Title:       "Test Example",
		Description: "Test",
		ChunkID:     1,
	}

	tests := []struct {
		name    string
		summary AggregatedSummary
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid summary with all fields",
			summary: AggregatedSummary{
				SummaryMarkdown: "# Summary\nThis is a comprehensive summary",
				Clusters:        []AggregatedCluster{validCluster},
				Conflicts:       []ConflictInsight{validConflict},
				Examples:        []PreservedExample{validExample},
				Stats: AggregationStats{
					TotalChunks:    10,
					TotalClusters:  1,
					RawSourceCount: 50,
					CriticalCount:  2,
					ConflictCount:  1,
				},
				GeneratedAt: time.Now(),
			},
			wantErr: false,
		},
		{
			name: "valid summary without conflicts and examples",
			summary: AggregatedSummary{
				SummaryMarkdown: "# Summary\nBasic summary",
				Clusters:        []AggregatedCluster{validCluster},
				Conflicts:       []ConflictInsight{},
				Examples:        []PreservedExample{},
				Stats: AggregationStats{
					TotalChunks:    5,
					TotalClusters:  1,
					RawSourceCount: 20,
					CriticalCount:  0,
					ConflictCount:  0,
				},
			},
			wantErr: false,
		},
		{
			name: "missing summary markdown",
			summary: AggregatedSummary{
				Clusters: []AggregatedCluster{validCluster},
				Stats: AggregationStats{
					TotalClusters: 1,
				},
			},
			wantErr: true,
			errMsg:  "summary markdown",
		},
		{
			name: "empty clusters",
			summary: AggregatedSummary{
				SummaryMarkdown: "# Summary",
				Clusters:        []AggregatedCluster{},
				Stats: AggregationStats{
					TotalClusters: 0,
				},
			},
			wantErr: true,
			errMsg:  "at least one cluster",
		},
		{
			name: "invalid cluster",
			summary: AggregatedSummary{
				SummaryMarkdown: "# Summary",
				Clusters: []AggregatedCluster{
					{ID: "", Label: "Invalid"},
				},
				Stats: AggregationStats{
					TotalClusters: 1,
				},
			},
			wantErr: true,
			errMsg:  "cluster 0 validation failed",
		},
		{
			name: "invalid conflict",
			summary: AggregatedSummary{
				SummaryMarkdown: "# Summary",
				Clusters:        []AggregatedCluster{validCluster},
				Conflicts: []ConflictInsight{
					{ID: "", Description: "Invalid"},
				},
				Stats: AggregationStats{
					TotalClusters: 1,
					ConflictCount: 1,
				},
			},
			wantErr: true,
			errMsg:  "conflict 0 validation failed",
		},
		{
			name: "invalid example",
			summary: AggregatedSummary{
				SummaryMarkdown: "# Summary",
				Clusters:        []AggregatedCluster{validCluster},
				Examples: []PreservedExample{
					{ID: "", Title: "Invalid"},
				},
				Stats: AggregationStats{
					TotalClusters: 1,
				},
			},
			wantErr: true,
			errMsg:  "example 0 validation failed",
		},
		{
			name: "invalid stats",
			summary: AggregatedSummary{
				SummaryMarkdown: "# Summary",
				Clusters:        []AggregatedCluster{validCluster},
				Stats: AggregationStats{
					TotalChunks:   -1,
					TotalClusters: 1,
				},
			},
			wantErr: true,
			errMsg:  "stats validation failed",
		},
		{
			name: "stats cluster count mismatch",
			summary: AggregatedSummary{
				SummaryMarkdown: "# Summary",
				Clusters:        []AggregatedCluster{validCluster},
				Stats: AggregationStats{
					TotalChunks:   10,
					TotalClusters: 5,
				},
			},
			wantErr: true,
			errMsg:  "does not match actual clusters count",
		},
		{
			name: "stats conflict count mismatch",
			summary: AggregatedSummary{
				SummaryMarkdown: "# Summary",
				Clusters:        []AggregatedCluster{validCluster},
				Conflicts:       []ConflictInsight{validConflict},
				Stats: AggregationStats{
					TotalClusters: 1,
					ConflictCount: 5,
				},
			},
			wantErr: true,
			errMsg:  "does not match actual conflicts count",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.summary.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
