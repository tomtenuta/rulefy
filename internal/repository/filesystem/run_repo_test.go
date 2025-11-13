package filesystem

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
)

func TestRunRepository_SaveManifest(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	manifest := &domain.RunManifest{
		Runs: []domain.RunManifestEntry{
			{
				RunID:              "run-2025-01-15T10-30-00-000Z",
				CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
				ChunkCount:         10,
				CategoriesCount:    5,
				OutputDir:          "/path/to/output",
				AggregationEnabled: true,
				Options:            map[string]interface{}{"provider": "claude"},
			},
		},
	}

	// Save manifest
	err := repo.SaveManifest(ctx, manifest)
	require.NoError(t, err)

	// Verify file exists
	manifestPath := filepath.Join(tmpDir, "runs.json")
	exists, err := fileRepo.Exists(ctx, manifestPath)
	require.NoError(t, err)
	assert.True(t, exists)

	// Verify file content
	content := testutil.ReadFile(t, manifestPath)
	testutil.AssertValidJSON(t, []byte(content))

	// Verify ends with newline
	assert.True(t, content[len(content)-1] == '\n')

	// Verify 2-space indentation
	assert.Contains(t, content, "  \"runs\": [")
}

func TestRunRepository_SaveManifest_ValidationFailure(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Empty runs list should fail
	manifest := &domain.RunManifest{
		Runs: []domain.RunManifestEntry{},
	}

	err := repo.SaveManifest(ctx, manifest)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "validation failed")
}

func TestRunRepository_LoadManifest(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	original := &domain.RunManifest{
		Runs: []domain.RunManifestEntry{
			{
				RunID:              "run-2025-01-15T10-30-00-000Z",
				CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
				ChunkCount:         10,
				CategoriesCount:    5,
				OutputDir:          "/path/to/output",
				AggregationEnabled: true,
				Options:            map[string]interface{}{"provider": "claude"},
			},
			{
				RunID:              "run-2025-01-14T09-00-00-000Z",
				CreatedAt:          time.Date(2025, 1, 14, 9, 0, 0, 0, time.UTC),
				ChunkCount:         8,
				CategoriesCount:    4,
				OutputDir:          "/path/to/output2",
				AggregationEnabled: false,
				Options:            map[string]interface{}{"provider": "gpt-4"},
			},
		},
	}

	// Save first
	require.NoError(t, repo.SaveManifest(ctx, original))

	// Load and verify
	loaded, err := repo.LoadManifest(ctx)
	require.NoError(t, err)
	require.Len(t, loaded.Runs, 2)

	assert.Equal(t, original.Runs[0].RunID, loaded.Runs[0].RunID)
	assert.Equal(t, original.Runs[0].ChunkCount, loaded.Runs[0].ChunkCount)
	assert.Equal(t, original.Runs[1].RunID, loaded.Runs[1].RunID)
}

func TestRunRepository_LoadManifest_NotFound(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	_, err := repo.LoadManifest(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "file not found")
}

func TestRunRepository_AddRun(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	entry := &domain.RunManifestEntry{
		RunID:              "run-2025-01-15T10-30-00-000Z",
		CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		ChunkCount:         10,
		CategoriesCount:    5,
		OutputDir:          "/path/to/output",
		AggregationEnabled: true,
		Options:            map[string]interface{}{"provider": "claude"},
	}

	// Add run to new manifest
	err := repo.AddRun(ctx, entry)
	require.NoError(t, err)

	// Verify manifest exists and contains the run
	manifest, err := repo.LoadManifest(ctx)
	require.NoError(t, err)
	require.Len(t, manifest.Runs, 1)
	assert.Equal(t, entry.RunID, manifest.Runs[0].RunID)
}

func TestRunRepository_AddRun_Multiple(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Add multiple runs
	runs := []domain.RunManifestEntry{
		{
			RunID:              "run-2025-01-15T10-30-00-000Z",
			CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
			ChunkCount:         10,
			CategoriesCount:    5,
			OutputDir:          "/path/1",
			AggregationEnabled: true,
			Options:            map[string]interface{}{},
		},
		{
			RunID:              "run-2025-01-16T11-00-00-000Z",
			CreatedAt:          time.Date(2025, 1, 16, 11, 0, 0, 0, time.UTC),
			ChunkCount:         8,
			CategoriesCount:    4,
			OutputDir:          "/path/2",
			AggregationEnabled: false,
			Options:            map[string]interface{}{},
		},
	}

	for _, run := range runs {
		err := repo.AddRun(ctx, &run)
		require.NoError(t, err)
	}

	// Verify manifest contains both runs
	manifest, err := repo.LoadManifest(ctx)
	require.NoError(t, err)
	require.Len(t, manifest.Runs, 2)

	// Verify newest run is first (prepended)
	assert.Equal(t, "run-2025-01-16T11-00-00-000Z", manifest.Runs[0].RunID)
	assert.Equal(t, "run-2025-01-15T10-30-00-000Z", manifest.Runs[1].RunID)
}

func TestRunRepository_AddRun_Duplicate(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	entry := &domain.RunManifestEntry{
		RunID:              "run-2025-01-15T10-30-00-000Z",
		CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		ChunkCount:         10,
		CategoriesCount:    5,
		OutputDir:          "/path/to/output",
		AggregationEnabled: true,
		Options:            map[string]interface{}{},
	}

	// Add run first time
	err := repo.AddRun(ctx, entry)
	require.NoError(t, err)

	// Try to add same run again
	err = repo.AddRun(ctx, entry)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestRunRepository_UpdateRun(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Add initial run
	entry := &domain.RunManifestEntry{
		RunID:              "run-2025-01-15T10-30-00-000Z",
		CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		ChunkCount:         10,
		CategoriesCount:    5,
		OutputDir:          "/path/to/output",
		AggregationEnabled: true,
		Options:            map[string]interface{}{},
	}
	require.NoError(t, repo.AddRun(ctx, entry))

	// Update the run
	err := repo.UpdateRun(ctx, "run-2025-01-15T10-30-00-000Z", func(run *domain.RunManifestEntry) error {
		run.ChunkCount = 20
		run.CategoriesCount = 10
		run.ReviewStatus = "approved"
		return nil
	})
	require.NoError(t, err)

	// Verify update
	updated, err := repo.GetRun(ctx, "run-2025-01-15T10-30-00-000Z")
	require.NoError(t, err)
	assert.Equal(t, 20, updated.ChunkCount)
	assert.Equal(t, 10, updated.CategoriesCount)
	assert.Equal(t, "approved", updated.ReviewStatus)
}

func TestRunRepository_UpdateRun_NotFound(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Try to update non-existent run (no manifest)
	err := repo.UpdateRun(ctx, "run-nonexistent", func(run *domain.RunManifestEntry) error {
		return nil
	})
	require.Error(t, err)
}

func TestRunRepository_UpdateRun_ValidationFailure(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Add initial run
	entry := &domain.RunManifestEntry{
		RunID:              "run-2025-01-15T10-30-00-000Z",
		CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		ChunkCount:         10,
		CategoriesCount:    5,
		OutputDir:          "/path/to/output",
		AggregationEnabled: true,
		Options:            map[string]interface{}{},
	}
	require.NoError(t, repo.AddRun(ctx, entry))

	// Try to update with invalid data
	err := repo.UpdateRun(ctx, "run-2025-01-15T10-30-00-000Z", func(run *domain.RunManifestEntry) error {
		run.ChunkCount = -1 // Invalid
		return nil
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "validation failed")
}

func TestRunRepository_GetRun(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Add run
	entry := &domain.RunManifestEntry{
		RunID:              "run-2025-01-15T10-30-00-000Z",
		CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		ChunkCount:         10,
		CategoriesCount:    5,
		OutputDir:          "/path/to/output",
		AggregationEnabled: true,
		Options:            map[string]interface{}{"key": "value"},
	}
	require.NoError(t, repo.AddRun(ctx, entry))

	// Get run
	run, err := repo.GetRun(ctx, "run-2025-01-15T10-30-00-000Z")
	require.NoError(t, err)
	assert.Equal(t, entry.RunID, run.RunID)
	assert.Equal(t, entry.ChunkCount, run.ChunkCount)
	assert.Equal(t, entry.Options["key"], run.Options["key"])
}

func TestRunRepository_GetRun_NotFound(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Add a run
	entry := &domain.RunManifestEntry{
		RunID:              "run-2025-01-15T10-30-00-000Z",
		CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		ChunkCount:         10,
		CategoriesCount:    5,
		OutputDir:          "/path/to/output",
		AggregationEnabled: true,
		Options:            map[string]interface{}{},
	}
	require.NoError(t, repo.AddRun(ctx, entry))

	// Try to get different run
	_, err := repo.GetRun(ctx, "run-nonexistent")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestRunRepository_ListRuns(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Add runs in non-chronological order
	runs := []domain.RunManifestEntry{
		{
			RunID:              "run-2025-01-14T09-00-00-000Z",
			CreatedAt:          time.Date(2025, 1, 14, 9, 0, 0, 0, time.UTC),
			ChunkCount:         8,
			CategoriesCount:    4,
			OutputDir:          "/path/2",
			AggregationEnabled: false,
			Options:            map[string]interface{}{},
		},
		{
			RunID:              "run-2025-01-16T11-00-00-000Z",
			CreatedAt:          time.Date(2025, 1, 16, 11, 0, 0, 0, time.UTC),
			ChunkCount:         12,
			CategoriesCount:    6,
			OutputDir:          "/path/3",
			AggregationEnabled: true,
			Options:            map[string]interface{}{},
		},
		{
			RunID:              "run-2025-01-15T10-30-00-000Z",
			CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
			ChunkCount:         10,
			CategoriesCount:    5,
			OutputDir:          "/path/1",
			AggregationEnabled: true,
			Options:            map[string]interface{}{},
		},
	}

	for _, run := range runs {
		require.NoError(t, repo.AddRun(ctx, &run))
	}

	// List runs
	runIDs, err := repo.ListRuns(ctx)
	require.NoError(t, err)
	require.Len(t, runIDs, 3)

	// Verify sorted by creation date (newest first)
	assert.Equal(t, "run-2025-01-16T11-00-00-000Z", runIDs[0])
	assert.Equal(t, "run-2025-01-15T10-30-00-000Z", runIDs[1])
	assert.Equal(t, "run-2025-01-14T09-00-00-000Z", runIDs[2])
}

func TestRunRepository_ListRuns_Empty(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// List from non-existent manifest
	runIDs, err := repo.ListRuns(ctx)
	require.NoError(t, err)
	assert.Len(t, runIDs, 0)
}

func TestRunRepository_DeleteRun(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Add two runs
	runs := []domain.RunManifestEntry{
		{
			RunID:              "run-2025-01-15T10-30-00-000Z",
			CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
			ChunkCount:         10,
			CategoriesCount:    5,
			OutputDir:          "/path/1",
			AggregationEnabled: true,
			Options:            map[string]interface{}{},
		},
		{
			RunID:              "run-2025-01-16T11-00-00-000Z",
			CreatedAt:          time.Date(2025, 1, 16, 11, 0, 0, 0, time.UTC),
			ChunkCount:         8,
			CategoriesCount:    4,
			OutputDir:          "/path/2",
			AggregationEnabled: false,
			Options:            map[string]interface{}{},
		},
	}

	for _, run := range runs {
		require.NoError(t, repo.AddRun(ctx, &run))
	}

	// Delete one run
	err := repo.DeleteRun(ctx, "run-2025-01-15T10-30-00-000Z")
	require.NoError(t, err)

	// Verify only one run remains
	manifest, err := repo.LoadManifest(ctx)
	require.NoError(t, err)
	require.Len(t, manifest.Runs, 1)
	assert.Equal(t, "run-2025-01-16T11-00-00-000Z", manifest.Runs[0].RunID)
}

func TestRunRepository_DeleteRun_LastRun(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Add single run
	entry := &domain.RunManifestEntry{
		RunID:              "run-2025-01-15T10-30-00-000Z",
		CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		ChunkCount:         10,
		CategoriesCount:    5,
		OutputDir:          "/path/to/output",
		AggregationEnabled: true,
		Options:            map[string]interface{}{},
	}
	require.NoError(t, repo.AddRun(ctx, entry))

	// Delete the run
	err := repo.DeleteRun(ctx, "run-2025-01-15T10-30-00-000Z")
	require.NoError(t, err)

	// Verify manifest file is deleted
	manifestPath := filepath.Join(tmpDir, "runs.json")
	exists, err := fileRepo.Exists(ctx, manifestPath)
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestRunRepository_DeleteRun_NotFound(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Add a run
	entry := &domain.RunManifestEntry{
		RunID:              "run-2025-01-15T10-30-00-000Z",
		CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		ChunkCount:         10,
		CategoriesCount:    5,
		OutputDir:          "/path/to/output",
		AggregationEnabled: true,
		Options:            map[string]interface{}{},
	}
	require.NoError(t, repo.AddRun(ctx, entry))

	// Try to delete non-existent run
	err := repo.DeleteRun(ctx, "run-nonexistent")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestRunRepository_CreateRunDirectories(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	paths := &domain.RunPaths{
		RunID:          "run-2025-01-15T10-30-00-000Z",
		BaseRunDir:     filepath.Join(tmpDir, "run-2025-01-15T10-30-00-000Z"),
		AggregationDir: filepath.Join(tmpDir, "run-2025-01-15T10-30-00-000Z", "aggregation"),
		CategorizedDir: filepath.Join(tmpDir, "run-2025-01-15T10-30-00-000Z", "categorized"),
		ManifestsDir:   filepath.Join(tmpDir, "run-2025-01-15T10-30-00-000Z", "manifests"),
		CharterDir:     filepath.Join(tmpDir, "run-2025-01-15T10-30-00-000Z", "charter"),
		PromptedDir:    filepath.Join(tmpDir, "run-2025-01-15T10-30-00-000Z", "prompted"),
	}

	// Create directories
	err := repo.CreateRunDirectories(ctx, paths)
	require.NoError(t, err)

	// Verify all directories exist
	exists, err := fileRepo.Exists(ctx, paths.BaseRunDir)
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = fileRepo.Exists(ctx, paths.AggregationDir)
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = fileRepo.Exists(ctx, paths.CategorizedDir)
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = fileRepo.Exists(ctx, paths.ManifestsDir)
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = fileRepo.Exists(ctx, paths.CharterDir)
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = fileRepo.Exists(ctx, paths.PromptedDir)
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestRunRepository_UpdateLatestSymlink(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	runID := "run-2025-01-15T10-30-00-000Z"

	// Update symlink
	err := repo.UpdateLatestSymlink(ctx, runID, tmpDir)
	require.NoError(t, err)

	// Verify symlink exists and points to correct target
	retrieved, err := repo.GetLatestRunID(ctx, tmpDir)
	require.NoError(t, err)
	assert.Equal(t, runID, retrieved)
}

func TestRunRepository_UpdateLatestSymlink_Replace(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	oldRunID := "run-2025-01-15T10-30-00-000Z"
	newRunID := "run-2025-01-16T11-00-00-000Z"

	// Create initial symlink
	err := repo.UpdateLatestSymlink(ctx, oldRunID, tmpDir)
	require.NoError(t, err)

	// Update to new symlink
	err = repo.UpdateLatestSymlink(ctx, newRunID, tmpDir)
	require.NoError(t, err)

	// Verify symlink points to new target
	retrieved, err := repo.GetLatestRunID(ctx, tmpDir)
	require.NoError(t, err)
	assert.Equal(t, newRunID, retrieved)
}

func TestRunRepository_GetLatestRunID(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	runID := "run-2025-01-15T10-30-00-000Z"

	// Create symlink
	err := repo.UpdateLatestSymlink(ctx, runID, tmpDir)
	require.NoError(t, err)

	// Get latest run ID
	latest, err := repo.GetLatestRunID(ctx, tmpDir)
	require.NoError(t, err)
	assert.Equal(t, runID, latest)
}

func TestRunRepository_GetLatestRunID_NotFound(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	// Try to get latest when symlink doesn't exist
	_, err := repo.GetLatestRunID(ctx, tmpDir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestRunRepository_RunExists(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	runID := "run-2025-01-15T10-30-00-000Z"
	runDir := filepath.Join(tmpDir, runID)

	// Check non-existent run
	exists, err := repo.RunExists(ctx, runID, tmpDir)
	require.NoError(t, err)
	assert.False(t, exists)

	// Create run directory
	testutil.CreateDir(t, runDir)

	// Check existing run
	exists, err = repo.RunExists(ctx, runID, tmpDir)
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestRunRepository_DeleteRunDirectory(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	runID := "run-2025-01-15T10-30-00-000Z"
	runDir := filepath.Join(tmpDir, runID)

	// Create run directory with content
	testutil.CreateDir(t, runDir)
	testutil.CreateDir(t, filepath.Join(runDir, "aggregation"))
	testutil.WriteFile(t, filepath.Join(runDir, "test.txt"), "content")

	// Verify exists
	exists, err := repo.RunExists(ctx, runID, tmpDir)
	require.NoError(t, err)
	assert.True(t, exists)

	// Delete run directory
	err = repo.DeleteRunDirectory(ctx, runID, tmpDir)
	require.NoError(t, err)

	// Verify deleted
	exists, err = repo.RunExists(ctx, runID, tmpDir)
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestRunRepository_RoundTrip(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	tmpDir := testutil.TempDir(t)
	repo := NewRunRepository(fileRepo, logger, tmpDir)

	original := &domain.RunManifestEntry{
		RunID:              "run-2025-01-15T10-30-00-000Z",
		CreatedAt:          time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		ChunkCount:         42,
		CategoriesCount:    12,
		RawSourceCount:     100,
		CriticalCount:      5,
		ConflictCount:      2,
		ReviewStatus:       "approved",
		Notes:              []string{"Note 1", "Note 2"},
		OutputDir:          "/path/to/output",
		AggregationEnabled: true,
		Options: map[string]interface{}{
			"provider":  "claude-opus",
			"maxTokens": float64(8000),
		},
		CharterGenerated: true,
		CharterPath:      "/path/to/charter",
		CharterProvider:  "claude-opus",
		CharterUpdatedAt: time.Date(2025, 1, 15, 12, 0, 0, 0, time.UTC),
		LastInstalledAt:  time.Date(2025, 1, 15, 14, 30, 0, 0, time.UTC),
	}

	// Add run
	err := repo.AddRun(ctx, original)
	require.NoError(t, err)

	// Retrieve run
	retrieved, err := repo.GetRun(ctx, original.RunID)
	require.NoError(t, err)

	// Verify all fields
	assert.Equal(t, original.RunID, retrieved.RunID)
	assert.WithinDuration(t, original.CreatedAt, retrieved.CreatedAt, time.Second)
	assert.Equal(t, original.ChunkCount, retrieved.ChunkCount)
	assert.Equal(t, original.CategoriesCount, retrieved.CategoriesCount)
	assert.Equal(t, original.RawSourceCount, retrieved.RawSourceCount)
	assert.Equal(t, original.CriticalCount, retrieved.CriticalCount)
	assert.Equal(t, original.ConflictCount, retrieved.ConflictCount)
	assert.Equal(t, original.ReviewStatus, retrieved.ReviewStatus)
	assert.Equal(t, original.Notes, retrieved.Notes)
	assert.Equal(t, original.OutputDir, retrieved.OutputDir)
	assert.Equal(t, original.AggregationEnabled, retrieved.AggregationEnabled)
	assert.Equal(t, original.Options["provider"], retrieved.Options["provider"])
	assert.Equal(t, original.CharterGenerated, retrieved.CharterGenerated)
	assert.Equal(t, original.CharterPath, retrieved.CharterPath)
	assert.Equal(t, original.CharterProvider, retrieved.CharterProvider)
	assert.WithinDuration(t, original.CharterUpdatedAt, retrieved.CharterUpdatedAt, time.Second)
	assert.WithinDuration(t, original.LastInstalledAt, retrieved.LastInstalledAt, time.Second)
}
