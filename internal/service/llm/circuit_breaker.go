package llm

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/niklub/rulefy/internal/domain"
)

// CircuitState represents the state of a circuit breaker.
type CircuitState int

const (
	// StateClosed indicates the circuit is closed (normal operation).
	StateClosed CircuitState = iota
	// StateOpen indicates the circuit is open (failing, reject requests).
	StateOpen
	// StateHalfOpen indicates the circuit is half-open (testing recovery).
	StateHalfOpen
)

// String returns the string representation of a CircuitState.
func (s CircuitState) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

// CircuitBreakerConfig defines configuration for circuit breaker behavior.
type CircuitBreakerConfig struct {
	// MaxFailures is the threshold of consecutive failures to open the circuit.
	MaxFailures int
	// Timeout is the duration to wait before transitioning from Open to HalfOpen.
	Timeout time.Duration
	// OnStateChange is an optional callback invoked when the circuit state changes.
	OnStateChange func(from, to CircuitState)
}

// DefaultCircuitBreakerConfig returns a sensible default configuration.
func DefaultCircuitBreakerConfig() CircuitBreakerConfig {
	return CircuitBreakerConfig{
		MaxFailures: 5,
		Timeout:     60 * time.Second,
	}
}

// CircuitBreaker implements the circuit breaker pattern to prevent cascading failures.
// It tracks failures and opens the circuit when a threshold is reached.
type CircuitBreaker struct {
	mu sync.RWMutex

	config CircuitBreakerConfig
	state  CircuitState

	consecutiveFailures int
	lastFailureTime     time.Time
	lastStateChange     time.Time
}

// NewCircuitBreaker creates a new CircuitBreaker with the given configuration.
func NewCircuitBreaker(config CircuitBreakerConfig) *CircuitBreaker {
	return &CircuitBreaker{
		config:          config,
		state:           StateClosed,
		lastStateChange: time.Now(),
	}
}

// Execute runs the given operation through the circuit breaker.
// It returns an error if the circuit is open or if the operation fails.
func (cb *CircuitBreaker) Execute(ctx context.Context, operation func(context.Context) (*MessageResponse, error)) (*MessageResponse, error) {
	// Check if circuit allows the operation
	if err := cb.beforeRequest(); err != nil {
		return nil, err
	}

	// Execute the operation
	resp, err := operation(ctx)

	// Record the result
	cb.afterRequest(err)

	return resp, err
}

// beforeRequest checks if the circuit allows a new request.
// It returns an error if the circuit is open.
func (cb *CircuitBreaker) beforeRequest() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	// Check current state
	switch cb.state {
	case StateClosed:
		// Circuit is closed, allow the request
		return nil

	case StateOpen:
		// Check if timeout has passed to transition to half-open
		if time.Since(cb.lastStateChange) >= cb.config.Timeout {
			cb.setState(StateHalfOpen)
			return nil
		}
		// Circuit is still open
		return fmt.Errorf("%w: circuit is open", domain.ErrCircuitBreakerOpen)

	case StateHalfOpen:
		// Allow one request in half-open state
		return nil

	default:
		return fmt.Errorf("unknown circuit breaker state: %d", cb.state)
	}
}

// afterRequest records the result of a request and updates circuit state.
func (cb *CircuitBreaker) afterRequest(err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		// Request failed
		cb.onFailure()
	} else {
		// Request succeeded
		cb.onSuccess()
	}
}

// onSuccess handles a successful request.
func (cb *CircuitBreaker) onSuccess() {
	switch cb.state {
	case StateClosed:
		// Reset failure count on success
		cb.consecutiveFailures = 0

	case StateHalfOpen:
		// Success in half-open state means recovery, close the circuit
		cb.setState(StateClosed)
		cb.consecutiveFailures = 0

	case StateOpen:
		// Shouldn't happen, but handle gracefully
		cb.consecutiveFailures = 0
	}
}

// onFailure handles a failed request.
func (cb *CircuitBreaker) onFailure() {
	cb.consecutiveFailures++
	cb.lastFailureTime = time.Now()

	switch cb.state {
	case StateClosed:
		// Check if we've reached the threshold to open the circuit
		if cb.consecutiveFailures >= cb.config.MaxFailures {
			cb.setState(StateOpen)
		}

	case StateHalfOpen:
		// Failure in half-open state means not recovered, open the circuit again
		cb.setState(StateOpen)

	case StateOpen:
		// Already open, just track the failure
	}
}

// setState transitions the circuit breaker to a new state.
// It must be called with the mutex held.
func (cb *CircuitBreaker) setState(newState CircuitState) {
	if cb.state == newState {
		return
	}

	oldState := cb.state
	cb.state = newState
	cb.lastStateChange = time.Now()

	// Invoke callback if provided
	if cb.config.OnStateChange != nil {
		// Call in goroutine to avoid blocking
		go cb.config.OnStateChange(oldState, newState)
	}
}

// GetState returns the current state of the circuit breaker.
func (cb *CircuitBreaker) GetState() CircuitState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// GetFailureCount returns the current consecutive failure count.
func (cb *CircuitBreaker) GetFailureCount() int {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.consecutiveFailures
}

// Reset manually resets the circuit breaker to closed state.
// This should be used sparingly, typically for administrative control.
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	oldState := cb.state
	cb.state = StateClosed
	cb.consecutiveFailures = 0
	cb.lastStateChange = time.Now()

	if cb.config.OnStateChange != nil && oldState != StateClosed {
		go cb.config.OnStateChange(oldState, StateClosed)
	}
}
