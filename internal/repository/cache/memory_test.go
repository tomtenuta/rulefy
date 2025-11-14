package cache

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMemoryCache(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		maxSize  int
		wantSize int
	}{
		{
			name:     "positive max size",
			maxSize:  100,
			wantSize: 100,
		},
		{
			name:     "zero max size uses default",
			maxSize:  0,
			wantSize: 1000,
		},
		{
			name:     "negative max size uses default",
			maxSize:  -1,
			wantSize: 1000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cache := NewMemoryCache(tt.maxSize, 1*time.Second)
			defer cache.Close()

			stats := cache.Stats()
			assert.Equal(t, tt.wantSize, stats.MaxSize)
			assert.Equal(t, 0, stats.Size)
			assert.Equal(t, int64(0), stats.Hits)
			assert.Equal(t, int64(0), stats.Misses)
			assert.Equal(t, int64(0), stats.Evictions)
		})
	}
}

func TestMemoryCache_SetAndGet(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	ctx := context.Background()

	// Set a value
	err := cache.Set(ctx, "key1", "value1", 0)
	require.NoError(t, err)

	// Get the value
	val, found := cache.Get(ctx, "key1")
	assert.True(t, found)
	assert.Equal(t, "value1", val)

	// Get non-existent key
	val, found = cache.Get(ctx, "nonexistent")
	assert.False(t, found)
	assert.Nil(t, val)

	// Verify stats
	stats := cache.Stats()
	assert.Equal(t, int64(1), stats.Hits)
	assert.Equal(t, int64(1), stats.Misses)
	assert.Equal(t, 1, stats.Size)
}

func TestMemoryCache_Update(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	ctx := context.Background()

	// Set initial value
	err := cache.Set(ctx, "key1", "value1", 0)
	require.NoError(t, err)

	// Update value
	err = cache.Set(ctx, "key1", "value2", 0)
	require.NoError(t, err)

	// Get updated value
	val, found := cache.Get(ctx, "key1")
	assert.True(t, found)
	assert.Equal(t, "value2", val)

	// Size should still be 1
	stats := cache.Stats()
	assert.Equal(t, 1, stats.Size)
}

func TestMemoryCache_Delete(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	ctx := context.Background()

	// Set a value
	err := cache.Set(ctx, "key1", "value1", 0)
	require.NoError(t, err)

	// Verify it exists
	val, found := cache.Get(ctx, "key1")
	assert.True(t, found)
	assert.Equal(t, "value1", val)

	// Delete it
	err = cache.Delete(ctx, "key1")
	require.NoError(t, err)

	// Verify it's gone
	val, found = cache.Get(ctx, "key1")
	assert.False(t, found)
	assert.Nil(t, val)

	// Size should be 0
	stats := cache.Stats()
	assert.Equal(t, 0, stats.Size)
}

func TestMemoryCache_Clear(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	ctx := context.Background()

	// Add multiple entries
	for i := 0; i < 5; i++ {
		err := cache.Set(ctx, "key"+string(rune(i)), "value", 0)
		require.NoError(t, err)
	}

	stats := cache.Stats()
	assert.Equal(t, 5, stats.Size)

	// Clear cache
	err := cache.Clear(ctx)
	require.NoError(t, err)

	// Verify all entries are gone
	stats = cache.Stats()
	assert.Equal(t, 0, stats.Size)
}

func TestMemoryCache_TTL(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(10, 50*time.Millisecond)
	defer cache.Close()

	ctx := context.Background()

	// Set a value with short TTL
	err := cache.Set(ctx, "key1", "value1", 100*time.Millisecond)
	require.NoError(t, err)

	// Should be accessible immediately
	val, found := cache.Get(ctx, "key1")
	assert.True(t, found)
	assert.Equal(t, "value1", val)

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	// Should be expired and not accessible
	val, found = cache.Get(ctx, "key1")
	assert.False(t, found)
	assert.Nil(t, val)
}

func TestMemoryCache_LRUEviction(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(3, 1*time.Second)
	defer cache.Close()

	ctx := context.Background()

	// Fill cache to capacity
	err := cache.Set(ctx, "key1", "value1", 0)
	require.NoError(t, err)
	err = cache.Set(ctx, "key2", "value2", 0)
	require.NoError(t, err)
	err = cache.Set(ctx, "key3", "value3", 0)
	require.NoError(t, err)

	stats := cache.Stats()
	assert.Equal(t, 3, stats.Size)
	assert.Equal(t, int64(0), stats.Evictions)

	// Add one more entry, should evict oldest (key1)
	err = cache.Set(ctx, "key4", "value4", 0)
	require.NoError(t, err)

	stats = cache.Stats()
	assert.Equal(t, 3, stats.Size)
	assert.Equal(t, int64(1), stats.Evictions)

	// key1 should be evicted
	val, found := cache.Get(ctx, "key1")
	assert.False(t, found)
	assert.Nil(t, val)

	// Other keys should still exist
	val, found = cache.Get(ctx, "key2")
	assert.True(t, found)
	assert.Equal(t, "value2", val)
}

func TestMemoryCache_LRUAccess(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(3, 1*time.Second)
	defer cache.Close()

	ctx := context.Background()

	// Fill cache
	cache.Set(ctx, "key1", "value1", 0)
	cache.Set(ctx, "key2", "value2", 0)
	cache.Set(ctx, "key3", "value3", 0)

	// Access key1 to make it most recently used
	cache.Get(ctx, "key1")

	// Add new entry, should evict key2 (least recently used)
	cache.Set(ctx, "key4", "value4", 0)

	// key2 should be evicted
	_, found := cache.Get(ctx, "key2")
	assert.False(t, found)

	// key1 should still exist (was accessed)
	val, found := cache.Get(ctx, "key1")
	assert.True(t, found)
	assert.Equal(t, "value1", val)
}

func TestMemoryCache_ContextCancellation(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	// Operations should respect context cancellation
	val, found := cache.Get(ctx, "key1")
	assert.False(t, found)
	assert.Nil(t, val)

	err := cache.Set(ctx, "key1", "value1", 0)
	assert.Error(t, err)

	err = cache.Delete(ctx, "key1")
	assert.Error(t, err)

	err = cache.Clear(ctx)
	assert.Error(t, err)
}

func TestMemoryCache_ConcurrentAccess(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(100, 1*time.Second)
	defer cache.Close()

	ctx := context.Background()

	var wg sync.WaitGroup
	numGoroutines := 10
	operationsPerGoroutine := 100

	// Concurrent writes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				key := "key" + string(rune(id*operationsPerGoroutine+j))
				cache.Set(ctx, key, id, 0)
			}
		}(i)
	}

	// Concurrent reads
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				key := "key" + string(rune(id*operationsPerGoroutine+j))
				cache.Get(ctx, key)
			}
		}(i)
	}

	wg.Wait()

	// Verify cache is in consistent state
	stats := cache.Stats()
	assert.True(t, stats.Size <= 100) // Should not exceed max size
}

func TestMemoryCache_AutomaticCleanup(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(10, 50*time.Millisecond)
	defer cache.Close()

	ctx := context.Background()

	// Add entries with short TTL
	for i := 0; i < 5; i++ {
		err := cache.Set(ctx, "key"+string(rune(i)), "value", 100*time.Millisecond)
		require.NoError(t, err)
	}

	stats := cache.Stats()
	assert.Equal(t, 5, stats.Size)

	// Wait for automatic cleanup to run
	time.Sleep(200 * time.Millisecond)

	// Entries should be cleaned up
	stats = cache.Stats()
	assert.Equal(t, 0, stats.Size)
}

func TestMemoryCache_DifferentValueTypes(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	ctx := context.Background()

	// Test different types
	tests := []struct {
		name  string
		key   string
		value interface{}
	}{
		{"string", "key1", "string value"},
		{"int", "key2", 42},
		{"struct", "key3", struct{ Name string }{Name: "test"}},
		{"slice", "key4", []int{1, 2, 3}},
		{"map", "key5", map[string]int{"a": 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := cache.Set(ctx, tt.key, tt.value, 0)
			require.NoError(t, err)

			val, found := cache.Get(ctx, tt.key)
			assert.True(t, found)
			assert.Equal(t, tt.value, val)
		})
	}
}

func TestMemoryCache_Close(t *testing.T) {
	t.Parallel()

	cache := NewMemoryCache(10, 1*time.Second)

	// Verify cleanup goroutine is running
	ctx := context.Background()
	err := cache.Set(ctx, "key1", "value1", 0)
	require.NoError(t, err)

	// Close the cache
	err = cache.Close()
	require.NoError(t, err)

	// Cleanup goroutine should be stopped
	// Note: We can't easily verify this without inspecting internals,
	// but at least verify Close doesn't hang
}
