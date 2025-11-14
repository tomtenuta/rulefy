package analysis

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/niklub/rulefy/internal/domain"
)

// InsightExtractor extracts structured insights from LLM-generated chunk analysis.
// It parses markdown-formatted responses to extract summaries, bullet points, and keywords.
type InsightExtractor interface {
	// ExtractInsights processes all chunk files in a directory and extracts insights.
	ExtractInsights(ctx context.Context, chunksDir string) ([]*domain.ChunkInsight, error)

	// ExtractFromContent parses a single chunk's content and extracts insight.
	ExtractFromContent(ctx context.Context, content string, chunkID int, sourceFile string) (*domain.ChunkInsight, error)
}

// DefaultInsightExtractor implements InsightExtractor with regex-based parsing.
type DefaultInsightExtractor struct {
	keywordExtractor KeywordExtractor
	sectionRegex     *regexp.Regexp
	codeBlockRegex   *regexp.Regexp
	htmlTagRegex     *regexp.Regexp
	boldRegex        *regexp.Regexp
	italicRegex      *regexp.Regexp
	bulletRegex      *regexp.Regexp
}

// NewDefaultInsightExtractor creates an insight extractor with default configuration.
func NewDefaultInsightExtractor(keywordExtractor KeywordExtractor) InsightExtractor {
	return &DefaultInsightExtractor{
		keywordExtractor: keywordExtractor,
		sectionRegex:     regexp.MustCompile(`(?i)<new_insights>([\s\S]*?)</new_insights>`),
		codeBlockRegex:   regexp.MustCompile("```[\\s\\S]*?```"),
		htmlTagRegex:     regexp.MustCompile("<[^>]*>"),
		boldRegex:        regexp.MustCompile(`\*\*`),
		italicRegex:      regexp.MustCompile("`"),
	}
}

// ExtractInsights processes all chunk files in the specified directory.
func (e *DefaultInsightExtractor) ExtractInsights(ctx context.Context, chunksDir string) ([]*domain.ChunkInsight, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Read directory
	entries, err := os.ReadDir(chunksDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read chunks directory %q: %w", chunksDir, err)
	}

	var insights []*domain.ChunkInsight
	for i, entry := range entries {
		// Check context periodically
		if err := ctx.Err(); err != nil {
			return insights, err
		}

		if entry.IsDir() {
			continue
		}

		// Only process .txt or .md files
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".txt" && ext != ".md" {
			continue
		}

		// Read file content
		filePath := filepath.Join(chunksDir, entry.Name())
		content, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read chunk file %q: %w", filePath, err)
		}

		// Extract insight
		insight, err := e.ExtractFromContent(ctx, string(content), i, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("failed to extract insight from %q: %w", entry.Name(), err)
		}

		// Get file modification time
		info, err := entry.Info()
		if err == nil {
			insight.ModifiedAt = info.ModTime()
		}

		insights = append(insights, insight)
	}

	return insights, nil
}

// ExtractFromContent parses chunk content and extracts structured insight.
// This implements the exact parsing logic from the TypeScript version.
func (e *DefaultInsightExtractor) ExtractFromContent(ctx context.Context, content string, chunkID int, sourceFile string) (*domain.ChunkInsight, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	insight := &domain.ChunkInsight{
		ChunkID:    chunkID,
		SourceFile: sourceFile,
		RawContent: content,
	}

	// Step 1: Extract section content
	sectionContent := e.extractSection(content)
	if sectionContent == "" {
		// If no section found, use whole content
		sectionContent = content
	}

	// Step 2: Clean markdown
	cleanedContent := e.cleanMarkdown(sectionContent)

	// Step 3: Extract bullet points
	bulletPoints := e.extractBulletPoints(cleanedContent)
	insight.BulletPoints = bulletPoints

	// Step 4: Create summary
	summary := e.createSummary(bulletPoints, cleanedContent)
	insight.Summary = summary

	// Step 5: Extract keywords
	keywords, err := e.keywordExtractor.Extract(ctx, cleanedContent, 15)
	if err != nil {
		return nil, fmt.Errorf("failed to extract keywords: %w", err)
	}
	insight.Keywords = keywords

	// Step 6: Calculate importance score
	insight.ImportanceScore = e.calculateImportanceScore(summary, bulletPoints)

	return insight, nil
}

// extractSection finds and extracts content between <new_insights> tags.
func (e *DefaultInsightExtractor) extractSection(content string) string {
	matches := e.sectionRegex.FindStringSubmatch(content)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// cleanMarkdown removes code blocks, HTML tags, and formatting markers.
func (e *DefaultInsightExtractor) cleanMarkdown(content string) string {
	// Remove code blocks
	cleaned := e.codeBlockRegex.ReplaceAllString(content, "")

	// Remove HTML tags
	cleaned = e.htmlTagRegex.ReplaceAllString(cleaned, "")

	// Remove bold markers
	cleaned = e.boldRegex.ReplaceAllString(cleaned, "")

	// Remove backticks
	cleaned = e.italicRegex.ReplaceAllString(cleaned, "")

	return strings.TrimSpace(cleaned)
}

// extractBulletPoints extracts bullet points from markdown text.
// Matches lines starting with -, *, or numbered lists.
func (e *DefaultInsightExtractor) extractBulletPoints(content string) []string {
	lines := strings.Split(content, "\n")
	var bullets []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Match bullet points: -, *, or numbers like "1."
		if strings.HasPrefix(trimmed, "- ") {
			bullets = append(bullets, strings.TrimSpace(trimmed[2:]))
		} else if strings.HasPrefix(trimmed, "* ") {
			bullets = append(bullets, strings.TrimSpace(trimmed[2:]))
		} else if matched, _ := regexp.MatchString(`^\d+\.\s+`, trimmed); matched {
			// Remove number prefix
			parts := strings.SplitN(trimmed, " ", 2)
			if len(parts) > 1 {
				bullets = append(bullets, strings.TrimSpace(parts[1]))
			}
		}
	}

	return bullets
}

// createSummary generates a summary from bullet points or content.
// Priority: first 3 bullets joined, then first 2 sentences (max 280 chars).
func (e *DefaultInsightExtractor) createSummary(bulletPoints []string, content string) string {
	// Try bullet points first
	if len(bulletPoints) > 0 {
		maxBullets := 3
		if len(bulletPoints) < maxBullets {
			maxBullets = len(bulletPoints)
		}

		summary := strings.Join(bulletPoints[:maxBullets], " | ")
		if len(summary) <= 280 {
			return summary
		}

		// If too long, try first 2 bullets
		if len(bulletPoints) >= 2 {
			summary = strings.Join(bulletPoints[:2], " | ")
			if len(summary) <= 280 {
				return summary
			}
		}

		// Use first bullet truncated
		if len(bulletPoints[0]) <= 280 {
			return bulletPoints[0]
		}
		return bulletPoints[0][:277] + "..."
	}

	// Fallback: extract first 2 sentences
	sentences := e.extractSentences(content)
	if len(sentences) == 0 {
		// Last resort: truncate content
		if len(content) <= 280 {
			return content
		}
		return content[:277] + "..."
	}

	var summary strings.Builder
	for i := 0; i < len(sentences) && i < 2; i++ {
		if summary.Len() > 0 {
			summary.WriteString(" ")
		}
		summary.WriteString(sentences[i])

		if summary.Len() > 280 {
			break
		}
	}

	result := summary.String()
	if len(result) > 280 {
		result = result[:277] + "..."
	}

	return result
}

// extractSentences splits content into sentences.
// Simple heuristic: split on ., !, or ? followed by space or end.
func (e *DefaultInsightExtractor) extractSentences(content string) []string {
	// Simple sentence splitting
	sentenceRegex := regexp.MustCompile(`[.!?]+\s+|\n+`)
	parts := sentenceRegex.Split(content, -1)

	var sentences []string
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" && len(trimmed) > 10 { // Minimum sentence length
			sentences = append(sentences, trimmed)
		}
	}

	return sentences
}

// calculateImportanceScore computes a score based on summary and bullet points.
// Adapts the TypeScript formula to produce a 0-1 range as expected by domain model.
func (e *DefaultInsightExtractor) calculateImportanceScore(summary string, bulletPoints []string) float64 {
	// Base score from summary length (normalized to ~0-0.5)
	baseScore := float64(len(summary)) / 280.0 // 280 is max summary length

	// Bullet point score (0.1 per bullet, max 0.5)
	bulletScore := math.Min(float64(len(bulletPoints))*0.1, 0.5)

	// Combine and ensure in range [0, 1]
	score := baseScore + bulletScore
	score = math.Max(0.0, math.Min(1.0, score))

	return score
}
