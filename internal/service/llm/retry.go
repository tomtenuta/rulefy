package llm

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cenkalti/backoff/v4"
	"github.com/niklub/rulefy/internal/domain"
	"github.com/rs/zerolog"
)

// RetryConfig defines configuration for retry behavior with exponential backoff.
type RetryConfig struct {
	MaxRetries     int           // Maximum number of retry attempts (0 = no retries)
	InitialBackoff time.Duration // Initial backoff duration
	MaxBackoff     time.Duration // Maximum backoff duration
	Multiplier     float64       // Backoff multiplier (typically 2.0 for exponential)
}

// DefaultRetryConfig returns a sensible default retry configuration.
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:     3,
		InitialBackoff: 1 * time.Second,
		MaxBackoff:     60 * time.Second,
		Multiplier:     2.0,
	}
}

// RetryClient wraps an AnthropicClient with retry logic using exponential backoff.
type RetryClient struct {
	client AnthropicClient
	config RetryConfig
	logger zerolog.Logger
}

// NewRetryClient creates a new RetryClient with the given configuration.
func NewRetryClient(client AnthropicClient, config RetryConfig) *RetryClient {
	return &RetryClient{
		client: client,
		config: config,
		logger: zerolog.Nop(), // Default to no-op logger
	}
}

// WithLogger sets the logger for the RetryClient.
func (r *RetryClient) WithLogger(logger zerolog.Logger) *RetryClient {
	r.logger = logger
	return r
}

// CreateMessage implements AnthropicClient with retry logic.
func (r *RetryClient) CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	var resp *MessageResponse
	var lastErr error

	operation := func() error {
		var err error
		resp, err = r.client.CreateMessage(ctx, req)
		if err != nil {
			// Check if error is retryable
			if !isRetryable(err) {
				// Return permanent error to stop retrying
				return backoff.Permanent(err)
			}
			lastErr = err
			return err
		}
		return nil
	}

	// Create exponential backoff
	b := r.createBackoff(ctx)

	// Execute with retry
	if err := backoff.Retry(operation, b); err != nil {
		if lastErr != nil {
			return nil, fmt.Errorf("request failed after %d retries: %w", r.config.MaxRetries, lastErr)
		}
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// StreamMessage implements AnthropicClient with retry logic.
// Note: Streaming is typically not retried as it's a long-lived connection.
func (r *RetryClient) StreamMessage(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error) {
	// For streaming, we don't retry - it's a long-lived connection
	// If it fails, the caller should handle reconnection
	return r.client.StreamMessage(ctx, req)
}

// createBackoff creates an exponential backoff with the configured parameters.
func (r *RetryClient) createBackoff(ctx context.Context) backoff.BackOff {
	b := backoff.NewExponentialBackOff()
	b.InitialInterval = r.config.InitialBackoff
	b.MaxInterval = r.config.MaxBackoff
	b.Multiplier = r.config.Multiplier
	b.MaxElapsedTime = 0 // No max elapsed time, rely on MaxRetries

	// Wrap with context to respect cancellation
	ctxBackoff := backoff.WithContext(b, ctx)

	// Limit number of retries
	if r.config.MaxRetries > 0 {
		limited := backoff.WithMaxRetries(ctxBackoff, uint64(r.config.MaxRetries))
		return backoff.WithContext(limited, ctx)
	}

	return ctxBackoff
}

// isRetryable determines if an error should trigger a retry.
// Transient errors (rate limits, timeouts, server errors) are retryable.
// Permanent errors (invalid requests, auth errors) are not.
func isRetryable(err error) bool {
	if err == nil {
		return false
	}

	// Rate limit errors are retryable
	if errors.Is(err, domain.ErrRateLimitExceeded) {
		return true
	}

	// Timeout errors are retryable
	if errors.Is(err, domain.ErrLLMTimeout) {
		return true
	}

	// Generic LLM API errors might be transient (server errors)
	if errors.Is(err, domain.ErrLLMAPIError) {
		return true
	}

	// Circuit breaker errors should not be retried immediately
	if errors.Is(err, domain.ErrCircuitBreakerOpen) {
		return false
	}

	// Invalid request errors are not retryable
	if errors.Is(err, domain.ErrInvalidPrompt) {
		return false
	}

	if errors.Is(err, domain.ErrInvalidModel) {
		return false
	}

	// Validation errors are not retryable
	if errors.Is(err, domain.ErrValidation) {
		return false
	}

	// Cost ceiling errors are not retryable
	if errors.Is(err, domain.ErrCostCeilingExceeded) {
		return false
	}

	// Context errors are not retryable
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	// Default to not retrying unknown errors
	return false
}

// RetryableOperation is a function that can be retried.
type RetryableOperation[T any] func() (T, error)

// RetryWithBackoff executes an operation with exponential backoff retry logic.
// This is a generic helper function that can be used outside of the client.
func RetryWithBackoff[T any](
	ctx context.Context,
	operation RetryableOperation[T],
	config RetryConfig,
	logger zerolog.Logger,
) (T, error) {
	var result T
	var lastErr error

	op := func() error {
		var err error
		result, err = operation()
		if err != nil {
			if !isRetryable(err) {
				return backoff.Permanent(err)
			}
			lastErr = err

			logger.Warn().
				Err(err).
				Msg("operation failed, will retry")

			return err
		}
		return nil
	}

	b := backoff.NewExponentialBackOff()
	b.InitialInterval = config.InitialBackoff
	b.MaxInterval = config.MaxBackoff
	b.Multiplier = config.Multiplier
	b.MaxElapsedTime = 0

	var finalBackoff backoff.BackOff = b

	if config.MaxRetries > 0 {
		finalBackoff = backoff.WithMaxRetries(finalBackoff, uint64(config.MaxRetries))
	}

	ctxBackoff := backoff.WithContext(finalBackoff, ctx)

	if err := backoff.Retry(op, ctxBackoff); err != nil {
		if lastErr != nil {
			return result, fmt.Errorf("operation failed after %d retries: %w", config.MaxRetries, lastErr)
		}
		return result, fmt.Errorf("operation failed: %w", err)
	}

	return result, nil
}

// CalculateBackoff calculates the backoff duration for a given retry attempt.
// This is useful for logging or debugging retry behavior.
func CalculateBackoff(attempt int, config RetryConfig) time.Duration {
	if attempt < 0 {
		return 0
	}

	// Calculate exponential backoff: InitialBackoff * (Multiplier ^ attempt)
	backoff := float64(config.InitialBackoff)
	for i := 0; i < attempt; i++ {
		backoff *= config.Multiplier
	}

	duration := time.Duration(backoff)

	// Cap at MaxBackoff
	if duration > config.MaxBackoff {
		return config.MaxBackoff
	}

	return duration
}
