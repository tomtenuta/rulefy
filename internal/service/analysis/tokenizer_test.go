package analysis

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTiktokenCounter(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	require.NotNil(t, counter)

	// Verify it's the correct concrete type
	tc, ok := counter.(*TiktokenCounter)
	require.True(t, ok)
	assert.Equal(t, "cl100k_base", tc.encodingName)
}

func TestNewTiktokenCounterWithEncoding(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounterWithEncoding("gpt2")
	require.NotNil(t, counter)

	tc, ok := counter.(*TiktokenCounter)
	require.True(t, ok)
	assert.Equal(t, "gpt2", tc.encodingName)
}

func TestTiktokenCounter_CountTokens(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		text          string
		expectedMin   int
		expectedMax   int
		expectedExact int
	}{
		{
			name:          "empty string",
			text:          "",
			expectedExact: 0,
		},
		{
			name:          "single word",
			text:          "hello",
			expectedExact: 1,
		},
		{
			name:          "simple sentence",
			text:          "Hello, world!",
			expectedMin:   2,
			expectedMax:   5,
		},
		{
			name:        "long text",
			text:        strings.Repeat("This is a test sentence. ", 100),
			expectedMin: 400,
			expectedMax: 700,
		},
		{
			name:        "unicode characters",
			text:        "Hello 世界 🌍",
			expectedMin: 3,
			expectedMax: 10,
		},
		{
			name:        "code snippet",
			text:        "func main() { fmt.Println(\"Hello, World!\") }",
			expectedMin: 10,
			expectedMax: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			counter := NewTiktokenCounter()
			ctx := context.Background()

			count, err := counter.CountTokens(ctx, tt.text)
			require.NoError(t, err)

			if tt.expectedExact > 0 {
				assert.Equal(t, tt.expectedExact, count)
			} else {
				assert.GreaterOrEqual(t, count, tt.expectedMin)
				assert.LessOrEqual(t, count, tt.expectedMax)
			}
		})
	}
}

func TestTiktokenCounter_CountTokens_ContextCancellation(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()

	// Cancel context before operation
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := counter.CountTokens(ctx, "test")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "context cancelled")
}

func TestTiktokenCounter_Encode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		text        string
		expectEmpty bool
		expectSize  int
	}{
		{
			name:        "empty string",
			text:        "",
			expectEmpty: true,
		},
		{
			name:       "single word",
			text:       "hello",
			expectSize: 1,
		},
		{
			name:       "simple sentence",
			text:       "Hello, world!",
			expectSize: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			counter := NewTiktokenCounter()
			ctx := context.Background()

			tokens, err := counter.Encode(ctx, tt.text)
			require.NoError(t, err)

			if tt.expectEmpty {
				assert.Empty(t, tokens)
			} else if tt.expectSize > 0 {
				assert.Len(t, tokens, tt.expectSize)
			} else {
				assert.NotEmpty(t, tokens)
			}
		})
	}
}

func TestTiktokenCounter_Encode_ContextCancellation(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := counter.Encode(ctx, "test")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "context cancelled")
}

func TestTiktokenCounter_Decode(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	ctx := context.Background()

	tests := []struct {
		name         string
		text         string
		expectRoundTrip bool
	}{
		{
			name:            "empty string",
			text:            "",
			expectRoundTrip: true,
		},
		{
			name:            "simple text",
			text:            "hello",
			expectRoundTrip: true,
		},
		{
			name:            "sentence",
			text:            "Hello, world!",
			expectRoundTrip: true,
		},
		{
			name:            "unicode",
			text:            "Hello 世界",
			expectRoundTrip: false, // May not round-trip perfectly
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Encode first
			tokens, err := counter.Encode(ctx, tt.text)
			require.NoError(t, err)

			// Then decode
			decoded, err := counter.Decode(ctx, tokens)
			require.NoError(t, err)

			if tt.expectRoundTrip {
				assert.Equal(t, tt.text, decoded)
			} else {
				// At least verify we got something back
				assert.NotEmpty(t, decoded)
			}
		})
	}
}

func TestTiktokenCounter_Decode_ContextCancellation(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := counter.Decode(ctx, []int{123})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "context cancelled")
}

func TestTiktokenCounter_Initialize_ThreadSafety(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounter()
	ctx := context.Background()

	// Launch multiple goroutines to test thread safety
	const numGoroutines = 10
	errors := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			_, err := counter.CountTokens(ctx, "test")
			errors <- err
		}()
	}

	// Collect all errors
	for i := 0; i < numGoroutines; i++ {
		err := <-errors
		assert.NoError(t, err)
	}
}

func TestTiktokenCounter_InvalidEncoding(t *testing.T) {
	t.Parallel()

	counter := NewTiktokenCounterWithEncoding("invalid_encoding")
	ctx := context.Background()

	_, err := counter.CountTokens(ctx, "test")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to initialize tiktoken encoding")
}

// Benchmark token counting performance
func BenchmarkTiktokenCounter_CountTokens(b *testing.B) {
	counter := NewTiktokenCounter()
	ctx := context.Background()
	text := strings.Repeat("This is a test sentence with multiple words. ", 1000)

	// Pre-initialize to avoid timing initialization
	_, _ = counter.CountTokens(ctx, "warmup")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = counter.CountTokens(ctx, text)
	}
}

// Benchmark encoding performance
func BenchmarkTiktokenCounter_Encode(b *testing.B) {
	counter := NewTiktokenCounter()
	ctx := context.Background()
	text := strings.Repeat("This is a test sentence. ", 100)

	// Pre-initialize
	_, _ = counter.Encode(ctx, "warmup")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = counter.Encode(ctx, text)
	}
}

// Benchmark decoding performance
func BenchmarkTiktokenCounter_Decode(b *testing.B) {
	counter := NewTiktokenCounter()
	ctx := context.Background()
	text := strings.Repeat("This is a test sentence. ", 100)

	// Pre-encode
	tokens, _ := counter.Encode(ctx, text)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = counter.Decode(ctx, tokens)
	}
}

// Test large text performance
func TestTiktokenCounter_LargeText_Performance(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping performance test in short mode")
	}

	counter := NewTiktokenCounter()
	ctx := context.Background()

	// Generate ~100K characters
	text := strings.Repeat("This is a test sentence with various words and punctuation marks. ", 1500)

	// Pre-initialize to measure only encoding time
	_, _ = counter.CountTokens(ctx, "warmup")

	start := time.Now()
	count, err := counter.CountTokens(ctx, text)
	duration := time.Since(start)

	require.NoError(t, err)
	assert.Greater(t, count, 0)

	// Should complete in less than 200ms after warmup (tiktoken-go overhead)
	assert.Less(t, duration, 200*time.Millisecond, "Token counting took too long: %v", duration)
}
