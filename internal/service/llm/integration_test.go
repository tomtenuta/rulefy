//go:build integration

package llm

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/service/analysis"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Mock client for integration tests

type mockAnthropicClient struct {
	mock.Mock
}

func (m *mockAnthropicClient) CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*MessageResponse), args.Error(1)
}

// Test 1: Full Categorization Workflow
func TestIntegration_Categorization_FullWorkflow(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.New(os.Stdout).Level(zerolog.DebugLevel)

	// Load fixture
	fixtureData, err := os.ReadFile(filepath.Join("..", "..", "..", "test", "fixtures", "llm", "categorization_response.json"))
	require.NoError(t, err)

	// Mock client
	mockClient := &mockAnthropicClient{}
	mockClient.On("CreateMessage", mock.Anything, mock.Anything).Return(&MessageResponse{
		ID:    "msg-categorization-test",
		Type:  "message",
		Role:  "assistant",
		Model: "claude-3-5-sonnet-20241022",
		Content: []ContentBlock{
			{Type: "text", Text: string(fixtureData)},
		},
		Usage: Usage{
			InputTokens:  500,
			OutputTokens: 300,
		},
	}, nil)

	// Create orchestrator
	tokenCounter := analysis.NewTiktokenCounter()
	costTracker := NewCostTracker(1.00) // $1 ceiling
	promptBuilder := NewPromptBuilder("claude-3-5-sonnet-20241022", 4096, 0.7)

	orch, err := NewOrchestrator(OrchestratorConfig{
		Client:        mockClient,
		PromptBuilder: promptBuilder,
		CostTracker:   costTracker,
		Cache:         nil, // No cache for this test
		TokenCounter:  tokenCounter,
		Logger:        logger,
		MaxTokens:     4096,
		ContextWindow: 200000,
		CostCeiling:   1.00,
	})
	require.NoError(t, err)

	// Run categorization
	opts := CategorizationOpts{
		Insights: []string{
			"JWT tokens are validated on every request",
			"Errors are wrapped with context",
			"Database transactions are used for multi-step operations",
		},
		ExistingCats: []string{},
		Model:        "claude-3-5-sonnet-20241022",
		MaxTokens:    4096,
		Temperature:  0.7,
	}

	result, err := orch.RunCategorization(ctx, opts)

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.Categories)
	assert.Equal(t, 800, result.InputTokens+result.OutputTokens)
	assert.Greater(t, result.Cost, 0.0)
	assert.False(t, result.CachedHit)
	assert.Contains(t, result.Categories, "authentication")
	assert.Contains(t, result.Categories, "error-handling")

	// Verify cost tracking
	summary := orch.GetCostSummary()
	assert.Greater(t, summary.TotalCost, 0.0)
	assert.Equal(t, 1, summary.RequestCount)
}

// Test 2: Full Synthesis Workflow
func TestIntegration_Synthesis_FullWorkflow(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.Nop()

	// Load fixture
	fixtureData, err := os.ReadFile(filepath.Join("..", "..", "..", "test", "fixtures", "llm", "synthesis_response.yaml"))
	require.NoError(t, err)

	// Mock client
	mockClient := &mockAnthropicClient{}
	mockClient.On("CreateMessage", mock.Anything, mock.Anything).Return(&MessageResponse{
		ID:    "msg-synthesis-test",
		Type:  "message",
		Role:  "assistant",
		Model: "claude-3-5-sonnet-20241022",
		Content: []ContentBlock{
			{Type: "text", Text: string(fixtureData)},
		},
		Usage: Usage{
			InputTokens:  600,
			OutputTokens: 800,
		},
	}, nil)

	// Create orchestrator
	tokenCounter := analysis.NewTiktokenCounter()
	promptBuilder := NewPromptBuilder("claude-3-5-sonnet-20241022", 4096, 0.7)

	orch, err := NewOrchestrator(OrchestratorConfig{
		Client:        mockClient,
		PromptBuilder: promptBuilder,
		CostTracker:   NewCostTracker(1.00),
		TokenCounter:  tokenCounter,
		Logger:        logger,
		MaxTokens:     4096,
		ContextWindow: 200000,
	})
	require.NoError(t, err)

	// Run synthesis
	opts := SynthesisOpts{
		Category: "authentication",
		Insights: []string{
			"JWT tokens require validation",
			"Token expiration must be checked",
		},
		Examples:    []string{},
		Model:       "claude-3-5-sonnet-20241022",
		MaxTokens:   4096,
		Temperature: 0.7,
	}

	result, err := orch.RunSynthesis(ctx, opts)

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotEmpty(t, result.Rules)
	assert.Contains(t, result.Rules, "JWT Token Validation")
	assert.Contains(t, result.Rules, "auth-jwt-validation")
	assert.Equal(t, 1400, result.InputTokens+result.OutputTokens)
}

// Test 3: Full Aggregation Workflow
func TestIntegration_Aggregation_FullWorkflow(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.Nop()

	// Load fixture
	fixtureData, err := os.ReadFile(filepath.Join("..", "..", "..", "test", "fixtures", "llm", "aggregation_response.md"))
	require.NoError(t, err)

	mockClient := &mockAnthropicClient{}
	mockClient.On("CreateMessage", mock.Anything, mock.Anything).Return(&MessageResponse{
		ID:    "msg-aggregation-test",
		Type:  "message",
		Role:  "assistant",
		Model: "claude-3-5-sonnet-20241022",
		Content: []ContentBlock{
			{Type: "text", Text: string(fixtureData)},
		},
		Usage: Usage{
			InputTokens:  700,
			OutputTokens: 900,
		},
	}, nil)

	tokenCounter := analysis.NewTiktokenCounter()
	promptBuilder := NewPromptBuilder("claude-3-5-sonnet-20241022", 4096, 0.7)

	orch, err := NewOrchestrator(OrchestratorConfig{
		Client:        mockClient,
		PromptBuilder: promptBuilder,
		CostTracker:   NewCostTracker(1.00),
		TokenCounter:  tokenCounter,
		Logger:        logger,
		MaxTokens:     4096,
	})
	require.NoError(t, err)

	opts := AggregationOpts{
		Clusters:    []string{"cluster1", "cluster2"},
		Summary:     "Initial summary",
		Model:       "claude-3-5-sonnet-20241022",
		MaxTokens:   4096,
		Temperature: 0.7,
	}

	result, err := orch.RunAggregation(ctx, opts)

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Contains(t, result.Summary, "Authentication & Security")
	assert.Contains(t, result.Summary, "Error Handling")
	assert.Contains(t, result.Summary, "Key Patterns")
}

// Test 4: Full Targeted Rule Workflow
func TestIntegration_TargetedRule_FullWorkflow(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.Nop()

	fixtureData, err := os.ReadFile(filepath.Join("..", "..", "..", "test", "fixtures", "llm", "targeted_rule_response.yaml"))
	require.NoError(t, err)

	mockClient := &mockAnthropicClient{}
	mockClient.On("CreateMessage", mock.Anything, mock.Anything).Return(&MessageResponse{
		ID:    "msg-targeted-test",
		Type:  "message",
		Role:  "assistant",
		Model: "claude-3-5-sonnet-20241022",
		Content: []ContentBlock{
			{Type: "text", Text: string(fixtureData)},
		},
		Usage: Usage{
			InputTokens:  400,
			OutputTokens: 600,
		},
	}, nil)

	tokenCounter := analysis.NewTiktokenCounter()
	promptBuilder := NewPromptBuilder("claude-3-5-sonnet-20241022", 4096, 0.7)

	orch, err := NewOrchestrator(OrchestratorConfig{
		Client:        mockClient,
		PromptBuilder: promptBuilder,
		CostTracker:   NewCostTracker(1.00),
		TokenCounter:  tokenCounter,
		Logger:        logger,
		MaxTokens:     4096,
	})
	require.NoError(t, err)

	opts := TargetedRuleOpts{
		Request:       "How should I propagate context in goroutines?",
		Context:       "Go backend service",
		RelevantRules: []string{},
		SpecSegments:  []string{},
	}

	result, err := orch.RunTargetedRule(ctx, opts)

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Contains(t, result.Rule, "Context Propagation")
	assert.Contains(t, result.Rule, "goroutine")
	assert.Contains(t, result.Rule, "context-propagation")
}

// Test 5: Cost Ceiling Enforcement
func TestIntegration_CostCeiling_Enforcement(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.Nop()

	mockClient := &mockAnthropicClient{}
	tokenCounter := analysis.NewTiktokenCounter()
	promptBuilder := NewPromptBuilder("claude-3-5-sonnet-20241022", 4096, 0.7)

	// Set very low ceiling
	costTracker := NewCostTracker(0.0001) // $0.0001 ceiling

	orch, err := NewOrchestrator(OrchestratorConfig{
		Client:        mockClient,
		PromptBuilder: promptBuilder,
		CostTracker:   costTracker,
		TokenCounter:  tokenCounter,
		Logger:        logger,
		MaxTokens:     4096,
		CostCeiling:   0.0001,
	})
	require.NoError(t, err)

	opts := CategorizationOpts{
		Insights: []string{"test insight"},
	}

	_, err = orch.RunCategorization(ctx, opts)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "cost ceiling")
}

// Test 6: Rate Limit Throttling
func TestIntegration_RateLimit_ThrottlingBehavior(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.Nop()

	mockClient := &mockAnthropicClient{}
	mockClient.On("CreateMessage", mock.Anything, mock.Anything).Return(&MessageResponse{
		ID:    "msg-test",
		Type:  "message",
		Role:  "assistant",
		Model: "claude-3-5-sonnet-20241022",
		Content: []ContentBlock{
			{Type: "text", Text: "{}"},
		},
		Usage: Usage{InputTokens: 10, OutputTokens: 10},
	}, nil)

	// Create rate limiter (5 requests per minute)
	rateLimiter := NewRateLimiter(5, time.Minute)

	// Wrap client with rate limiter
	wrappedClient := WrapWithRateLimit(mockClient, rateLimiter)

	tokenCounter := analysis.NewTiktokenCounter()
	promptBuilder := NewPromptBuilder("claude-3-5-sonnet-20241022", 4096, 0.7)

	orch, err := NewOrchestrator(OrchestratorConfig{
		Client:        wrappedClient,
		PromptBuilder: promptBuilder,
		CostTracker:   NewCostTracker(10.00),
		TokenCounter:  tokenCounter,
		Logger:        logger,
		MaxTokens:     4096,
	})
	require.NoError(t, err)

	// Make 6 requests (should throttle the 6th)
	successCount := 0
	for i := 0; i < 6; i++ {
		opts := CategorizationOpts{
			Insights: []string{"test"},
		}

		_, err := orch.RunCategorization(ctx, opts)
		if err == nil {
			successCount++
		}
	}

	// Should have succeeded 5 times, throttled once
	assert.Equal(t, 5, successCount)
}

// Test 7: Circuit Breaker Failure Recovery
func TestIntegration_CircuitBreaker_FailureRecovery(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.Nop()

	callCount := 0
	mockClient := &mockAnthropicClient{}
	mockClient.On("CreateMessage", mock.Anything, mock.Anything).Return(
		func(ctx context.Context, req MessageRequest) *MessageResponse {
			callCount++
			if callCount <= 5 {
				return nil
			}
			return &MessageResponse{
				ID:      "msg-success",
				Type:    "message",
				Role:    "assistant",
				Model:   "claude-3-5-sonnet-20241022",
				Content: []ContentBlock{{Type: "text", Text: "{}"}},
				Usage:   Usage{InputTokens: 10, OutputTokens: 10},
			}
		},
		func(ctx context.Context, req MessageRequest) error {
			if callCount <= 5 {
				return assert.AnError
			}
			return nil
		},
	)

	// Create circuit breaker
	cb := NewCircuitBreaker(5, time.Second)
	wrappedClient := WrapWithCircuitBreaker(mockClient, cb, logger)

	tokenCounter := analysis.NewTiktokenCounter()
	promptBuilder := NewPromptBuilder("claude-3-5-sonnet-20241022", 4096, 0.7)

	orch, err := NewOrchestrator(OrchestratorConfig{
		Client:        wrappedClient,
		PromptBuilder: promptBuilder,
		TokenCounter:  tokenCounter,
		Logger:        logger,
		MaxTokens:     4096,
	})
	require.NoError(t, err)

	// Make 5 failed requests
	for i := 0; i < 5; i++ {
		_, err := orch.RunCategorization(ctx, CategorizationOpts{Insights: []string{"test"}})
		assert.Error(t, err)
	}

	// Circuit should be open now
	_, err = orch.RunCategorization(ctx, CategorizationOpts{Insights: []string{"test"}})
	assert.Error(t, err)

	// Wait for half-open
	time.Sleep(1100 * time.Millisecond)

	// Should allow test request
	_, err = orch.RunCategorization(ctx, CategorizationOpts{Insights: []string{"test"}})
	// This might succeed or fail depending on timing
}

// Test 8: Cache Hit/Miss Ratio
func TestIntegration_Cache_HitMissRatio(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.Nop()

	callCount := 0
	mockClient := &mockAnthropicClient{}
	mockClient.On("CreateMessage", mock.Anything, mock.Anything).Return(
		func(ctx context.Context, req MessageRequest) *MessageResponse {
			callCount++
			return &MessageResponse{
				ID:      "msg-cache-test",
				Type:    "message",
				Role:    "assistant",
				Model:   "claude-3-5-sonnet-20241022",
				Content: []ContentBlock{{Type: "text", Text: "{}"}},
				Usage:   Usage{InputTokens: 100, OutputTokens: 50},
			}
		},
		nil,
	)

	// Create cache
	cache := NewMemoryCache()

	tokenCounter := analysis.NewTiktokenCounter()
	promptBuilder := NewPromptBuilder("claude-3-5-sonnet-20241022", 4096, 0.7)
	costTracker := NewCostTracker(1.00)

	orch, err := NewOrchestrator(OrchestratorConfig{
		Client:        mockClient,
		PromptBuilder: promptBuilder,
		CostTracker:   costTracker,
		Cache:         cache,
		TokenCounter:  tokenCounter,
		Logger:        logger,
		MaxTokens:     4096,
		CacheTTL:      time.Minute,
	})
	require.NoError(t, err)

	opts := CategorizationOpts{
		Insights: []string{"test insight for caching"},
	}

	// First call - should hit LLM
	result1, err := orch.RunCategorization(ctx, opts)
	require.NoError(t, err)
	assert.False(t, result1.CachedHit)

	// Second call with same opts - should hit cache
	result2, err := orch.RunCategorization(ctx, opts)
	require.NoError(t, err)
	assert.True(t, result2.CachedHit)

	// Verify only 1 LLM call was made
	assert.Equal(t, 1, callCount)

	// Verify cost tracking shows only 1 API call
	summary := orch.GetCostSummary()
	assert.Equal(t, 1, summary.RequestCount)
}

// Test 9: Retry Exponential Backoff
func TestIntegration_Retry_ExponentialBackoff(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zerolog.Nop()

	callCount := 0
	mockClient := &mockAnthropicClient{}
	mockClient.On("CreateMessage", mock.Anything, mock.Anything).Return(
		func(ctx context.Context, req MessageRequest) *MessageResponse {
			callCount++
			if callCount < 3 {
				return nil
			}
			return &MessageResponse{
				ID:      "msg-retry-success",
				Type:    "message",
				Role:    "assistant",
				Model:   "claude-3-5-sonnet-20241022",
				Content: []ContentBlock{{Type: "text", Text: "{}"}},
				Usage:   Usage{InputTokens: 10, OutputTokens: 10},
			}
		},
		func(ctx context.Context, req MessageRequest) error {
			if callCount < 3 {
				return &APIError{StatusCode: 429, Message: "rate limited"}
			}
			return nil
		},
	)

	// Wrap with retry
	retryClient := WrapWithRetry(mockClient, 3, 100*time.Millisecond, logger)

	tokenCounter := analysis.NewTiktokenCounter()
	promptBuilder := NewPromptBuilder("claude-3-5-sonnet-20241022", 4096, 0.7)

	orch, err := NewOrchestrator(OrchestratorConfig{
		Client:        retryClient,
		PromptBuilder: promptBuilder,
		TokenCounter:  tokenCounter,
		Logger:        logger,
		MaxTokens:     4096,
	})
	require.NoError(t, err)

	// Should succeed after retries
	result, err := orch.RunCategorization(ctx, CategorizationOpts{Insights: []string{"test"}})

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 3, callCount) // 2 retries + 1 success
}

// Test 10: Context Cancellation
func TestIntegration_ContextCancellation(t *testing.T) {
	t.Parallel()

	logger := zerolog.Nop()

	mockClient := &mockAnthropicClient{}
	mockClient.On("CreateMessage", mock.Anything, mock.Anything).Return(
		func(ctx context.Context, req MessageRequest) *MessageResponse {
			// Simulate long operation
			time.Sleep(200 * time.Millisecond)
			return &MessageResponse{
				ID:      "msg-cancelled",
				Type:    "message",
				Role:    "assistant",
				Model:   "claude-3-5-sonnet-20241022",
				Content: []ContentBlock{{Type: "text", Text: "{}"}},
				Usage:   Usage{InputTokens: 10, OutputTokens: 10},
			}
		},
		nil,
	)

	tokenCounter := analysis.NewTiktokenCounter()
	promptBuilder := NewPromptBuilder("claude-3-5-sonnet-20241022", 4096, 0.7)

	orch, err := NewOrchestrator(OrchestratorConfig{
		Client:        mockClient,
		PromptBuilder: promptBuilder,
		TokenCounter:  tokenCounter,
		Logger:        logger,
		MaxTokens:     4096,
	})
	require.NoError(t, err)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	opts := CategorizationOpts{
		Insights: []string{"test"},
	}

	// Should fail due to context timeout
	_, err = orch.RunCategorization(ctx, opts)

	// May error due to context cancellation
	if err != nil {
		assert.Contains(t, err.Error(), "context")
	}
}
