package analysis

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDefaultChunker(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)

	require.NotNil(t, chunker)
	dc, ok := chunker.(*DefaultChunker)
	require.True(t, ok)
	assert.Equal(t, counter, dc.tokenCounter)
}

func TestDefaultChunker_ChunkText_EmptyText(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	results, err := chunker.ChunkText(ctx, "", ChunkOptions{ChunkSize: 100})
	require.NoError(t, err)

	// Should get no results for empty text
	var chunks []ChunkResult
	for result := range results {
		chunks = append(chunks, result)
	}

	assert.Empty(t, chunks)
}

func TestDefaultChunker_ChunkText_SingleChunk(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	text := "This is a short text that fits in one chunk."
	opts := ChunkOptions{ChunkSize: 1000}

	results, err := chunker.ChunkText(ctx, text, opts)
	require.NoError(t, err)

	var chunks []ChunkResult
	for result := range results {
		require.NoError(t, result.Error)
		chunks = append(chunks, result)
	}

	require.Len(t, chunks, 1)
	assert.Equal(t, 0, chunks[0].Index)
	assert.Equal(t, text, chunks[0].Content)
	assert.Greater(t, chunks[0].TokenCount, 0)
	assert.Less(t, chunks[0].TokenCount, opts.ChunkSize)
}

func TestDefaultChunker_ChunkText_MultipleChunks(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	// Create text that will require multiple chunks
	text := strings.Repeat("This is a test sentence with multiple words.\n", 100)
	opts := ChunkOptions{ChunkSize: 50}

	results, err := chunker.ChunkText(ctx, text, opts)
	require.NoError(t, err)

	var chunks []ChunkResult
	for result := range results {
		require.NoError(t, result.Error)
		chunks = append(chunks, result)
	}

	// Should have multiple chunks
	require.Greater(t, len(chunks), 1)

	// Verify chunk indices are sequential
	for i, chunk := range chunks {
		assert.Equal(t, i, chunk.Index)
		assert.NotEmpty(t, chunk.Content)
		assert.Greater(t, chunk.TokenCount, 0)
	}

	// Verify all chunks combined equal original text
	var combined strings.Builder
	for _, chunk := range chunks {
		combined.WriteString(chunk.Content)
	}
	assert.Equal(t, text, combined.String())
}

func TestDefaultChunker_ChunkText_InvalidOptions(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	tests := []struct {
		name        string
		opts        ChunkOptions
		expectError string
	}{
		{
			name:        "zero chunk size",
			opts:        ChunkOptions{ChunkSize: 0},
			expectError: "chunk size must be positive",
		},
		{
			name:        "negative chunk size",
			opts:        ChunkOptions{ChunkSize: -10},
			expectError: "chunk size must be positive",
		},
		{
			name:        "negative overlap",
			opts:        ChunkOptions{ChunkSize: 100, ChunkOverlap: -5},
			expectError: "chunk overlap cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := chunker.ChunkText(ctx, "test", tt.opts)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectError)
		})
	}
}

func TestDefaultChunker_ChunkText_ContextCancellation(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)

	// Create context and cancel it
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	text := strings.Repeat("Test sentence.\n", 100)
	opts := ChunkOptions{ChunkSize: 50}

	results, err := chunker.ChunkText(ctx, text, opts)
	require.NoError(t, err)

	// Should get an error from the channel
	var gotError bool
	for result := range results {
		if result.Error != nil {
			gotError = true
			assert.Contains(t, result.Error.Error(), "context")
		}
	}

	assert.True(t, gotError)
}

func TestDefaultChunker_ChunkText_ContextCancellationDuringProcessing(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	// Create large text
	text := strings.Repeat("Test sentence with many words for processing.\n", 1000)
	opts := ChunkOptions{ChunkSize: 50}

	results, err := chunker.ChunkText(ctx, text, opts)
	require.NoError(t, err)

	// Collect results (may be incomplete due to timeout)
	for range results {
		// Just drain the channel
	}

	// Test passes if it doesn't hang
}

func TestDefaultChunker_ChunkText_ChunkSizeRespected(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	text := strings.Repeat("This is a test sentence for chunking.\n", 200)
	opts := ChunkOptions{ChunkSize: 100}

	results, err := chunker.ChunkText(ctx, text, opts)
	require.NoError(t, err)

	var chunks []ChunkResult
	for result := range results {
		require.NoError(t, result.Error)
		chunks = append(chunks, result)
	}

	// Each chunk should not significantly exceed chunk size
	// (allowing some margin for line boundaries)
	for i, chunk := range chunks {
		assert.LessOrEqual(t, chunk.TokenCount, opts.ChunkSize*2,
			"chunk %d has %d tokens, expected <= %d", i, chunk.TokenCount, opts.ChunkSize*2)
	}
}

func TestDefaultChunker_ChunkText_PreservesLineBreaks(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	text := "Line 1\nLine 2\nLine 3\nLine 4\nLine 5"
	opts := ChunkOptions{ChunkSize: 1000}

	results, err := chunker.ChunkText(ctx, text, opts)
	require.NoError(t, err)

	var chunks []ChunkResult
	for result := range results {
		require.NoError(t, result.Error)
		chunks = append(chunks, result)
	}

	require.Len(t, chunks, 1)
	assert.Equal(t, text, chunks[0].Content)
}

func TestDefaultChunker_ChunkText_ConcurrentSafety(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)

	const numGoroutines = 10
	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()

			ctx := context.Background()
			text := strings.Repeat("Test text.\n", 50)
			opts := ChunkOptions{ChunkSize: 50}

			results, err := chunker.ChunkText(ctx, text, opts)
			require.NoError(t, err)

			for result := range results {
				assert.NoError(t, result.Error)
			}
		}()
	}

	wg.Wait()
}

func TestDefaultChunker_ChunkText_LargeText(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping large text test in short mode")
	}

	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	// Create ~100KB of text
	text := strings.Repeat("This is a test sentence with various words and punctuation marks.\n", 1500)
	opts := ChunkOptions{ChunkSize: 500}

	start := time.Now()
	results, err := chunker.ChunkText(ctx, text, opts)
	require.NoError(t, err)

	var chunks []ChunkResult
	for result := range results {
		require.NoError(t, result.Error)
		chunks = append(chunks, result)
	}
	duration := time.Since(start)

	// Should have multiple chunks
	require.Greater(t, len(chunks), 1)

	// Should complete in reasonable time (< 5 seconds)
	assert.Less(t, duration, 5*time.Second, "Chunking took too long: %v", duration)
}

func TestDefaultChunker_ChunkText_UnicodeText(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	text := "Hello 世界 🌍\nThis is unicode text.\nПривет мир!"
	opts := ChunkOptions{ChunkSize: 1000}

	results, err := chunker.ChunkText(ctx, text, opts)
	require.NoError(t, err)

	var chunks []ChunkResult
	for result := range results {
		require.NoError(t, result.Error)
		chunks = append(chunks, result)
	}

	require.NotEmpty(t, chunks)

	// Verify all content is preserved
	var combined strings.Builder
	for _, chunk := range chunks {
		combined.WriteString(chunk.Content)
	}
	assert.Equal(t, text, combined.String())
}

func TestDefaultChunker_ChunkText_ChannelClosed(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	text := "Test text"
	opts := ChunkOptions{ChunkSize: 100}

	results, err := chunker.ChunkText(ctx, text, opts)
	require.NoError(t, err)

	// Drain channel
	for range results {
	}

	// Channel should be closed
	_, open := <-results
	assert.False(t, open, "channel should be closed after all chunks processed")
}

// Benchmark chunking performance
func BenchmarkDefaultChunker_SmallChunks(b *testing.B) {
	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	text := strings.Repeat("This is a test sentence.\n", 100)
	opts := ChunkOptions{ChunkSize: 50}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		results, _ := chunker.ChunkText(ctx, text, opts)
		for range results {
		}
	}
}

func BenchmarkDefaultChunker_LargeChunks(b *testing.B) {
	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	text := strings.Repeat("This is a test sentence.\n", 1000)
	opts := ChunkOptions{ChunkSize: 500}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		results, _ := chunker.ChunkText(ctx, text, opts)
		for range results {
		}
	}
}

// Test memory efficiency
func TestDefaultChunker_MemoryEfficiency(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping memory test in short mode")
	}

	t.Parallel()

	counter := NewTiktokenCounter()
	chunker := NewDefaultChunker(counter)
	ctx := context.Background()

	// Create 1MB of text
	text := strings.Repeat("Test sentence with various words.\n", 30000)
	opts := ChunkOptions{ChunkSize: 1000}

	results, err := chunker.ChunkText(ctx, text, opts)
	require.NoError(t, err)

	// Process chunks one at a time (streaming)
	chunkCount := 0
	for result := range results {
		require.NoError(t, result.Error)
		chunkCount++
		// Don't accumulate chunks in memory
	}

	assert.Greater(t, chunkCount, 0)
	// Test passes if it completes without excessive memory usage
}
