package aggregation

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/niklub/rulefy/internal/domain"
)

// ExampleCollector extracts and preserves code examples from clusters.
type ExampleCollector interface {
	// CollectExamples finds code examples in clusters and preserves them.
	CollectExamples(ctx context.Context, clusters []*domain.AggregatedCluster) ([]*domain.PreservedExample, error)
}

// CodeExampleCollector implements example collection by searching for code blocks.
type CodeExampleCollector struct{}

// NewCodeExampleCollector creates an example collector that extracts code snippets.
func NewCodeExampleCollector() *CodeExampleCollector {
	return &CodeExampleCollector{}
}

// CollectExamples searches clusters for code examples and extracts them.
func (c *CodeExampleCollector) CollectExamples(ctx context.Context, clusters []*domain.AggregatedCluster) ([]*domain.PreservedExample, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var examples []*domain.PreservedExample
	exampleID := 1

	for _, cluster := range clusters {
		// Check context periodically
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		// Search representative points first (higher quality)
		var foundExample *domain.PreservedExample
		for _, point := range cluster.RepresentativePoints {
			if isCodeExample(point) {
				foundExample = &domain.PreservedExample{
					ID:          fmt.Sprintf("example-%d", exampleID),
					Title:       createExampleTitle(cluster.Label, point),
					Description: extractDescription(point),
					Code:        extractCode(point),
					ChunkID:     getFirstChunkID(cluster),
				}
				break
			}
		}

		// If not found, search source contents
		if foundExample == nil {
			for _, source := range cluster.Sources {
				if isCodeExample(source.Content) {
					foundExample = &domain.PreservedExample{
						ID:          fmt.Sprintf("example-%d", exampleID),
						Title:       createExampleTitle(cluster.Label, source.Content),
						Description: extractDescription(source.Content),
						Code:        extractCode(source.Content),
						ChunkID:     source.ChunkID,
					}
					break
				}
			}
		}

		if foundExample != nil {
			examples = append(examples, foundExample)
			exampleID++
		}
	}

	return examples, nil
}

// isCodeExample checks if text contains a code example.
func isCodeExample(text string) bool {
	lowerText := strings.ToLower(text)

	// Check for code block markers
	if strings.Contains(text, "```") {
		return true
	}

	// Check for example keywords
	exampleKeywords := []string{"example", "sample", "snippet", "code"}
	for _, keyword := range exampleKeywords {
		if strings.Contains(lowerText, keyword) {
			return true
		}
	}

	// Check for common code patterns (function definitions, etc.)
	codePatterns := []regexp.Regexp{
		*regexp.MustCompile(`func\s+\w+\(`),           // Go functions
		*regexp.MustCompile(`function\s+\w+\(`),       // JavaScript functions
		*regexp.MustCompile(`def\s+\w+\(`),            // Python functions
		*regexp.MustCompile(`class\s+\w+`),            // Class definitions
		*regexp.MustCompile(`import\s+[\w.]+`),        // Import statements
		*regexp.MustCompile(`\w+\s*=\s*function\(`),   // Function assignments
	}

	for _, pattern := range codePatterns {
		if pattern.MatchString(text) {
			return true
		}
	}

	return false
}

// extractCode extracts code content from text.
func extractCode(text string) string {
	// First try to extract content between ``` markers
	codeBlockRegex := regexp.MustCompile("```[\\s\\S]*?```")
	matches := codeBlockRegex.FindAllString(text, -1)

	if len(matches) > 0 {
		// Return the first code block found
		return matches[0]
	}

	// If no code blocks, look for indented code (4 spaces or tab)
	lines := strings.Split(text, "\n")
	var codeLines []string
	inCodeBlock := false

	for _, line := range lines {
		// Check if line starts with 4 spaces or tab
		if len(line) > 0 && (strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")) {
			codeLines = append(codeLines, line)
			inCodeBlock = true
		} else if inCodeBlock && strings.TrimSpace(line) == "" {
			// Allow blank lines in code blocks
			codeLines = append(codeLines, line)
		} else if inCodeBlock {
			// End of code block
			break
		}
	}

	if len(codeLines) > 0 {
		return strings.Join(codeLines, "\n")
	}

	// No code found, return empty string
	return ""
}

// extractDescription extracts the descriptive text before code.
func extractDescription(text string) string {
	// Find the first code block or indented code
	codeBlockIdx := strings.Index(text, "```")
	if codeBlockIdx > 0 {
		// Return text before first code block
		description := strings.TrimSpace(text[:codeBlockIdx])
		return truncateToSentence(description)
	}

	// Check for indented code
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if len(line) > 0 && (strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")) {
			// Return text before indented code
			if i > 0 {
				description := strings.TrimSpace(strings.Join(lines[:i], "\n"))
				return truncateToSentence(description)
			}
			break
		}
	}

	// No code found, return first sentence
	return truncateToSentence(text)
}

// truncateToSentence truncates text to the first 1-2 sentences.
func truncateToSentence(text string) string {
	// Split by sentence-ending punctuation
	sentences := regexp.MustCompile(`[.!?]+\s+`).Split(text, -1)

	if len(sentences) == 0 {
		return text
	}

	// Return first sentence (or first two if first is very short)
	if len(sentences) == 1 {
		return strings.TrimSpace(sentences[0])
	}

	firstSentence := strings.TrimSpace(sentences[0])
	if len(firstSentence) < 40 && len(sentences) > 1 {
		// First sentence is short, include second
		secondSentence := strings.TrimSpace(sentences[1])
		return firstSentence + ". " + secondSentence
	}

	return firstSentence
}

// createExampleTitle generates a descriptive title for an example.
func createExampleTitle(clusterLabel, content string) string {
	// Try to extract a meaningful title from content
	lowerContent := strings.ToLower(content)

	// Check for explicit example titles
	if strings.Contains(lowerContent, "example:") {
		// Extract text after "example:"
		parts := strings.SplitN(content, ":", 2)
		if len(parts) > 1 {
			title := strings.TrimSpace(parts[1])
			// Take first line
			firstLine := strings.Split(title, "\n")[0]
			return truncateTitle(firstLine)
		}
	}

	// Check for function/class names in code
	funcRegex := regexp.MustCompile(`(?:func|function|def|class)\s+(\w+)`)
	matches := funcRegex.FindStringSubmatch(content)
	if len(matches) > 1 {
		return fmt.Sprintf("%s Example", capitalizeFirst(matches[1]))
	}

	// Default to cluster label
	return fmt.Sprintf("Example from %s", clusterLabel)
}

// truncateTitle truncates a title to a reasonable length.
func truncateTitle(title string) string {
	maxLength := 60
	if len(title) <= maxLength {
		return title
	}

	// Truncate at word boundary
	truncated := title[:maxLength]
	lastSpace := strings.LastIndex(truncated, " ")
	if lastSpace > 0 {
		truncated = truncated[:lastSpace]
	}

	return truncated + "..."
}

// getFirstChunkID safely gets the first chunk ID from a cluster.
func getFirstChunkID(cluster *domain.AggregatedCluster) int {
	if len(cluster.ChunkIDs) > 0 {
		return cluster.ChunkIDs[0]
	}
	return 0
}

// capitalizeFirst capitalizes the first letter of a string.
func capitalizeFirst(s string) string {
	if s == "" {
		return s
	}

	runes := []rune(s)
	if len(runes) == 0 {
		return s
	}

	runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
	return string(runes)
}
