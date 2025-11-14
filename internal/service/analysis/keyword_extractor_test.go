package analysis

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDefaultKeywordExtractor(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	require.NotNil(t, extractor)

	de, ok := extractor.(*DefaultKeywordExtractor)
	require.True(t, ok)
	assert.NotNil(t, de.stopWords)
	assert.NotNil(t, de.tokenizer)

	// Verify stop words count (40 stop words)
	assert.Equal(t, 40, len(de.stopWords))
}

func TestNewKeywordExtractorWithStopWords(t *testing.T) {
	t.Parallel()

	customStopWords := []string{"test", "example", "sample"}
	extractor := NewKeywordExtractorWithStopWords(customStopWords)
	require.NotNil(t, extractor)

	de, ok := extractor.(*DefaultKeywordExtractor)
	require.True(t, ok)
	assert.Equal(t, len(customStopWords), len(de.stopWords))
	assert.True(t, de.stopWords["test"])
	assert.True(t, de.stopWords["example"])
	assert.True(t, de.stopWords["sample"])
}

func TestKeywordExtractor_Extract_EmptyText(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	keywords, err := extractor.Extract(ctx, "", 10)
	require.NoError(t, err)
	assert.Empty(t, keywords)
}

func TestKeywordExtractor_Extract_ZeroLimit(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	keywords, err := extractor.Extract(ctx, "test example code", 0)
	require.NoError(t, err)
	assert.Empty(t, keywords)
}

func TestKeywordExtractor_Extract_NegativeLimit(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	keywords, err := extractor.Extract(ctx, "test example code", -5)
	require.NoError(t, err)
	assert.Empty(t, keywords)
}

func TestKeywordExtractor_Extract_SimpleText(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	text := "The authentication system uses security tokens for validation."
	keywords, err := extractor.Extract(ctx, text, 5)
	require.NoError(t, err)

	// Should extract meaningful words, filtering stop words
	assert.NotEmpty(t, keywords)
	assert.LessOrEqual(t, len(keywords), 5)

	// Verify stop words are not included
	for _, kw := range keywords {
		assert.NotEqual(t, "the", kw)
		assert.NotEqual(t, "for", kw)
	}
}

func TestKeywordExtractor_Extract_StopWordsFiltered(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	// Text with many stop words
	text := "The system provides support for authentication and ensures security."
	keywords, err := extractor.Extract(ctx, text, 10)
	require.NoError(t, err)

	// Stop words should be filtered
	stopWords := []string{"the", "for", "and", "provides", "support", "ensures"}
	for _, kw := range keywords {
		for _, stopWord := range stopWords {
			assert.NotEqual(t, stopWord, kw, "Stop word %q should be filtered", stopWord)
		}
	}
}

func TestKeywordExtractor_Extract_MinimumLength(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	// Text with short words
	text := "go run cmd app for api web dev job"
	keywords, err := extractor.Extract(ctx, text, 10)
	require.NoError(t, err)

	// Only words with 4+ characters should be included (after first character)
	// Pattern is [a-z][\w-]{3,} which means: 1 letter + at least 3 more chars = 4+ total
	for _, kw := range keywords {
		assert.GreaterOrEqual(t, len(kw), 4, "Keyword %q should be at least 4 characters", kw)
	}
}

func TestKeywordExtractor_Extract_FrequencyRanking(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	// Text where "authentication" appears most frequently
	text := "authentication system authentication module authentication process"
	keywords, err := extractor.Extract(ctx, text, 5)
	require.NoError(t, err)

	require.NotEmpty(t, keywords)
	// "authentication" should be first (appears 3 times)
	assert.Equal(t, "authentication", keywords[0])
}

func TestKeywordExtractor_Extract_CaseInsensitive(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	text := "Authentication AUTHENTICATION authentication"
	keywords, err := extractor.Extract(ctx, text, 5)
	require.NoError(t, err)

	require.Len(t, keywords, 1)
	assert.Equal(t, "authentication", keywords[0])
}

func TestKeywordExtractor_Extract_HyphenatedWords(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	text := "The multi-factor authentication uses two-step verification."
	keywords, err := extractor.Extract(ctx, text, 5)
	require.NoError(t, err)

	// Should extract hyphenated words
	assert.Contains(t, keywords, "multi-factor")
	assert.Contains(t, keywords, "two-step")
}

func TestKeywordExtractor_Extract_LimitRespected(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	text := strings.Repeat("alpha bravo charlie delta echo foxtrot golf hotel india juliet ", 10)

	tests := []struct {
		name  string
		limit int
	}{
		{"limit 1", 1},
		{"limit 5", 5},
		{"limit 10", 10},
		{"limit 20", 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			keywords, err := extractor.Extract(ctx, text, tt.limit)
			require.NoError(t, err)
			assert.LessOrEqual(t, len(keywords), tt.limit)
		})
	}
}

func TestKeywordExtractor_Extract_ContextCancellation(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	text := "test authentication system"
	_, err := extractor.Extract(ctx, text, 10)
	require.Error(t, err)
}

func TestKeywordExtractor_Extract_AlphanumericWords(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	text := "The system uses oauth2 and http2 protocols with base64 encoding."
	keywords, err := extractor.Extract(ctx, text, 10)
	require.NoError(t, err)

	// Should extract alphanumeric words
	assert.Contains(t, keywords, "oauth2")
	assert.Contains(t, keywords, "http2")
	assert.Contains(t, keywords, "base64")
}

func TestKeywordExtractor_Extract_SpecialCharactersIgnored(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	text := "The authentication! system? uses, tokens; for: validation."
	keywords, err := extractor.Extract(ctx, text, 10)
	require.NoError(t, err)

	// Should extract clean words without punctuation
	assert.NotEmpty(t, keywords)
	for _, kw := range keywords {
		assert.NotContains(t, kw, "!")
		assert.NotContains(t, kw, "?")
		assert.NotContains(t, kw, ",")
		assert.NotContains(t, kw, ";")
		assert.NotContains(t, kw, ":")
	}
}

func TestKeywordExtractor_Extract_UnicodeText(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	text := "The système uses autenticación and 验证 mechanisms."
	keywords, err := extractor.Extract(ctx, text, 10)
	require.NoError(t, err)

	// Should only extract ASCII words (pattern is [a-z][\w-]{3,})
	for _, kw := range keywords {
		for _, r := range kw {
			assert.True(t, (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-',
				"Keyword %q contains non-ASCII character %c", kw, r)
		}
	}
}

func TestKeywordExtractor_Extract_DeterministicOrder(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	text := "alpha bravo charlie alpha bravo alpha"

	// Extract multiple times
	results := make([][]string, 3)
	for i := 0; i < 3; i++ {
		keywords, err := extractor.Extract(ctx, text, 5)
		require.NoError(t, err)
		results[i] = keywords
	}

	// All results should be identical
	for i := 1; i < len(results); i++ {
		assert.Equal(t, results[0], results[i])
	}

	// Verify order: alpha (3), bravo (2), charlie (1)
	assert.Equal(t, "alpha", results[0][0])
	assert.Equal(t, "bravo", results[0][1])
	assert.Equal(t, "charlie", results[0][2])
}

func TestKeywordExtractor_Extract_AllStopWords(t *testing.T) {
	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	// Text with only stop words
	text := "the and for with that from this into when using"
	keywords, err := extractor.Extract(ctx, text, 10)
	require.NoError(t, err)

	// Should return empty since all are stop words
	assert.Empty(t, keywords)
}

func TestKeywordExtractor_Extract_LargeText(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping large text test in short mode")
	}

	t.Parallel()

	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()

	// Create large text
	text := strings.Repeat("authentication security validation authorization encryption decryption tokens session management ", 1000)

	start := time.Now()
	keywords, err := extractor.Extract(ctx, text, 15)
	duration := time.Since(start)

	require.NoError(t, err)
	assert.Len(t, keywords, 9) // Unique words

	// Should be fast (<200ms for large text with regex)
	assert.Less(t, duration, 200*time.Millisecond, "Extraction took too long: %v", duration)
}

// Benchmark keyword extraction
func BenchmarkKeywordExtractor_Extract_Small(b *testing.B) {
	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()
	text := "The authentication system uses security tokens for validation."

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = extractor.Extract(ctx, text, 15)
	}
}

func BenchmarkKeywordExtractor_Extract_Medium(b *testing.B) {
	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()
	text := strings.Repeat("authentication security validation authorization encryption ", 100)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = extractor.Extract(ctx, text, 15)
	}
}

func BenchmarkKeywordExtractor_Extract_Large(b *testing.B) {
	extractor := NewDefaultKeywordExtractor()
	ctx := context.Background()
	text := strings.Repeat("authentication security validation authorization encryption ", 1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = extractor.Extract(ctx, text, 15)
	}
}

func TestStopWordsExactMatch(t *testing.T) {
	t.Parallel()

	// Verify exact list of 40 stop words from TypeScript
	expectedStopWords := []string{
		"the", "and", "for", "with", "that", "from", "this", "into",
		"when", "using", "used", "each", "such", "must", "should",
		"could", "would", "while", "where", "through", "also", "very",
		"more", "than", "have", "their", "about", "your", "those",
		"these", "which", "being", "ensure", "ensures", "make",
		"provides", "providing", "support", "supports", "across",
	}

	stopWords := makeStopWords()

	// Verify count
	assert.Equal(t, 40, len(stopWords))
	assert.Equal(t, len(expectedStopWords), len(stopWords))

	// Verify each stop word is present
	for _, word := range expectedStopWords {
		assert.True(t, stopWords[word], "Stop word %q should be present", word)
	}
}
