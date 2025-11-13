package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

// TempDir creates a temporary directory for tests.
// The directory is automatically cleaned up when the test completes.
// Returns the absolute path to the temporary directory.
func TempDir(t *testing.T) string {
	t.Helper()

	dir, err := os.MkdirTemp("", "rulefy-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Logf("warning: failed to remove temp dir %s: %v", dir, err)
		}
	})

	return dir
}

// TempDirNamed creates a temporary directory with a specific name prefix.
// Useful for debugging when you need to identify test directories.
func TempDirNamed(t *testing.T, prefix string) string {
	t.Helper()

	dir, err := os.MkdirTemp("", prefix+"-*")
	if err != nil {
		t.Fatalf("failed to create temp dir with prefix %s: %v", prefix, err)
	}

	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Logf("warning: failed to remove temp dir %s: %v", dir, err)
		}
	})

	return dir
}

// WriteFile creates a test file with the given content.
// Parent directories are created automatically if they don't exist.
// The file path must be absolute or relative to the current working directory.
func WriteFile(t *testing.T, path, content string) {
	t.Helper()

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("failed to create dir %s: %v", dir, err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write file %s: %v", path, err)
	}
}

// ReadFile reads a test file and returns its content as a string.
// Fails the test if the file cannot be read.
func ReadFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file %s: %v", path, err)
	}

	return string(content)
}

// FileExists checks if a file or directory exists at the given path.
// Returns true if the path exists, false otherwise.
func FileExists(t *testing.T, path string) bool {
	t.Helper()

	_, err := os.Stat(path)
	if err == nil {
		return true
	}

	if os.IsNotExist(err) {
		return false
	}

	t.Fatalf("failed to check if file exists %s: %v", path, err)
	return false
}

// CreateDir creates a directory and all parent directories.
// Does nothing if the directory already exists.
func CreateDir(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatalf("failed to create dir %s: %v", path, err)
	}
}

// ListDir returns all entries in a directory.
// Returns an empty slice if the directory is empty.
// Fails the test if the directory cannot be read.
func ListDir(t *testing.T, path string) []string {
	t.Helper()

	entries, err := os.ReadDir(path)
	if err != nil {
		t.Fatalf("failed to list dir %s: %v", path, err)
	}

	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}

	return names
}
