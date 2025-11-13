package filesystem

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/niklub/rulefy/internal/domain"
	"go.uber.org/zap"
)

// RunRepository implements domain.RunRepository for filesystem storage
type RunRepository struct {
	fileRepo    *FileRepository
	logger      *zap.Logger
	manifestDir string
}

// NewRunRepository creates a filesystem run repository
func NewRunRepository(fileRepo *FileRepository, logger *zap.Logger, manifestDir string) *RunRepository {
	return &RunRepository{
		fileRepo:    fileRepo,
		logger:      logger,
		manifestDir: manifestDir,
	}
}

// SaveManifest writes the entire run manifest to runs.json atomically
func (r *RunRepository) SaveManifest(ctx context.Context, manifest *domain.RunManifest) error {
	if err := manifest.Validate(); err != nil {
		return fmt.Errorf("manifest validation failed: %w", err)
	}

	manifestPath := filepath.Join(r.manifestDir, "runs.json")

	r.logger.Debug("saving manifest",
		zap.String("path", manifestPath),
		zap.Int("run_count", len(manifest.Runs)),
	)

	// Marshal to JSON with indentation (TypeScript compatibility: 2 spaces)
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling manifest: %w", err)
	}

	// Add newline at end (POSIX compliance)
	data = append(data, '\n')

	// Ensure manifest directory exists
	if err := r.fileRepo.CreateDir(ctx, r.manifestDir, 0755); err != nil {
		return fmt.Errorf("creating manifest directory: %w", err)
	}

	// Write atomically
	if err := r.fileRepo.WriteFile(ctx, manifestPath, data, 0644); err != nil {
		return fmt.Errorf("writing manifest file: %w", err)
	}

	return nil
}

// LoadManifest reads the run manifest from runs.json
func (r *RunRepository) LoadManifest(ctx context.Context) (*domain.RunManifest, error) {
	manifestPath := filepath.Join(r.manifestDir, "runs.json")

	r.logger.Debug("loading manifest", zap.String("path", manifestPath))

	data, err := r.fileRepo.ReadFile(ctx, manifestPath)
	if err != nil {
		return nil, fmt.Errorf("reading manifest file: %w", err)
	}

	var manifest domain.RunManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("unmarshaling manifest: %w", err)
	}

	// Validate loaded manifest
	if err := manifest.Validate(); err != nil {
		return nil, fmt.Errorf("loaded manifest validation failed: %w", err)
	}

	r.logger.Debug("loaded manifest", zap.Int("run_count", len(manifest.Runs)))

	return &manifest, nil
}

// AddRun adds a new run entry to the manifest and saves it atomically
func (r *RunRepository) AddRun(ctx context.Context, entry *domain.RunManifestEntry) error {
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("entry validation failed: %w", err)
	}

	r.logger.Debug("adding run to manifest", zap.String("run_id", entry.RunID))

	// Load existing manifest or create new one
	manifest, err := r.LoadManifest(ctx)
	if err != nil {
		// If manifest doesn't exist, create new one
		if os.IsNotExist(err) || (err != nil && (strings.Contains(err.Error(), "file not found") || strings.Contains(err.Error(), "no such file"))) {
			manifest = &domain.RunManifest{
				Runs: []domain.RunManifestEntry{},
			}
		} else {
			return fmt.Errorf("loading manifest: %w", err)
		}
	}

	// Check for duplicate run ID
	for _, run := range manifest.Runs {
		if run.RunID == entry.RunID {
			return fmt.Errorf("run ID %s already exists in manifest", entry.RunID)
		}
	}

	// Add new run (prepend to maintain newest-first ordering)
	manifest.Runs = append([]domain.RunManifestEntry{*entry}, manifest.Runs...)

	// Save updated manifest
	return r.SaveManifest(ctx, manifest)
}

// UpdateRun updates an existing run entry in the manifest
func (r *RunRepository) UpdateRun(ctx context.Context, runID string, updater func(*domain.RunManifestEntry) error) error {
	r.logger.Debug("updating run in manifest", zap.String("run_id", runID))

	manifest, err := r.LoadManifest(ctx)
	if err != nil {
		return fmt.Errorf("loading manifest: %w", err)
	}

	// Find and update the run
	found := false
	for i := range manifest.Runs {
		if manifest.Runs[i].RunID == runID {
			if err := updater(&manifest.Runs[i]); err != nil {
				return fmt.Errorf("updater function failed: %w", err)
			}
			if err := manifest.Runs[i].Validate(); err != nil {
				return fmt.Errorf("updated entry validation failed: %w", err)
			}
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("run ID %s not found in manifest", runID)
	}

	// Save updated manifest
	return r.SaveManifest(ctx, manifest)
}

// GetRun retrieves a specific run entry from the manifest
func (r *RunRepository) GetRun(ctx context.Context, runID string) (*domain.RunManifestEntry, error) {
	r.logger.Debug("getting run from manifest", zap.String("run_id", runID))

	manifest, err := r.LoadManifest(ctx)
	if err != nil {
		return nil, fmt.Errorf("loading manifest: %w", err)
	}

	for _, run := range manifest.Runs {
		if run.RunID == runID {
			return &run, nil
		}
	}

	return nil, fmt.Errorf("run ID %s not found in manifest", runID)
}

// ListRuns returns all run IDs from the manifest, sorted by creation date (newest first)
func (r *RunRepository) ListRuns(ctx context.Context) ([]string, error) {
	r.logger.Debug("listing all runs")

	manifest, err := r.LoadManifest(ctx)
	if err != nil {
		// If manifest doesn't exist, return empty list
		if os.IsNotExist(err) || (err != nil && (strings.Contains(err.Error(), "file not found") || strings.Contains(err.Error(), "no such file"))) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("loading manifest: %w", err)
	}

	// Sort by creation date (newest first)
	sorted := make([]domain.RunManifestEntry, len(manifest.Runs))
	copy(sorted, manifest.Runs)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].CreatedAt.After(sorted[j].CreatedAt)
	})

	runIDs := make([]string, len(sorted))
	for i, run := range sorted {
		runIDs[i] = run.RunID
	}

	r.logger.Debug("listed runs", zap.Int("count", len(runIDs)))

	return runIDs, nil
}

// DeleteRun removes a run entry from the manifest
func (r *RunRepository) DeleteRun(ctx context.Context, runID string) error {
	r.logger.Debug("deleting run from manifest", zap.String("run_id", runID))

	manifest, err := r.LoadManifest(ctx)
	if err != nil {
		return fmt.Errorf("loading manifest: %w", err)
	}

	// Find and remove the run
	found := false
	for i, run := range manifest.Runs {
		if run.RunID == runID {
			manifest.Runs = append(manifest.Runs[:i], manifest.Runs[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("run ID %s not found in manifest", runID)
	}

	// If this was the last run, we need to handle empty manifest
	if len(manifest.Runs) == 0 {
		// Delete the manifest file entirely
		manifestPath := filepath.Join(r.manifestDir, "runs.json")
		return r.fileRepo.Delete(ctx, manifestPath)
	}

	// Save updated manifest
	return r.SaveManifest(ctx, manifest)
}

// CreateRunDirectories creates the directory structure for a new run
func (r *RunRepository) CreateRunDirectories(ctx context.Context, paths *domain.RunPaths) error {
	if err := paths.Validate(); err != nil {
		return fmt.Errorf("paths validation failed: %w", err)
	}

	r.logger.Debug("creating run directories",
		zap.String("run_id", paths.RunID),
		zap.String("base_dir", paths.BaseRunDir),
	)

	// Create all required directories
	dirs := []string{
		paths.BaseRunDir,
		paths.AggregationDir,
		paths.CategorizedDir,
		paths.ManifestsDir,
		paths.CharterDir,
		paths.PromptedDir,
	}

	for _, dir := range dirs {
		if err := r.fileRepo.CreateDir(ctx, dir, 0755); err != nil {
			return fmt.Errorf("creating directory %s: %w", dir, err)
		}
	}

	return nil
}

// UpdateLatestSymlink updates the "latest" symlink to point to the specified run
func (r *RunRepository) UpdateLatestSymlink(ctx context.Context, runID, baseDir string) error {
	r.logger.Debug("updating latest symlink",
		zap.String("run_id", runID),
		zap.String("base_dir", baseDir),
	)

	// Symlink target is just the run directory name (relative path)
	target := runID

	// Symlink path is in the base directory
	linkPath := filepath.Join(baseDir, "latest")

	return r.fileRepo.CreateSymlink(ctx, target, linkPath)
}

// GetLatestRunID reads the "latest" symlink to determine the most recent run
func (r *RunRepository) GetLatestRunID(ctx context.Context, baseDir string) (string, error) {
	linkPath := filepath.Join(baseDir, "latest")

	r.logger.Debug("reading latest symlink", zap.String("path", linkPath))

	// Read symlink target
	target, err := os.Readlink(linkPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("latest symlink not found: %w", err)
		}
		return "", fmt.Errorf("reading latest symlink: %w", err)
	}

	// Target is the run ID (directory name)
	r.logger.Debug("latest run ID", zap.String("run_id", target))

	return target, nil
}

// RunExists checks if a run directory exists
func (r *RunRepository) RunExists(ctx context.Context, runID, baseDir string) (bool, error) {
	runDir := filepath.Join(baseDir, runID)
	return r.fileRepo.Exists(ctx, runDir)
}

// DeleteRunDirectory removes the entire run directory and all its contents
func (r *RunRepository) DeleteRunDirectory(ctx context.Context, runID, baseDir string) error {
	runDir := filepath.Join(baseDir, runID)

	r.logger.Debug("deleting run directory",
		zap.String("run_id", runID),
		zap.String("path", runDir),
	)

	return r.fileRepo.Delete(ctx, runDir)
}
