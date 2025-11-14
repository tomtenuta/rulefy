package llm

import (
	"context"
	"fmt"
	"time"

	"github.com/niklub/rulefy/internal/service/analysis"
	"github.com/rs/zerolog"
)

// Orchestrator coordinates all LLM workflows with cost tracking, caching, and error handling.
type Orchestrator interface {
	// RunCategorization categorizes insights into meaningful groups.
	RunCategorization(ctx context.Context, opts CategorizationOpts) (*CategorizationResult, error)

	// RunSynthesis generates rules from categorized insights.
	RunSynthesis(ctx context.Context, opts SynthesisOpts) (*SynthesisResult, error)

	// RunAggregation summarizes aggregated clusters.
	RunAggregation(ctx context.Context, opts AggregationOpts) (*AggregationResult, error)

	// RunTargetedRule generates a specific rule based on a request.
	RunTargetedRule(ctx context.Context, opts TargetedRuleOpts) (*TargetedRuleResult, error)

	// GetCostSummary returns the current cost tracking summary.
	GetCostSummary() CostSummary
}

// CategorizationResult holds the result of a categorization workflow.
type CategorizationResult struct {
	Response      *MessageResponse
	Categories    string // JSON string of categories
	Cost          float64
	InputTokens   int
	OutputTokens  int
	Duration      time.Duration
	CachedHit     bool
}

// SynthesisResult holds the result of a synthesis workflow.
type SynthesisResult struct {
	Response     *MessageResponse
	Rules        string // JSON string of rules
	Cost         float64
	InputTokens  int
	OutputTokens int
	Duration     time.Duration
	CachedHit    bool
}

// AggregationResult holds the result of an aggregation workflow.
type AggregationResult struct {
	Response     *MessageResponse
	Summary      string // JSON string of summary
	Cost         float64
	InputTokens  int
	OutputTokens int
	Duration     time.Duration
	CachedHit    bool
}

// TargetedRuleResult holds the result of a targeted rule workflow.
type TargetedRuleResult struct {
	Response     *MessageResponse
	Rule         string // JSON string of rule
	Cost         float64
	InputTokens  int
	OutputTokens int
	Duration     time.Duration
	CachedHit    bool
}

// orchestrator implements Orchestrator with full middleware stack.
type orchestrator struct {
	client        AnthropicClient
	promptBuilder PromptBuilder
	costTracker   *CostTracker
	cache         PromptCache
	truncator     Truncator
	tokenCounter  analysis.TokenCounter
	logger        zerolog.Logger

	// Configuration
	maxTokens      int
	contextWindow  int
	cacheTTL       time.Duration
	costCeiling    float64
}

// OrchestratorConfig holds configuration for the orchestrator.
type OrchestratorConfig struct {
	// Core dependencies
	Client        AnthropicClient
	PromptBuilder PromptBuilder
	CostTracker   *CostTracker
	Cache         PromptCache
	TokenCounter  analysis.TokenCounter
	Logger        zerolog.Logger

	// Limits
	MaxTokens     int
	ContextWindow int
	CostCeiling   float64

	// Cache settings
	CacheTTL time.Duration
}

// NewOrchestrator creates a new LLM orchestrator with all dependencies.
func NewOrchestrator(config OrchestratorConfig) (Orchestrator, error) {
	if config.Client == nil {
		return nil, fmt.Errorf("client is required")
	}
	if config.PromptBuilder == nil {
		return nil, fmt.Errorf("prompt builder is required")
	}
	if config.TokenCounter == nil {
		return nil, fmt.Errorf("token counter is required")
	}

	truncator := NewTruncator(config.TokenCounter)

	return &orchestrator{
		client:        config.Client,
		promptBuilder: config.PromptBuilder,
		costTracker:   config.CostTracker,
		cache:         config.Cache,
		truncator:     truncator,
		tokenCounter:  config.TokenCounter,
		logger:        config.Logger,
		maxTokens:     config.MaxTokens,
		contextWindow: config.ContextWindow,
		cacheTTL:      config.CacheTTL,
		costCeiling:   config.CostCeiling,
	}, nil
}

// RunCategorization categorizes insights into meaningful groups.
func (o *orchestrator) RunCategorization(ctx context.Context, opts CategorizationOpts) (*CategorizationResult, error) {
	start := time.Now()

	o.logger.Info().Msg("starting categorization workflow")

	// 1. Build prompt
	req, err := o.promptBuilder.BuildCategorizationPrompt(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to build prompt: %w", err)
	}

	// 2. Execute request with full workflow
	resp, cachedHit, err := o.executeRequest(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("categorization failed: %w", err)
	}

	// 3. Calculate cost
	cost := 0.0
	if o.costTracker != nil && !cachedHit {
		cost, _ = o.costTracker.EstimateCost(req.Model, resp.Usage.InputTokens, resp.Usage.OutputTokens)
	}

	result := &CategorizationResult{
		Response:     resp,
		Categories:   resp.GetText(),
		Cost:         cost,
		InputTokens:  resp.Usage.InputTokens,
		OutputTokens: resp.Usage.OutputTokens,
		Duration:     time.Since(start),
		CachedHit:    cachedHit,
	}

	o.logger.Info().
		Float64("cost", cost).
		Int("input_tokens", resp.Usage.InputTokens).
		Int("output_tokens", resp.Usage.OutputTokens).
		Dur("duration", result.Duration).
		Bool("cached", cachedHit).
		Msg("categorization completed")

	return result, nil
}

// RunSynthesis generates rules from categorized insights.
func (o *orchestrator) RunSynthesis(ctx context.Context, opts SynthesisOpts) (*SynthesisResult, error) {
	start := time.Now()

	o.logger.Info().Str("category", opts.Category).Msg("starting synthesis workflow")

	// 1. Build prompt
	req, err := o.promptBuilder.BuildSynthesisPrompt(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to build prompt: %w", err)
	}

	// 2. Execute request
	resp, cachedHit, err := o.executeRequest(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("synthesis failed: %w", err)
	}

	// 3. Calculate cost
	cost := 0.0
	if o.costTracker != nil && !cachedHit {
		cost, _ = o.costTracker.EstimateCost(req.Model, resp.Usage.InputTokens, resp.Usage.OutputTokens)
	}

	result := &SynthesisResult{
		Response:     resp,
		Rules:        resp.GetText(),
		Cost:         cost,
		InputTokens:  resp.Usage.InputTokens,
		OutputTokens: resp.Usage.OutputTokens,
		Duration:     time.Since(start),
		CachedHit:    cachedHit,
	}

	o.logger.Info().
		Float64("cost", cost).
		Dur("duration", result.Duration).
		Bool("cached", cachedHit).
		Msg("synthesis completed")

	return result, nil
}

// RunAggregation summarizes aggregated clusters.
func (o *orchestrator) RunAggregation(ctx context.Context, opts AggregationOpts) (*AggregationResult, error) {
	start := time.Now()

	o.logger.Info().Msg("starting aggregation workflow")

	// 1. Build prompt
	req, err := o.promptBuilder.BuildAggregationPrompt(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to build prompt: %w", err)
	}

	// 2. Execute request
	resp, cachedHit, err := o.executeRequest(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("aggregation failed: %w", err)
	}

	// 3. Calculate cost
	cost := 0.0
	if o.costTracker != nil && !cachedHit {
		cost, _ = o.costTracker.EstimateCost(req.Model, resp.Usage.InputTokens, resp.Usage.OutputTokens)
	}

	result := &AggregationResult{
		Response:     resp,
		Summary:      resp.GetText(),
		Cost:         cost,
		InputTokens:  resp.Usage.InputTokens,
		OutputTokens: resp.Usage.OutputTokens,
		Duration:     time.Since(start),
		CachedHit:    cachedHit,
	}

	o.logger.Info().
		Float64("cost", cost).
		Dur("duration", result.Duration).
		Bool("cached", cachedHit).
		Msg("aggregation completed")

	return result, nil
}

// RunTargetedRule generates a specific rule based on a request.
func (o *orchestrator) RunTargetedRule(ctx context.Context, opts TargetedRuleOpts) (*TargetedRuleResult, error) {
	start := time.Now()

	o.logger.Info().Str("request", opts.Request).Msg("starting targeted rule workflow")

	// 1. Build prompt
	req, err := o.promptBuilder.BuildTargetedRulePrompt(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to build prompt: %w", err)
	}

	// 2. Execute request
	resp, cachedHit, err := o.executeRequest(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("targeted rule generation failed: %w", err)
	}

	// 3. Calculate cost
	cost := 0.0
	if o.costTracker != nil && !cachedHit {
		cost, _ = o.costTracker.EstimateCost(req.Model, resp.Usage.InputTokens, resp.Usage.OutputTokens)
	}

	result := &TargetedRuleResult{
		Response:     resp,
		Rule:         resp.GetText(),
		Cost:         cost,
		InputTokens:  resp.Usage.InputTokens,
		OutputTokens: resp.Usage.OutputTokens,
		Duration:     time.Since(start),
		CachedHit:    cachedHit,
	}

	o.logger.Info().
		Float64("cost", cost).
		Dur("duration", result.Duration).
		Bool("cached", cachedHit).
		Msg("targeted rule generation completed")

	return result, nil
}

// executeRequest executes a request with the full workflow:
// 1. Check cost ceiling
// 2. Check cache
// 3. Truncate if needed
// 4. Call LLM
// 5. Track cost
// 6. Cache result
func (o *orchestrator) executeRequest(ctx context.Context, req MessageRequest) (*MessageResponse, bool, error) {
	// 1. Pre-flight cost check
	if o.costTracker != nil && o.costCeiling > 0 {
		estimatedTokens := estimateRequestTokens(req)
		estimatedCost, _ := o.costTracker.EstimateCost(req.Model, estimatedTokens, req.MaxTokens/2)
		if err := o.costTracker.CheckCeiling(estimatedCost); err != nil {
			return nil, false, fmt.Errorf("cost ceiling check failed: %w", err)
		}
	}

	// 2. Check cache
	if o.cache != nil {
		cacheKey := GenerateCacheKey(req)
		if cached, found, err := o.cache.Get(ctx, cacheKey); err == nil && found {
			o.logger.Debug().Str("cache_key", cacheKey).Msg("cache hit")
			return cached, true, nil
		}
	}

	// 3. Truncate if needed
	if o.contextWindow > 0 {
		totalTokens, err := o.tokenCounter.CountTokens(ctx, req.System)
		if err == nil {
			for _, msg := range req.Messages {
				for _, content := range msg.Content {
					tokens, _ := o.tokenCounter.CountTokens(ctx, content.Text)
					totalTokens += tokens
				}
			}

			if totalTokens > o.contextWindow {
				o.logger.Warn().
					Int("total_tokens", totalTokens).
					Int("context_window", o.contextWindow).
					Msg("truncating request to fit context window")

				req, err = TruncateMessageRequest(ctx, req, o.contextWindow, o.tokenCounter)
				if err != nil {
					return nil, false, fmt.Errorf("truncation failed: %w", err)
				}
			}
		}
	}

	// 4. Call LLM
	resp, err := o.client.CreateMessage(ctx, req)
	if err != nil {
		return nil, false, err
	}

	// 5. Track cost
	if o.costTracker != nil {
		if err := o.costTracker.TrackUsage(ctx, req.Model, resp.Usage.InputTokens, resp.Usage.OutputTokens); err != nil {
			o.logger.Warn().Err(err).Msg("failed to track cost")
		}
	}

	// 6. Cache result
	if o.cache != nil {
		cacheKey := GenerateCacheKey(req)
		if err := o.cache.Set(ctx, cacheKey, resp, o.cacheTTL); err != nil {
			o.logger.Warn().Err(err).Msg("failed to cache response")
		}
	}

	return resp, false, nil
}

// GetCostSummary returns the current cost tracking summary.
func (o *orchestrator) GetCostSummary() CostSummary {
	if o.costTracker == nil {
		return CostSummary{}
	}
	return o.costTracker.GetSummary()
}
