package analysis

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/niklub/rulefy/internal/domain"
)

// ClusteringService groups related chunks based on keyword similarity.
// It uses Jaccard similarity with greedy clustering algorithm.
type ClusteringService interface {
	// ClusterChunks groups insights into clusters based on keyword similarity.
	ClusterChunks(ctx context.Context, insights []*domain.ChunkInsight, opts ClusterOptions) ([]*domain.AggregatedCluster, error)
}

// ClusterOptions configures clustering behavior.
type ClusterOptions struct {
	// SimilarityThreshold is the minimum Jaccard similarity for clustering (0-1).
	// Default: 0.3
	SimilarityThreshold float64

	// MaxClusterSize limits the number of chunks per cluster.
	// 0 means unlimited. Default: 0
	MaxClusterSize int
}

// DefaultClusteringService implements ClusteringService using Jaccard similarity.
type DefaultClusteringService struct{}

// NewDefaultClusteringService creates a clustering service with default configuration.
func NewDefaultClusteringService() ClusteringService {
	return &DefaultClusteringService{}
}

// ClusterChunks performs greedy clustering based on Jaccard keyword similarity.
func (s *DefaultClusteringService) ClusterChunks(ctx context.Context, insights []*domain.ChunkInsight, opts ClusterOptions) ([]*domain.AggregatedCluster, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if len(insights) == 0 {
		return []*domain.AggregatedCluster{}, nil
	}

	// Set defaults
	if opts.SimilarityThreshold == 0 {
		opts.SimilarityThreshold = 0.3
	}
	if opts.SimilarityThreshold < 0 || opts.SimilarityThreshold > 1 {
		return nil, fmt.Errorf("similarity threshold must be between 0 and 1, got %.2f", opts.SimilarityThreshold)
	}

	var clusters []*clusterBuilder

	// Greedy clustering algorithm
	for _, insight := range insights {
		// Check context
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		// Find best matching cluster
		bestCluster := s.findBestCluster(insight, clusters, opts)

		if bestCluster != nil {
			// Add to existing cluster
			bestCluster.addChunk(insight)
		} else {
			// Create new cluster
			newCluster := newClusterBuilder(len(clusters) + 1)
			newCluster.addChunk(insight)
			clusters = append(clusters, newCluster)
		}
	}

	// Convert builders to aggregated clusters
	result := make([]*domain.AggregatedCluster, len(clusters))
	for i, builder := range clusters {
		result[i] = builder.build()
	}

	return result, nil
}

// findBestCluster finds the cluster with highest similarity above threshold.
func (s *DefaultClusteringService) findBestCluster(insight *domain.ChunkInsight, clusters []*clusterBuilder, opts ClusterOptions) *clusterBuilder {
	var bestCluster *clusterBuilder
	bestScore := 0.0

	insightKeywords := insight.KeywordSet()

	for _, cluster := range clusters {
		// Check size limit
		if opts.MaxClusterSize > 0 && len(cluster.chunkIDs) >= opts.MaxClusterSize {
			continue
		}

		// Calculate similarity
		score := jaccardSimilarity(insightKeywords, cluster.keywordSet)

		if score > bestScore && score >= opts.SimilarityThreshold {
			bestScore = score
			bestCluster = cluster
		}
	}

	return bestCluster
}

// jaccardSimilarity computes Jaccard similarity between two keyword sets.
// Returns a value between 0 and 1, where 1 means identical sets.
func jaccardSimilarity(setA, setB map[string]struct{}) float64 {
	if len(setA) == 0 && len(setB) == 0 {
		return 1.0
	}

	if len(setA) == 0 || len(setB) == 0 {
		return 0.0
	}

	// Count intersection
	intersection := 0
	for key := range setA {
		if _, exists := setB[key]; exists {
			intersection++
		}
	}

	// Calculate union size (without actually creating union set)
	union := make(map[string]struct{}, len(setA)+len(setB))
	for key := range setA {
		union[key] = struct{}{}
	}
	for key := range setB {
		union[key] = struct{}{}
	}

	if len(union) == 0 {
		return 0.0
	}

	return float64(intersection) / float64(len(union))
}

// clusterBuilder helps build aggregated clusters incrementally.
type clusterBuilder struct {
	id               string
	chunkIDs         []int
	insights         []*domain.ChunkInsight
	keywordSet       map[string]struct{}
	keywordFrequency map[string]int
}

// newClusterBuilder creates a new cluster builder.
func newClusterBuilder(id int) *clusterBuilder {
	return &clusterBuilder{
		id:               fmt.Sprintf("cluster-%d", id),
		chunkIDs:         []int{},
		insights:         []*domain.ChunkInsight{},
		keywordSet:       make(map[string]struct{}),
		keywordFrequency: make(map[string]int),
	}
}

// addChunk adds an insight to the cluster.
func (cb *clusterBuilder) addChunk(insight *domain.ChunkInsight) {
	cb.chunkIDs = append(cb.chunkIDs, insight.ChunkID)
	cb.insights = append(cb.insights, insight)

	// Update keyword set and frequency
	for _, keyword := range insight.Keywords {
		normalized := strings.ToLower(strings.TrimSpace(keyword))
		if normalized != "" {
			cb.keywordSet[normalized] = struct{}{}
			cb.keywordFrequency[normalized]++
		}
	}
}

// build creates the final AggregatedCluster from the builder.
func (cb *clusterBuilder) build() *domain.AggregatedCluster {
	// Get top 5 keywords by frequency
	topKeywords := cb.getTopKeywords(5)

	// Create label from top 3 keywords (capitalized)
	label := cb.createLabel(topKeywords)

	// Get synopsis from first chunk
	synopsis := ""
	if len(cb.insights) > 0 {
		synopsis = cb.insights[0].Summary
	}

	// Get representative points (top 10 bullet points)
	representativePoints := cb.getRepresentativePoints(10)

	// Create sources
	sources := cb.createSources()

	// Count tags
	criticalCount := 0
	conflictCount := 0
	for _, source := range sources {
		// Tags would be in domain.SourceExcerpt if it had a Tags field
		// For now, detect from content
		content := strings.ToLower(source.Content)
		if strings.Contains(content, "security") || strings.Contains(content, "encryption") || strings.Contains(content, "secret") {
			criticalCount++
		}
		if strings.Contains(content, "conflict") || strings.Contains(content, "warning") {
			conflictCount++
		}
	}

	return &domain.AggregatedCluster{
		ID:                   cb.id,
		Label:                label,
		Keywords:             topKeywords,
		ChunkIDs:             cb.chunkIDs,
		Synopsis:             synopsis,
		RepresentativePoints: representativePoints,
		Sources:              sources,
		CriticalCount:        criticalCount,
		ConflictCount:        conflictCount,
	}
}

// getTopKeywords returns the N most frequent keywords.
func (cb *clusterBuilder) getTopKeywords(n int) []string {
	type keywordCount struct {
		word  string
		count int
	}

	keywords := make([]keywordCount, 0, len(cb.keywordFrequency))
	for word, count := range cb.keywordFrequency {
		keywords = append(keywords, keywordCount{word, count})
	}

	// Sort by frequency (descending), then alphabetically
	sort.Slice(keywords, func(i, j int) bool {
		if keywords[i].count != keywords[j].count {
			return keywords[i].count > keywords[j].count
		}
		return keywords[i].word < keywords[j].word
	})

	// Take top N
	maxCount := n
	if maxCount > len(keywords) {
		maxCount = len(keywords)
	}

	result := make([]string, maxCount)
	for i := 0; i < maxCount; i++ {
		result[i] = keywords[i].word
	}

	return result
}

// createLabel creates a cluster label from keywords.
// Format: "Keyword1 / Keyword2 / Keyword3" (capitalized)
func (cb *clusterBuilder) createLabel(keywords []string) string {
	maxKeywords := 3
	if len(keywords) < maxKeywords {
		maxKeywords = len(keywords)
	}

	if maxKeywords == 0 {
		return "Cluster " + cb.id
	}

	labelParts := make([]string, maxKeywords)
	for i := 0; i < maxKeywords; i++ {
		// Capitalize first letter
		labelParts[i] = capitalizeFirst(keywords[i])
	}

	return strings.Join(labelParts, " / ")
}

// getRepresentativePoints collects top N bullet points from all chunks.
func (cb *clusterBuilder) getRepresentativePoints(n int) []string {
	var points []string

	for _, insight := range cb.insights {
		points = append(points, insight.BulletPoints...)
	}

	// Take first N points
	maxPoints := n
	if maxPoints > len(points) {
		maxPoints = len(points)
	}

	return points[:maxPoints]
}

// createSources converts insights to source excerpts.
func (cb *clusterBuilder) createSources() []domain.SourceExcerpt {
	sources := make([]domain.SourceExcerpt, len(cb.insights))

	for i, insight := range cb.insights {
		sources[i] = domain.SourceExcerpt{
			ChunkID: insight.ChunkID,
			File:    insight.SourceFile,
			Content: insight.Summary,
		}
	}

	return sources
}

// capitalizeFirst capitalizes the first letter of a string.
func capitalizeFirst(s string) string {
	if s == "" {
		return s
	}

	// Handle multi-rune strings properly
	runes := []rune(s)
	if len(runes) == 0 {
		return s
	}

	// Capitalize first rune
	runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]

	return string(runes)
}
