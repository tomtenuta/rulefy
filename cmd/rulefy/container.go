package main

import (
	"context"
	"fmt"
	"time"

	"github.com/niklub/rulefy/internal/config"
	"github.com/niklub/rulefy/internal/repository/filesystem"
	"github.com/niklub/rulefy/internal/service/aggregation"
	"github.com/niklub/rulefy/internal/service/analysis"
	"github.com/niklub/rulefy/internal/service/ingestion"
	"github.com/niklub/rulefy/internal/service/llm"
	"github.com/niklub/rulefy/internal/service/targeting"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.uber.org/zap"
)

// Container holds all application services and their dependencies.
// It provides centralized dependency injection for the CLI layer.
type Container struct {
	Config *config.Config
	Logger zerolog.Logger

	// Repositories
	FileRepo        *filesystem.FileRepository
	ChunkRepo       *filesystem.ChunkRepository
	CategoryRepo    *filesystem.CategoryRepository
	RunRepo         *filesystem.RunRepository
	SpecRepo        *filesystem.SpecRepository
	AggregationRepo *filesystem.AggregationRepository

	// Analysis Services
	TokenCounter      analysis.TokenCounter
	ChunkerService    analysis.ChunkerService
	KeywordExtractor  analysis.KeywordExtractor
	InsightExtractor  analysis.InsightExtractor
	ClusteringService analysis.ClusteringService

	// Aggregation Services
	AggregatorService aggregation.AggregatorService

	// Ingestion Services
	RepomixService ingestion.RepomixService

	// LLM Services
	AnthropicClient llm.AnthropicClient
	PromptBuilder   llm.PromptBuilder
	CostTracker     *llm.CostTracker
	PromptCache     llm.PromptCache
	LLMOrchestrator llm.Orchestrator

	// Targeting Services
	ContextBuilder  targeting.ContextBuilder
	ProfileMatcher  targeting.ProfileMatcher
	CritiqueService targeting.CritiqueService
}

// NewContainer creates a new container with all services initialized.
// Returns an error if any service fails to initialize.
func NewContainer(cfg *config.Config) (*Container, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Setup loggers (we need both zerolog and zap)
	zerologLogger := log.With().Str("service", "rulefy").Logger()

	// Create zap logger for repositories
	zapLogger, err := zap.NewProduction()
	if err != nil {
		return nil, fmt.Errorf("failed to create zap logger: %w", err)
	}

	// Initialize base file repository
	fileRepo := filesystem.NewFileRepository(zapLogger)

	// Initialize repositories
	chunkRepo := filesystem.NewChunkRepository(fileRepo, zapLogger)
	categoryRepo := filesystem.NewCategoryRepository(fileRepo, zapLogger)
	runRepo := filesystem.NewRunRepository(fileRepo, zapLogger, cfg.OutputDir)
	specRepo := filesystem.NewSpecRepository(fileRepo, zapLogger)
	aggRepo := filesystem.NewAggregationRepository(fileRepo, zapLogger)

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

	// Initialize LLM services
	promptCache, err := llm.NewLRUCache(llm.LRUCacheConfig{
		MaxSize:         cfg.LLM.Cache.MaxSize,
		CleanupInterval: 1 * time.Minute,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create prompt cache: %w", err)
	}

	costTracker := llm.NewCostTracker(llm.CostTrackerConfig{
		CostCeiling: cfg.LLM.CostCeiling,
	})

	// Create Anthropic client
	anthropicClient, err := llm.NewAnthropicClient(llm.AnthropicClientConfig{
		APIKey:  cfg.Providers.AnthropicAPIKey,
		Timeout: cfg.Providers.Timeout,
		Logger:  zerologLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Anthropic client: %w", err)
	}

	// Wrap with retry
	retryClient := llm.NewRetryClient(anthropicClient, llm.RetryConfig{
		MaxRetries:     cfg.LLM.Retry.MaxRetries,
		InitialBackoff: cfg.LLM.Retry.InitialBackoff,
		MaxBackoff:     cfg.LLM.Retry.MaxBackoff,
		Multiplier:     cfg.LLM.Retry.Multiplier,
	})

	// Wrap with caching
	cachedClient := llm.NewCachingClient(retryClient, promptCache, cfg.LLM.Cache.DefaultTTL)

	// Create prompt builder
	promptBuilder := llm.NewPromptBuilder(
		cfg.LLM.DefaultModel,
		cfg.LLM.MaxTokens,
		cfg.LLM.Temperature,
	)

	// Create orchestrator
	orchestrator, err := llm.NewOrchestrator(llm.OrchestratorConfig{
		Client:        cachedClient,
		PromptBuilder: promptBuilder,
		CostTracker:   costTracker,
		Cache:         promptCache,
		TokenCounter:  tokenCounter,
		Logger:        zerologLogger,
		MaxTokens:     cfg.LLM.MaxTokens,
		ContextWindow: cfg.LLM.ContextWindow,
		CacheTTL:      cfg.LLM.Cache.DefaultTTL,
		CostCeiling:   cfg.LLM.CostCeiling,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM orchestrator: %w", err)
	}

	// Initialize targeting services
	// Note: SpecsDir defaults to "rulefy_specs" if not configured
	specsDir := "rulefy_specs"
	contextBuilder, err := targeting.NewContextBuilder(targeting.ContextBuilderConfig{
		ChunkRepo:    nil, // Not used by context builder
		CategoryRepo: categoryRepo,
		SpecRepo:     specRepo,
		AggRepo:      aggRepo,
		TokenCounter: tokenCounter,
		Logger:       zerologLogger,
		BaseDir:      cfg.OutputDir,
		RegistryDir:  specsDir,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create context builder: %w", err)
	}

	profileMatcher := targeting.NewProfileMatcher(zerologLogger)

	critiqueService, err := targeting.NewCritiqueService(targeting.CritiqueServiceConfig{
		Orchestrator: orchestrator,
		Logger:       zerologLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create critique service: %w", err)
	}

	// Build container
	container := &Container{
		Config: cfg,
		Logger: zerologLogger,

		// Repositories
		FileRepo:        fileRepo,
		ChunkRepo:       chunkRepo,
		CategoryRepo:    categoryRepo,
		RunRepo:         runRepo,
		SpecRepo:        specRepo,
		AggregationRepo: aggRepo,

		// Analysis Services
		TokenCounter:      tokenCounter,
		ChunkerService:    chunkerService,
		KeywordExtractor:  keywordExtractor,
		InsightExtractor:  insightExtractor,
		ClusteringService: clusteringService,

		// Aggregation Services
		AggregatorService: aggregatorService,

		// Ingestion Services
		RepomixService: repomixService,

		// LLM Services
		AnthropicClient: cachedClient,
		PromptBuilder:   promptBuilder,
		CostTracker:     costTracker,
		PromptCache:     promptCache,
		LLMOrchestrator: orchestrator,

		// Targeting Services
		ContextBuilder:  contextBuilder,
		ProfileMatcher:  profileMatcher,
		CritiqueService: critiqueService,
	}

	zerologLogger.Debug().Msg("Container initialized successfully")

	return container, nil
}

// Close gracefully shuts down the container and releases resources.
// This should be called when the application terminates.
func (c *Container) Close() error {
	c.Logger.Debug().Msg("Shutting down container")

	// Print cost summary
	if c.CostTracker != nil {
		summary := c.CostTracker.GetSummary()
		c.Logger.Info().
			Float64("total_cost", summary.TotalCost).
			Int64("request_count", summary.RequestCount).
			Int64("input_tokens", summary.TotalInputTokens).
			Int64("output_tokens", summary.TotalOutputTokens).
			Msg("LLM usage summary")
	}

	c.Logger.Debug().Msg("Container closed successfully")
	return nil
}

// ValidateServices checks that all required services are non-nil.
// This is useful for testing and debugging container initialization.
func (c *Container) ValidateServices() error {
	if c.Config == nil {
		return fmt.Errorf("config is nil")
	}

	// Validate repositories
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
	if c.AggregationRepo == nil {
		return fmt.Errorf("aggregation repository is nil")
	}

	// Validate analysis services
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

	// Validate aggregation services
	if c.AggregatorService == nil {
		return fmt.Errorf("aggregator service is nil")
	}

	// Validate ingestion services
	if c.RepomixService == nil {
		return fmt.Errorf("repomix service is nil")
	}

	// Validate LLM services
	if c.AnthropicClient == nil {
		return fmt.Errorf("Anthropic client is nil")
	}
	if c.PromptBuilder == nil {
		return fmt.Errorf("prompt builder is nil")
	}
	if c.CostTracker == nil {
		return fmt.Errorf("cost tracker is nil")
	}
	if c.PromptCache == nil {
		return fmt.Errorf("prompt cache is nil")
	}
	if c.LLMOrchestrator == nil {
		return fmt.Errorf("LLM orchestrator is nil")
	}

	// Validate targeting services
	if c.ContextBuilder == nil {
		return fmt.Errorf("context builder is nil")
	}
	if c.ProfileMatcher == nil {
		return fmt.Errorf("profile matcher is nil")
	}
	if c.CritiqueService == nil {
		return fmt.Errorf("critique service is nil")
	}

	return nil
}

// CreateExecutionContext creates a context for command execution.
// It includes timeout and cancellation support.
func (c *Container) CreateExecutionContext(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout > 0 {
		return context.WithTimeout(ctx, timeout)
	}
	return context.WithCancel(ctx)
}
