package analysis

import (
	"context"
	"regexp"
	"sort"
	"strings"
)

// KeywordExtractor extracts significant keywords from text.
// It uses frequency-based ranking with stop word filtering.
type KeywordExtractor interface {
	// Extract returns the top N keywords from the given text.
	// Keywords are returned in descending order of frequency.
	Extract(ctx context.Context, text string, limit int) ([]string, error)
}

// DefaultKeywordExtractor implements KeywordExtractor with stop word filtering.
type DefaultKeywordExtractor struct {
	stopWords map[string]bool
	tokenizer *regexp.Regexp
}

// NewDefaultKeywordExtractor creates a keyword extractor with default stop words.
// The stop words list matches the TypeScript implementation exactly.
func NewDefaultKeywordExtractor() KeywordExtractor {
	return &DefaultKeywordExtractor{
		stopWords: makeStopWords(),
		tokenizer: regexp.MustCompile(`[a-z][\w-]{3,}`),
	}
}

// NewKeywordExtractorWithStopWords creates a keyword extractor with custom stop words.
func NewKeywordExtractorWithStopWords(stopWords []string) KeywordExtractor {
	stopWordMap := make(map[string]bool, len(stopWords))
	for _, word := range stopWords {
		stopWordMap[strings.ToLower(word)] = true
	}

	return &DefaultKeywordExtractor{
		stopWords: stopWordMap,
		tokenizer: regexp.MustCompile(`[a-z][\w-]{3,}`),
	}
}

// makeStopWords returns the exact 40 stop words from the TypeScript implementation.
func makeStopWords() map[string]bool {
	words := []string{
		"the", "and", "for", "with", "that", "from", "this", "into",
		"when", "using", "used", "each", "such", "must", "should",
		"could", "would", "while", "where", "through", "also", "very",
		"more", "than", "have", "their", "about", "your", "those",
		"these", "which", "being", "ensure", "ensures", "make",
		"provides", "providing", "support", "supports", "across",
	}

	stopWordMap := make(map[string]bool, len(words))
	for _, word := range words {
		stopWordMap[word] = true
	}

	return stopWordMap
}

// Extract extracts keywords from text using frequency-based ranking.
// It tokenizes the text, filters stop words, and returns the top N by frequency.
func (e *DefaultKeywordExtractor) Extract(ctx context.Context, text string, limit int) ([]string, error) {
	// Check context
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Handle empty text
	if text == "" {
		return []string{}, nil
	}

	// Handle zero or negative limit
	if limit <= 0 {
		return []string{}, nil
	}

	// Convert to lowercase for matching
	lowerText := strings.ToLower(text)

	// Find all tokens matching the pattern
	matches := e.tokenizer.FindAllString(lowerText, -1)

	// Count frequencies, filtering stop words
	frequencies := make(map[string]int)
	for _, match := range matches {
		if !e.stopWords[match] {
			frequencies[match]++
		}
	}

	// Check context after processing
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Convert to slice for sorting
	type keywordCount struct {
		word  string
		count int
	}

	keywords := make([]keywordCount, 0, len(frequencies))
	for word, count := range frequencies {
		keywords = append(keywords, keywordCount{word, count})
	}

	// Sort by frequency (descending), then alphabetically for ties
	sort.Slice(keywords, func(i, j int) bool {
		if keywords[i].count != keywords[j].count {
			return keywords[i].count > keywords[j].count
		}
		return keywords[i].word < keywords[j].word
	})

	// Take top N keywords
	maxKeywords := limit
	if maxKeywords > len(keywords) {
		maxKeywords = len(keywords)
	}

	result := make([]string, maxKeywords)
	for i := 0; i < maxKeywords; i++ {
		result[i] = keywords[i].word
	}

	return result, nil
}
