package install

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/niklub/rulefy/internal/repository/filesystem"
	"go.uber.org/zap"
)

func TestCreateBackup(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, ".cursorrules")

	// Create file repository
	logger := zap.NewNop()
	fileRepo := filesystem.NewFileRepository(logger)

	// Create test file
	testContent := []byte("test content for backup")
	if err := fileRepo.WriteFile(context.Background(), filePath, testContent, 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create backup manager
	mgr := NewBackupManager(fileRepo)

	// Create backup
	backupPath, err := mgr.CreateBackup(context.Background(), filePath)
	if err != nil {
		t.Fatalf("CreateBackup() error = %v", err)
	}

	if backupPath == "" {
		t.Error("expected backup path to be non-empty")
	}

	// Verify backup exists
	exists, err := fileRepo.Exists(context.Background(), backupPath)
	if err != nil {
		t.Fatalf("failed to check backup existence: %v", err)
	}

	if !exists {
		t.Error("backup file does not exist")
	}

	// Verify backup content matches original
	backupContent, err := fileRepo.ReadFile(context.Background(), backupPath)
	if err != nil {
		t.Fatalf("failed to read backup: %v", err)
	}

	if string(backupContent) != string(testContent) {
		t.Errorf("backup content mismatch: got %s, want %s", backupContent, testContent)
	}
}

func TestRestoreBackup(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, ".cursorrules")

	// Create file repository
	logger := zap.NewNop()
	fileRepo := filesystem.NewFileRepository(logger)

	// Create and backup original file
	originalContent := []byte("original content")
	if err := fileRepo.WriteFile(context.Background(), filePath, originalContent, 0644); err != nil {
		t.Fatalf("failed to create original file: %v", err)
	}

	mgr := NewBackupManager(fileRepo)
	backupPath, err := mgr.CreateBackup(context.Background(), filePath)
	if err != nil {
		t.Fatalf("failed to create backup: %v", err)
	}

	// Modify original file
	modifiedContent := []byte("modified content")
	if err := fileRepo.WriteFile(context.Background(), filePath, modifiedContent, 0644); err != nil {
		t.Fatalf("failed to modify file: %v", err)
	}

	// Restore from backup
	if err := mgr.RestoreBackup(context.Background(), backupPath, filePath); err != nil {
		t.Fatalf("RestoreBackup() error = %v", err)
	}

	// Verify content is restored
	restoredContent, err := fileRepo.ReadFile(context.Background(), filePath)
	if err != nil {
		t.Fatalf("failed to read restored file: %v", err)
	}

	if string(restoredContent) != string(originalContent) {
		t.Errorf("restored content mismatch: got %s, want %s", restoredContent, originalContent)
	}
}
