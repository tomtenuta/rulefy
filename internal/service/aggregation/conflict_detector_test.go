package aggregation

import (
	"context"
	"testing"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDualSourceDetector(t *testing.T) {
	t.Parallel()

	detector := NewDualSourceDetector()
	assert.NotNil(t, detector)
}

func TestDetectFromText(t *testing.T) {
	t.Parallel()

	detector := NewDualSourceDetector()

	tests := []struct {
		name            string
		markdown        string
		expectedCount   int
		expectedDesc    string
		expectedError   bool
	}{
		{
			name:          "No conflicts",
			markdown:      "# Test\n\nNo conflicts here",
			expectedCount: 0,
		},
		{
			name:          "Single conflict with emoji",
			markdown:      "# Test\n\n⚠️ This is a conflict",
			expectedCount: 1,
			expectedDesc:  "This is a conflict",
		},
		{
			name:          "Multiple conflicts",
			markdown:      "# Test\n\n⚠️ First conflict\n\n⚠️ Second conflict",
			expectedCount: 2,
		},
		{
			name:          "Conflict with formatting",
			markdown:      "# Test\n\n⚠️ **Bold conflict**",
			expectedCount: 1,
			expectedDesc:  "Bold conflict",
		},
		{
			name:          "Empty conflict line",
			markdown:      "# Test\n\n⚠️",
			expectedCount: 0,
		},
		{
			name:          "Conflict in list",
			markdown:      "# Test\n\n- ⚠️ List item conflict",
			expectedCount: 1,
			expectedDesc:  "List item conflict",
		},
		{
			name:          "Multiple emojis same line",
			markdown:      "# Test\n\n⚠️ Conflict ⚠️ here",
			expectedCount: 1,
		},
		{
			name:          "Emoji in middle of text",
			markdown:      "# Test\n\nSome text ⚠️ with conflict in middle",
			expectedCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			conflicts, err := detector.DetectFromText(context.Background(), tt.markdown, nil)

			if tt.expectedError {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Len(t, conflicts, tt.expectedCount)

			if tt.expectedCount > 0 && tt.expectedDesc != "" {
				assert.Contains(t, conflicts[0].Description, tt.expectedDesc)
				assert.Equal(t, "medium", conflicts[0].Severity)
			}
		})
	}
}

func TestDetectFromText_CancelledContext(t *testing.T) {
	t.Parallel()

	detector := NewDualSourceDetector()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	conflicts, err := detector.DetectFromText(ctx, "⚠️ Test", nil)

	assert.Error(t, err)
	assert.Nil(t, conflicts)
}

func TestDetectFromTags(t *testing.T) {
	t.Parallel()

	detector := NewDualSourceDetector()

	tests := []struct {
		name          string
		clusters      []*domain.AggregatedCluster
		expectedCount int
		expectedDesc  string
	}{
		{
			name:          "No clusters",
			clusters:      []*domain.AggregatedCluster{},
			expectedCount: 0,
		},
		{
			name: "Cluster with conflict keyword",
			clusters: []*domain.AggregatedCluster{
				{
					ID:    "cluster-1",
					Label: "Test Cluster",
					Sources: []domain.SourceExcerpt{
						{ChunkID: 1, File: "test.go", Content: "This has a conflict issue"},
					},
					Keywords: []string{"test"},
					ChunkIDs: []int{1},
					Synopsis: "test",
				},
			},
			expectedCount: 1,
		},
		{
			name: "Cluster with warning keyword",
			clusters: []*domain.AggregatedCluster{
				{
					ID:    "cluster-1",
					Label: "Test Cluster",
					Sources: []domain.SourceExcerpt{
						{ChunkID: 1, File: "test.go", Content: "Warning: this is problematic"},
					},
					Keywords: []string{"test"},
					ChunkIDs: []int{1},
					Synopsis: "test",
				},
			},
			expectedCount: 1,
		},
		{
			name: "Cluster without conflicts",
			clusters: []*domain.AggregatedCluster{
				{
					ID:    "cluster-1",
					Label: "Test Cluster",
					Sources: []domain.SourceExcerpt{
						{ChunkID: 1, File: "test.go", Content: "Normal content"},
					},
					Keywords: []string{"test"},
					ChunkIDs: []int{1},
					Synopsis: "test",
				},
			},
			expectedCount: 0,
		},
		{
			name: "Multiple sources with conflicts",
			clusters: []*domain.AggregatedCluster{
				{
					ID:    "cluster-1",
					Label: "Test Cluster",
					Sources: []domain.SourceExcerpt{
						{ChunkID: 1, File: "test1.go", Content: "This has a conflict"},
						{ChunkID: 2, File: "test2.go", Content: "This has a warning"},
					},
					Keywords: []string{"test"},
					ChunkIDs: []int{1, 2},
					Synopsis: "test",
				},
			},
			expectedCount: 1,
		},
		{
			name: "Conflict in representative points",
			clusters: []*domain.AggregatedCluster{
				{
					ID:                   "cluster-1",
					Label:                "Test Cluster",
					RepresentativePoints: []string{"This is a critical issue"},
					Sources: []domain.SourceExcerpt{
						{ChunkID: 1, File: "test.go", Content: "Normal content"},
					},
					Keywords: []string{"test"},
					ChunkIDs: []int{1},
					Synopsis: "test",
				},
			},
			expectedCount: 1,
		},
		{
			name: "Critical severity detection",
			clusters: []*domain.AggregatedCluster{
				{
					ID:    "cluster-1",
					Label: "Test Cluster",
					Sources: []domain.SourceExcerpt{
						{ChunkID: 1, File: "test.go", Content: "Critical security issue"},
					},
					Keywords: []string{"test"},
					ChunkIDs: []int{1},
					Synopsis: "test",
				},
			},
			expectedCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			conflicts, err := detector.DetectFromTags(context.Background(), tt.clusters)

			require.NoError(t, err)
			assert.Len(t, conflicts, tt.expectedCount)

			if tt.expectedCount > 0 {
				assert.NotEmpty(t, conflicts[0].ID)
				assert.NotEmpty(t, conflicts[0].Description)
				assert.NotEmpty(t, conflicts[0].Severity)
			}
		})
	}
}

func TestDetectFromTags_CancelledContext(t *testing.T) {
	t.Parallel()

	detector := NewDualSourceDetector()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	clusters := []*domain.AggregatedCluster{
		{
			ID:       "cluster-1",
			Label:    "Test",
			Keywords: []string{"test"},
			ChunkIDs: []int{1},
			Synopsis: "test",
			Sources: []domain.SourceExcerpt{
				{ChunkID: 1, File: "test.go", Content: "conflict"},
			},
		},
	}

	conflicts, err := detector.DetectFromTags(ctx, clusters)

	assert.Error(t, err)
	assert.Nil(t, conflicts)
}

func TestMergeConflicts(t *testing.T) {
	t.Parallel()

	detector := NewDualSourceDetector()

	tests := []struct {
		name          string
		conflicts1    []*domain.ConflictInsight
		conflicts2    []*domain.ConflictInsight
		expectedCount int
	}{
		{
			name:          "Both empty",
			conflicts1:    []*domain.ConflictInsight{},
			conflicts2:    []*domain.ConflictInsight{},
			expectedCount: 0,
		},
		{
			name: "No duplicates",
			conflicts1: []*domain.ConflictInsight{
				{ID: "c1", Description: "First conflict", ChunkIDs: []int{1, 2}, Severity: "medium"},
			},
			conflicts2: []*domain.ConflictInsight{
				{ID: "c2", Description: "Second conflict", ChunkIDs: []int{3, 4}, Severity: "high"},
			},
			expectedCount: 2,
		},
		{
			name: "Exact duplicates",
			conflicts1: []*domain.ConflictInsight{
				{ID: "c1", Description: "Same conflict", ChunkIDs: []int{1, 2}, Severity: "medium"},
			},
			conflicts2: []*domain.ConflictInsight{
				{ID: "c2", Description: "Same conflict", ChunkIDs: []int{3, 4}, Severity: "high"},
			},
			expectedCount: 1,
		},
		{
			name: "Merge chunk IDs",
			conflicts1: []*domain.ConflictInsight{
				{ID: "c1", Description: "Test conflict", ChunkIDs: []int{1, 2}, Severity: "medium"},
			},
			conflicts2: []*domain.ConflictInsight{
				{ID: "c2", Description: "Test conflict", ChunkIDs: []int{2, 3}, Severity: "medium"},
			},
			expectedCount: 1,
		},
		{
			name: "Case insensitive merge",
			conflicts1: []*domain.ConflictInsight{
				{ID: "c1", Description: "Test Conflict", ChunkIDs: []int{1, 2}, Severity: "low"},
			},
			conflicts2: []*domain.ConflictInsight{
				{ID: "c2", Description: "test conflict", ChunkIDs: []int{3, 4}, Severity: "high"},
			},
			expectedCount: 1,
		},
		{
			name: "Higher severity wins",
			conflicts1: []*domain.ConflictInsight{
				{ID: "c1", Description: "Test conflict", ChunkIDs: []int{1, 2}, Severity: "low"},
			},
			conflicts2: []*domain.ConflictInsight{
				{ID: "c2", Description: "Test conflict", ChunkIDs: []int{3, 4}, Severity: "critical"},
			},
			expectedCount: 1,
		},
		{
			name:       "First list empty",
			conflicts1: []*domain.ConflictInsight{},
			conflicts2: []*domain.ConflictInsight{
				{ID: "c1", Description: "Test", ChunkIDs: []int{1, 2}, Severity: "medium"},
			},
			expectedCount: 1,
		},
		{
			name: "Second list empty",
			conflicts1: []*domain.ConflictInsight{
				{ID: "c1", Description: "Test", ChunkIDs: []int{1, 2}, Severity: "medium"},
			},
			conflicts2:    []*domain.ConflictInsight{},
			expectedCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			merged := detector.MergeConflicts(tt.conflicts1, tt.conflicts2)
			assert.Len(t, merged, tt.expectedCount)

			// Verify merged chunk IDs contain no duplicates
			for _, conflict := range merged {
				chunkMap := make(map[int]bool)
				for _, id := range conflict.ChunkIDs {
					assert.False(t, chunkMap[id], "Duplicate chunk ID found")
					chunkMap[id] = true
				}
			}
		})
	}
}

func TestContainsConflictKeyword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		text     string
		expected bool
	}{
		{"Empty text", "", false},
		{"No keywords", "Normal text without any special words", false},
		{"Has conflict", "This is a conflict", true},
		{"Has warning", "Warning: something wrong", true},
		{"Has issue", "There is an issue here", true},
		{"Has problem", "This is problematic", true},
		{"Has incompatible", "Incompatible version", true},
		{"Has deprecated", "This is deprecated", true},
		{"Has legacy", "Legacy code", true},
		{"Has breaking", "Breaking change", true},
		{"Has critical", "Critical error", true},
		{"Has error", "Error occurred", true},
		{"Case insensitive", "THIS IS A CONFLICT", true},
		{"Multiple keywords", "Warning: critical issue", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := containsConflictKeyword(tt.text)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDetermineSeverity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		cluster          *domain.AggregatedCluster
		expectedSeverity string
	}{
		{
			name: "Critical - security keyword",
			cluster: &domain.AggregatedCluster{
				Sources: []domain.SourceExcerpt{
					{ChunkID: 1, File: "test.go", Content: "Security vulnerability detected"},
				},
			},
			expectedSeverity: "critical",
		},
		{
			name: "Critical - encryption keyword",
			cluster: &domain.AggregatedCluster{
				Sources: []domain.SourceExcerpt{
					{ChunkID: 1, File: "test.go", Content: "Encryption key compromised"},
				},
			},
			expectedSeverity: "critical",
		},
		{
			name: "High - error keyword",
			cluster: &domain.AggregatedCluster{
				Sources: []domain.SourceExcerpt{
					{ChunkID: 1, File: "test.go", Content: "Error in processing"},
				},
			},
			expectedSeverity: "high",
		},
		{
			name: "Medium - no special keywords",
			cluster: &domain.AggregatedCluster{
				Sources: []domain.SourceExcerpt{
					{ChunkID: 1, File: "test.go", Content: "Normal content"},
				},
			},
			expectedSeverity: "medium",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			severity := determineSeverity(tt.cluster)
			assert.Equal(t, tt.expectedSeverity, severity)
		})
	}
}

func TestNormalizeDescription(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Simple text",
			input:    "Test Description",
			expected: "test description",
		},
		{
			name:     "With cluster ID",
			input:    "Conflict in cluster-123",
			expected: "conflict in cluster",
		},
		{
			name:     "With file path",
			input:    "Issue in /path/to/file.go",
			expected: "issue in ",
		},
		{
			name:     "Multiple whitespace",
			input:    "Test   with    spaces",
			expected: "test with spaces",
		},
		{
			name:     "Leading/trailing whitespace",
			input:    "  Test Description  ",
			expected: "test description",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := normalizeDescription(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCleanMarkdown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Plain text", "Test text", "Test text"},
		{"Bold markers", "**Bold text**", "Bold text"},
		{"Italic markers", "*Italic text*", "Italic text"},
		{"Underscores", "__Underlined__", "Underlined"},
		{"List item", "- List item", "List item"},
		{"Multiple markers", "**Bold** and *italic*", "Bold and italic"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := cleanMarkdown(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSeverityRank(t *testing.T) {
	t.Parallel()

	tests := []struct {
		severity     string
		expectedRank int
	}{
		{"critical", 4},
		{"CRITICAL", 4},
		{"high", 3},
		{"medium", 2},
		{"low", 1},
		{"unknown", 0},
		{"", 0},
	}

	for _, tt := range tests {
		t.Run(tt.severity, func(t *testing.T) {
			t.Parallel()

			rank := severityRank(tt.severity)
			assert.Equal(t, tt.expectedRank, rank)
		})
	}
}

func TestUniqueIntSlice(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Empty slice", []int{}, []int{}},
		{"No duplicates", []int{1, 2, 3}, []int{1, 2, 3}},
		{"With duplicates", []int{1, 2, 2, 3, 1}, []int{1, 2, 3}},
		{"All same", []int{1, 1, 1}, []int{1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := uniqueIntSlice(tt.input)
			assert.ElementsMatch(t, tt.expected, result)
		})
	}
}

func TestUniqueStringSlice(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{"Empty slice", []string{}, []string{}},
		{"No duplicates", []string{"a", "b", "c"}, []string{"a", "b", "c"}},
		{"With duplicates", []string{"a", "b", "b", "c", "a"}, []string{"a", "b", "c"}},
		{"All same", []string{"a", "a", "a"}, []string{"a"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := uniqueStringSlice(tt.input)
			assert.ElementsMatch(t, tt.expected, result)
		})
	}
}
