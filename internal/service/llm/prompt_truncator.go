package llm

import (
	"context"
	"fmt"
	"sort"

	"github.com/niklub/rulefy/internal/service/analysis"
)

// TruncationStrategy defines how content should be truncated when exceeding token limits.
type TruncationStrategy string

const (
	// TruncateOldest removes the earliest segments first.
	TruncateOldest TruncationStrategy = "oldest"
	// TruncateLowest removes segments with lowest importance scores first.
	TruncateLowest TruncationStrategy = "lowest"
	// TruncateSummarize attempts to summarize old content before removal.
	TruncateSummarize TruncationStrategy = "summarize"
)

// PromptSegment represents a segment of a prompt with metadata.
type PromptSegment struct {
	Content    string
	Importance float64 // 0.0 to 1.0, higher is more important
	Timestamp  int64   // Unix timestamp for ordering
	Type       string  // e.g., "system", "context", "examples"
}

// Truncator manages prompt truncation to fit within token limits.
type Truncator interface {
	// Truncate reduces the content to fit within maxTokens using the specified strategy.
	Truncate(ctx context.Context, segments []PromptSegment, maxTokens int, strategy TruncationStrategy) ([]PromptSegment, error)

	// EstimateTokens estimates the total token count of segments.
	EstimateTokens(ctx context.Context, segments []PromptSegment) (int, error)
}

// promptTruncator implements Truncator using tiktoken for token counting.
type promptTruncator struct {
	tokenCounter analysis.TokenCounter
}

// NewTruncator creates a new prompt truncator.
func NewTruncator(tokenCounter analysis.TokenCounter) Truncator {
	return &promptTruncator{
		tokenCounter: tokenCounter,
	}
}

// Truncate reduces the content to fit within maxTokens.
func (t *promptTruncator) Truncate(
	ctx context.Context,
	segments []PromptSegment,
	maxTokens int,
	strategy TruncationStrategy,
) ([]PromptSegment, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled: %w", err)
	}

	// First, check if truncation is needed
	totalTokens, err := t.EstimateTokens(ctx, segments)
	if err != nil {
		return nil, fmt.Errorf("failed to estimate tokens: %w", err)
	}

	if totalTokens <= maxTokens {
		// No truncation needed
		return segments, nil
	}

	// Apply truncation strategy
	switch strategy {
	case TruncateOldest:
		return t.truncateOldest(ctx, segments, maxTokens)
	case TruncateLowest:
		return t.truncateLowest(ctx, segments, maxTokens)
	case TruncateSummarize:
		// Placeholder: summarization would require LLM call
		// Fall back to oldest strategy for now
		return t.truncateOldest(ctx, segments, maxTokens)
	default:
		return nil, fmt.Errorf("unknown truncation strategy: %s", strategy)
	}
}

// EstimateTokens estimates the total token count of segments.
func (t *promptTruncator) EstimateTokens(ctx context.Context, segments []PromptSegment) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("context cancelled: %w", err)
	}

	totalTokens := 0
	for _, segment := range segments {
		tokens, err := t.tokenCounter.CountTokens(ctx, segment.Content)
		if err != nil {
			return 0, fmt.Errorf("failed to count tokens: %w", err)
		}
		totalTokens += tokens
	}

	return totalTokens, nil
}

// truncateOldest removes the oldest segments until within token limit.
func (t *promptTruncator) truncateOldest(
	ctx context.Context,
	segments []PromptSegment,
	maxTokens int,
) ([]PromptSegment, error) {
	// Sort by timestamp (oldest first)
	sorted := make([]PromptSegment, len(segments))
	copy(sorted, segments)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp < sorted[j].Timestamp
	})

	// Remove segments from oldest until we fit
	result := make([]PromptSegment, 0, len(sorted))
	currentTokens := 0

	// Start from newest (end of sorted array)
	for i := len(sorted) - 1; i >= 0; i-- {
		segment := sorted[i]
		segmentTokens, err := t.tokenCounter.CountTokens(ctx, segment.Content)
		if err != nil {
			return nil, fmt.Errorf("failed to count tokens: %w", err)
		}

		if currentTokens+segmentTokens <= maxTokens {
			result = append([]PromptSegment{segment}, result...)
			currentTokens += segmentTokens
		}
		// Skip segments that don't fit
	}

	return result, nil
}

// truncateLowest removes segments with lowest importance until within token limit.
func (t *promptTruncator) truncateLowest(
	ctx context.Context,
	segments []PromptSegment,
	maxTokens int,
) ([]PromptSegment, error) {
	// Sort by importance (lowest first)
	sorted := make([]PromptSegment, len(segments))
	copy(sorted, segments)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Importance < sorted[j].Importance
	})

	// Remove segments from lowest importance until we fit
	result := make([]PromptSegment, 0, len(sorted))
	currentTokens := 0

	// Start from highest importance (end of sorted array)
	for i := len(sorted) - 1; i >= 0; i-- {
		segment := sorted[i]
		segmentTokens, err := t.tokenCounter.CountTokens(ctx, segment.Content)
		if err != nil {
			return nil, fmt.Errorf("failed to count tokens: %w", err)
		}

		if currentTokens+segmentTokens <= maxTokens {
			result = append([]PromptSegment{segment}, result...)
			currentTokens += segmentTokens
		}
		// Skip segments that don't fit
	}

	return result, nil
}

// TruncateMessageRequest truncates a message request to fit within token limits.
// This is a convenience function that works directly with MessageRequest.
func TruncateMessageRequest(
	ctx context.Context,
	req MessageRequest,
	maxTokens int,
	tokenCounter analysis.TokenCounter,
) (MessageRequest, error) {
	if err := ctx.Err(); err != nil {
		return MessageRequest{}, fmt.Errorf("context cancelled: %w", err)
	}

	// Convert messages to segments
	segments := make([]PromptSegment, 0, len(req.Messages))
	for i, msg := range req.Messages {
		for _, content := range msg.Content {
			segments = append(segments, PromptSegment{
				Content:    content.Text,
				Importance: 0.5, // Default importance
				Timestamp:  int64(i),
				Type:       string(msg.Role),
			})
		}
	}

	// Add system prompt as highest importance
	if req.System != "" {
		segments = append([]PromptSegment{{
			Content:    req.System,
			Importance: 1.0,
			Timestamp:  0,
			Type:       "system",
		}}, segments...)
	}

	// Truncate
	truncator := NewTruncator(tokenCounter)
	truncated, err := truncator.Truncate(ctx, segments, maxTokens, TruncateLowest)
	if err != nil {
		return MessageRequest{}, fmt.Errorf("truncation failed: %w", err)
	}

	// Rebuild request
	newReq := req
	newReq.Messages = make([]Message, 0)

	for _, segment := range truncated {
		if segment.Type == "system" {
			newReq.System = segment.Content
		} else {
			role := RoleUser
			if segment.Type == string(RoleAssistant) {
				role = RoleAssistant
			}
			newReq.Messages = append(newReq.Messages, Message{
				Role: role,
				Content: []ContentBlock{{
					Type: "text",
					Text: segment.Content,
				}},
			})
		}
	}

	return newReq, nil
}
