package aggregation

import (
	"context"
	"testing"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCodeExampleCollector(t *testing.T) {
	t.Parallel()

	collector := NewCodeExampleCollector()
	assert.NotNil(t, collector)
}

func TestCollectExamples(t *testing.T) {
	t.Parallel()

	collector := NewCodeExampleCollector()

	tests := []struct {
		name          string
		clusters      []*domain.AggregatedCluster
		expectedCount int
	}{
		{
			name:          "No clusters",
			clusters:      []*domain.AggregatedCluster{},
			expectedCount: 0,
		},
		{
			name: "Cluster with code block in representative point",
			clusters: []*domain.AggregatedCluster{
				{
					ID:    "cluster-1",
					Label: "Test Cluster",
					RepresentativePoints: []string{
						"```go\nfunc main() {}\n```",
					},
					ChunkIDs: []int{1},
					Keywords: []string{"test"},
					Synopsis: "test",
					Sources:  []domain.SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
				},
			},
			expectedCount: 1,
		},
		{
			name: "Cluster with example keyword",
			clusters: []*domain.AggregatedCluster{
				{
					ID:    "cluster-1",
					Label: "Test Cluster",
					RepresentativePoints: []string{
						"Example usage of function",
					},
					ChunkIDs: []int{1},
					Keywords: []string{"test"},
					Synopsis: "test",
					Sources:  []domain.SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
				},
			},
			expectedCount: 1,
		},
		{
			name: "Cluster with code in source",
			clusters: []*domain.AggregatedCluster{
				{
					ID:                   "cluster-1",
					Label:                "Test Cluster",
					RepresentativePoints: []string{"Normal text"},
					Sources: []domain.SourceExcerpt{
						{ChunkID: 1, File: "test.go", Content: "```python\ndef hello():\n    pass\n```"},
					},
					ChunkIDs: []int{1},
					Keywords: []string{"test"},
					Synopsis: "test",
				},
			},
			expectedCount: 1,
		},
		{
			name: "Cluster without examples",
			clusters: []*domain.AggregatedCluster{
				{
					ID:                   "cluster-1",
					Label:                "Test Cluster",
					RepresentativePoints: []string{"Normal text"},
					Sources: []domain.SourceExcerpt{
						{ChunkID: 1, File: "test.go", Content: "Normal content"},
					},
					ChunkIDs: []int{1},
					Keywords: []string{"test"},
					Synopsis: "test",
				},
			},
			expectedCount: 0,
		},
		{
			name: "Multiple clusters with examples",
			clusters: []*domain.AggregatedCluster{
				{
					ID:                   "cluster-1",
					Label:                "Cluster 1",
					RepresentativePoints: []string{"```go\ncode\n```"},
					ChunkIDs:             []int{1},
					Keywords:             []string{"test"},
					Synopsis:             "test",
					Sources:              []domain.SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
				},
				{
					ID:                   "cluster-2",
					Label:                "Cluster 2",
					RepresentativePoints: []string{"Example code"},
					ChunkIDs:             []int{2},
					Keywords:             []string{"test"},
					Synopsis:             "test",
					Sources:              []domain.SourceExcerpt{{ChunkID: 2, File: "test.go", Content: "test"}},
				},
			},
			expectedCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			examples, err := collector.CollectExamples(context.Background(), tt.clusters)

			require.NoError(t, err)
			assert.Len(t, examples, tt.expectedCount)

			// Verify each example has required fields
			for _, example := range examples {
				assert.NotEmpty(t, example.ID)
				assert.NotEmpty(t, example.Title)
				assert.NotZero(t, example.ChunkID)
			}
		})
	}
}

func TestCollectExamples_CancelledContext(t *testing.T) {
	t.Parallel()

	collector := NewCodeExampleCollector()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	clusters := []*domain.AggregatedCluster{
		{
			ID:                   "cluster-1",
			Label:                "Test",
			RepresentativePoints: []string{"```code```"},
			ChunkIDs:             []int{1},
			Keywords:             []string{"test"},
			Synopsis:             "test",
			Sources:              []domain.SourceExcerpt{{ChunkID: 1, File: "test.go", Content: "test"}},
		},
	}

	examples, err := collector.CollectExamples(ctx, clusters)

	assert.Error(t, err)
	assert.Nil(t, examples)
}

func TestIsCodeExample(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		text     string
		expected bool
	}{
		{"Empty text", "", false},
		{"Code block", "```go\nfunc main() {}\n```", true},
		{"Example keyword", "This is an example", true},
		{"Sample keyword", "Sample code here", true},
		{"Snippet keyword", "Code snippet:", true},
		{"Go function", "func Process(data string) error {", true},
		{"JavaScript function", "function handleClick() {", true},
		{"Python function", "def calculate():", true},
		{"Class definition", "class MyClass {", true},
		{"Import statement", "import fmt", true},
		{"Function assignment", "const handler = function() {", true},
		{"Normal text", "This is normal text", false},
		{"No code patterns", "Just some description", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := isCodeExample(tt.text)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestExtractCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		text     string
		expected string
	}{
		{
			name:     "Code block",
			text:     "Description\n```go\nfunc main() {}\n```\nMore text",
			expected: "```go\nfunc main() {}\n```",
		},
		{
			name:     "Multiple code blocks",
			text:     "```python\ncode1\n```\ntext\n```python\ncode2\n```",
			expected: "```python\ncode1\n```",
		},
		{
			name:     "No code blocks",
			text:     "Just plain text",
			expected: "",
		},
		{
			name:     "Indented code",
			text:     "Description:\n    code line 1\n    code line 2\nNormal text",
			expected: "    code line 1\n    code line 2",
		},
		{
			name:     "Tab indented code",
			text:     "Description:\n\tcode line 1\n\tcode line 2",
			expected: "\tcode line 1\n\tcode line 2",
		},
		{
			name:     "Empty string",
			text:     "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := extractCode(tt.text)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestExtractDescription(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		text     string
		expected string
	}{
		{
			name:     "Text before code block",
			text:     "This is a description.\n```go\ncode\n```",
			expected: "This is a description.",
		},
		{
			name:     "Text before indented code",
			text:     "Description here\n    code line",
			expected: "Description here",
		},
		{
			name:     "No code",
			text:     "Just a simple sentence. And another one.",
			expected: "Just a simple sentence. And another one.",
		},
		{
			name:     "Very short first sentence",
			text:     "Hi. This is a longer second sentence with more details.",
			expected: "Hi. This is a longer second sentence with more details.",
		},
		{
			name:     "Long first sentence",
			text:     "This is a reasonably long first sentence with enough content. Second sentence.",
			expected: "This is a reasonably long first sentence with enough content",
		},
		{
			name:     "Empty string",
			text:     "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := extractDescription(tt.text)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTruncateToSentence(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		text     string
		expected string
	}{
		{
			name:     "Single sentence",
			text:     "This is one sentence.",
			expected: "This is one sentence.",
		},
		{
			name:     "Multiple sentences",
			text:     "First sentence. Second sentence.",
			expected: "First sentence. Second sentence.",
		},
		{
			name:     "Short first sentence",
			text:     "Hi. This is a longer second sentence.",
			expected: "Hi. This is a longer second sentence.",
		},
		{
			name:     "No punctuation",
			text:     "Just text without ending",
			expected: "Just text without ending",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := truncateToSentence(tt.text)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCreateExampleTitle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		clusterLabel string
		content      string
		expected     string
	}{
		{
			name:         "With explicit example title",
			clusterLabel: "Test Cluster",
			content:      "Example: Using the API",
			expected:     "Using the API",
		},
		{
			name:         "With function name",
			clusterLabel: "Test Cluster",
			content:      "```go\nfunc ProcessData() {}\n```",
			expected:     "ProcessData Example",
		},
		{
			name:         "With class name",
			clusterLabel: "Test Cluster",
			content:      "class MyHandler {\n}",
			expected:     "MyHandler Example",
		},
		{
			name:         "Default to cluster label",
			clusterLabel: "Test Cluster",
			content:      "Some normal content",
			expected:     "Example from Test Cluster",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := createExampleTitle(tt.clusterLabel, tt.content)
			assert.Contains(t, result, tt.expected)
		})
	}
}

func TestTruncateTitle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		title    string
		maxLen   int
		truncate bool
	}{
		{
			name:     "Short title",
			title:    "Short",
			maxLen:   60,
			truncate: false,
		},
		{
			name:     "Long title",
			title:    "This is a very long title that exceeds the maximum allowed length and should be truncated",
			maxLen:   60,
			truncate: true,
		},
		{
			name:     "Exactly max length",
			title:    "This title is exactly sixty characters long for testing now",
			maxLen:   60,
			truncate: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := truncateTitle(tt.title)

			if tt.truncate {
				assert.LessOrEqual(t, len(result), 65) // max + "..."
				assert.Contains(t, result, "...")
			} else {
				assert.Equal(t, tt.title, result)
			}
		})
	}
}

func TestGetFirstChunkID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		cluster  *domain.AggregatedCluster
		expected int
	}{
		{
			name:     "Empty chunk IDs",
			cluster:  &domain.AggregatedCluster{ChunkIDs: []int{}},
			expected: 0,
		},
		{
			name:     "Single chunk ID",
			cluster:  &domain.AggregatedCluster{ChunkIDs: []int{42}},
			expected: 42,
		},
		{
			name:     "Multiple chunk IDs",
			cluster:  &domain.AggregatedCluster{ChunkIDs: []int{10, 20, 30}},
			expected: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := getFirstChunkID(tt.cluster)
			assert.Equal(t, tt.expected, result)
		})
	}
}
