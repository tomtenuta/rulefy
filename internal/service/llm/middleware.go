package llm

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog"
)

// Middleware is a function that wraps an AnthropicClient with additional behavior.
// Middlewares can be chained to compose multiple behaviors (logging, metrics, retries, etc.).
type Middleware func(AnthropicClient) AnthropicClient

// Chain creates a middleware chain that applies middlewares in order.
// The first middleware in the slice is the outermost (called first).
func Chain(client AnthropicClient, middlewares ...Middleware) AnthropicClient {
	// Apply middlewares in reverse order so the first one is outermost
	for i := len(middlewares) - 1; i >= 0; i-- {
		client = middlewares[i](client)
	}
	return client
}

// loggingMiddleware wraps a client with structured logging.
type loggingMiddleware struct {
	client AnthropicClient
	logger zerolog.Logger
}

// LoggingMiddleware creates a middleware that logs all requests and responses.
// It logs the request details before execution and the response/error after.
func LoggingMiddleware(logger zerolog.Logger) Middleware {
	return func(client AnthropicClient) AnthropicClient {
		return &loggingMiddleware{
			client: client,
			logger: logger,
		}
	}
}

func (m *loggingMiddleware) CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	start := time.Now()

	m.logger.Info().
		Str("model", req.Model).
		Int("max_tokens", req.MaxTokens).
		Float64("temperature", req.Temperature).
		Int("message_count", len(req.Messages)).
		Msg("creating message")

	resp, err := m.client.CreateMessage(ctx, req)

	duration := time.Since(start)

	if err != nil {
		m.logger.Error().
			Err(err).
			Dur("duration_ms", duration).
			Msg("message creation failed")
		return nil, err
	}

	m.logger.Info().
		Str("message_id", resp.ID).
		Int("input_tokens", resp.Usage.InputTokens).
		Int("output_tokens", resp.Usage.OutputTokens).
		Dur("duration_ms", duration).
		Msg("message created successfully")

	return resp, nil
}

func (m *loggingMiddleware) StreamMessage(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error) {
	m.logger.Info().
		Str("model", req.Model).
		Int("max_tokens", req.MaxTokens).
		Msg("starting streaming message")

	ch, err := m.client.StreamMessage(ctx, req)

	if err != nil {
		m.logger.Error().
			Err(err).
			Msg("streaming message failed")
		return nil, err
	}

	return ch, nil
}

// telemetryMiddleware wraps a client with OpenTelemetry instrumentation.
type telemetryMiddleware struct {
	client AnthropicClient
}

// TelemetryMiddleware creates a middleware that adds OpenTelemetry spans and metrics.
// This is a placeholder implementation that should be enhanced with actual tracing.
func TelemetryMiddleware() Middleware {
	return func(client AnthropicClient) AnthropicClient {
		return &telemetryMiddleware{
			client: client,
		}
	}
}

func (m *telemetryMiddleware) CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	// TODO: Add OpenTelemetry span creation here
	// ctx, span := tracer.Start(ctx, "anthropic.CreateMessage")
	// defer span.End()

	resp, err := m.client.CreateMessage(ctx, req)

	// TODO: Record metrics here
	// - Request count
	// - Token usage
	// - Latency
	// - Error rate

	if err != nil {
		// span.RecordError(err)
		// span.SetStatus(codes.Error, "message creation failed")
		return nil, err
	}

	return resp, nil
}

func (m *telemetryMiddleware) StreamMessage(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error) {
	// TODO: Add OpenTelemetry span creation here
	return m.client.StreamMessage(ctx, req)
}

// costTrackingMiddleware wraps a client with cost tracking.
type costTrackingMiddleware struct {
	client  AnthropicClient
	tracker *CostTracker
}

// CostTrackingMiddleware creates a middleware that tracks token usage and costs.
// It updates the provided CostTracker with usage information from each request.
func CostTrackingMiddleware(tracker *CostTracker) Middleware {
	return func(client AnthropicClient) AnthropicClient {
		return &costTrackingMiddleware{
			client:  client,
			tracker: tracker,
		}
	}
}

func (m *costTrackingMiddleware) CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	resp, err := m.client.CreateMessage(ctx, req)
	if err != nil {
		return nil, err
	}

	// Track the cost
	if m.tracker != nil {
		if trackErr := m.tracker.TrackUsage(ctx, req.Model, resp.Usage.InputTokens, resp.Usage.OutputTokens); trackErr != nil {
			// Log but don't fail the request
			// We got a valid response, tracking is non-critical
		}
	}

	return resp, nil
}

func (m *costTrackingMiddleware) StreamMessage(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error) {
	return m.client.StreamMessage(ctx, req)
}

// retryMiddleware wraps a client with retry logic.
type retryMiddleware struct {
	client *RetryClient
}

// RetryMiddleware creates a middleware that adds retry logic with exponential backoff.
// It uses the provided RetryConfig to configure retry behavior.
func RetryMiddleware(cfg RetryConfig) Middleware {
	return func(client AnthropicClient) AnthropicClient {
		retryClient := NewRetryClient(client, cfg)
		return &retryMiddleware{
			client: retryClient,
		}
	}
}

func (m *retryMiddleware) CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	return m.client.CreateMessage(ctx, req)
}

func (m *retryMiddleware) StreamMessage(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error) {
	return m.client.StreamMessage(ctx, req)
}

// circuitBreakerMiddleware wraps a client with circuit breaker logic.
type circuitBreakerMiddleware struct {
	client AnthropicClient
	cb     *CircuitBreaker
}

// CircuitBreakerMiddleware creates a middleware that adds circuit breaker protection.
// It uses the provided CircuitBreaker to prevent cascading failures.
func CircuitBreakerMiddleware(cb *CircuitBreaker) Middleware {
	return func(client AnthropicClient) AnthropicClient {
		return &circuitBreakerMiddleware{
			client: client,
			cb:     cb,
		}
	}
}

func (m *circuitBreakerMiddleware) CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	return m.cb.Execute(ctx, func(ctx context.Context) (*MessageResponse, error) {
		return m.client.CreateMessage(ctx, req)
	})
}

func (m *circuitBreakerMiddleware) StreamMessage(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error) {
	// Circuit breaker is less relevant for streaming, pass through
	return m.client.StreamMessage(ctx, req)
}

// rateLimitMiddleware wraps a client with rate limiting.
type rateLimitMiddleware struct {
	client  AnthropicClient
	limiter *RateLimiter
}

// RateLimitMiddleware creates a middleware that enforces rate limits.
// It uses the provided RateLimiter to control request and token rates.
func RateLimitMiddleware(limiter *RateLimiter) Middleware {
	return func(client AnthropicClient) AnthropicClient {
		return &rateLimitMiddleware{
			client:  client,
			limiter: limiter,
		}
	}
}

func (m *rateLimitMiddleware) CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	// Estimate tokens from request
	estimatedTokens := estimateRequestTokens(req)

	// Wait for rate limit
	if err := m.limiter.Wait(ctx, estimatedTokens); err != nil {
		return nil, fmt.Errorf("rate limit wait failed: %w", err)
	}

	return m.client.CreateMessage(ctx, req)
}

func (m *rateLimitMiddleware) StreamMessage(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error) {
	// Estimate tokens from request
	estimatedTokens := estimateRequestTokens(req)

	// Wait for rate limit
	if err := m.limiter.Wait(ctx, estimatedTokens); err != nil {
		return nil, fmt.Errorf("rate limit wait failed: %w", err)
	}

	return m.client.StreamMessage(ctx, req)
}

// estimateRequestTokens estimates the number of tokens in a request.
// This is a simple heuristic: 4 characters per token on average.
// For production, use tiktoken for accurate counting.
func estimateRequestTokens(req MessageRequest) int {
	totalChars := len(req.System)
	for _, msg := range req.Messages {
		for _, content := range msg.Content {
			totalChars += len(content.Text)
		}
	}
	// Rough estimate: 4 chars per token + max_tokens for response
	return (totalChars / 4) + req.MaxTokens
}
