package filesystem

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/niklub/rulefy/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
)

func TestFileRepository_ReadFile(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	testFile := filepath.Join(tmpDir, "test.txt")
	testutil.WriteFile(t, testFile, "test content")

	// Test successful read
	data, err := repo.ReadFile(ctx, testFile)
	require.NoError(t, err)
	assert.Equal(t, "test content", string(data))
}

func TestFileRepository_ReadFile_NotFound(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	nonExistentFile := filepath.Join(tmpDir, "nonexistent.txt")

	// Test non-existent file
	_, err := repo.ReadFile(ctx, nonExistentFile)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "file not found")
}

func TestFileRepository_WriteFile(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	testFile := filepath.Join(tmpDir, "subdir", "test.txt")

	// Test write creates parent directories
	err := repo.WriteFile(ctx, testFile, []byte("new content"), 0644)
	require.NoError(t, err)

	// Verify content
	data, err := repo.ReadFile(ctx, testFile)
	require.NoError(t, err)
	assert.Equal(t, "new content", string(data))
}

func TestFileRepository_WriteFile_Atomic(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	testFile := filepath.Join(tmpDir, "atomic.txt")

	// Create initial file
	testutil.WriteFile(t, testFile, "original content")

	// Overwrite atomically
	err := repo.WriteFile(ctx, testFile, []byte("updated content"), 0644)
	require.NoError(t, err)

	// Verify no temp file remains
	tempFile := testFile + ".tmp"
	assert.False(t, testutil.FileExists(t, tempFile), "temp file should be removed")

	// Verify updated content
	content := testutil.ReadFile(t, testFile)
	assert.Equal(t, "updated content", content)
}

func TestFileRepository_WriteFile_Permissions(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	testFile := filepath.Join(tmpDir, "perms.txt")

	// Write with specific permissions
	err := repo.WriteFile(ctx, testFile, []byte("content"), 0600)
	require.NoError(t, err)

	// Verify permissions
	info, err := os.Stat(testFile)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

func TestFileRepository_Exists(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	testFile := filepath.Join(tmpDir, "exists.txt")
	testutil.WriteFile(t, testFile, "content")

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "existing file",
			path:     testFile,
			expected: true,
		},
		{
			name:     "existing directory",
			path:     tmpDir,
			expected: true,
		},
		{
			name:     "non-existent file",
			path:     filepath.Join(tmpDir, "missing.txt"),
			expected: false,
		},
		{
			name:     "non-existent directory",
			path:     filepath.Join(tmpDir, "missing-dir"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exists, err := repo.Exists(ctx, tt.path)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, exists)
		})
	}
}

func TestFileRepository_Delete(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)

	tests := []struct {
		name  string
		setup func(t *testing.T) string // Returns path to delete
	}{
		{
			name: "delete file",
			setup: func(t *testing.T) string {
				path := filepath.Join(tmpDir, "file.txt")
				testutil.WriteFile(t, path, "content")
				return path
			},
		},
		{
			name: "delete empty directory",
			setup: func(t *testing.T) string {
				path := filepath.Join(tmpDir, "empty-dir")
				testutil.CreateDir(t, path)
				return path
			},
		},
		{
			name: "delete directory with files",
			setup: func(t *testing.T) string {
				dir := filepath.Join(tmpDir, "dir-with-files")
				testutil.CreateDir(t, dir)
				testutil.WriteFile(t, filepath.Join(dir, "file1.txt"), "content1")
				testutil.WriteFile(t, filepath.Join(dir, "file2.txt"), "content2")
				return dir
			},
		},
		{
			name: "delete nested directories",
			setup: func(t *testing.T) string {
				dir := filepath.Join(tmpDir, "nested", "deep", "path")
				testutil.CreateDir(t, dir)
				testutil.WriteFile(t, filepath.Join(dir, "file.txt"), "content")
				return filepath.Join(tmpDir, "nested")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setup(t)

			// Verify path exists before deletion
			exists, err := repo.Exists(ctx, path)
			require.NoError(t, err)
			require.True(t, exists, "setup should create the path")

			// Delete the path
			err = repo.Delete(ctx, path)
			require.NoError(t, err)

			// Verify path no longer exists
			exists, err = repo.Exists(ctx, path)
			require.NoError(t, err)
			assert.False(t, exists, "path should be deleted")
		})
	}
}

func TestFileRepository_Delete_NonExistent(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	nonExistent := filepath.Join(tmpDir, "does-not-exist")

	// Deleting non-existent path should succeed (idempotent)
	err := repo.Delete(ctx, nonExistent)
	require.NoError(t, err)
}

func TestFileRepository_CreateDir(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)

	tests := []struct {
		name string
		path string
		perm os.FileMode
	}{
		{
			name: "create single directory",
			path: filepath.Join(tmpDir, "single"),
			perm: 0755,
		},
		{
			name: "create nested directories",
			path: filepath.Join(tmpDir, "nested", "deep", "path"),
			perm: 0755,
		},
		{
			name: "create with custom permissions",
			path: filepath.Join(tmpDir, "custom-perms"),
			perm: 0700,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.CreateDir(ctx, tt.path, tt.perm)
			require.NoError(t, err)

			// Verify directory exists
			exists, err := repo.Exists(ctx, tt.path)
			require.NoError(t, err)
			assert.True(t, exists)

			// Verify it's a directory
			info, err := os.Stat(tt.path)
			require.NoError(t, err)
			assert.True(t, info.IsDir())

			// Verify permissions
			assert.Equal(t, tt.perm, info.Mode().Perm())
		})
	}
}

func TestFileRepository_CreateDir_Idempotent(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	dirPath := filepath.Join(tmpDir, "idempotent")

	// Create directory first time
	err := repo.CreateDir(ctx, dirPath, 0755)
	require.NoError(t, err)

	// Create same directory again (should succeed)
	err = repo.CreateDir(ctx, dirPath, 0755)
	require.NoError(t, err)

	// Verify directory still exists
	exists, err := repo.Exists(ctx, dirPath)
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestFileRepository_ListDir(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)

	// Create test structure
	testutil.WriteFile(t, filepath.Join(tmpDir, "file1.txt"), "content1")
	testutil.WriteFile(t, filepath.Join(tmpDir, "file2.txt"), "content2")
	testutil.CreateDir(t, filepath.Join(tmpDir, "subdir"))
	testutil.WriteFile(t, filepath.Join(tmpDir, "subdir", "nested.txt"), "nested")

	// List directory
	entries, err := repo.ListDir(ctx, tmpDir)
	require.NoError(t, err)
	require.Len(t, entries, 3) // file1.txt, file2.txt, subdir

	// Extract names
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}

	// Verify contents (order not guaranteed)
	assert.Contains(t, names, "file1.txt")
	assert.Contains(t, names, "file2.txt")
	assert.Contains(t, names, "subdir")

	// Verify subdir is a directory
	for _, entry := range entries {
		if entry.Name() == "subdir" {
			assert.True(t, entry.IsDir())
		}
	}
}

func TestFileRepository_ListDir_Empty(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)

	// List empty directory
	entries, err := repo.ListDir(ctx, tmpDir)
	require.NoError(t, err)
	assert.Len(t, entries, 0)
}

func TestFileRepository_ListDir_NotFound(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	nonExistentDir := filepath.Join(tmpDir, "does-not-exist")

	// List non-existent directory
	_, err := repo.ListDir(ctx, nonExistentDir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "directory not found")
}

func TestFileRepository_CreateSymlink(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	target := "run-20250101-120000"
	linkPath := filepath.Join(tmpDir, "latest")

	// Create symlink
	err := repo.CreateSymlink(ctx, target, linkPath)
	require.NoError(t, err)

	// Verify symlink exists
	info, err := os.Lstat(linkPath)
	require.NoError(t, err)
	assert.Equal(t, os.ModeSymlink, info.Mode()&os.ModeSymlink)

	// Verify symlink target
	linkTarget, err := os.Readlink(linkPath)
	require.NoError(t, err)
	assert.Equal(t, target, linkTarget)
}

func TestFileRepository_CreateSymlink_Replace(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	oldTarget := "run-20250101-120000"
	newTarget := "run-20250102-120000"
	linkPath := filepath.Join(tmpDir, "latest")

	// Create initial symlink
	err := repo.CreateSymlink(ctx, oldTarget, linkPath)
	require.NoError(t, err)

	// Verify initial target
	linkTarget, err := os.Readlink(linkPath)
	require.NoError(t, err)
	assert.Equal(t, oldTarget, linkTarget)

	// Replace with new symlink
	err = repo.CreateSymlink(ctx, newTarget, linkPath)
	require.NoError(t, err)

	// Verify new target
	linkTarget, err = os.Readlink(linkPath)
	require.NoError(t, err)
	assert.Equal(t, newTarget, linkTarget)
}

func TestFileRepository_CreateSymlink_AbsolutePath(t *testing.T) {
	t.Parallel()

	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	targetDir := filepath.Join(tmpDir, "target")
	testutil.CreateDir(t, targetDir)

	linkPath := filepath.Join(tmpDir, "link")

	// Create symlink with absolute path
	err := repo.CreateSymlink(ctx, targetDir, linkPath)
	require.NoError(t, err)

	// Verify symlink target
	linkTarget, err := os.Readlink(linkPath)
	require.NoError(t, err)
	assert.Equal(t, targetDir, linkTarget)
}

func TestFileRepository_Operations_WithContext(t *testing.T) {
	t.Parallel()

	// Verify all operations respect context (even if just accepting it)
	ctx := testutil.NewTestContext(t)
	logger := zaptest.NewLogger(t)
	repo := NewFileRepository(logger)

	tmpDir := testutil.TempDir(t)
	testFile := filepath.Join(tmpDir, "context-test.txt")

	// Write with context
	err := repo.WriteFile(ctx, testFile, []byte("content"), 0644)
	require.NoError(t, err)

	// Read with context
	_, err = repo.ReadFile(ctx, testFile)
	require.NoError(t, err)

	// Exists with context
	_, err = repo.Exists(ctx, testFile)
	require.NoError(t, err)

	// ListDir with context
	_, err = repo.ListDir(ctx, tmpDir)
	require.NoError(t, err)

	// CreateDir with context
	newDir := filepath.Join(tmpDir, "new-dir")
	err = repo.CreateDir(ctx, newDir, 0755)
	require.NoError(t, err)

	// CreateSymlink with context
	link := filepath.Join(tmpDir, "link")
	err = repo.CreateSymlink(ctx, testFile, link)
	require.NoError(t, err)

	// Delete with context
	err = repo.Delete(ctx, testFile)
	require.NoError(t, err)
}
