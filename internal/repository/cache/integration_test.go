// +build integration

package cache

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/repository/filesystem"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCachedChunkRepository_Integration tests the full cache flow with a real filesystem repository.
func TestCachedChunkRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	tempDir := t.TempDir()

	// Create filesystem repository
	fileRepo := filesystem.NewFileRepository()
	fsRepo := filesystem.NewChunkRepository(fileRepo)

	// Create cache with short TTL for testing
	cache := NewMemoryCache(10, 100*time.Millisecond)
	defer cache.Close()

	// Create cached repository
	cachedRepo := NewCachedChunkRepository(fsRepo, cache, 500*time.Millisecond)

	// Test data
	sourceDir := filepath.Join(tempDir, "source")
	chunk := &domain.ChunkInsight{
		ChunkID:    1,
		SourceFile: filepath.Join(sourceDir, "chunk-1.json"),
		Summary:    "Test summary",
		BulletPoints: []string{
			"Point 1",
			"Point 2",
		},
		Keywords:        []string{"test", "integration"},
		RawContent:      "Test content",
		ImportanceScore: 0.8,
	}

	// Save chunk
	err := cachedRepo.Save(ctx, chunk)
	require.NoError(t, err)

	// First load - should hit filesystem
	loadedChunk, err := cachedRepo.Load(ctx, 1, sourceDir)
	require.NoError(t, err)
	assert.Equal(t, chunk.Summary, loadedChunk.Summary)

	stats := cache.Stats()
	initialMisses := stats.Misses

	// Second load - should hit cache
	loadedChunk, err = cachedRepo.Load(ctx, 1, sourceDir)
	require.NoError(t, err)
	assert.Equal(t, chunk.Summary, loadedChunk.Summary)

	stats = cache.Stats()
	assert.Equal(t, int64(1), stats.Hits)
	assert.Equal(t, initialMisses, stats.Misses) // Shouldn't increase

	// Wait for TTL expiration
	time.Sleep(600 * time.Millisecond)

	// Load after expiration - should hit filesystem again
	loadedChunk, err = cachedRepo.Load(ctx, 1, sourceDir)
	require.NoError(t, err)
	assert.Equal(t, chunk.Summary, loadedChunk.Summary)

	stats = cache.Stats()
	assert.Greater(t, stats.Misses, initialMisses) // Should have increased
}

// TestCachedRunRepository_Integration tests run manifest caching with real filesystem.
func TestCachedRunRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()
	tempDir := t.TempDir()

	// Create filesystem repository
	fileRepo := filesystem.NewFileRepository()
	fsRepo := filesystem.NewRunRepository(fileRepo)

	// Create cache
	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	// Create cached repository
	cachedRepo := NewCachedRunRepository(fsRepo, cache, 1*time.Minute)

	// Create manifest
	manifestPath := filepath.Join(tempDir, "runs.json")
	manifest := &domain.RunManifest{
		Runs: []domain.RunManifestEntry{
			{
				RunID:           "run-test-001",
				CreatedAt:       time.Now(),
				ChunkCount:      5,
				CategoriesCount: 3,
				OutputDir:       "run-test-001",
				Options:         map[string]interface{}{},
			},
		},
	}

	// Save manifest
	err := cachedRepo.SaveManifest(ctx, manifest, manifestPath)
	require.NoError(t, err)

	// Load manifest - should cache it
	loadedManifest, err := cachedRepo.LoadManifest(ctx, manifestPath)
	require.NoError(t, err)
	assert.Len(t, loadedManifest.Runs, 1)
	assert.Equal(t, "run-test-001", loadedManifest.Runs[0].RunID)

	stats := cache.Stats()
	assert.Equal(t, int64(0), stats.Hits) // First load is a miss
	assert.Equal(t, int64(1), stats.Misses)

	// Load again - should hit cache
	loadedManifest, err = cachedRepo.LoadManifest(ctx, manifestPath)
	require.NoError(t, err)
	assert.Len(t, loadedManifest.Runs, 1)

	stats = cache.Stats()
	assert.Equal(t, int64(1), stats.Hits)
}

// TestCacheConcurrency tests cache behavior under concurrent access.
func TestCacheConcurrency(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping concurrency test in short mode")
	}

	ctx := context.Background()
	cache := NewMemoryCache(100, 1*time.Second)
	defer cache.Close()

	// Simulate concurrent reads and writes
	done := make(chan bool)
	numGoroutines := 10
	operationsPerGoroutine := 100

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			for j := 0; j < operationsPerGoroutine; j++ {
				key := "concurrent-key"
				value := id * 1000 + j

				// Write
				cache.Set(ctx, key, value, 1*time.Minute)

				// Read
				cache.Get(ctx, key)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		<-done
	}

	// Cache should be in consistent state
	stats := cache.Stats()
	assert.True(t, stats.Size <= 100) // Should not exceed max size
	assert.True(t, stats.Hits+stats.Misses > 0) // Should have some activity
}
