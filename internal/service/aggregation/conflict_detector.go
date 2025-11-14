package aggregation

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/niklub/rulefy/internal/domain"
)

// ConflictDetector identifies conflicts and warnings in aggregated content.
// It supports two detection methods: text-based (emoji markers) and tag-based (content analysis).
type ConflictDetector interface {
	// DetectFromText extracts conflicts from markdown text using emoji markers (⚠️).
	DetectFromText(ctx context.Context, markdown string, clusters []*domain.AggregatedCluster) ([]*domain.ConflictInsight, error)

	// DetectFromTags detects conflicts by analyzing cluster content and tags.
	DetectFromTags(ctx context.Context, clusters []*domain.AggregatedCluster) ([]*domain.ConflictInsight, error)

	// MergeConflicts combines two conflict lists, deduplicating by description.
	MergeConflicts(conflicts1, conflicts2 []*domain.ConflictInsight) []*domain.ConflictInsight
}

// DualSourceDetector implements conflict detection from both text and tags.
type DualSourceDetector struct{}

// NewDualSourceDetector creates a conflict detector with dual detection modes.
func NewDualSourceDetector() *DualSourceDetector {
	return &DualSourceDetector{}
}

// DetectFromText extracts conflicts from markdown using emoji markers.
func (d *DualSourceDetector) DetectFromText(ctx context.Context, markdown string, _ []*domain.AggregatedCluster) ([]*domain.ConflictInsight, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var conflicts []*domain.ConflictInsight
	conflictID := 1

	lines := strings.Split(markdown, "\n")
	for _, line := range lines {
		if strings.Contains(line, "⚠️") {
			// Extract conflict description (remove emoji and trim)
			description := strings.ReplaceAll(line, "⚠️", "")
			description = strings.TrimSpace(description)

			// Remove markdown formatting
			description = cleanMarkdown(description)

			if description != "" {
				conflicts = append(conflicts, &domain.ConflictInsight{
					ID:          fmt.Sprintf("conflict-%d", conflictID),
					Description: description,
					ChunkIDs:    []int{}, // Can't determine from text alone
					Severity:    "medium",
					Resolution:  "",
				})
				conflictID++
			}
		}
	}

	return conflicts, nil
}

// DetectFromTags analyzes cluster content for conflict indicators.
func (d *DualSourceDetector) DetectFromTags(ctx context.Context, clusters []*domain.AggregatedCluster) ([]*domain.ConflictInsight, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var conflicts []*domain.ConflictInsight
	conflictID := 1

	for _, cluster := range clusters {
		hasConflict := false
		var conflictChunks []int
		var conflictSources []string

		// Check sources for conflict keywords
		for _, source := range cluster.Sources {
			if containsConflictKeyword(source.Content) {
				hasConflict = true
				conflictChunks = append(conflictChunks, source.ChunkID)
				conflictSources = append(conflictSources, source.File)
			}
		}

		// Also check representative points
		for _, point := range cluster.RepresentativePoints {
			if containsConflictKeyword(point) {
				hasConflict = true
			}
		}

		if hasConflict {
			// Deduplicate chunk IDs
			uniqueChunks := uniqueIntSlice(conflictChunks)

			description := fmt.Sprintf("Potential conflict detected in cluster %s", cluster.Label)
			if len(conflictSources) > 0 {
				description = fmt.Sprintf("Conflict detected in %s", strings.Join(uniqueStringSlice(conflictSources), ", "))
			}

			conflicts = append(conflicts, &domain.ConflictInsight{
				ID:          fmt.Sprintf("conflict-%d", conflictID),
				Description: description,
				ChunkIDs:    uniqueChunks,
				Severity:    determineSeverity(cluster),
				Resolution:  "",
			})
			conflictID++
		}
	}

	return conflicts, nil
}

// MergeConflicts combines two conflict lists, deduplicating by normalized description.
func (d *DualSourceDetector) MergeConflicts(conflicts1, conflicts2 []*domain.ConflictInsight) []*domain.ConflictInsight {
	seen := make(map[string]*domain.ConflictInsight)

	// Add all conflicts from first list
	for _, c := range conflicts1 {
		key := normalizeDescription(c.Description)
		seen[key] = c
	}

	// Merge conflicts from second list
	for _, c := range conflicts2 {
		key := normalizeDescription(c.Description)
		if existing, exists := seen[key]; exists {
			// Merge chunk IDs
			chunkMap := make(map[int]struct{})
			for _, id := range existing.ChunkIDs {
				chunkMap[id] = struct{}{}
			}
			for _, id := range c.ChunkIDs {
				chunkMap[id] = struct{}{}
			}

			merged := make([]int, 0, len(chunkMap))
			for id := range chunkMap {
				merged = append(merged, id)
			}
			existing.ChunkIDs = merged

			// Use higher severity
			if severityRank(c.Severity) > severityRank(existing.Severity) {
				existing.Severity = c.Severity
			}
		} else {
			seen[key] = c
		}
	}

	// Convert map to slice
	result := make([]*domain.ConflictInsight, 0, len(seen))
	for _, conflict := range seen {
		result = append(result, conflict)
	}

	return result
}

// containsConflictKeyword checks if text contains conflict-related keywords.
func containsConflictKeyword(text string) bool {
	lowerText := strings.ToLower(text)
	keywords := []string{
		"conflict", "warning", "issue", "problem",
		"incompatible", "deprecated", "legacy",
		"breaking", "critical", "error",
	}

	for _, keyword := range keywords {
		if strings.Contains(lowerText, keyword) {
			return true
		}
	}

	return false
}

// determineSeverity infers severity from cluster characteristics.
func determineSeverity(cluster *domain.AggregatedCluster) string {
	// Check for critical keywords in cluster content
	criticalKeywords := []string{"critical", "security", "encryption", "secret"}
	highKeywords := []string{"error", "fail", "break"}

	for _, source := range cluster.Sources {
		lowerContent := strings.ToLower(source.Content)
		for _, keyword := range criticalKeywords {
			if strings.Contains(lowerContent, keyword) {
				return "critical"
			}
		}
		for _, keyword := range highKeywords {
			if strings.Contains(lowerContent, keyword) {
				return "high"
			}
		}
	}

	return "medium"
}

// normalizeDescription creates a normalized key for deduplication.
func normalizeDescription(description string) string {
	// Convert to lowercase and remove extra whitespace
	normalized := strings.ToLower(strings.TrimSpace(description))

	// Remove cluster IDs and file names for better matching
	re := regexp.MustCompile(`cluster-\d+`)
	normalized = re.ReplaceAllString(normalized, "cluster")

	// Remove file paths
	re = regexp.MustCompile(`/[^\s]+`)
	normalized = re.ReplaceAllString(normalized, "")

	// Collapse whitespace
	normalized = regexp.MustCompile(`\s+`).ReplaceAllString(normalized, " ")

	return normalized
}

// cleanMarkdown removes common markdown formatting.
func cleanMarkdown(text string) string {
	// Remove bold/italic markers
	text = strings.ReplaceAll(text, "**", "")
	text = strings.ReplaceAll(text, "*", "")
	text = strings.ReplaceAll(text, "__", "")
	text = strings.ReplaceAll(text, "_", "")

	// Remove leading dashes/bullets
	text = strings.TrimLeft(text, "- ")

	return strings.TrimSpace(text)
}

// severityRank returns a numeric rank for severity comparison.
func severityRank(severity string) int {
	switch strings.ToLower(severity) {
	case "critical":
		return 4
	case "high":
		return 3
	case "medium":
		return 2
	case "low":
		return 1
	default:
		return 0
	}
}

// uniqueIntSlice removes duplicates from an int slice.
func uniqueIntSlice(slice []int) []int {
	seen := make(map[int]struct{})
	result := make([]int, 0, len(slice))

	for _, v := range slice {
		if _, exists := seen[v]; !exists {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}

	return result
}

// uniqueStringSlice removes duplicates from a string slice.
func uniqueStringSlice(slice []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(slice))

	for _, v := range slice {
		if _, exists := seen[v]; !exists {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}

	return result
}
