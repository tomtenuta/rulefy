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

func TestChunkRepository_Save(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	chunk := &domain.ChunkInsight{
		ChunkID:         1,
		SourceFile:      "main.go",
		SourcePath:      "cmd/main.go",
		Summary:         "Main entry point",
		BulletPoints:    []string{"Initializes app", "Starts server"},
		Keywords:        []string{"main", "server"},
		RawContent:      "package main...",
		ModifiedAt:      time.Now(),
		ImportanceScore: 0.75,
	}

	// Test save
	err := repo.Save(ctx, chunk, tmpDir)
	require.NoError(t, err)

	// Verify file exists
	exists, err := fileRepo.Exists(ctx, filepath.Join(tmpDir, "chunk-1.json"))
	require.NoError(t, err)
	assert.True(t, exists)

	// Verify file content is valid JSON
	data := testutil.ReadFile(t, filepath.Join(tmpDir, "chunk-1.json"))
	testutil.AssertValidJSON(t, []byte(data))

	// Verify it ends with newline (POSIX compliance)
	assert.True(t, len(data) > 0 && data[len(data)-1] == '\n', "file should end with newline")
}

func TestChunkRepository_Save_ValidationFailure(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	tests := []struct {
		name  string
		chunk *domain.ChunkInsight
	}{
		{
			name: "negative chunk ID",
			chunk: &domain.ChunkInsight{
				ChunkID:      -1,
				SourceFile:   "test.go",
				Summary:      "Test",
				BulletPoints: []string{},
				Keywords:     []string{},
			},
		},
		{
			name: "empty source file",
			chunk: &domain.ChunkInsight{
				ChunkID:      1,
				SourceFile:   "",
				Summary:      "Test",
				BulletPoints: []string{},
				Keywords:     []string{},
			},
		},
		{
			name: "empty summary",
			chunk: &domain.ChunkInsight{
				ChunkID:      1,
				SourceFile:   "test.go",
				Summary:      "",
				BulletPoints: []string{},
				Keywords:     []string{},
			},
		},
		{
			name: "invalid importance score",
			chunk: &domain.ChunkInsight{
				ChunkID:         1,
				SourceFile:      "test.go",
				Summary:         "Test",
				BulletPoints:    []string{},
				Keywords:        []string{},
				ImportanceScore: 1.5,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.Save(ctx, tt.chunk, tmpDir)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "validation failed")
		})
	}
}

func TestChunkRepository_Load(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	original := &domain.ChunkInsight{
		ChunkID:         42,
		SourceFile:      "test.go",
		SourcePath:      "internal/test.go",
		Summary:         "Test file",
		BulletPoints:    []string{"Tests features", "Validates behavior"},
		Keywords:        []string{"test", "validation"},
		RawContent:      "package test...",
		ModifiedAt:      time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		ImportanceScore: 0.65,
	}

	// Save first
	require.NoError(t, repo.Save(ctx, original, tmpDir))

	// Load and verify
	loaded, err := repo.Load(ctx, 42, tmpDir)
	require.NoError(t, err)
	assert.Equal(t, original.ChunkID, loaded.ChunkID)
	assert.Equal(t, original.SourceFile, loaded.SourceFile)
	assert.Equal(t, original.SourcePath, loaded.SourcePath)
	assert.Equal(t, original.Summary, loaded.Summary)
	assert.Equal(t, original.BulletPoints, loaded.BulletPoints)
	assert.Equal(t, original.Keywords, loaded.Keywords)
	assert.Equal(t, original.RawContent, loaded.RawContent)
	assert.Equal(t, original.ImportanceScore, loaded.ImportanceScore)

	// Time comparison - allow slight differences due to JSON marshaling
	assert.WithinDuration(t, original.ModifiedAt, loaded.ModifiedAt, time.Second)
}

func TestChunkRepository_Load_NotFound(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	// Try to load non-existent chunk
	_, err := repo.Load(ctx, 999, tmpDir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "file not found")
}

func TestChunkRepository_Load_InvalidJSON(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	// Create invalid JSON file
	testutil.WriteFile(t, filepath.Join(tmpDir, "chunk-1.json"), "{ invalid json }")

	// Try to load invalid chunk
	_, err := repo.Load(ctx, 1, tmpDir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unmarshaling")
}

func TestChunkRepository_LoadAll(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	// Create multiple chunks in non-sequential order
	chunks := []*domain.ChunkInsight{
		{
			ChunkID:      3,
			SourceFile:   "c.go",
			Summary:      "C",
			BulletPoints: []string{},
			Keywords:     []string{},
			RawContent:   "c",
		},
		{
			ChunkID:      1,
			SourceFile:   "a.go",
			Summary:      "A",
			BulletPoints: []string{},
			Keywords:     []string{},
			RawContent:   "a",
		},
		{
			ChunkID:      2,
			SourceFile:   "b.go",
			Summary:      "B",
			BulletPoints: []string{},
			Keywords:     []string{},
			RawContent:   "b",
		},
	}

	for _, chunk := range chunks {
		require.NoError(t, repo.Save(ctx, chunk, tmpDir))
	}

	// Load all
	loaded, err := repo.LoadAll(ctx, tmpDir)
	require.NoError(t, err)
	assert.Len(t, loaded, 3)

	// Verify sorted by ID
	assert.Equal(t, 1, loaded[0].ChunkID)
	assert.Equal(t, 2, loaded[1].ChunkID)
	assert.Equal(t, 3, loaded[2].ChunkID)

	// Verify content
	assert.Equal(t, "a.go", loaded[0].SourceFile)
	assert.Equal(t, "b.go", loaded[1].SourceFile)
	assert.Equal(t, "c.go", loaded[2].SourceFile)
}

func TestChunkRepository_LoadAll_EmptyDirectory(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	// Load from empty directory
	loaded, err := repo.LoadAll(ctx, tmpDir)
	require.NoError(t, err)
	assert.Len(t, loaded, 0)
}

func TestChunkRepository_LoadAll_SkipsInvalidFiles(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	// Create valid chunk
	chunk := &domain.ChunkInsight{
		ChunkID:      1,
		SourceFile:   "valid.go",
		Summary:      "Valid",
		BulletPoints: []string{},
		Keywords:     []string{},
		RawContent:   "valid",
	}
	require.NoError(t, repo.Save(ctx, chunk, tmpDir))

	// Create invalid/unrelated files
	testutil.WriteFile(t, filepath.Join(tmpDir, "not-a-chunk.txt"), "random file")
	testutil.WriteFile(t, filepath.Join(tmpDir, "chunk-invalid.json"), "not a number")
	testutil.WriteFile(t, filepath.Join(tmpDir, "chunk-2.json"), "{ invalid json }")

	// Load all - should only load valid chunk
	loaded, err := repo.LoadAll(ctx, tmpDir)
	require.NoError(t, err)
	assert.Len(t, loaded, 1)
	assert.Equal(t, 1, loaded[0].ChunkID)
}

func TestChunkRepository_LoadAll_SkipsSubdirectories(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	// Create chunk in main directory
	chunk := &domain.ChunkInsight{
		ChunkID:      1,
		SourceFile:   "main.go",
		Summary:      "Main",
		BulletPoints: []string{},
		Keywords:     []string{},
		RawContent:   "main",
	}
	require.NoError(t, repo.Save(ctx, chunk, tmpDir))

	// Create subdirectory with chunk file (should be ignored)
	subDir := filepath.Join(tmpDir, "subdir")
	testutil.CreateDir(t, subDir)
	subChunk := &domain.ChunkInsight{
		ChunkID:      2,
		SourceFile:   "sub.go",
		Summary:      "Sub",
		BulletPoints: []string{},
		Keywords:     []string{},
		RawContent:   "sub",
	}
	require.NoError(t, repo.Save(ctx, subChunk, subDir))

	// Load all - should only load chunk from main directory
	loaded, err := repo.LoadAll(ctx, tmpDir)
	require.NoError(t, err)
	assert.Len(t, loaded, 1)
	assert.Equal(t, 1, loaded[0].ChunkID)
}

func TestChunkRepository_List(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	// Create chunks with non-sequential IDs
	chunkIDs := []int{5, 2, 8, 1, 3}
	for _, id := range chunkIDs {
		chunk := &domain.ChunkInsight{
			ChunkID:      id,
			SourceFile:   "test.go",
			Summary:      "Test",
			BulletPoints: []string{},
			Keywords:     []string{},
			RawContent:   "test",
		}
		require.NoError(t, repo.Save(ctx, chunk, tmpDir))
	}

	// List chunk IDs
	ids, err := repo.List(ctx, tmpDir)
	require.NoError(t, err)
	assert.Len(t, ids, 5)

	// Verify sorted
	expected := []int{1, 2, 3, 5, 8}
	assert.Equal(t, expected, ids)
}

func TestChunkRepository_List_EmptyDirectory(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	// List from empty directory
	ids, err := repo.List(ctx, tmpDir)
	require.NoError(t, err)
	assert.Len(t, ids, 0)
}

func TestChunkRepository_List_SkipsInvalidFiles(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	// Create valid chunks
	for _, id := range []int{1, 2, 3} {
		chunk := &domain.ChunkInsight{
			ChunkID:      id,
			SourceFile:   "test.go",
			Summary:      "Test",
			BulletPoints: []string{},
			Keywords:     []string{},
			RawContent:   "test",
		}
		require.NoError(t, repo.Save(ctx, chunk, tmpDir))
	}

	// Create invalid files
	testutil.WriteFile(t, filepath.Join(tmpDir, "not-a-chunk.txt"), "random")
	testutil.WriteFile(t, filepath.Join(tmpDir, "chunk-abc.json"), "invalid ID")
	testutil.WriteFile(t, filepath.Join(tmpDir, "chunks.json"), "wrong pattern")

	// List - should only return valid IDs
	ids, err := repo.List(ctx, tmpDir)
	require.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3}, ids)
}

func TestChunkRepository_Delete(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	chunk := &domain.ChunkInsight{
		ChunkID:      1,
		SourceFile:   "test.go",
		Summary:      "Test",
		BulletPoints: []string{},
		Keywords:     []string{},
		RawContent:   "test",
	}

	// Save chunk
	require.NoError(t, repo.Save(ctx, chunk, tmpDir))

	// Verify exists
	exists, err := repo.Exists(ctx, 1, tmpDir)
	require.NoError(t, err)
	assert.True(t, exists)

	// Delete chunk
	err = repo.Delete(ctx, 1, tmpDir)
	require.NoError(t, err)

	// Verify no longer exists
	exists, err = repo.Exists(ctx, 1, tmpDir)
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestChunkRepository_Delete_Idempotent(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	// Delete non-existent chunk (should succeed)
	err := repo.Delete(ctx, 999, tmpDir)
	require.NoError(t, err)
}

func TestChunkRepository_Exists(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	chunk := &domain.ChunkInsight{
		ChunkID:      1,
		SourceFile:   "test.go",
		Summary:      "Test",
		BulletPoints: []string{},
		Keywords:     []string{},
		RawContent:   "test",
	}

	// Check non-existent chunk
	exists, err := repo.Exists(ctx, 1, tmpDir)
	require.NoError(t, err)
	assert.False(t, exists)

	// Save chunk
	require.NoError(t, repo.Save(ctx, chunk, tmpDir))

	// Check existing chunk
	exists, err = repo.Exists(ctx, 1, tmpDir)
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestChunkRepository_JSONFormatting(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	chunk := &domain.ChunkInsight{
		ChunkID:         1,
		SourceFile:      "test.go",
		Summary:         "Test",
		BulletPoints:    []string{"Point 1", "Point 2"},
		Keywords:        []string{"keyword1", "keyword2"},
		RawContent:      "content",
		ModifiedAt:      time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
		ImportanceScore: 0.75,
	}

	// Save chunk
	require.NoError(t, repo.Save(ctx, chunk, tmpDir))

	// Read raw file content
	content := testutil.ReadFile(t, filepath.Join(tmpDir, "chunk-1.json"))

	// Verify 2-space indentation (TypeScript compatibility)
	assert.Contains(t, content, "  \"chunkId\": 1")
	assert.Contains(t, content, "  \"sourceFile\": \"test.go\"")

	// Verify ends with newline
	assert.True(t, content[len(content)-1] == '\n')

	// Verify valid JSON
	testutil.AssertValidJSON(t, []byte(content))

	// Verify RFC3339 timestamp format
	assert.Contains(t, content, "\"modifiedAt\": \"2025-01-15T10:30:00Z\"")
}

func TestChunkRepository_RoundTrip(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	fileRepo := NewFileRepository(logger)
	repo := NewChunkRepository(fileRepo, logger)

	tmpDir := testutil.TempDir(t)

	original := &domain.ChunkInsight{
		ChunkID:         42,
		SourceFile:      "handler.go",
		SourcePath:      "internal/handler/handler.go",
		Summary:         "HTTP request handler with middleware support",
		BulletPoints:    []string{"Handles GET requests", "Validates input", "Returns JSON"},
		Keywords:        []string{"http", "handler", "middleware", "json"},
		RawContent:      "package handler\n\nfunc Handle() {}\n",
		ModifiedAt:      time.Date(2025, 1, 15, 14, 30, 45, 0, time.UTC),
		ImportanceScore: 0.82,
	}

	// Save
	err := repo.Save(ctx, original, tmpDir)
	require.NoError(t, err)

	// Load
	loaded, err := repo.Load(ctx, original.ChunkID, tmpDir)
	require.NoError(t, err)

	// Verify all fields match
	assert.Equal(t, original.ChunkID, loaded.ChunkID)
	assert.Equal(t, original.SourceFile, loaded.SourceFile)
	assert.Equal(t, original.SourcePath, loaded.SourcePath)
	assert.Equal(t, original.Summary, loaded.Summary)
	assert.Equal(t, original.BulletPoints, loaded.BulletPoints)
	assert.Equal(t, original.Keywords, loaded.Keywords)
	assert.Equal(t, original.RawContent, loaded.RawContent)
	assert.Equal(t, original.ImportanceScore, loaded.ImportanceScore)
	assert.WithinDuration(t, original.ModifiedAt, loaded.ModifiedAt, time.Second)
}
