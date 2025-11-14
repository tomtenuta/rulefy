package analysis

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDefaultInsightExtractor(t *testing.T) {
	t.Parallel()

	keywordExtractor := NewDefaultKeywordExtractor()
	extractor := NewDefaultInsightExtractor(keywordExtractor)

	require.NotNil(t, extractor)
	de, ok := extractor.(*DefaultInsightExtractor)
	require.True(t, ok)
	assert.NotNil(t, de.keywordExtractor)
	assert.NotNil(t, de.sectionRegex)
	assert.NotNil(t, de.codeBlockRegex)
}

func TestInsightExtractor_ExtractSection(t *testing.T) {
	t.Parallel()

	extractor := createTestExtractor()

	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "with section tags",
			content:  "prefix <new_insights>actual content</new_insights> suffix",
			expected: "actual content",
		},
		{
			name:     "multiline section",
			content:  "<new_insights>\nline 1\nline 2\n</new_insights>",
			expected: "\nline 1\nline 2\n",
		},
		{
			name:     "no section tags",
			content:  "just plain content",
			expected: "",
		},
		{
			name:     "case insensitive",
			content:  "<NEW_INSIGHTS>content</NEW_INSIGHTS>",
			expected: "content",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := extractor.extractSection(tt.content)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestInsightExtractor_CleanMarkdown(t *testing.T) {
	t.Parallel()

	extractor := createTestExtractor()

	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "remove code blocks",
			content:  "text ```code block``` more text",
			expected: "text  more text",
		},
		{
			name:     "remove HTML tags",
			content:  "text <div>html</div> more text",
			expected: "text html more text",
		},
		{
			name:     "remove bold markers",
			content:  "text **bold** more text",
			expected: "text bold more text",
		},
		{
			name:     "remove backticks",
			content:  "text `code` more text",
			expected: "text code more text",
		},
		{
			name: "all combined",
			content: `# Title
**Bold text** and ` + "`code`" + `
` + "```\ncode block\n```" + `
<div>HTML</div>
Plain text`,
			expected: "# Title\nBold text and code\n\nHTML\nPlain text",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := extractor.cleanMarkdown(tt.content)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestInsightExtractor_ExtractBulletPoints(t *testing.T) {
	t.Parallel()

	extractor := createTestExtractor()

	tests := []struct {
		name     string
		content  string
		expected []string
	}{
		{
			name:     "dash bullets",
			content:  "- First point\n- Second point\n- Third point",
			expected: []string{"First point", "Second point", "Third point"},
		},
		{
			name:     "asterisk bullets",
			content:  "* First point\n* Second point",
			expected: []string{"First point", "Second point"},
		},
		{
			name:     "numbered bullets",
			content:  "1. First point\n2. Second point\n3. Third point",
			expected: []string{"First point", "Second point", "Third point"},
		},
		{
			name:     "mixed bullets",
			content:  "- Dash point\n* Asterisk point\n1. Numbered point",
			expected: []string{"Dash point", "Asterisk point", "Numbered point"},
		},
		{
			name:     "with extra whitespace",
			content:  "-   Padded   \n*   More padding   ",
			expected: []string{"Padded", "More padding"},
		},
		{
			name:     "no bullets",
			content:  "Just plain text\nNo bullets here",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := extractor.extractBulletPoints(tt.content)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestInsightExtractor_CreateSummary(t *testing.T) {
	t.Parallel()

	extractor := createTestExtractor()

	tests := []struct {
		name         string
		bulletPoints []string
		content      string
		maxLength    int
	}{
		{
			name:         "from 3 bullets",
			bulletPoints: []string{"First", "Second", "Third", "Fourth"},
			content:      "",
			maxLength:    280,
		},
		{
			name:         "from 2 bullets when 3 too long",
			bulletPoints: []string{strings.Repeat("a", 100), strings.Repeat("b", 100), strings.Repeat("c", 100)},
			content:      "",
			maxLength:    280,
		},
		{
			name:         "from 1 bullet",
			bulletPoints: []string{"Single bullet point"},
			content:      "",
			maxLength:    280,
		},
		{
			name:         "from content when no bullets",
			bulletPoints: []string{},
			content:      "This is the first sentence. This is the second sentence. This is the third.",
			maxLength:    280,
		},
		{
			name:         "truncate long content",
			bulletPoints: []string{},
			content:      strings.Repeat("x", 500),
			maxLength:    280,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := extractor.createSummary(tt.bulletPoints, tt.content)
			assert.NotEmpty(t, result)
			assert.LessOrEqual(t, len(result), tt.maxLength)
		})
	}
}

func TestInsightExtractor_ExtractSentences(t *testing.T) {
	t.Parallel()

	extractor := createTestExtractor()

	tests := []struct {
		name     string
		content  string
		minCount int
	}{
		{
			name:     "multiple sentences",
			content:  "First sentence. Second sentence! Third sentence? Fourth.",
			minCount: 3, // Last "Fourth." is too short (< 10 chars)
		},
		{
			name:     "with newlines",
			content:  "First sentence.\nSecond sentence.\n",
			minCount: 2,
		},
		{
			name:     "no sentences",
			content:  "just words",
			minCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := extractor.extractSentences(tt.content)
			assert.GreaterOrEqual(t, len(result), tt.minCount)
		})
	}
}

func TestInsightExtractor_CalculateImportanceScore(t *testing.T) {
	t.Parallel()

	extractor := createTestExtractor()

	tests := []struct {
		name         string
		summary      string
		bulletPoints []string
		minScore     float64
		maxScore     float64
	}{
		{
			name:         "short summary no bullets",
			summary:      "Short",
			bulletPoints: []string{},
			minScore:     0.0,
			maxScore:     0.1,
		},
		{
			name:         "long summary no bullets",
			summary:      strings.Repeat("x", 280),
			bulletPoints: []string{},
			minScore:     0.8,
			maxScore:     1.0,
		},
		{
			name:         "no summary many bullets",
			summary:      "",
			bulletPoints: []string{"a", "b", "c", "d", "e"},
			minScore:     0.4,
			maxScore:     0.6,
		},
		{
			name:         "long summary many bullets",
			summary:      strings.Repeat("x", 280),
			bulletPoints: []string{"a", "b", "c", "d", "e"},
			minScore:     1.0,
			maxScore:     1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			score := extractor.calculateImportanceScore(tt.summary, tt.bulletPoints)
			assert.GreaterOrEqual(t, score, tt.minScore)
			assert.LessOrEqual(t, score, tt.maxScore)
			assert.GreaterOrEqual(t, score, 0.0)
			assert.LessOrEqual(t, score, 1.0)
		})
	}
}

func TestInsightExtractor_ExtractFromContent(t *testing.T) {
	t.Parallel()

	keywordExtractor := NewDefaultKeywordExtractor()
	extractor := NewDefaultInsightExtractor(keywordExtractor)
	ctx := context.Background()

	content := `
<new_insights>
# Analysis Results

Key findings:
- Authentication uses JWT tokens
- Security headers are configured
- Rate limiting is implemented

The system provides comprehensive authentication and authorization.
</new_insights>
`

	insight, err := extractor.ExtractFromContent(ctx, content, 1, "test.md")
	require.NoError(t, err)
	require.NotNil(t, insight)

	assert.Equal(t, 1, insight.ChunkID)
	assert.Equal(t, "test.md", insight.SourceFile)
	assert.NotEmpty(t, insight.Summary)
	assert.NotEmpty(t, insight.BulletPoints)
	assert.NotEmpty(t, insight.Keywords)
	assert.GreaterOrEqual(t, insight.ImportanceScore, 0.0)
	assert.LessOrEqual(t, insight.ImportanceScore, 1.0)
}

func TestInsightExtractor_ExtractFromContent_WithoutTags(t *testing.T) {
	t.Parallel()

	keywordExtractor := NewDefaultKeywordExtractor()
	extractor := NewDefaultInsightExtractor(keywordExtractor)
	ctx := context.Background()

	content := `
- Authentication system
- Security validation
- Token management
`

	insight, err := extractor.ExtractFromContent(ctx, content, 0, "test.md")
	require.NoError(t, err)
	require.NotNil(t, insight)

	assert.Equal(t, 0, insight.ChunkID)
	assert.Len(t, insight.BulletPoints, 3)
}

func TestInsightExtractor_ExtractFromContent_ContextCancellation(t *testing.T) {
	t.Parallel()

	keywordExtractor := NewDefaultKeywordExtractor()
	extractor := NewDefaultInsightExtractor(keywordExtractor)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	content := "test content"
	_, err := extractor.ExtractFromContent(ctx, content, 0, "test.md")
	require.Error(t, err)
}

func TestInsightExtractor_ExtractInsights(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping file I/O test in short mode")
	}

	t.Parallel()

	// Create temp directory with test files
	tmpDir := t.TempDir()

	// Create test chunk files
	chunks := []struct {
		filename string
		content  string
	}{
		{
			filename: "chunk-0.txt",
			content: `<new_insights>
- Authentication implementation
- Security best practices
</new_insights>`,
		},
		{
			filename: "chunk-1.md",
			content: `<new_insights>
- Database schema
- Query optimization
</new_insights>`,
		},
		{
			filename: "ignored.json",
			content:  "should be ignored",
		},
	}

	for _, chunk := range chunks {
		path := filepath.Join(tmpDir, chunk.filename)
		err := os.WriteFile(path, []byte(chunk.content), 0644)
		require.NoError(t, err)
	}

	// Extract insights
	keywordExtractor := NewDefaultKeywordExtractor()
	extractor := NewDefaultInsightExtractor(keywordExtractor)
	ctx := context.Background()

	insights, err := extractor.ExtractInsights(ctx, tmpDir)
	require.NoError(t, err)

	// Should have 2 insights (ignoring .json file)
	assert.Len(t, insights, 2)

	for _, insight := range insights {
		assert.NotEmpty(t, insight.SourceFile)
		assert.NotEmpty(t, insight.Summary)
		assert.NotEmpty(t, insight.BulletPoints)
	}
}

func TestInsightExtractor_ExtractInsights_EmptyDirectory(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	keywordExtractor := NewDefaultKeywordExtractor()
	extractor := NewDefaultInsightExtractor(keywordExtractor)
	ctx := context.Background()

	insights, err := extractor.ExtractInsights(ctx, tmpDir)
	require.NoError(t, err)
	assert.Empty(t, insights)
}

func TestInsightExtractor_ExtractInsights_InvalidDirectory(t *testing.T) {
	t.Parallel()

	keywordExtractor := NewDefaultKeywordExtractor()
	extractor := NewDefaultInsightExtractor(keywordExtractor)
	ctx := context.Background()

	_, err := extractor.ExtractInsights(ctx, "/nonexistent/directory")
	require.Error(t, err)
}

func TestInsightExtractor_ExtractInsights_ContextCancellation(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	// Create test file
	err := os.WriteFile(filepath.Join(tmpDir, "test.txt"), []byte("content"), 0644)
	require.NoError(t, err)

	keywordExtractor := NewDefaultKeywordExtractor()
	extractor := NewDefaultInsightExtractor(keywordExtractor)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = extractor.ExtractInsights(ctx, tmpDir)
	require.Error(t, err)
}

// Helper function to create a test extractor
func createTestExtractor() *DefaultInsightExtractor {
	keywordExtractor := NewDefaultKeywordExtractor()
	extractor := NewDefaultInsightExtractor(keywordExtractor)
	return extractor.(*DefaultInsightExtractor)
}

// Benchmark extraction performance
func BenchmarkInsightExtractor_ExtractFromContent(b *testing.B) {
	keywordExtractor := NewDefaultKeywordExtractor()
	extractor := NewDefaultInsightExtractor(keywordExtractor)
	ctx := context.Background()

	content := `
<new_insights>
# Analysis

Key points:
- Authentication using JWT
- Authorization with RBAC
- Session management
- Token refresh strategy
- Security headers configured

The system implements a comprehensive authentication and authorization framework.
</new_insights>
`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = extractor.ExtractFromContent(ctx, content, 0, "test.md")
	}
}
