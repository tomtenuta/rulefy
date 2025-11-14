package cache

import (
	"context"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockChunkRepository implements domain.ChunkRepository for testing
type mockChunkRepository struct {
	saveFunc    func(ctx context.Context, chunk *domain.ChunkInsight) error
	loadFunc    func(ctx context.Context, chunkID int, sourceDir string) (*domain.ChunkInsight, error)
	loadAllFunc func(ctx context.Context, sourceDir string) ([]*domain.ChunkInsight, error)
	listFunc    func(ctx context.Context, sourceDir string) ([]int, error)
	deleteFunc  func(ctx context.Context, chunkID int, sourceDir string) error
}

func (m *mockChunkRepository) Save(ctx context.Context, chunk *domain.ChunkInsight) error {
	if m.saveFunc != nil {
		return m.saveFunc(ctx, chunk)
	}
	return nil
}

func (m *mockChunkRepository) Load(ctx context.Context, chunkID int, sourceDir string) (*domain.ChunkInsight, error) {
	if m.loadFunc != nil {
		return m.loadFunc(ctx, chunkID, sourceDir)
	}
	return nil, nil
}

func (m *mockChunkRepository) LoadAll(ctx context.Context, sourceDir string) ([]*domain.ChunkInsight, error) {
	if m.loadAllFunc != nil {
		return m.loadAllFunc(ctx, sourceDir)
	}
	return nil, nil
}

func (m *mockChunkRepository) List(ctx context.Context, sourceDir string) ([]int, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, sourceDir)
	}
	return nil, nil
}

func (m *mockChunkRepository) Delete(ctx context.Context, chunkID int, sourceDir string) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, chunkID, sourceDir)
	}
	return nil
}

func TestCachedChunkRepository_Load(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	loadCount := 0
	mockRepo := &mockChunkRepository{
		loadFunc: func(ctx context.Context, chunkID int, sourceDir string) (*domain.ChunkInsight, error) {
			loadCount++
			return &domain.ChunkInsight{
				ChunkID:    chunkID,
				SourceFile: sourceDir + "/chunk.txt",
				Summary:    "test summary",
			}, nil
		},
	}

	cachedRepo := NewCachedChunkRepository(mockRepo, cache, 1*time.Minute)

	// First load - should hit repository
	chunk, err := cachedRepo.Load(ctx, 1, "/test/dir")
	require.NoError(t, err)
	assert.Equal(t, 1, chunk.ChunkID)
	assert.Equal(t, 1, loadCount)

	// Second load - should hit cache
	chunk, err = cachedRepo.Load(ctx, 1, "/test/dir")
	require.NoError(t, err)
	assert.Equal(t, 1, chunk.ChunkID)
	assert.Equal(t, 1, loadCount) // Count should not increase

	// Verify cache stats
	stats := cache.Stats()
	assert.Equal(t, int64(1), stats.Hits)
	assert.Equal(t, int64(1), stats.Misses)
}

func TestCachedChunkRepository_Save(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	saveCount := 0
	mockRepo := &mockChunkRepository{
		saveFunc: func(ctx context.Context, chunk *domain.ChunkInsight) error {
			saveCount++
			return nil
		},
	}

	cachedRepo := NewCachedChunkRepository(mockRepo, cache, 1*time.Minute)

	// Save should delegate to repository
	chunk := &domain.ChunkInsight{
		ChunkID:    1,
		SourceFile: "/test/dir/chunk.txt",
		Summary:    "test summary",
	}
	err := cachedRepo.Save(ctx, chunk)
	require.NoError(t, err)
	assert.Equal(t, 1, saveCount)
}

func TestCachedChunkRepository_List(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	listCount := 0
	mockRepo := &mockChunkRepository{
		listFunc: func(ctx context.Context, sourceDir string) ([]int, error) {
			listCount++
			return []int{1, 2, 3}, nil
		},
	}

	cachedRepo := NewCachedChunkRepository(mockRepo, cache, 1*time.Minute)

	// First list - should hit repository
	ids, err := cachedRepo.List(ctx, "/test/dir")
	require.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3}, ids)
	assert.Equal(t, 1, listCount)

	// Second list - should hit cache
	ids, err = cachedRepo.List(ctx, "/test/dir")
	require.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3}, ids)
	assert.Equal(t, 1, listCount) // Count should not increase
}

func TestCachedChunkRepository_Delete_InvalidatesCache(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	deleteCount := 0
	listCount := 0
	mockRepo := &mockChunkRepository{
		deleteFunc: func(ctx context.Context, chunkID int, sourceDir string) error {
			deleteCount++
			return nil
		},
		listFunc: func(ctx context.Context, sourceDir string) ([]int, error) {
			listCount++
			if deleteCount > 0 {
				return []int{2, 3}, nil // After delete, chunk 1 is gone
			}
			return []int{1, 2, 3}, nil // Before delete
		},
	}

	cachedRepo := NewCachedChunkRepository(mockRepo, cache, 1*time.Minute)

	// List to populate cache
	ids, err := cachedRepo.List(ctx, "/test/dir")
	require.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3}, ids)
	assert.Equal(t, 1, listCount)

	// Delete should invalidate list cache
	err = cachedRepo.Delete(ctx, 1, "/test/dir")
	require.NoError(t, err)
	assert.Equal(t, 1, deleteCount)

	// Next list should hit repository (cache was invalidated)
	ids, err = cachedRepo.List(ctx, "/test/dir")
	require.NoError(t, err)
	assert.Equal(t, []int{2, 3}, ids)
	assert.Equal(t, 2, listCount) // Count should increase
}

// mockRunRepository implements domain.RunRepository for testing
type mockRunRepository struct {
	saveManifestFunc       func(ctx context.Context, manifest *domain.RunManifest, manifestPath string) error
	loadManifestFunc       func(ctx context.Context, manifestPath string) (*domain.RunManifest, error)
	getRunFunc             func(ctx context.Context, runID string, manifestPath string) (*domain.RunManifestEntry, error)
	addRunFunc             func(ctx context.Context, entry *domain.RunManifestEntry, manifestPath string) error
	updateRunFunc          func(ctx context.Context, entry *domain.RunManifestEntry, manifestPath string) error
	deleteRunFunc          func(ctx context.Context, runID string, manifestPath string) error
	createRunPathsFunc     func(ctx context.Context, baseDir string, runID string) (*domain.RunPaths, error)
	updateLatestSymlinkFunc func(ctx context.Context, baseDir string, runID string) error
}

func (m *mockRunRepository) SaveManifest(ctx context.Context, manifest *domain.RunManifest, manifestPath string) error {
	if m.saveManifestFunc != nil {
		return m.saveManifestFunc(ctx, manifest, manifestPath)
	}
	return nil
}

func (m *mockRunRepository) LoadManifest(ctx context.Context, manifestPath string) (*domain.RunManifest, error) {
	if m.loadManifestFunc != nil {
		return m.loadManifestFunc(ctx, manifestPath)
	}
	return nil, nil
}

func (m *mockRunRepository) GetRun(ctx context.Context, runID string, manifestPath string) (*domain.RunManifestEntry, error) {
	if m.getRunFunc != nil {
		return m.getRunFunc(ctx, runID, manifestPath)
	}
	return nil, nil
}

func (m *mockRunRepository) AddRun(ctx context.Context, entry *domain.RunManifestEntry, manifestPath string) error {
	if m.addRunFunc != nil {
		return m.addRunFunc(ctx, entry, manifestPath)
	}
	return nil
}

func (m *mockRunRepository) UpdateRun(ctx context.Context, entry *domain.RunManifestEntry, manifestPath string) error {
	if m.updateRunFunc != nil {
		return m.updateRunFunc(ctx, entry, manifestPath)
	}
	return nil
}

func (m *mockRunRepository) DeleteRun(ctx context.Context, runID string, manifestPath string) error {
	if m.deleteRunFunc != nil {
		return m.deleteRunFunc(ctx, runID, manifestPath)
	}
	return nil
}

func (m *mockRunRepository) CreateRunPaths(ctx context.Context, baseDir string, runID string) (*domain.RunPaths, error) {
	if m.createRunPathsFunc != nil {
		return m.createRunPathsFunc(ctx, baseDir, runID)
	}
	return &domain.RunPaths{}, nil
}

func (m *mockRunRepository) UpdateLatestSymlink(ctx context.Context, baseDir string, runID string) error {
	if m.updateLatestSymlinkFunc != nil {
		return m.updateLatestSymlinkFunc(ctx, baseDir, runID)
	}
	return nil
}

func TestCachedRunRepository_LoadManifest(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	loadCount := 0
	mockRepo := &mockRunRepository{
		loadManifestFunc: func(ctx context.Context, manifestPath string) (*domain.RunManifest, error) {
			loadCount++
			return &domain.RunManifest{
				Runs: []domain.RunManifestEntry{
					{RunID: "run-1", CreatedAt: time.Now(), ChunkCount: 5, CategoriesCount: 3, OutputDir: "out", Options: map[string]interface{}{}},
				},
			}, nil
		},
	}

	cachedRepo := NewCachedRunRepository(mockRepo, cache, 1*time.Minute)

	// First load - should hit repository
	manifest, err := cachedRepo.LoadManifest(ctx, "/test/manifest.json")
	require.NoError(t, err)
	assert.Len(t, manifest.Runs, 1)
	assert.Equal(t, 1, loadCount)

	// Second load - should hit cache
	manifest, err = cachedRepo.LoadManifest(ctx, "/test/manifest.json")
	require.NoError(t, err)
	assert.Len(t, manifest.Runs, 1)
	assert.Equal(t, 1, loadCount) // Count should not increase
}

func TestCachedRunRepository_GetRun(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	getCount := 0
	mockRepo := &mockRunRepository{
		getRunFunc: func(ctx context.Context, runID string, manifestPath string) (*domain.RunManifestEntry, error) {
			getCount++
			return &domain.RunManifestEntry{
				RunID:           runID,
				CreatedAt:       time.Now(),
				ChunkCount:      5,
				CategoriesCount: 3,
				OutputDir:       "out",
				Options:         map[string]interface{}{},
			}, nil
		},
	}

	cachedRepo := NewCachedRunRepository(mockRepo, cache, 1*time.Minute)

	// First get - should hit repository
	entry, err := cachedRepo.GetRun(ctx, "run-1", "/test/manifest.json")
	require.NoError(t, err)
	assert.Equal(t, "run-1", entry.RunID)
	assert.Equal(t, 1, getCount)

	// Second get - should hit cache
	entry, err = cachedRepo.GetRun(ctx, "run-1", "/test/manifest.json")
	require.NoError(t, err)
	assert.Equal(t, "run-1", entry.RunID)
	assert.Equal(t, 1, getCount) // Count should not increase
}

func TestCachedRunRepository_UpdateRun_InvalidatesCache(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	getCount := 0
	mockRepo := &mockRunRepository{
		getRunFunc: func(ctx context.Context, runID string, manifestPath string) (*domain.RunManifestEntry, error) {
			getCount++
			return &domain.RunManifestEntry{
				RunID:           runID,
				CreatedAt:       time.Now(),
				ChunkCount:      5,
				CategoriesCount: 3,
				OutputDir:       "out",
				Options:         map[string]interface{}{},
			}, nil
		},
		updateRunFunc: func(ctx context.Context, entry *domain.RunManifestEntry, manifestPath string) error {
			return nil
		},
	}

	cachedRepo := NewCachedRunRepository(mockRepo, cache, 1*time.Minute)

	// Get to populate cache
	entry, err := cachedRepo.GetRun(ctx, "run-1", "/test/manifest.json")
	require.NoError(t, err)
	assert.Equal(t, 1, getCount)

	// Update should invalidate cache
	err = cachedRepo.UpdateRun(ctx, entry, "/test/manifest.json")
	require.NoError(t, err)

	// Next get should hit repository
	_, err = cachedRepo.GetRun(ctx, "run-1", "/test/manifest.json")
	require.NoError(t, err)
	assert.Equal(t, 2, getCount)
}

// mockCategoryRepository implements domain.CategoryRepository for testing
type mockCategoryRepository struct {
	saveManifestFunc func(ctx context.Context, manifest *domain.CategoryManifest, outputPath string) error
	loadManifestFunc func(ctx context.Context, manifestPath string) (*domain.CategoryManifest, error)
	saveRuleFunc     func(ctx context.Context, rule *domain.CategorizedRule, outputDir string) error
	loadRuleFunc     func(ctx context.Context, rulePath string) (*domain.CategorizedRule, error)
	listRulesFunc    func(ctx context.Context, categorizedDir string) ([]string, error)
}

func (m *mockCategoryRepository) SaveManifest(ctx context.Context, manifest *domain.CategoryManifest, outputPath string) error {
	if m.saveManifestFunc != nil {
		return m.saveManifestFunc(ctx, manifest, outputPath)
	}
	return nil
}

func (m *mockCategoryRepository) LoadManifest(ctx context.Context, manifestPath string) (*domain.CategoryManifest, error) {
	if m.loadManifestFunc != nil {
		return m.loadManifestFunc(ctx, manifestPath)
	}
	return nil, nil
}

func (m *mockCategoryRepository) SaveRule(ctx context.Context, rule *domain.CategorizedRule, outputDir string) error {
	if m.saveRuleFunc != nil {
		return m.saveRuleFunc(ctx, rule, outputDir)
	}
	return nil
}

func (m *mockCategoryRepository) LoadRule(ctx context.Context, rulePath string) (*domain.CategorizedRule, error) {
	if m.loadRuleFunc != nil {
		return m.loadRuleFunc(ctx, rulePath)
	}
	return nil, nil
}

func (m *mockCategoryRepository) ListRules(ctx context.Context, categorizedDir string) ([]string, error) {
	if m.listRulesFunc != nil {
		return m.listRulesFunc(ctx, categorizedDir)
	}
	return nil, nil
}

func TestCachedCategoryRepository_LoadRule(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	loadCount := 0
	mockRepo := &mockCategoryRepository{
		loadRuleFunc: func(ctx context.Context, rulePath string) (*domain.CategorizedRule, error) {
			loadCount++
			return &domain.CategorizedRule{
				CategoryDefinition: domain.CategoryDefinition{
					ID:          "test-category",
					Title:       "Test",
					Description: "Test category",
					Group:       "test",
				},
				RuleContent: "# Test Rule",
				RulePath:    rulePath,
			}, nil
		},
	}

	cachedRepo := NewCachedCategoryRepository(mockRepo, cache, 1*time.Minute)

	// First load - should hit repository
	rule, err := cachedRepo.LoadRule(ctx, "/test/rule.mdc")
	require.NoError(t, err)
	assert.Equal(t, "test-category", rule.ID)
	assert.Equal(t, 1, loadCount)

	// Second load - should hit cache
	rule, err = cachedRepo.LoadRule(ctx, "/test/rule.mdc")
	require.NoError(t, err)
	assert.Equal(t, "test-category", rule.ID)
	assert.Equal(t, 1, loadCount) // Count should not increase
}

func TestCachedCategoryRepository_ListRules(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cache := NewMemoryCache(10, 1*time.Second)
	defer cache.Close()

	listCount := 0
	mockRepo := &mockCategoryRepository{
		listRulesFunc: func(ctx context.Context, categorizedDir string) ([]string, error) {
			listCount++
			return []string{"rule1.mdc", "rule2.mdc"}, nil
		},
	}

	cachedRepo := NewCachedCategoryRepository(mockRepo, cache, 1*time.Minute)

	// First list - should hit repository
	rules, err := cachedRepo.ListRules(ctx, "/test/categorized")
	require.NoError(t, err)
	assert.Len(t, rules, 2)
	assert.Equal(t, 1, listCount)

	// Second list - should hit cache
	rules, err = cachedRepo.ListRules(ctx, "/test/categorized")
	require.NoError(t, err)
	assert.Len(t, rules, 2)
	assert.Equal(t, 1, listCount) // Count should not increase
}
