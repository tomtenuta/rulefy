package aggregation

import (
	"context"
	"fmt"
	"strings"

	"github.com/niklub/rulefy/internal/domain"
)

// MarkdownBuilder generates hybrid markdown output combining LLM synthesis with structured data.
type MarkdownBuilder interface {
	// BuildHybridMarkdown creates markdown from LLM synthesis, clusters, conflicts, and examples.
	BuildHybridMarkdown(
		ctx context.Context,
		llmSynthesis string,
		clusters []*domain.AggregatedCluster,
		conflicts []*domain.ConflictInsight,
		examples []*domain.PreservedExample,
		includeRawSources bool,
	) (string, error)
}

// HybridMarkdownBuilder implements markdown generation with multiple sections.
type HybridMarkdownBuilder struct{}

// NewHybridMarkdownBuilder creates a markdown builder for hybrid output.
func NewHybridMarkdownBuilder() *HybridMarkdownBuilder {
	return &HybridMarkdownBuilder{}
}

// BuildHybridMarkdown generates the complete markdown document.
func (b *HybridMarkdownBuilder) BuildHybridMarkdown(
	ctx context.Context,
	llmSynthesis string,
	clusters []*domain.AggregatedCluster,
	conflicts []*domain.ConflictInsight,
	examples []*domain.PreservedExample,
	includeRawSources bool,
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	var md strings.Builder

	// Section 1: LLM Synthesis
	if llmSynthesis != "" {
		md.WriteString(llmSynthesis)
		if !strings.HasSuffix(llmSynthesis, "\n") {
			md.WriteString("\n")
		}
		md.WriteString("\n---\n\n")
	}

	// Section 2: Clusters
	for i, cluster := range clusters {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		b.writeClusterSection(&md, cluster, includeRawSources)

		// Add separator between clusters (except after last one)
		if i < len(clusters)-1 {
			md.WriteString("\n---\n\n")
		}
	}

	// Section 3: Conflicts (if any)
	if len(conflicts) > 0 {
		md.WriteString("\n---\n\n")
		b.writeConflictSection(&md, conflicts)
	}

	// Section 4: Examples (if any)
	if len(examples) > 0 {
		md.WriteString("\n---\n\n")
		b.writeExampleSection(&md, examples)
	}

	return md.String(), nil
}

// writeClusterSection writes a single cluster to the markdown output.
func (b *HybridMarkdownBuilder) writeClusterSection(md *strings.Builder, cluster *domain.AggregatedCluster, includeRawSources bool) {
	// Header: ## [Label] (Cluster cluster-1)
	md.WriteString(fmt.Sprintf("## %s (Cluster %s)\n\n", cluster.Label, cluster.ID))

	// Keywords
	if len(cluster.Keywords) > 0 {
		md.WriteString(fmt.Sprintf("**Keywords:** %s\n\n", strings.Join(cluster.Keywords, ", ")))
	}

	// Synopsis
	if cluster.Synopsis != "" {
		md.WriteString(fmt.Sprintf("**Synopsis:** %s\n\n", escapeMarkdown(cluster.Synopsis)))
	}

	// Highlighted Points
	if len(cluster.HighlightedPoints) > 0 {
		md.WriteString("### Key Insights\n\n")
		for _, point := range cluster.HighlightedPoints {
			emoji := getImportanceEmoji(point.Importance)
			md.WriteString(fmt.Sprintf("- %s %s\n", emoji, escapeMarkdown(point.Point)))
		}
		md.WriteString("\n")
	}

	// Raw Sources (collapsible)
	if includeRawSources && len(cluster.Sources) > 0 {
		md.WriteString(fmt.Sprintf("<details>\n<summary>Source Excerpts (%d)</summary>\n\n", len(cluster.Sources)))

		for _, source := range cluster.Sources {
			tags := buildTags(source.Content)
			tagStr := ""
			if tags != "" {
				tagStr = " " + tags
			}
			md.WriteString(fmt.Sprintf("#### Chunk %d (%s)%s\n\n", source.ChunkID, source.File, tagStr))
			md.WriteString(fmt.Sprintf("%s\n\n", escapeMarkdown(source.Content)))
		}

		md.WriteString("</details>\n\n")
	}
}

// writeConflictSection writes the conflict summary section.
func (b *HybridMarkdownBuilder) writeConflictSection(md *strings.Builder, conflicts []*domain.ConflictInsight) {
	md.WriteString("## ⚠️ Conflict Summary\n\n")

	for _, conflict := range conflicts {
		md.WriteString(fmt.Sprintf("- **%s** (Severity: %s)\n", escapeMarkdown(conflict.Description), conflict.Severity))

		if len(conflict.ChunkIDs) > 0 {
			md.WriteString(fmt.Sprintf("  - Affected Chunks: %v\n", conflict.ChunkIDs))
		}

		if conflict.Resolution != "" {
			md.WriteString(fmt.Sprintf("  - Resolution: %s\n", escapeMarkdown(conflict.Resolution)))
		}

		md.WriteString("\n")
	}
}

// writeExampleSection writes the preserved examples section.
func (b *HybridMarkdownBuilder) writeExampleSection(md *strings.Builder, examples []*domain.PreservedExample) {
	md.WriteString("## 💡 Example Snippets\n\n")

	for _, example := range examples {
		md.WriteString(fmt.Sprintf("### %s (Chunk %d)\n\n", example.Title, example.ChunkID))

		if example.Description != "" {
			md.WriteString(fmt.Sprintf("%s\n\n", escapeMarkdown(example.Description)))
		}

		if example.Code != "" {
			// Code is already wrapped in ``` if it's a code block
			if strings.Contains(example.Code, "```") {
				md.WriteString(fmt.Sprintf("%s\n\n", example.Code))
			} else {
				// Wrap in generic code block
				md.WriteString(fmt.Sprintf("```\n%s\n```\n\n", example.Code))
			}
		}
	}
}

// escapeMarkdown escapes special markdown characters to prevent formatting issues.
func escapeMarkdown(text string) string {
	// Don't escape if the text contains code blocks (already formatted)
	if strings.Contains(text, "```") {
		return text
	}

	replacer := strings.NewReplacer(
		`\`, `\\`,
		`*`, `\*`,
		`_`, `\_`,
		`[`, `\[`,
		`]`, `\]`,
		`<`, `\<`,
		`>`, `\>`,
	)

	return replacer.Replace(text)
}

// getImportanceEmoji returns an emoji for importance level.
func getImportanceEmoji(importance string) string {
	switch strings.ToLower(importance) {
	case "high", "critical":
		return "🔴"
	case "medium":
		return "🟡"
	case "low":
		return "🟢"
	default:
		return "⚪"
	}
}

// buildTags generates tag emojis based on content analysis.
func buildTags(content string) string {
	var tags []string
	lowerContent := strings.ToLower(content)

	// Security/critical tag
	securityKeywords := []string{"security", "encryption", "secret", "credential", "password", "token"}
	for _, keyword := range securityKeywords {
		if strings.Contains(lowerContent, keyword) {
			tags = append(tags, "🔴")
			break
		}
	}

	// Warning/conflict tag
	warningKeywords := []string{"conflict", "warning", "issue", "problem"}
	for _, keyword := range warningKeywords {
		if strings.Contains(lowerContent, keyword) {
			tags = append(tags, "⚠️")
			break
		}
	}

	// Legacy/deprecated tag
	legacyKeywords := []string{"legacy", "deprecated", "obsolete", "old"}
	for _, keyword := range legacyKeywords {
		if strings.Contains(lowerContent, keyword) {
			tags = append(tags, "⚙️")
			break
		}
	}

	return strings.Join(tags, " ")
}
