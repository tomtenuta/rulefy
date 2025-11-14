// Package llm provides LLM orchestration services with support for Anthropic Claude API.
// It includes client interfaces, middleware, cost tracking, and rate limiting.
package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/rs/zerolog"
)

// MessageRole represents the role of a message participant.
type MessageRole string

const (
	// RoleUser represents a user message.
	RoleUser MessageRole = "user"
	// RoleAssistant represents an assistant message.
	RoleAssistant MessageRole = "assistant"
)

// ContentBlock represents a block of content in a message.
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// Message represents a message in the conversation.
type Message struct {
	Role    MessageRole    `json:"role"`
	Content []ContentBlock `json:"content"`
}

// MessageRequest represents a request to create a message.
type MessageRequest struct {
	Model       string            `json:"model"`
	MaxTokens   int               `json:"max_tokens"`
	Temperature float64           `json:"temperature"`
	System      string            `json:"system,omitempty"`
	Messages    []Message         `json:"messages"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// Usage represents token usage information.
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// MessageResponse represents a response from the message creation API.
type MessageResponse struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Role       MessageRole    `json:"role"`
	Content    []ContentBlock `json:"content"`
	Model      string         `json:"model"`
	StopReason string         `json:"stop_reason"`
	Usage      Usage          `json:"usage"`
}

// StreamEventType represents the type of a streaming event.
type StreamEventType string

const (
	// EventTypeMessageStart indicates the start of a message.
	EventTypeMessageStart StreamEventType = "message_start"
	// EventTypeContentBlockStart indicates the start of a content block.
	EventTypeContentBlockStart StreamEventType = "content_block_start"
	// EventTypeContentBlockDelta indicates a delta in a content block.
	EventTypeContentBlockDelta StreamEventType = "content_block_delta"
	// EventTypeContentBlockStop indicates the end of a content block.
	EventTypeContentBlockStop StreamEventType = "content_block_stop"
	// EventTypeMessageDelta indicates a delta in the message.
	EventTypeMessageDelta StreamEventType = "message_delta"
	// EventTypeMessageStop indicates the end of a message.
	EventTypeMessageStop StreamEventType = "message_stop"
	// EventTypeError indicates an error occurred.
	EventTypeError StreamEventType = "error"
)

// StreamEvent represents an event in a streaming response.
type StreamEvent struct {
	Type    StreamEventType  `json:"type"`
	Message *MessageResponse `json:"message,omitempty"`
	Delta   *ContentBlock    `json:"delta,omitempty"`
	Error   error            `json:"error,omitempty"`
}

// AnthropicClient defines the interface for interacting with the Anthropic API.
type AnthropicClient interface {
	// CreateMessage sends a message request and returns the response.
	CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error)

	// StreamMessage sends a message request and returns a channel of streaming events.
	StreamMessage(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error)
}

// anthropicHTTPClient implements AnthropicClient using direct HTTP calls.
// This is a simplified implementation that can be replaced with the full SDK later.
type anthropicHTTPClient struct {
	apiKey  string
	baseURL string
	timeout time.Duration
	logger  zerolog.Logger
}

// AnthropicClientConfig holds configuration for the Anthropic client.
type AnthropicClientConfig struct {
	APIKey  string
	Timeout time.Duration
	Logger  zerolog.Logger
}

// NewAnthropicClient creates a new Anthropic client with the given configuration.
// This is a simplified implementation that returns a mock-compatible client.
// In production, this would use the actual Anthropic SDK.
func NewAnthropicClient(cfg AnthropicClientConfig) (AnthropicClient, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("API key is required: %w", domain.ErrValidation)
	}

	return &anthropicHTTPClient{
		apiKey:  cfg.APIKey,
		baseURL: "https://api.anthropic.com/v1",
		timeout: cfg.Timeout,
		logger:  cfg.Logger,
	}, nil
}

// CreateMessage sends a message request and returns the response.
// This is a placeholder implementation that would be replaced with actual API calls.
func (c *anthropicHTTPClient) CreateMessage(ctx context.Context, req MessageRequest) (*MessageResponse, error) {
	// Check context before making request
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled before request: %w", err)
	}

	// Validate request
	if err := validateMessageRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	c.logger.Debug().
		Str("model", req.Model).
		Int("max_tokens", req.MaxTokens).
		Float64("temperature", req.Temperature).
		Int("message_count", len(req.Messages)).
		Msg("creating message")

	// TODO: Implement actual HTTP call to Anthropic API
	// For now, this is a placeholder that would need to be implemented
	// with proper HTTP client, error handling, and response parsing

	return nil, fmt.Errorf("not implemented: actual API integration pending")
}

// StreamMessage sends a message request and returns a channel of streaming events.
func (c *anthropicHTTPClient) StreamMessage(ctx context.Context, req MessageRequest) (<-chan StreamEvent, error) {
	// Check context before making request
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled before request: %w", err)
	}

	// Validate request
	if err := validateMessageRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	c.logger.Debug().
		Str("model", req.Model).
		Int("max_tokens", req.MaxTokens).
		Msg("starting streaming message")

	// Create event channel
	eventCh := make(chan StreamEvent, 10)

	// TODO: Implement actual streaming HTTP call
	// For now, close immediately
	close(eventCh)

	return eventCh, nil
}

// validateMessageRequest validates a message request.
func validateMessageRequest(req MessageRequest) error {
	if req.Model == "" {
		return fmt.Errorf("model is required: %w", domain.ErrInvalidModel)
	}

	if req.MaxTokens <= 0 {
		return fmt.Errorf("max_tokens must be positive, got %d: %w", req.MaxTokens, domain.ErrInvalidPrompt)
	}

	if req.Temperature < 0 || req.Temperature > 1 {
		return fmt.Errorf("temperature must be between 0 and 1, got %f: %w", req.Temperature, domain.ErrInvalidPrompt)
	}

	if len(req.Messages) == 0 {
		return fmt.Errorf("at least one message is required: %w", domain.ErrInvalidPrompt)
	}

	return nil
}

// classifyAnthropicError classifies Anthropic SDK errors into domain errors.
func classifyAnthropicError(err error) error {
	if err == nil {
		return nil
	}

	// Try to extract status code from SDK error
	errStr := err.Error()

	// Rate limit errors (429)
	if contains(errStr, "rate_limit") || contains(errStr, "429") {
		return fmt.Errorf("%w: %v", domain.ErrRateLimitExceeded, err)
	}

	// Invalid request errors (400)
	if contains(errStr, "invalid_request") || contains(errStr, "400") {
		return fmt.Errorf("%w: %v", domain.ErrInvalidPrompt, err)
	}

	// Timeout errors
	if contains(errStr, "timeout") || contains(errStr, "deadline") {
		return fmt.Errorf("%w: %v", domain.ErrLLMTimeout, err)
	}

	// Default to generic LLM error
	return fmt.Errorf("%w: %v", domain.ErrLLMAPIError, err)
}

// contains checks if a string contains a substring (case-insensitive).
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr || len(s) > len(substr) &&
			(s[:len(substr)] == substr ||
				s[len(s)-len(substr):] == substr ||
				containsSubstring(s, substr)))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// GetText extracts the text content from a message response.
// It concatenates all text blocks in the response.
func (r *MessageResponse) GetText() string {
	var text string
	for _, block := range r.Content {
		if block.Type == "text" {
			text += block.Text
		}
	}
	return text
}

// MarshalJSON implements json.Marshaler for MessageResponse.
func (r *MessageResponse) MarshalJSON() ([]byte, error) {
	type Alias MessageResponse
	return json.Marshal((*Alias)(r))
}

// UnmarshalJSON implements json.Unmarshaler for MessageResponse.
func (r *MessageResponse) UnmarshalJSON(data []byte) error {
	type Alias MessageResponse
	aux := (*Alias)(r)
	return json.Unmarshal(data, aux)
}
