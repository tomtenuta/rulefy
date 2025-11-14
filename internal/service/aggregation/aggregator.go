// Package aggregation provides services for aggregating analysis results.
// It orchestrates the clustering, conflict detection, example collection, and markdown generation pipeline.
package aggregation

import (
	"context"
	"fmt"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/service/analysis"
)

// AggregatorService orchestrates the complete aggregation pipeline.
// It clusters insights, detects conflicts, collects examples, and builds markdown output.
type AggregatorService interface {
	// ShouldAggregate determines if aggregation should be performed based on options.
	ShouldAggregate(ctx context.Context, insights []*domain.ChunkInsight, opts AggregateOptions) bool

	// AggregateInsights performs the full aggregation pipeline.
	AggregateInsights(ctx context.Context, insights []*domain.ChunkInsight, opts AggregateOptions) (*domain.AggregatedSummary, error)
}

// AggregateOptions configures the aggregation process.
type AggregateOptions struct {
	// ChunkThreshold is the minimum number of chunks required for aggregation.
	ChunkThreshold int

	// MaxOutputTokens limits the size of the output (not enforced in Phase 3).
	MaxOutputTokens int

	// PreserveExamples enables code example collection.
	PreserveExamples bool

	// ConflictDetection enables conflict detection.
	ConflictDetection bool

	// ClusterSimilarity is the Jaccard similarity threshold for clustering.
	ClusterSimilarity float64

	// IncludeRawSources includes raw source excerpts in markdown output.
	IncludeRawSources bool
}

// DefaultAggregator implements the aggregation pipeline using modular services.
type DefaultAggregator struct {
	clusterer        analysis.ClusteringService
	conflictDetector ConflictDetector
	exampleCollector ExampleCollector
	markdownBuilder  MarkdownBuilder
}

// NewDefaultAggregator creates an aggregator with injected dependencies.
func NewDefaultAggregator(
	clusterer analysis.ClusteringService,
	conflictDetector ConflictDetector,
	exampleCollector ExampleCollector,
	markdownBuilder MarkdownBuilder,
) *DefaultAggregator {
	return &DefaultAggregator{
		clusterer:        clusterer,
		conflictDetector: conflictDetector,
		exampleCollector: exampleCollector,
		markdownBuilder:  markdownBuilder,
	}
}

// ShouldAggregate checks if the number of insights meets the threshold.
func (a *DefaultAggregator) ShouldAggregate(ctx context.Context, insights []*domain.ChunkInsight, opts AggregateOptions) bool {
	if err := ctx.Err(); err != nil {
		return false
	}

	return len(insights) >= opts.ChunkThreshold
}

// AggregateInsights executes the complete aggregation pipeline.
func (a *DefaultAggregator) AggregateInsights(ctx context.Context, insights []*domain.ChunkInsight, opts AggregateOptions) (*domain.AggregatedSummary, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if len(insights) == 0 {
		return nil, fmt.Errorf("no insights to aggregate: %w", domain.ErrValidation)
	}

	// Step 1: Cluster insights
	clusterOpts := analysis.ClusterOptions{
		SimilarityThreshold: opts.ClusterSimilarity,
		MaxClusterSize:      0, // unlimited
	}

	clusters, err := a.clusterer.ClusterChunks(ctx, insights, clusterOpts)
	if err != nil {
		return nil, fmt.Errorf("clustering failed: %w", err)
	}

	if len(clusters) == 0 {
		return nil, fmt.Errorf("clustering produced no clusters: %w", domain.ErrValidation)
	}

	// Step 2: Detect conflicts (if enabled)
	var conflicts []*domain.ConflictInsight
	if opts.ConflictDetection {
		// For Phase 3, only tag-based detection (text-based requires LLM markdown)
		conflicts, err = a.conflictDetector.DetectFromTags(ctx, clusters)
		if err != nil {
			return nil, fmt.Errorf("conflict detection failed: %w", err)
		}
	}

	// Step 3: Collect examples (if enabled)
	var examples []*domain.PreservedExample
	if opts.PreserveExamples {
		examples, err = a.exampleCollector.CollectExamples(ctx, clusters)
		if err != nil {
			return nil, fmt.Errorf("example collection failed: %w", err)
		}
	}

	// Step 4: Build markdown
	// For Phase 3, we skip LLM synthesis (that's Phase 4)
	// Use placeholder synthesis text
	llmSynthesis := "# Aggregated Repository Analysis\n\nThis is a placeholder for LLM-synthesized content (Phase 4).\n"

	markdown, err := a.markdownBuilder.BuildHybridMarkdown(ctx, llmSynthesis, clusters, conflicts, examples, opts.IncludeRawSources)
	if err != nil {
		return nil, fmt.Errorf("markdown building failed: %w", err)
	}

	// Step 5: Calculate statistics
	stats := calculateStats(clusters, conflicts)

	return &domain.AggregatedSummary{
		SummaryMarkdown: markdown,
		Clusters:        toClusterSlice(clusters),
		Conflicts:       toConflictSlice(conflicts),
		Examples:        toExampleSlice(examples),
		Stats:           stats,
		GeneratedAt:     time.Now().UTC(),
	}, nil
}

// calculateStats computes aggregation statistics from clusters and conflicts.
func calculateStats(clusters []*domain.AggregatedCluster, conflicts []*domain.ConflictInsight) domain.AggregationStats {
	uniqueChunks := make(map[int]struct{})
	rawSourceCount := 0
	criticalCount := 0

	for _, cluster := range clusters {
		for _, chunkID := range cluster.ChunkIDs {
			uniqueChunks[chunkID] = struct{}{}
		}
		rawSourceCount += len(cluster.Sources)
		criticalCount += cluster.CriticalCount
	}

	return domain.AggregationStats{
		TotalChunks:    len(uniqueChunks),
		TotalClusters:  len(clusters),
		RawSourceCount: rawSourceCount,
		CriticalCount:  criticalCount,
		ConflictCount:  len(conflicts),
	}
}

// toClusterSlice converts pointer slice to value slice for domain compatibility.
func toClusterSlice(clusters []*domain.AggregatedCluster) []domain.AggregatedCluster {
	result := make([]domain.AggregatedCluster, len(clusters))
	for i, cluster := range clusters {
		result[i] = *cluster
	}
	return result
}

// toConflictSlice converts pointer slice to value slice for domain compatibility.
func toConflictSlice(conflicts []*domain.ConflictInsight) []domain.ConflictInsight {
	result := make([]domain.ConflictInsight, len(conflicts))
	for i, conflict := range conflicts {
		result[i] = *conflict
	}
	return result
}

// toExampleSlice converts pointer slice to value slice for domain compatibility.
func toExampleSlice(examples []*domain.PreservedExample) []domain.PreservedExample {
	result := make([]domain.PreservedExample, len(examples))
	for i, example := range examples {
		result[i] = *example
	}
	return result
}
