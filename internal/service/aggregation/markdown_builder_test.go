package aggregation

import (
	"context"
	"strings"
	"testing"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewHybridMarkdownBuilder(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()
	assert.NotNil(t, builder)
}

func TestBuildHybridMarkdown_Complete(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()

	clusters := []*domain.AggregatedCluster{
		{
			ID:       "cluster-1",
			Label:    "Test / Cluster",
			Keywords: []string{"test", "keyword"},
			ChunkIDs: []int{1, 2},
			Synopsis: "This is a test synopsis",
			HighlightedPoints: []domain.HighlightedPoint{
				{Point: "Important point", Importance: "high", ChunkID: 1},
				{Point: "Medium point", Importance: "medium", ChunkID: 2},
			},
			RepresentativePoints: []string{"Point 1", "Point 2"},
			Sources: []domain.SourceExcerpt{
				{ChunkID: 1, File: "test1.go", Content: "Source content 1"},
				{ChunkID: 2, File: "test2.go", Content: "Source content 2"},
			},
		},
	}

	conflicts := []*domain.ConflictInsight{
		{
			ID:          "conflict-1",
			Description: "Test conflict",
			ChunkIDs:    []int{1, 2},
			Severity:    "high",
			Resolution:  "Fix it",
		},
	}

	examples := []*domain.PreservedExample{
		{
			ID:          "example-1",
			Title:       "Test Example",
			Description: "Example description",
			Code:        "```go\ncode\n```",
			ChunkID:     1,
		},
	}

	markdown, err := builder.BuildHybridMarkdown(
		context.Background(),
		"# LLM Synthesis\n",
		clusters,
		conflicts,
		examples,
		true,
	)

	require.NoError(t, err)
	assert.NotEmpty(t, markdown)
	assert.Contains(t, markdown, "# LLM Synthesis")
	assert.Contains(t, markdown, "Test / Cluster")
	assert.Contains(t, markdown, "test, keyword")
	assert.Contains(t, markdown, "Important point")
	assert.Contains(t, markdown, "⚠️ Conflict Summary")
	assert.Contains(t, markdown, "💡 Example Snippets")
}

func TestBuildHybridMarkdown_MinimalClusters(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()

	clusters := []*domain.AggregatedCluster{
		{
			ID:       "cluster-1",
			Label:    "Simple Cluster",
			Keywords: []string{"test"},
			ChunkIDs: []int{1},
			Synopsis: "Simple synopsis",
			Sources: []domain.SourceExcerpt{
				{ChunkID: 1, File: "test.go", Content: "content"},
			},
		},
	}

	markdown, err := builder.BuildHybridMarkdown(
		context.Background(),
		"",
		clusters,
		nil,
		nil,
		false,
	)

	require.NoError(t, err)
	assert.Contains(t, markdown, "Simple Cluster")
	assert.NotContains(t, markdown, "⚠️ Conflict Summary")
	assert.NotContains(t, markdown, "💡 Example Snippets")
	assert.NotContains(t, markdown, "<details>") // No raw sources
}

func TestBuildHybridMarkdown_NoConflicts(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()

	clusters := []*domain.AggregatedCluster{
		{
			ID:       "cluster-1",
			Label:    "Test",
			Keywords: []string{"test"},
			ChunkIDs: []int{1},
			Synopsis: "test",
			Sources:  []domain.SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
		},
	}

	markdown, err := builder.BuildHybridMarkdown(
		context.Background(),
		"",
		clusters,
		[]*domain.ConflictInsight{},
		nil,
		false,
	)

	require.NoError(t, err)
	assert.NotContains(t, markdown, "⚠️ Conflict Summary")
}

func TestBuildHybridMarkdown_NoExamples(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()

	clusters := []*domain.AggregatedCluster{
		{
			ID:       "cluster-1",
			Label:    "Test",
			Keywords: []string{"test"},
			ChunkIDs: []int{1},
			Synopsis: "test",
			Sources:  []domain.SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
		},
	}

	markdown, err := builder.BuildHybridMarkdown(
		context.Background(),
		"",
		clusters,
		nil,
		[]*domain.PreservedExample{},
		false,
	)

	require.NoError(t, err)
	assert.NotContains(t, markdown, "💡 Example Snippets")
}

func TestBuildHybridMarkdown_CancelledContext(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	clusters := []*domain.AggregatedCluster{
		{
			ID:       "cluster-1",
			Label:    "Test",
			Keywords: []string{"test"},
			ChunkIDs: []int{1},
			Synopsis: "test",
			Sources:  []domain.SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
		},
	}

	markdown, err := builder.BuildHybridMarkdown(ctx, "", clusters, nil, nil, false)

	assert.Error(t, err)
	assert.Empty(t, markdown)
}

func TestWriteClusterSection(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()

	tests := []struct {
		name              string
		cluster           *domain.AggregatedCluster
		includeRawSources bool
		expectedContains  []string
		expectedNotContains []string
	}{
		{
			name: "Complete cluster with sources",
			cluster: &domain.AggregatedCluster{
				ID:       "cluster-1",
				Label:    "Test Cluster",
				Keywords: []string{"keyword1", "keyword2"},
				Synopsis: "Test synopsis",
				HighlightedPoints: []domain.HighlightedPoint{
					{Point: "Important", Importance: "high", ChunkID: 1},
				},
				Sources: []domain.SourceExcerpt{
					{ChunkID: 1, File: "test.go", Content: "source content"},
				},
			},
			includeRawSources: true,
			expectedContains: []string{
				"## Test Cluster (Cluster cluster-1)",
				"**Keywords:** keyword1, keyword2",
				"**Synopsis:** Test synopsis",
				"### Key Insights",
				"🔴 Important",
				"<details>",
				"Source Excerpts (1)",
			},
		},
		{
			name: "Cluster without raw sources",
			cluster: &domain.AggregatedCluster{
				ID:       "cluster-1",
				Label:    "Test",
				Keywords: []string{"test"},
				Synopsis: "synopsis",
				Sources: []domain.SourceExcerpt{
					{ChunkID: 1, File: "test.go", Content: "content"},
				},
			},
			includeRawSources: false,
			expectedContains: []string{
				"## Test (Cluster cluster-1)",
			},
			expectedNotContains: []string{
				"<details>",
			},
		},
		{
			name: "Cluster with security tag",
			cluster: &domain.AggregatedCluster{
				ID:       "cluster-1",
				Label:    "Security",
				Keywords: []string{"security"},
				Synopsis: "test",
				Sources: []domain.SourceExcerpt{
					{ChunkID: 1, File: "test.go", Content: "security encryption"},
				},
			},
			includeRawSources: true,
			expectedContains: []string{
				"🔴",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var md strings.Builder
			builder.writeClusterSection(&md, tt.cluster, tt.includeRawSources)
			result := md.String()

			for _, expected := range tt.expectedContains {
				assert.Contains(t, result, expected)
			}

			for _, notExpected := range tt.expectedNotContains {
				assert.NotContains(t, result, notExpected)
			}
		})
	}
}

func TestWriteConflictSection(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()

	tests := []struct {
		name             string
		conflicts        []*domain.ConflictInsight
		expectedContains []string
	}{
		{
			name: "Single conflict",
			conflicts: []*domain.ConflictInsight{
				{
					ID:          "c1",
					Description: "Test conflict",
					ChunkIDs:    []int{1, 2},
					Severity:    "high",
					Resolution:  "Fix it",
				},
			},
			expectedContains: []string{
				"## ⚠️ Conflict Summary",
				"Test conflict",
				"Severity: high",
				"Affected Chunks: [1 2]",
				"Resolution: Fix it",
			},
		},
		{
			name: "Multiple conflicts",
			conflicts: []*domain.ConflictInsight{
				{ID: "c1", Description: "First", ChunkIDs: []int{1, 2}, Severity: "high"},
				{ID: "c2", Description: "Second", ChunkIDs: []int{3, 4}, Severity: "medium"},
			},
			expectedContains: []string{
				"First",
				"Second",
				"Severity: high",
				"Severity: medium",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var md strings.Builder
			builder.writeConflictSection(&md, tt.conflicts)
			result := md.String()

			for _, expected := range tt.expectedContains {
				assert.Contains(t, result, expected)
			}
		})
	}
}

func TestWriteExampleSection(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()

	tests := []struct {
		name             string
		examples         []*domain.PreservedExample
		expectedContains []string
	}{
		{
			name: "Example with code block",
			examples: []*domain.PreservedExample{
				{
					ID:          "e1",
					Title:       "Test Example",
					Description: "Example description",
					Code:        "```go\nfunc test() {}\n```",
					ChunkID:     1,
				},
			},
			expectedContains: []string{
				"## 💡 Example Snippets",
				"### Test Example (Chunk 1)",
				"Example description",
				"```go",
				"func test() {}",
			},
		},
		{
			name: "Example without code block markers",
			examples: []*domain.PreservedExample{
				{
					ID:          "e1",
					Title:       "Plain Example",
					Description: "desc",
					Code:        "plain code",
					ChunkID:     1,
				},
			},
			expectedContains: []string{
				"Plain Example",
				"```\nplain code\n```",
			},
		},
		{
			name: "Example without description",
			examples: []*domain.PreservedExample{
				{
					ID:      "e1",
					Title:   "No Desc",
					Code:    "```code```",
					ChunkID: 1,
				},
			},
			expectedContains: []string{
				"### No Desc (Chunk 1)",
				"```code```",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var md strings.Builder
			builder.writeExampleSection(&md, tt.examples)
			result := md.String()

			for _, expected := range tt.expectedContains {
				assert.Contains(t, result, expected)
			}
		})
	}
}

func TestEscapeMarkdown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "No special characters",
			input:    "Normal text",
			expected: "Normal text",
		},
		{
			name:     "Asterisks",
			input:    "Text with *asterisks*",
			expected: "Text with \\*asterisks\\*",
		},
		{
			name:     "Underscores",
			input:    "Text with _underscores_",
			expected: "Text with \\_underscores\\_",
		},
		{
			name:     "Brackets",
			input:    "Text with [brackets]",
			expected: "Text with \\[brackets\\]",
		},
		{
			name:     "Angle brackets",
			input:    "Text with <angle> brackets",
			expected: "Text with \\<angle\\> brackets",
		},
		{
			name:     "Backslashes",
			input:    "Text with \\ backslash",
			expected: "Text with \\\\ backslash",
		},
		{
			name:     "Code block not escaped",
			input:    "```go\ncode\n```",
			expected: "```go\ncode\n```",
		},
		{
			name:     "Multiple special chars",
			input:    "*Bold* and _italic_ and [link]",
			expected: "\\*Bold\\* and \\_italic\\_ and \\[link\\]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := escapeMarkdown(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetImportanceEmoji(t *testing.T) {
	t.Parallel()

	tests := []struct {
		importance string
		expected   string
	}{
		{"high", "🔴"},
		{"HIGH", "🔴"},
		{"critical", "🔴"},
		{"medium", "🟡"},
		{"MEDIUM", "🟡"},
		{"low", "🟢"},
		{"LOW", "🟢"},
		{"unknown", "⚪"},
		{"", "⚪"},
	}

	for _, tt := range tests {
		t.Run(tt.importance, func(t *testing.T) {
			t.Parallel()

			result := getImportanceEmoji(tt.importance)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestBuildTags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		content  string
		expected []string
	}{
		{
			name:     "Security keyword",
			content:  "This has security issues",
			expected: []string{"🔴"},
		},
		{
			name:     "Encryption keyword",
			content:  "Encryption is broken",
			expected: []string{"🔴"},
		},
		{
			name:     "Secret keyword",
			content:  "Secret exposed",
			expected: []string{"🔴"},
		},
		{
			name:     "Conflict keyword",
			content:  "Conflict detected",
			expected: []string{"⚠️"},
		},
		{
			name:     "Warning keyword",
			content:  "Warning: issue found",
			expected: []string{"⚠️"},
		},
		{
			name:     "Legacy keyword",
			content:  "Legacy code",
			expected: []string{"⚙️"},
		},
		{
			name:     "Deprecated keyword",
			content:  "This is deprecated",
			expected: []string{"⚙️"},
		},
		{
			name:     "Multiple tags",
			content:  "Security warning in legacy code",
			expected: []string{"🔴", "⚠️", "⚙️"},
		},
		{
			name:     "No tags",
			content:  "Normal content",
			expected: []string{},
		},
		{
			name:     "Case insensitive",
			content:  "SECURITY WARNING",
			expected: []string{"🔴", "⚠️"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := buildTags(tt.content)

			if len(tt.expected) == 0 {
				assert.Empty(t, result)
			} else {
				for _, tag := range tt.expected {
					assert.Contains(t, result, tag)
				}
			}
		})
	}
}

func TestBuildHybridMarkdown_MultipleClustersSeparation(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()

	clusters := []*domain.AggregatedCluster{
		{
			ID:       "cluster-1",
			Label:    "First",
			Keywords: []string{"test"},
			ChunkIDs: []int{1},
			Synopsis: "First synopsis",
			Sources:  []domain.SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
		},
		{
			ID:       "cluster-2",
			Label:    "Second",
			Keywords: []string{"test"},
			ChunkIDs: []int{2},
			Synopsis: "Second synopsis",
			Sources:  []domain.SourceExcerpt{{ChunkID: 2, File: "test.go", Content: "test"}},
		},
	}

	markdown, err := builder.BuildHybridMarkdown(
		context.Background(),
		"",
		clusters,
		nil,
		nil,
		false,
	)

	require.NoError(t, err)

	// Check that clusters are separated by ---
	parts := strings.Split(markdown, "---")
	assert.GreaterOrEqual(t, len(parts), 2)
	assert.Contains(t, markdown, "First")
	assert.Contains(t, markdown, "Second")
}

func TestBuildHybridMarkdown_LLMSynthesisFormatting(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()

	clusters := []*domain.AggregatedCluster{
		{
			ID:       "cluster-1",
			Label:    "Test",
			Keywords: []string{"test"},
			ChunkIDs: []int{1},
			Synopsis: "test",
			Sources:  []domain.SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
		},
	}

	tests := []struct {
		name         string
		llmSynthesis string
		expectSep    bool
	}{
		{
			name:         "LLM synthesis with newline",
			llmSynthesis: "# Synthesis\n",
			expectSep:    true,
		},
		{
			name:         "LLM synthesis without newline",
			llmSynthesis: "# Synthesis",
			expectSep:    true,
		},
		{
			name:         "Empty LLM synthesis",
			llmSynthesis: "",
			expectSep:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			markdown, err := builder.BuildHybridMarkdown(
				context.Background(),
				tt.llmSynthesis,
				clusters,
				nil,
				nil,
				false,
			)

			require.NoError(t, err)

			if tt.expectSep {
				assert.Contains(t, markdown, "---")
			}

			if tt.llmSynthesis != "" {
				assert.Contains(t, markdown, strings.TrimSpace(tt.llmSynthesis))
			}
		})
	}
}

func TestBuildHybridMarkdown_EmptyFields(t *testing.T) {
	t.Parallel()

	builder := NewHybridMarkdownBuilder()

	cluster := &domain.AggregatedCluster{
		ID:                   "cluster-1",
		Label:                "Test",
		Keywords:             []string{},
		ChunkIDs:             []int{1},
		Synopsis:             "",
		HighlightedPoints:    []domain.HighlightedPoint{},
		RepresentativePoints: []string{},
		Sources:              []domain.SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
	}

	markdown, err := builder.BuildHybridMarkdown(
		context.Background(),
		"",
		[]*domain.AggregatedCluster{cluster},
		nil,
		nil,
		false,
	)

	require.NoError(t, err)
	assert.Contains(t, markdown, "## Test")
	// Should still generate valid markdown even with empty fields
	assert.NotEmpty(t, markdown)
}
