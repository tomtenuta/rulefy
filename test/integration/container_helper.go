//go:build integration
// +build integration

package integration

import (
	"fmt"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/config"
	"github.com/niklub/rulefy/internal/handler"
	"github.com/niklub/rulefy/internal/repository/filesystem"
	"github.com/niklub/rulefy/internal/service/aggregation"
	"github.com/niklub/rulefy/internal/service/analysis"
	"github.com/niklub/rulefy/internal/service/ingestion"
	"github.com/rs/zerolog"
	"go.uber.org/zap"
)

// TestContainer holds services needed for integration tests
// This mimics the main Container but is simplified for testing
type TestContainer struct {
	Config *config.Config

	// Repositories
	FileRepo     *filesystem.FileRepository
	ChunkRepo    *filesystem.ChunkRepository
	CategoryRepo *filesystem.CategoryRepository
	RunRepo      *filesystem.RunRepository
	SpecRepo     *filesystem.SpecRepository

	// Services
	TokenCounter      analysis.TokenCounter
	ChunkerService    analysis.ChunkerService
	KeywordExtractor  analysis.KeywordExtractor
	InsightExtractor  analysis.InsightExtractor
	ClusteringService analysis.ClusteringService
	AggregatorService aggregation.AggregatorService
	RepomixService    ingestion.RepomixService
}

// NewTestContainer creates a test container with all services
func NewTestContainer(t *testing.T, cfg *config.Config) *TestContainer {
	t.Helper()

	// Create loggers
	zerologLogger := zerolog.Nop() // Silent logger for tests

	zapLogger, err := zap.NewDevelopment()
	if err != nil {
		t.Fatalf("failed to create zap logger: %v", err)
	}

	// Initialize repositories
	fileRepo := filesystem.NewFileRepository(zapLogger)
	chunkRepo := filesystem.NewChunkRepository(fileRepo, zapLogger)
	categoryRepo := filesystem.NewCategoryRepository(fileRepo, zapLogger)
	runRepo := filesystem.NewRunRepository(fileRepo, zapLogger, cfg.OutputDir)
	specRepo := filesystem.NewSpecRepository(fileRepo, zapLogger)

	// Initialize analysis services
	tokenCounter := analysis.NewTiktokenCounter()
	chunkerService := analysis.NewDefaultChunker(tokenCounter)
	keywordExtractor := analysis.NewDefaultKeywordExtractor()
	insightExtractor := analysis.NewDefaultInsightExtractor(keywordExtractor)
	clusteringService := analysis.NewDefaultClusteringService()

	// Initialize aggregation services
	conflictDetector := aggregation.NewDualSourceDetector()
	exampleCollector := aggregation.NewCodeExampleCollector()
	markdownBuilder := aggregation.NewHybridMarkdownBuilder()
	aggregatorService := aggregation.NewDefaultAggregator(
		clusteringService,
		conflictDetector,
		exampleCollector,
		markdownBuilder,
	)

	// Initialize ingestion services
	repomixService := ingestion.NewRepomixService()

	_ = zerologLogger // Suppress unused warning

	return &TestContainer{
		Config:            cfg,
		FileRepo:          fileRepo,
		ChunkRepo:         chunkRepo,
		CategoryRepo:      categoryRepo,
		RunRepo:           runRepo,
		SpecRepo:          specRepo,
		TokenCounter:      tokenCounter,
		ChunkerService:    chunkerService,
		KeywordExtractor:  keywordExtractor,
		InsightExtractor:  insightExtractor,
		ClusteringService: clusteringService,
		AggregatorService: aggregatorService,
		RepomixService:    repomixService,
	}
}

// GenerateHandler creates a generate handler using container services
func (c *TestContainer) GenerateHandler() *handler.GenerateHandler {
	return handler.NewGenerateHandler(
		c.RepomixService,
		c.TokenCounter,
		c.ChunkerService,
		c.KeywordExtractor,
		c.InsightExtractor,
		c.ClusteringService,
		c.AggregatorService,
		c.RunRepo,
		c.ChunkRepo,
		c.CategoryRepo,
	)
}

// AggregateHandler creates an aggregate handler using container services
func (c *TestContainer) AggregateHandler() *handler.AggregateHandler {
	return handler.NewAggregateHandler(
		c.AggregatorService,
		c.RunRepo,
		c.ChunkRepo,
	)
}

// InstallHandler creates an install handler using container services
func (c *TestContainer) InstallHandler() *handler.InstallHandler {
	return handler.NewInstallHandler(
		c.CategoryRepo,
		c.SpecRepo,
		c.FileRepo,
		c.RunRepo,
	)
}

// SpecsHandler creates a specs handler using container services
func (c *TestContainer) SpecsHandler() *handler.SpecsHandler {
	return handler.NewSpecsHandler(
		c.SpecRepo,
		c.FileRepo,
	)
}

// CreateTestConfig creates a test configuration
func CreateTestConfig(outputDir string) *config.Config {
	return &config.Config{
		LogLevel:    "info",
		Environment: "test",
		OutputDir:   outputDir,
		Providers: config.ProviderConfig{
			DefaultProvider: "anthropic",
			AnthropicAPIKey: "test-api-key-12345",
			OpenAIAPIKey:    "test-openai-key",
			Timeout:         30 * time.Second,
		},
		Pipeline: config.PipelineConfig{
			DefaultChunkSize:   8000,
			MaxConcurrency:     3,
			ChunkDelay:         0,
			AggregationEnabled: true,
		},
		Analysis: config.AnalysisConfig{
			ChunkSize:        8000,
			ChunkOverlap:     200,
			MaxKeywords:      50,
			MinKeywordLength: 3,
			StopWordsEnabled: true,
		},
		Clustering: config.ClusteringConfig{
			SimilarityThreshold: 0.65,
			MaxClusterSize:      100,
		},
		Aggregation: config.AggregationConfig{
			ChunkThreshold:    10,
			MaxOutputTokens:   4000,
			PreserveExamples:  true,
			ConflictDetection: true,
			IncludeRawSources: true,
		},
		LLM: config.LLMConfig{
			DefaultModel:  "claude-3-5-sonnet-20241022",
			MaxTokens:     4000,
			Temperature:   0.3,
			ContextWindow: 200000,
			CostCeiling:   10.0,
			Cache: config.CacheConfig{
				Enabled:    false,
				MaxSize:    100,
				DefaultTTL: 1 * time.Hour,
			},
			RateLimit: config.RateLimitConfig{
				Enabled:           false,
				RequestsPerMinute: 60,
				TokensPerMinute:   100000,
			},
			Retry: config.RetryConfig{
				MaxRetries:     3,
				InitialBackoff: 1 * time.Second,
				MaxBackoff:     30 * time.Second,
				Multiplier:     2.0,
			},
		},
		Telemetry: config.TelemetryConfig{
			Enabled:      false,
			OTLPEndpoint: "",
			ServiceName:  "rulefy-test",
		},
	}
}

// ValidateTestContainer validates that all services are initialized
func (c *TestContainer) Validate() error {
	if c.Config == nil {
		return fmt.Errorf("config is nil")
	}
	if c.FileRepo == nil {
		return fmt.Errorf("file repository is nil")
	}
	if c.ChunkRepo == nil {
		return fmt.Errorf("chunk repository is nil")
	}
	if c.CategoryRepo == nil {
		return fmt.Errorf("category repository is nil")
	}
	if c.RunRepo == nil {
		return fmt.Errorf("run repository is nil")
	}
	if c.SpecRepo == nil {
		return fmt.Errorf("spec repository is nil")
	}
	if c.TokenCounter == nil {
		return fmt.Errorf("token counter is nil")
	}
	if c.ChunkerService == nil {
		return fmt.Errorf("chunker service is nil")
	}
	if c.KeywordExtractor == nil {
		return fmt.Errorf("keyword extractor is nil")
	}
	if c.InsightExtractor == nil {
		return fmt.Errorf("insight extractor is nil")
	}
	if c.ClusteringService == nil {
		return fmt.Errorf("clustering service is nil")
	}
	if c.AggregatorService == nil {
		return fmt.Errorf("aggregator service is nil")
	}
	if c.RepomixService == nil {
		return fmt.Errorf("repomix service is nil")
	}
	return nil
}
