package analysis

import (
	"context"
	"fmt"
)

// ChunkerService provides text chunking capabilities.
// It splits large text into smaller chunks suitable for processing by LLMs.
type ChunkerService interface {
	// ChunkText splits text into chunks and returns them via a channel.
	// The channel is closed when all chunks are processed or an error occurs.
	ChunkText(ctx context.Context, text string, opts ChunkOptions) (<-chan ChunkResult, error)
}

// ChunkOptions configures the chunking behavior.
type ChunkOptions struct {
	// ChunkSize is the target size of each chunk in tokens.
	ChunkSize int

	// ChunkOverlap is the number of tokens to overlap between chunks.
	// Currently unused but reserved for future sliding window implementation.
	ChunkOverlap int
}

// ChunkResult represents a single chunk of text with metadata.
type ChunkResult struct {
	// Index is the zero-based position of this chunk in the sequence.
	Index int

	// Content is the actual text content of the chunk.
	Content string

	// TokenCount is the number of tokens in this chunk.
	TokenCount int

	// Error indicates if chunking failed for this chunk.
	Error error
}

// DefaultChunker implements ChunkerService with token-aware chunking.
type DefaultChunker struct {
	tokenCounter TokenCounter
}

// NewDefaultChunker creates a new chunker with the provided token counter.
func NewDefaultChunker(tokenCounter TokenCounter) ChunkerService {
	return &DefaultChunker{
		tokenCounter: tokenCounter,
	}
}

// ChunkText splits the input text into chunks based on token limits.
// It returns a channel that emits ChunkResult objects as chunks are processed.
// The channel is closed when all chunks are done or context is cancelled.
func (c *DefaultChunker) ChunkText(ctx context.Context, text string, opts ChunkOptions) (<-chan ChunkResult, error) {
	// Validate options
	if opts.ChunkSize <= 0 {
		return nil, fmt.Errorf("chunk size must be positive, got %d", opts.ChunkSize)
	}

	if opts.ChunkOverlap < 0 {
		return nil, fmt.Errorf("chunk overlap cannot be negative, got %d", opts.ChunkOverlap)
	}

	// Create output channel
	results := make(chan ChunkResult, 1)

	// Start chunking in background
	go c.processChunks(ctx, text, opts, results)

	return results, nil
}

// processChunks handles the actual chunking logic in a separate goroutine.
// It emits ChunkResult objects to the results channel.
func (c *DefaultChunker) processChunks(ctx context.Context, text string, opts ChunkOptions, results chan<- ChunkResult) {
	defer close(results)

	// Handle empty text
	if text == "" {
		return
	}

	// Check if context is already cancelled
	if err := ctx.Err(); err != nil {
		results <- ChunkResult{Error: fmt.Errorf("context cancelled before chunking: %w", err)}
		return
	}

	// Get total token count
	totalTokens, err := c.tokenCounter.CountTokens(ctx, text)
	if err != nil {
		results <- ChunkResult{Error: fmt.Errorf("failed to count tokens: %w", err)}
		return
	}

	// If text fits in one chunk, return it as-is
	if totalTokens <= opts.ChunkSize {
		select {
		case results <- ChunkResult{
			Index:      0,
			Content:    text,
			TokenCount: totalTokens,
		}:
		case <-ctx.Done():
			results <- ChunkResult{Error: ctx.Err()}
		}
		return
	}

	// Split text into chunks using sequential splitting
	// TODO: Implement overlap when ChunkOverlap > 0
	chunks := c.splitIntoChunks(ctx, text, opts.ChunkSize, totalTokens)

	// Emit chunks
	for i, chunk := range chunks {
		// Check context before each chunk
		select {
		case <-ctx.Done():
			results <- ChunkResult{Error: ctx.Err()}
			return
		default:
		}

		// Count tokens for this chunk
		tokenCount, err := c.tokenCounter.CountTokens(ctx, chunk)
		if err != nil {
			results <- ChunkResult{Error: fmt.Errorf("failed to count tokens for chunk %d: %w", i, err)}
			return
		}

		// Emit chunk result
		select {
		case results <- ChunkResult{
			Index:      i,
			Content:    chunk,
			TokenCount: tokenCount,
		}:
		case <-ctx.Done():
			results <- ChunkResult{Error: ctx.Err()}
			return
		}
	}
}

// splitIntoChunks divides text into approximately equal chunks based on character estimation.
// This uses a heuristic of ~4 characters per token for rough chunk sizing.
// Important: this preserves the exact text including all newlines.
func (c *DefaultChunker) splitIntoChunks(ctx context.Context, text string, chunkSize int, totalTokens int) []string {
	// Estimate characters per token (rough heuristic)
	const avgCharsPerToken = 4

	// Calculate approximate chunk size in characters
	targetCharsPerChunk := chunkSize * avgCharsPerToken

	// Calculate number of chunks needed
	numChunks := (len(text) + targetCharsPerChunk - 1) / targetCharsPerChunk

	if numChunks <= 1 {
		return []string{text}
	}

	chunks := make([]string, 0, numChunks)

	// Simple character-based chunking that preserves all content
	startIdx := 0
	for startIdx < len(text) {
		// Check context periodically
		select {
		case <-ctx.Done():
			return chunks
		default:
		}

		// Calculate end index for this chunk
		endIdx := startIdx + targetCharsPerChunk
		if endIdx >= len(text) {
			// Last chunk - take everything remaining
			chunks = append(chunks, text[startIdx:])
			break
		}

		// Try to find a good break point (newline) near the target
		// Search backward from target position to find a newline
		breakIdx := endIdx
		searchStart := endIdx - targetCharsPerChunk/4 // Search within last 25% of chunk
		if searchStart < startIdx {
			searchStart = startIdx
		}

		found := false
		for i := endIdx; i > searchStart; i-- {
			if i < len(text) && text[i] == '\n' {
				breakIdx = i + 1 // Include the newline in the current chunk
				found = true
				break
			}
		}

		// If no newline found, just break at target (mid-line)
		if !found {
			breakIdx = endIdx
		}

		// Add chunk
		chunks = append(chunks, text[startIdx:breakIdx])
		startIdx = breakIdx
	}

	return chunks
}
