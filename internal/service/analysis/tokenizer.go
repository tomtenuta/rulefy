// Package analysis provides services for analyzing and processing repository content.
// It includes tokenization, chunking, keyword extraction, and insight generation.
package analysis

import (
	"context"
	"fmt"
	"sync"

	"github.com/pkoukk/tiktoken-go"
)

// TokenCounter provides token counting and encoding/decoding operations.
// It uses OpenAI's tiktoken library with the cl100k_base encoding.
type TokenCounter interface {
	// CountTokens returns the number of tokens in the given text.
	CountTokens(ctx context.Context, text string) (int, error)

	// Encode converts text into a sequence of token IDs.
	Encode(ctx context.Context, text string) ([]int, error)

	// Decode converts a sequence of token IDs back into text.
	Decode(ctx context.Context, tokens []int) (string, error)
}

// TiktokenCounter implements TokenCounter using the tiktoken library.
// It lazily initializes the encoder on first use and caches it for subsequent operations.
type TiktokenCounter struct {
	tiktoken     *tiktoken.Tiktoken
	encodingName string
	initOnce     sync.Once
	initErr      error
}

// NewTiktokenCounter creates a new TokenCounter using the cl100k_base encoding.
// The encoder is initialized lazily on first use to avoid unnecessary overhead.
func NewTiktokenCounter() TokenCounter {
	return &TiktokenCounter{
		encodingName: "cl100k_base",
	}
}

// NewTiktokenCounterWithEncoding creates a TokenCounter with a specific encoding.
// This is useful for testing or when a different encoding is required.
func NewTiktokenCounterWithEncoding(encodingName string) TokenCounter {
	return &TiktokenCounter{
		encodingName: encodingName,
	}
}

// initialize lazily loads the tiktoken encoder.
// This is thread-safe and will only execute once.
func (t *TiktokenCounter) initialize() error {
	t.initOnce.Do(func() {
		var enc *tiktoken.Tiktoken
		enc, t.initErr = tiktoken.GetEncoding(t.encodingName)
		if t.initErr != nil {
			t.initErr = fmt.Errorf("failed to initialize tiktoken encoding %q: %w", t.encodingName, t.initErr)
			return
		}
		t.tiktoken = enc
	})
	return t.initErr
}

// CountTokens returns the number of tokens in the given text.
// It respects context cancellation and returns an error if the context is cancelled.
func (t *TiktokenCounter) CountTokens(ctx context.Context, text string) (int, error) {
	// Check context before expensive operation
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("context cancelled before counting tokens: %w", err)
	}

	if err := t.initialize(); err != nil {
		return 0, err
	}

	// Encode the text to get tokens
	tokens := t.tiktoken.Encode(text, nil, nil)

	// Check context after expensive operation
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("context cancelled while counting tokens: %w", err)
	}

	return len(tokens), nil
}

// Encode converts text into a sequence of token IDs.
// It respects context cancellation and returns an error if the context is cancelled.
func (t *TiktokenCounter) Encode(ctx context.Context, text string) ([]int, error) {
	// Check context before expensive operation
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled before encoding: %w", err)
	}

	if err := t.initialize(); err != nil {
		return nil, err
	}

	// Encode the text
	tokens := t.tiktoken.Encode(text, nil, nil)

	// Check context after expensive operation
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled while encoding: %w", err)
	}

	return tokens, nil
}

// Decode converts a sequence of token IDs back into text.
// It respects context cancellation and returns an error if the context is cancelled.
func (t *TiktokenCounter) Decode(ctx context.Context, tokens []int) (string, error) {
	// Check context before expensive operation
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("context cancelled before decoding: %w", err)
	}

	if err := t.initialize(); err != nil {
		return "", err
	}

	// Decode the tokens
	text := t.tiktoken.Decode(tokens)

	// Check context after expensive operation
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("context cancelled while decoding: %w", err)
	}

	return text, nil
}
