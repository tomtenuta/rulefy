package install

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/niklub/rulefy/internal/repository/filesystem"
)

// BackupManager manages backups of .cursorrules files
type BackupManager interface {
	// CreateBackup creates a timestamped backup of the file
	CreateBackup(ctx context.Context, filePath string) (string, error)
	
	// RestoreBackup restores a file from a backup
	RestoreBackup(ctx context.Context, backupPath string, targetPath string) error
	
	// ListBackups lists all backups for a file
	ListBackups(ctx context.Context, filePath string) ([]BackupInfo, error)
	
	// CleanupOldBackups removes backups older than retention period
	CleanupOldBackups(ctx context.Context, filePath string, retentionDays int) error
}

// BackupInfo contains metadata about a backup
type BackupInfo struct {
	Path      string
	Timestamp time.Time
	Size      int64
}

// DefaultBackupManager is the default implementation
type DefaultBackupManager struct {
	fileRepo *filesystem.FileRepository
}

// NewBackupManager creates a new backup manager
func NewBackupManager(fileRepo *filesystem.FileRepository) BackupManager {
	return &DefaultBackupManager{
		fileRepo: fileRepo,
	}
}

// CreateBackup creates a timestamped backup
func (b *DefaultBackupManager) CreateBackup(ctx context.Context, filePath string) (string, error) {
	// Check if file exists
	exists, err := b.fileRepo.Exists(ctx, filePath)
	if err != nil {
		return "", fmt.Errorf("failed to check file: %w", err)
	}
	
	if !exists {
		return "", fmt.Errorf("file does not exist: %s", filePath)
	}
	
	// Read file content
	content, err := b.fileRepo.ReadFile(ctx, filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}
	
	// Create backup filename with ISO 8601 timestamp
	// Format: .cursorrules.backup-YYYY-MM-DDTHH-MM-SS.sssZ
	timestamp := time.Now().UTC()
	backupSuffix := fmt.Sprintf(".backup-%04d-%02d-%02dT%02d-%02d-%02d.%03dZ",
		timestamp.Year(),
		int(timestamp.Month()),
		timestamp.Day(),
		timestamp.Hour(),
		timestamp.Minute(),
		timestamp.Second(),
		timestamp.Nanosecond()/1_000_000)
	
	dir := filepath.Dir(filePath)
	base := filepath.Base(filePath)
	backupPath := filepath.Join(dir, base+backupSuffix)
	
	// Write backup
	if err := b.fileRepo.WriteFile(ctx, backupPath, content, 0644); err != nil {
		return "", fmt.Errorf("failed to write backup: %w", err)
	}
	
	// Verify backup integrity
	backupContent, err := b.fileRepo.ReadFile(ctx, backupPath)
	if err != nil {
		return "", fmt.Errorf("failed to verify backup: %w", err)
	}
	
	if len(backupContent) != len(content) {
		return "", fmt.Errorf("backup verification failed: size mismatch")
	}
	
	return backupPath, nil
}

// RestoreBackup restores a file from backup
func (b *DefaultBackupManager) RestoreBackup(ctx context.Context, backupPath string, targetPath string) error {
	// Verify backup exists
	exists, err := b.fileRepo.Exists(ctx, backupPath)
	if err != nil {
		return fmt.Errorf("failed to check backup: %w", err)
	}
	
	if !exists {
		return fmt.Errorf("backup does not exist: %s", backupPath)
	}
	
	// Read backup content
	content, err := b.fileRepo.ReadFile(ctx, backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup: %w", err)
	}
	
	// Write to target (this will overwrite)
	if err := b.fileRepo.WriteFile(ctx, targetPath, content, 0644); err != nil {
		return fmt.Errorf("failed to restore: %w", err)
	}
	
	return nil
}

// ListBackups lists all backups for a file
func (b *DefaultBackupManager) ListBackups(ctx context.Context, filePath string) ([]BackupInfo, error) {
	dir := filepath.Dir(filePath)
	base := filepath.Base(filePath)
	
	// Check if directory exists
	exists, err := b.fileRepo.Exists(ctx, dir)
	if err != nil {
		return nil, fmt.Errorf("failed to check directory: %w", err)
	}
	
	if !exists {
		return []BackupInfo{}, nil
	}
	
	// List directory
	entries, err := b.fileRepo.ListDir(ctx, dir)
	if err != nil {
		return nil, fmt.Errorf("failed to list directory: %w", err)
	}
	
	// Filter for backup files
	var backups []BackupInfo
	prefix := base + ".backup-"
	
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		
		if strings.HasPrefix(entry.Name(), prefix) {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			
			// Parse timestamp from filename
			timestamp, err := b.parseBackupTimestamp(entry.Name(), prefix)
			if err != nil {
				continue
			}
			
			backups = append(backups, BackupInfo{
				Path:      filepath.Join(dir, entry.Name()),
				Timestamp: timestamp,
				Size:      info.Size(),
			})
		}
	}
	
	return backups, nil
}

// CleanupOldBackups removes backups older than retention period
func (b *DefaultBackupManager) CleanupOldBackups(ctx context.Context, filePath string, retentionDays int) error {
	if retentionDays <= 0 {
		return fmt.Errorf("retention days must be positive")
	}
	
	backups, err := b.ListBackups(ctx, filePath)
	if err != nil {
		return fmt.Errorf("failed to list backups: %w", err)
	}
	
	cutoff := time.Now().AddDate(0, 0, -retentionDays)
	deletedCount := 0
	
	for _, backup := range backups {
		if backup.Timestamp.Before(cutoff) {
			if err := b.fileRepo.Delete(ctx, backup.Path); err != nil {
				// Log but continue
				continue
			}
			deletedCount++
		}
	}
	
	return nil
}

// parseBackupTimestamp parses timestamp from backup filename
func (b *DefaultBackupManager) parseBackupTimestamp(filename, prefix string) (time.Time, error) {
	// Remove prefix to get timestamp part
	if !strings.HasPrefix(filename, prefix) {
		return time.Time{}, fmt.Errorf("invalid backup filename")
	}
	
	timestampStr := strings.TrimPrefix(filename, prefix)
	
	// Format: YYYY-MM-DDTHH-MM-SS.sssZ
	// Replace hyphens in time part with colons for parsing
	// Split at 'T'
	parts := strings.Split(timestampStr, "T")
	if len(parts) != 2 {
		return time.Time{}, fmt.Errorf("invalid timestamp format")
	}
	
	datePart := parts[0]
	timePart := strings.TrimSuffix(parts[1], "Z")
	
	// Parse date: YYYY-MM-DD
	var year, month, day int
	if _, err := fmt.Sscanf(datePart, "%04d-%02d-%02d", &year, &month, &day); err != nil {
		return time.Time{}, fmt.Errorf("invalid date format: %w", err)
	}
	
	// Parse time: HH-MM-SS.sss
	var hour, minute, second, millis int
	if _, err := fmt.Sscanf(timePart, "%02d-%02d-%02d.%03d", &hour, &minute, &second, &millis); err != nil {
		return time.Time{}, fmt.Errorf("invalid time format: %w", err)
	}
	
	return time.Date(year, time.Month(month), day, hour, minute, second, millis*1_000_000, time.UTC), nil
}
