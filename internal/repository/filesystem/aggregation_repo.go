package filesystem

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/niklub/rulefy/internal/domain"
	"go.uber.org/zap"
)

// AggregationRepository implements domain.AggregationRepository for filesystem storage.
// It manages aggregation summaries, clusters, and statistics.
type AggregationRepository struct {
	fileRepo *FileRepository
	logger   *zap.Logger
}

// NewAggregationRepository creates a filesystem-based aggregation repository.
func NewAggregationRepository(fileRepo *FileRepository, logger *zap.Logger) *AggregationRepository {
	return &AggregationRepository{
		fileRepo: fileRepo,
		logger:   logger,
	}
}

// SaveSummary persists an aggregated summary to the output directory.
// It saves both a markdown file and a complete JSON representation.
func (r *AggregationRepository) SaveSummary(ctx context.Context, summary *domain.AggregatedSummary, outputDir string) error {
	if err := summary.Validate(); err != nil {
		return fmt.Errorf("summary validation failed: %w", err)
	}

	r.logger.Debug("saving aggregation summary",
		zap.String("dir", outputDir),
		zap.Int("cluster_count", len(summary.Clusters)),
	)

	// Save summary markdown
	summaryPath := filepath.Join(outputDir, "aggregated-summary.md")
	summaryData := []byte(summary.SummaryMarkdown)
	if err := r.fileRepo.WriteFile(ctx, summaryPath, summaryData, 0644); err != nil {
		return fmt.Errorf("writing summary markdown: %w", err)
	}

	// Save complete summary as JSON
	summaryJSONPath := filepath.Join(outputDir, "aggregated-summary.json")
	summaryJSON, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling summary JSON: %w", err)
	}
	summaryJSON = append(summaryJSON, '\n')

	if err := r.fileRepo.WriteFile(ctx, summaryJSONPath, summaryJSON, 0644); err != nil {
		return fmt.Errorf("writing summary JSON: %w", err)
	}

	return nil
}

// LoadSummary retrieves an aggregated summary from the given path.
// It reads from the JSON file (not the markdown).
func (r *AggregationRepository) LoadSummary(ctx context.Context, summaryPath string) (*domain.AggregatedSummary, error) {
	r.logger.Debug("loading aggregation summary", zap.String("path", summaryPath))

	data, err := r.fileRepo.ReadFile(ctx, summaryPath)
	if err != nil {
		return nil, fmt.Errorf("reading summary: %w", err)
	}

	var summary domain.AggregatedSummary
	if err := json.Unmarshal(data, &summary); err != nil {
		return nil, fmt.Errorf("unmarshaling summary: %w", err)
	}

	if err := summary.Validate(); err != nil {
		return nil, fmt.Errorf("summary validation failed: %w", err)
	}

	return &summary, nil
}

// SaveClusters writes cluster metadata to the aggregation directory.
func (r *AggregationRepository) SaveClusters(ctx context.Context, clusters []domain.AggregatedCluster, outputDir string) error {
	r.logger.Debug("saving clusters",
		zap.String("dir", outputDir),
		zap.Int("count", len(clusters)),
	)

	// Validate each cluster
	for i, cluster := range clusters {
		if err := cluster.Validate(); err != nil {
			return fmt.Errorf("cluster %d validation failed: %w", i, err)
		}
	}

	clustersPath := filepath.Join(outputDir, "clusters.json")
	data, err := json.MarshalIndent(clusters, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling clusters: %w", err)
	}
	data = append(data, '\n')

	if err := r.fileRepo.WriteFile(ctx, clustersPath, data, 0644); err != nil {
		return fmt.Errorf("writing clusters: %w", err)
	}

	return nil
}

// LoadClusters reads cluster metadata from the aggregation directory.
func (r *AggregationRepository) LoadClusters(ctx context.Context, clustersPath string) ([]domain.AggregatedCluster, error) {
	r.logger.Debug("loading clusters", zap.String("path", clustersPath))

	data, err := r.fileRepo.ReadFile(ctx, clustersPath)
	if err != nil {
		return nil, fmt.Errorf("reading clusters: %w", err)
	}

	var clusters []domain.AggregatedCluster
	if err := json.Unmarshal(data, &clusters); err != nil {
		return nil, fmt.Errorf("unmarshaling clusters: %w", err)
	}

	// Validate each cluster
	for i, cluster := range clusters {
		if err := cluster.Validate(); err != nil {
			return nil, fmt.Errorf("cluster %d validation failed: %w", i, err)
		}
	}

	return clusters, nil
}

// SaveStats persists aggregation statistics to the output directory.
func (r *AggregationRepository) SaveStats(ctx context.Context, stats map[string]interface{}, outputDir string) error {
	r.logger.Debug("saving aggregation stats",
		zap.String("dir", outputDir),
		zap.Int("stat_count", len(stats)),
	)

	statsPath := filepath.Join(outputDir, "aggregation-stats.json")
	data, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling stats: %w", err)
	}
	data = append(data, '\n')

	if err := r.fileRepo.WriteFile(ctx, statsPath, data, 0644); err != nil {
		return fmt.Errorf("writing stats: %w", err)
	}

	return nil
}
