package filesystem

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.uber.org/zap"
)

// FileRepository provides low-level file system operations
type FileRepository struct {
	logger *zap.Logger
}

// NewFileRepository creates a new file repository
func NewFileRepository(logger *zap.Logger) *FileRepository {
	return &FileRepository{
		logger: logger,
	}
}

// ReadFile reads the entire contents of a file
func (r *FileRepository) ReadFile(ctx context.Context, path string) ([]byte, error) {
	r.logger.Debug("reading file", zap.String("path", path))

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s: %w", path, err)
		}
		return nil, fmt.Errorf("reading file %s: %w", path, err)
	}

	return data, nil
}

// WriteFile writes data to a file atomically (write to temp, then rename)
func (r *FileRepository) WriteFile(ctx context.Context, path string, data []byte, perm fs.FileMode) error {
	r.logger.Debug("writing file", zap.String("path", path), zap.Int("bytes", len(data)))

	// Ensure parent directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating directory %s: %w", dir, err)
	}

	// Write to temporary file first (atomic write)
	tempPath := path + ".tmp"
	if err := os.WriteFile(tempPath, data, perm); err != nil {
		return fmt.Errorf("writing temp file %s: %w", tempPath, err)
	}

	// Rename to final path
	if err := os.Rename(tempPath, path); err != nil {
		os.Remove(tempPath) // Clean up temp file
		return fmt.Errorf("renaming temp file: %w", err)
	}

	return nil
}

// Exists checks if a file or directory exists
func (r *FileRepository) Exists(ctx context.Context, path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, fmt.Errorf("checking existence of %s: %w", path, err)
}

// Delete removes a file or directory
func (r *FileRepository) Delete(ctx context.Context, path string) error {
	r.logger.Debug("deleting path", zap.String("path", path))

	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("deleting %s: %w", path, err)
	}

	return nil
}

// CreateDir creates a directory and all parent directories
func (r *FileRepository) CreateDir(ctx context.Context, path string, perm fs.FileMode) error {
	r.logger.Debug("creating directory", zap.String("path", path))

	if err := os.MkdirAll(path, perm); err != nil {
		return fmt.Errorf("creating directory %s: %w", path, err)
	}

	return nil
}

// ListDir lists all entries in a directory
func (r *FileRepository) ListDir(ctx context.Context, path string) ([]fs.DirEntry, error) {
	r.logger.Debug("listing directory", zap.String("path", path))

	entries, err := os.ReadDir(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("directory not found: %s: %w", path, err)
		}
		return nil, fmt.Errorf("reading directory %s: %w", path, err)
	}

	return entries, nil
}

// CreateSymlink creates a symbolic link
func (r *FileRepository) CreateSymlink(ctx context.Context, oldname, newname string) error {
	r.logger.Debug("creating symlink",
		zap.String("target", oldname),
		zap.String("link", newname),
	)

	// Remove existing symlink if present
	if _, err := os.Lstat(newname); err == nil {
		if err := os.Remove(newname); err != nil {
			return fmt.Errorf("removing existing symlink %s: %w", newname, err)
		}
	}

	// Create new symlink
	if err := os.Symlink(oldname, newname); err != nil {
		return fmt.Errorf("creating symlink %s -> %s: %w", newname, oldname, err)
	}

	return nil
}
