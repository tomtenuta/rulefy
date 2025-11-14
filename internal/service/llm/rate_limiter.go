package llm

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"golang.org/x/time/rate"
)

// RateLimiterConfig defines configuration for rate limiting.
type RateLimiterConfig struct {
	// RequestsPerMinute limits the number of requests per minute.
	RequestsPerMinute int
	// TokensPerMinute limits the number of tokens per minute.
	TokensPerMinute int
	// Burst allows a burst of requests up to this limit.
	Burst int
}

// DefaultRateLimiterConfig returns Anthropic Tier 1 rate limits.
func DefaultRateLimiterConfig() RateLimiterConfig {
	return RateLimiterConfig{
		RequestsPerMinute: 50,
		TokensPerMinute:   40000,
		Burst:             10,
	}
}

// RateLimiter enforces rate limits on LLM API requests using token bucket algorithm.
// It maintains separate limiters for request count and token count.
type RateLimiter struct {
	mu sync.Mutex

	config RateLimiterConfig

	// Request rate limiter
	requestLimiter *rate.Limiter

	// Token rate limiter
	tokenLimiter *rate.Limiter

	// Metrics
	totalRequests    int64
	totalTokens      int64
	rejectedRequests int64
}

// NewRateLimiter creates a new RateLimiter with the given configuration.
func NewRateLimiter(config RateLimiterConfig) *RateLimiter {
	// Convert per-minute rates to per-second rates for token bucket
	requestsPerSecond := float64(config.RequestsPerMinute) / 60.0
	tokensPerSecond := float64(config.TokensPerMinute) / 60.0

	// Set burst to config value or default to 1 second worth of requests
	burst := config.Burst
	if burst == 0 {
		burst = config.RequestsPerMinute / 60
		if burst < 1 {
			burst = 1
		}
	}

	return &RateLimiter{
		config:         config,
		requestLimiter: rate.NewLimiter(rate.Limit(requestsPerSecond), burst),
		tokenLimiter:   rate.NewLimiter(rate.Limit(tokensPerSecond), config.TokensPerMinute),
	}
}

// Wait blocks until the rate limiter allows the request with the estimated token count.
// It respects context cancellation and returns an error if the context is cancelled.
func (rl *RateLimiter) Wait(ctx context.Context, estimatedTokens int) error {
	// Check context before waiting
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("context cancelled before rate limit: %w", err)
	}

	// Wait for request limit
	if err := rl.requestLimiter.Wait(ctx); err != nil {
		rl.mu.Lock()
		rl.rejectedRequests++
		rl.mu.Unlock()
		return fmt.Errorf("%w: request rate limit: %v", domain.ErrRateLimitExceeded, err)
	}

	// Wait for token limit
	// Reserve tokens equal to estimated count
	reservation := rl.tokenLimiter.ReserveN(time.Now(), estimatedTokens)
	if !reservation.OK() {
		rl.mu.Lock()
		rl.rejectedRequests++
		rl.mu.Unlock()
		return fmt.Errorf("%w: token rate limit exceeded (estimated: %d tokens)", domain.ErrRateLimitExceeded, estimatedTokens)
	}

	// Wait for the reservation delay
	delay := reservation.Delay()
	if delay > 0 {
		select {
		case <-time.After(delay):
			// Wait completed
		case <-ctx.Done():
			// Context cancelled, cancel the reservation
			reservation.Cancel()
			rl.mu.Lock()
			rl.rejectedRequests++
			rl.mu.Unlock()
			return fmt.Errorf("context cancelled during rate limit wait: %w", ctx.Err())
		}
	}

	// Update metrics
	rl.mu.Lock()
	rl.totalRequests++
	rl.totalTokens += int64(estimatedTokens)
	rl.mu.Unlock()

	return nil
}

// TryWait attempts to acquire permission without blocking.
// It returns true if permission was granted, false if rate limit would be exceeded.
func (rl *RateLimiter) TryWait(estimatedTokens int) bool {
	// Try to reserve request slot
	if !rl.requestLimiter.Allow() {
		rl.mu.Lock()
		rl.rejectedRequests++
		rl.mu.Unlock()
		return false
	}

	// Try to reserve tokens
	reservation := rl.tokenLimiter.ReserveN(time.Now(), estimatedTokens)
	if !reservation.OK() {
		rl.mu.Lock()
		rl.rejectedRequests++
		rl.mu.Unlock()
		return false
	}

	// If there's a delay, we can't proceed immediately
	if reservation.Delay() > 0 {
		reservation.Cancel()
		rl.mu.Lock()
		rl.rejectedRequests++
		rl.mu.Unlock()
		return false
	}

	// Update metrics
	rl.mu.Lock()
	rl.totalRequests++
	rl.totalTokens += int64(estimatedTokens)
	rl.mu.Unlock()

	return true
}

// GetMetrics returns current rate limiter metrics.
func (rl *RateLimiter) GetMetrics() RateLimiterMetrics {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	return RateLimiterMetrics{
		TotalRequests:    rl.totalRequests,
		TotalTokens:      rl.totalTokens,
		RejectedRequests: rl.rejectedRequests,
		RequestsPerMinute: rl.config.RequestsPerMinute,
		TokensPerMinute:   rl.config.TokensPerMinute,
	}
}

// RateLimiterMetrics holds metrics about rate limiter behavior.
type RateLimiterMetrics struct {
	TotalRequests     int64
	TotalTokens       int64
	RejectedRequests  int64
	RequestsPerMinute int
	TokensPerMinute   int
}

// Reset resets the rate limiter metrics.
// Note: This does not reset the token buckets, only the counters.
func (rl *RateLimiter) Reset() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	rl.totalRequests = 0
	rl.totalTokens = 0
	rl.rejectedRequests = 0
}

// SetBurst updates the burst size for the request rate limiter.
// This allows temporary bursts of requests up to the specified limit.
func (rl *RateLimiter) SetBurst(burst int) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Create new limiter with updated burst
	requestsPerSecond := float64(rl.config.RequestsPerMinute) / 60.0
	rl.requestLimiter = rate.NewLimiter(rate.Limit(requestsPerSecond), burst)
	rl.config.Burst = burst
}
