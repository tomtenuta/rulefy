package cache

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
)

// BenchmarkMemoryCache_Set measures cache write performance.
func BenchmarkMemoryCache_Set(b *testing.B) {
	cache := NewMemoryCache(10000, 1*time.Minute)
	defer cache.Close()

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key-%d", i%1000)
		value := fmt.Sprintf("value-%d", i)
		cache.Set(ctx, key, value, 1*time.Minute)
	}
}

// BenchmarkMemoryCache_Get measures cache read performance.
func BenchmarkMemoryCache_Get(b *testing.B) {
	cache := NewMemoryCache(10000, 1*time.Minute)
	defer cache.Close()

	ctx := context.Background()

	// Populate cache
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("key-%d", i)
		value := fmt.Sprintf("value-%d", i)
		cache.Set(ctx, key, value, 1*time.Minute)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key-%d", i%1000)
		cache.Get(ctx, key)
	}
}

// BenchmarkMemoryCache_GetMiss measures performance on cache misses.
func BenchmarkMemoryCache_GetMiss(b *testing.B) {
	cache := NewMemoryCache(10000, 1*time.Minute)
	defer cache.Close()

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("nonexistent-key-%d", i)
		cache.Get(ctx, key)
	}
}

// BenchmarkMemoryCache_Concurrent measures performance under concurrent access.
func BenchmarkMemoryCache_Concurrent(b *testing.B) {
	cache := NewMemoryCache(10000, 1*time.Minute)
	defer cache.Close()

	ctx := context.Background()

	// Populate cache
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("key-%d", i)
		value := fmt.Sprintf("value-%d", i)
		cache.Set(ctx, key, value, 1*time.Minute)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := fmt.Sprintf("key-%d", i%1000)
			if i%2 == 0 {
				cache.Get(ctx, key)
			} else {
				cache.Set(ctx, key, "new-value", 1*time.Minute)
			}
			i++
		}
	})
}

// BenchmarkMemoryCache_LRUEviction measures eviction performance.
func BenchmarkMemoryCache_LRUEviction(b *testing.B) {
	cache := NewMemoryCache(100, 1*time.Minute)
	defer cache.Close()

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key-%d", i)
		value := fmt.Sprintf("value-%d", i)
		cache.Set(ctx, key, value, 1*time.Minute)
	}
}

// BenchmarkCachedChunkRepository_Load benchmarks cached chunk loading.
func BenchmarkCachedChunkRepository_Load(b *testing.B) {
	cache := NewMemoryCache(1000, 1*time.Minute)
	defer cache.Close()

	ctx := context.Background()

	// Create mock repository
	mockRepo := &mockChunkRepository{
		loadFunc: func(ctx context.Context, chunkID int, sourceDir string) (*domain.ChunkInsight, error) {
			return &domain.ChunkInsight{
				ChunkID:    chunkID,
				SourceFile: sourceDir + "/chunk.txt",
				Summary:    "Benchmark summary",
			}, nil
		},
	}

	cachedRepo := NewCachedChunkRepository(mockRepo, cache, 1*time.Minute)

	// Populate cache
	for i := 0; i < 100; i++ {
		cachedRepo.Load(ctx, i, "/test/dir")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		chunkID := i % 100
		cachedRepo.Load(ctx, chunkID, "/test/dir")
	}
}

// BenchmarkCachedChunkRepository_LoadMiss benchmarks cache misses.
func BenchmarkCachedChunkRepository_LoadMiss(b *testing.B) {
	cache := NewMemoryCache(1000, 1*time.Minute)
	defer cache.Close()

	ctx := context.Background()

	loadCount := 0
	mockRepo := &mockChunkRepository{
		loadFunc: func(ctx context.Context, chunkID int, sourceDir string) (*domain.ChunkInsight, error) {
			loadCount++
			return &domain.ChunkInsight{
				ChunkID:    chunkID,
				SourceFile: sourceDir + "/chunk.txt",
				Summary:    "Benchmark summary",
			}, nil
		},
	}

	cachedRepo := NewCachedChunkRepository(mockRepo, cache, 1*time.Minute)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Always miss cache by using unique IDs
		cachedRepo.Load(ctx, i, "/test/dir")
	}

	b.ReportMetric(float64(loadCount), "repo_loads")
}

// BenchmarkCachedRunRepository_GetRun benchmarks cached run retrieval.
func BenchmarkCachedRunRepository_GetRun(b *testing.B) {
	cache := NewMemoryCache(1000, 1*time.Minute)
	defer cache.Close()

	ctx := context.Background()

	mockRepo := &mockRunRepository{
		getRunFunc: func(ctx context.Context, runID string, manifestPath string) (*domain.RunManifestEntry, error) {
			return &domain.RunManifestEntry{
				RunID:           runID,
				CreatedAt:       time.Now(),
				ChunkCount:      10,
				CategoriesCount: 5,
				OutputDir:       "test",
				Options:         map[string]interface{}{},
			}, nil
		},
	}

	cachedRepo := NewCachedRunRepository(mockRepo, cache, 1*time.Minute)

	// Populate cache
	for i := 0; i < 50; i++ {
		runID := fmt.Sprintf("run-%d", i)
		cachedRepo.GetRun(ctx, runID, "/test/manifest.json")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runID := fmt.Sprintf("run-%d", i%50)
		cachedRepo.GetRun(ctx, runID, "/test/manifest.json")
	}
}

// BenchmarkCacheStats measures stats collection performance.
func BenchmarkCacheStats(b *testing.B) {
	cache := NewMemoryCache(1000, 1*time.Minute)
	defer cache.Close()

	ctx := context.Background()

	// Populate cache
	for i := 0; i < 100; i++ {
		cache.Set(ctx, fmt.Sprintf("key-%d", i), "value", 1*time.Minute)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Stats()
	}
}
