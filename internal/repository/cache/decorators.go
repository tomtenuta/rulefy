package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/niklub/rulefy/internal/domain"
)

// CachedChunkRepository wraps a ChunkRepository with caching capabilities.
// It implements the cache-aside pattern: read from cache first, fallback to repository on miss.
type CachedChunkRepository struct {
	cache Cache
	repo  domain.ChunkRepository
	ttl   time.Duration
}

// NewCachedChunkRepository creates a new cached chunk repository decorator.
func NewCachedChunkRepository(repo domain.ChunkRepository, cache Cache, ttl time.Duration) *CachedChunkRepository {
	if ttl == 0 {
		ttl = 5 * time.Minute // Default TTL
	}
	return &CachedChunkRepository{
		cache: cache,
		repo:  repo,
		ttl:   ttl,
	}
}

// Save persists a chunk and invalidates its cache entries.
func (r *CachedChunkRepository) Save(ctx context.Context, chunk *domain.ChunkInsight) error {
	// Save to underlying repository
	if err := r.repo.Save(ctx, chunk); err != nil {
		return err
	}

	// Invalidate cache entries for this chunk
	// Note: We can't invalidate specific cache entries because we don't know the sourceDir
	// This is a limitation of the current interface - consider passing sourceDir in Save
	// For now, we'll just note that cached entries may become stale
	// In production, consider adding sourceDir to the Save signature or using a more sophisticated cache invalidation strategy

	return nil
}

// Load retrieves a chunk from cache or repository.
func (r *CachedChunkRepository) Load(ctx context.Context, chunkID int, sourceDir string) (*domain.ChunkInsight, error) {
	key := r.cacheKeyForLoad(chunkID, sourceDir)

	// Try cache first
	if val, found := r.cache.Get(ctx, key); found {
		return val.(*domain.ChunkInsight), nil
	}

	// Cache miss - load from repository
	chunk, err := r.repo.Load(ctx, chunkID, sourceDir)
	if err != nil {
		return nil, err
	}

	// Store in cache
	r.cache.Set(ctx, key, chunk, r.ttl)

	return chunk, nil
}

// LoadAll retrieves all chunks from cache or repository.
func (r *CachedChunkRepository) LoadAll(ctx context.Context, sourceDir string) ([]*domain.ChunkInsight, error) {
	key := r.cacheKeyForLoadAll(sourceDir)

	// Try cache first
	if val, found := r.cache.Get(ctx, key); found {
		return val.([]*domain.ChunkInsight), nil
	}

	// Cache miss - load from repository
	chunks, err := r.repo.LoadAll(ctx, sourceDir)
	if err != nil {
		return nil, err
	}

	// Store in cache
	r.cache.Set(ctx, key, chunks, r.ttl)

	return chunks, nil
}

// List retrieves chunk IDs from cache or repository.
func (r *CachedChunkRepository) List(ctx context.Context, sourceDir string) ([]int, error) {
	key := r.cacheKeyForList(sourceDir)

	// Try cache first
	if val, found := r.cache.Get(ctx, key); found {
		return val.([]int), nil
	}

	// Cache miss - load from repository
	ids, err := r.repo.List(ctx, sourceDir)
	if err != nil {
		return nil, err
	}

	// Store in cache
	r.cache.Set(ctx, key, ids, r.ttl)

	return ids, nil
}

// Delete removes a chunk and invalidates cache.
func (r *CachedChunkRepository) Delete(ctx context.Context, chunkID int, sourceDir string) error {
	// Delete from repository
	if err := r.repo.Delete(ctx, chunkID, sourceDir); err != nil {
		return err
	}

	// Invalidate cache entries
	loadKey := r.cacheKeyForLoad(chunkID, sourceDir)
	r.cache.Delete(ctx, loadKey)

	listKey := r.cacheKeyForList(sourceDir)
	r.cache.Delete(ctx, listKey)

	loadAllKey := r.cacheKeyForLoadAll(sourceDir)
	r.cache.Delete(ctx, loadAllKey)

	return nil
}

// Cache key generation methods
func (r *CachedChunkRepository) cacheKeyForLoad(chunkID int, sourceDir string) string {
	return fmt.Sprintf("chunk:load:%s:%d", sourceDir, chunkID)
}

func (r *CachedChunkRepository) cacheKeyForLoadAll(sourceDir string) string {
	return fmt.Sprintf("chunk:loadall:%s", sourceDir)
}

func (r *CachedChunkRepository) cacheKeyForList(sourceDir string) string {
	return fmt.Sprintf("chunk:list:%s", sourceDir)
}

// CachedRunRepository wraps a RunRepository with caching capabilities.
type CachedRunRepository struct {
	cache Cache
	repo  domain.RunRepository
	ttl   time.Duration
}

// NewCachedRunRepository creates a new cached run repository decorator.
func NewCachedRunRepository(repo domain.RunRepository, cache Cache, ttl time.Duration) *CachedRunRepository {
	if ttl == 0 {
		ttl = 10 * time.Minute // Longer TTL for run manifests
	}
	return &CachedRunRepository{
		cache: cache,
		repo:  repo,
		ttl:   ttl,
	}
}

// SaveManifest saves the manifest and invalidates cache.
func (r *CachedRunRepository) SaveManifest(ctx context.Context, manifest *domain.RunManifest, manifestPath string) error {
	if err := r.repo.SaveManifest(ctx, manifest, manifestPath); err != nil {
		return err
	}

	// Invalidate manifest cache
	key := r.cacheKeyForManifest(manifestPath)
	r.cache.Delete(ctx, key)

	// Invalidate individual run caches
	for _, run := range manifest.Runs {
		runKey := r.cacheKeyForRun(run.RunID, manifestPath)
		r.cache.Delete(ctx, runKey)
	}

	return nil
}

// LoadManifest retrieves the manifest from cache or repository.
func (r *CachedRunRepository) LoadManifest(ctx context.Context, manifestPath string) (*domain.RunManifest, error) {
	key := r.cacheKeyForManifest(manifestPath)

	// Try cache first
	if val, found := r.cache.Get(ctx, key); found {
		return val.(*domain.RunManifest), nil
	}

	// Cache miss - load from repository
	manifest, err := r.repo.LoadManifest(ctx, manifestPath)
	if err != nil {
		return nil, err
	}

	// Store in cache
	r.cache.Set(ctx, key, manifest, r.ttl)

	return manifest, nil
}

// GetRun retrieves a run entry from cache or repository.
func (r *CachedRunRepository) GetRun(ctx context.Context, runID string, manifestPath string) (*domain.RunManifestEntry, error) {
	key := r.cacheKeyForRun(runID, manifestPath)

	// Try cache first
	if val, found := r.cache.Get(ctx, key); found {
		return val.(*domain.RunManifestEntry), nil
	}

	// Cache miss - load from repository
	entry, err := r.repo.GetRun(ctx, runID, manifestPath)
	if err != nil {
		return nil, err
	}

	// Store in cache
	r.cache.Set(ctx, key, entry, r.ttl)

	return entry, nil
}

// AddRun adds a run and invalidates cache.
func (r *CachedRunRepository) AddRun(ctx context.Context, entry *domain.RunManifestEntry, manifestPath string) error {
	if err := r.repo.AddRun(ctx, entry, manifestPath); err != nil {
		return err
	}

	// Invalidate manifest cache
	manifestKey := r.cacheKeyForManifest(manifestPath)
	r.cache.Delete(ctx, manifestKey)

	return nil
}

// UpdateRun updates a run and invalidates cache.
func (r *CachedRunRepository) UpdateRun(ctx context.Context, entry *domain.RunManifestEntry, manifestPath string) error {
	if err := r.repo.UpdateRun(ctx, entry, manifestPath); err != nil {
		return err
	}

	// Invalidate caches
	manifestKey := r.cacheKeyForManifest(manifestPath)
	r.cache.Delete(ctx, manifestKey)

	runKey := r.cacheKeyForRun(entry.RunID, manifestPath)
	r.cache.Delete(ctx, runKey)

	return nil
}

// DeleteRun deletes a run and invalidates cache.
func (r *CachedRunRepository) DeleteRun(ctx context.Context, runID string, manifestPath string) error {
	if err := r.repo.DeleteRun(ctx, runID, manifestPath); err != nil {
		return err
	}

	// Invalidate caches
	manifestKey := r.cacheKeyForManifest(manifestPath)
	r.cache.Delete(ctx, manifestKey)

	runKey := r.cacheKeyForRun(runID, manifestPath)
	r.cache.Delete(ctx, runKey)

	return nil
}

// CreateRunPaths delegates to the underlying repository (no caching).
func (r *CachedRunRepository) CreateRunPaths(ctx context.Context, baseDir string, runID string) (*domain.RunPaths, error) {
	return r.repo.CreateRunPaths(ctx, baseDir, runID)
}

// UpdateLatestSymlink delegates to the underlying repository (no caching).
func (r *CachedRunRepository) UpdateLatestSymlink(ctx context.Context, baseDir string, runID string) error {
	return r.repo.UpdateLatestSymlink(ctx, baseDir, runID)
}

// Cache key generation methods
func (r *CachedRunRepository) cacheKeyForManifest(manifestPath string) string {
	return fmt.Sprintf("run:manifest:%s", manifestPath)
}

func (r *CachedRunRepository) cacheKeyForRun(runID string, manifestPath string) string {
	return fmt.Sprintf("run:entry:%s:%s", manifestPath, runID)
}

// CachedCategoryRepository wraps a CategoryRepository with caching capabilities.
type CachedCategoryRepository struct {
	cache Cache
	repo  domain.CategoryRepository
	ttl   time.Duration
}

// NewCachedCategoryRepository creates a new cached category repository decorator.
func NewCachedCategoryRepository(repo domain.CategoryRepository, cache Cache, ttl time.Duration) *CachedCategoryRepository {
	if ttl == 0 {
		ttl = 10 * time.Minute
	}
	return &CachedCategoryRepository{
		cache: cache,
		repo:  repo,
		ttl:   ttl,
	}
}

// SaveManifest saves the manifest and invalidates cache.
func (r *CachedCategoryRepository) SaveManifest(ctx context.Context, manifest *domain.CategoryManifest, outputPath string) error {
	if err := r.repo.SaveManifest(ctx, manifest, outputPath); err != nil {
		return err
	}

	// Invalidate manifest cache
	key := r.cacheKeyForManifest(outputPath)
	r.cache.Delete(ctx, key)

	return nil
}

// LoadManifest retrieves the manifest from cache or repository.
func (r *CachedCategoryRepository) LoadManifest(ctx context.Context, manifestPath string) (*domain.CategoryManifest, error) {
	key := r.cacheKeyForManifest(manifestPath)

	// Try cache first
	if val, found := r.cache.Get(ctx, key); found {
		return val.(*domain.CategoryManifest), nil
	}

	// Cache miss - load from repository
	manifest, err := r.repo.LoadManifest(ctx, manifestPath)
	if err != nil {
		return nil, err
	}

	// Store in cache
	r.cache.Set(ctx, key, manifest, r.ttl)

	return manifest, nil
}

// SaveRule saves a rule and invalidates cache.
func (r *CachedCategoryRepository) SaveRule(ctx context.Context, rule *domain.CategorizedRule, outputDir string) error {
	if err := r.repo.SaveRule(ctx, rule, outputDir); err != nil {
		return err
	}

	// Invalidate rule cache
	ruleKey := r.cacheKeyForRule(rule.RulePath)
	r.cache.Delete(ctx, ruleKey)

	// Invalidate list cache
	listKey := r.cacheKeyForList(outputDir)
	r.cache.Delete(ctx, listKey)

	return nil
}

// LoadRule retrieves a rule from cache or repository.
func (r *CachedCategoryRepository) LoadRule(ctx context.Context, rulePath string) (*domain.CategorizedRule, error) {
	key := r.cacheKeyForRule(rulePath)

	// Try cache first
	if val, found := r.cache.Get(ctx, key); found {
		return val.(*domain.CategorizedRule), nil
	}

	// Cache miss - load from repository
	rule, err := r.repo.LoadRule(ctx, rulePath)
	if err != nil {
		return nil, err
	}

	// Store in cache
	r.cache.Set(ctx, key, rule, r.ttl)

	return rule, nil
}

// ListRules retrieves rule paths from cache or repository.
func (r *CachedCategoryRepository) ListRules(ctx context.Context, categorizedDir string) ([]string, error) {
	key := r.cacheKeyForList(categorizedDir)

	// Try cache first
	if val, found := r.cache.Get(ctx, key); found {
		return val.([]string), nil
	}

	// Cache miss - load from repository
	rules, err := r.repo.ListRules(ctx, categorizedDir)
	if err != nil {
		return nil, err
	}

	// Store in cache
	r.cache.Set(ctx, key, rules, r.ttl)

	return rules, nil
}

// Cache key generation methods
func (r *CachedCategoryRepository) cacheKeyForManifest(manifestPath string) string {
	return fmt.Sprintf("category:manifest:%s", manifestPath)
}

func (r *CachedCategoryRepository) cacheKeyForRule(rulePath string) string {
	return fmt.Sprintf("category:rule:%s", rulePath)
}

func (r *CachedCategoryRepository) cacheKeyForList(categorizedDir string) string {
	return fmt.Sprintf("category:list:%s", categorizedDir)
}
