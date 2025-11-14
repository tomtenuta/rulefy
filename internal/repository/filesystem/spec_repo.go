package filesystem

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/niklub/rulefy/internal/domain"
	"go.uber.org/zap"
)

// SpecRepository implements domain.SpecRepository for filesystem storage.
// It manages specification manifests and their segments in a structured registry.
type SpecRepository struct {
	fileRepo *FileRepository
	logger   *zap.Logger
}

// NewSpecRepository creates a filesystem-based spec repository.
func NewSpecRepository(fileRepo *FileRepository, logger *zap.Logger) *SpecRepository {
	return &SpecRepository{
		fileRepo: fileRepo,
		logger:   logger,
	}
}

// Register stores a spec manifest and its segments in the registry.
// Directory structure: {registryDir}/{specID}/manifest.json
//                      {registryDir}/{specID}/segments/{segmentID}.json
func (r *SpecRepository) Register(ctx context.Context, manifest *domain.SpecManifest, segments []domain.SpecSegment, registryDir string) error {
	if err := manifest.Validate(); err != nil {
		return fmt.Errorf("manifest validation failed: %w", err)
	}

	specDir := filepath.Join(registryDir, manifest.SpecID)
	segmentsDir := filepath.Join(specDir, "segments")

	r.logger.Debug("registering spec",
		zap.String("spec_id", manifest.SpecID),
		zap.String("dir", specDir),
		zap.Int("segment_count", len(segments)),
	)

	// Create directory structure
	if err := r.fileRepo.CreateDir(ctx, segmentsDir, 0755); err != nil {
		return fmt.Errorf("creating spec directories: %w", err)
	}

	// Save manifest
	manifestPath := filepath.Join(specDir, "manifest.json")
	manifestData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling manifest: %w", err)
	}
	manifestData = append(manifestData, '\n')

	if err := r.fileRepo.WriteFile(ctx, manifestPath, manifestData, 0644); err != nil {
		return fmt.Errorf("writing manifest: %w", err)
	}

	// Save each segment
	for i, segment := range segments {
		if err := segment.Validate(); err != nil {
			return fmt.Errorf("segment %d validation failed: %w", i, err)
		}

		segmentPath := filepath.Join(segmentsDir, fmt.Sprintf("%s.json", segment.SegmentID))
		segmentData, err := json.MarshalIndent(segment, "", "  ")
		if err != nil {
			return fmt.Errorf("marshaling segment %d: %w", i, err)
		}
		segmentData = append(segmentData, '\n')

		if err := r.fileRepo.WriteFile(ctx, segmentPath, segmentData, 0644); err != nil {
			return fmt.Errorf("writing segment %d: %w", i, err)
		}
	}

	return nil
}

// Load retrieves a spec manifest and all its segments by ID.
func (r *SpecRepository) Load(ctx context.Context, specID string, registryDir string) (*domain.SpecManifest, []domain.SpecSegment, error) {
	specDir := filepath.Join(registryDir, specID)

	r.logger.Debug("loading spec", zap.String("spec_id", specID), zap.String("dir", specDir))

	// Check if spec directory exists
	exists, err := r.fileRepo.Exists(ctx, specDir)
	if err != nil {
		return nil, nil, fmt.Errorf("checking spec directory: %w", err)
	}
	if !exists {
		return nil, nil, fmt.Errorf("spec not found: %s", specID)
	}

	// Load manifest
	manifestPath := filepath.Join(specDir, "manifest.json")
	manifestData, err := r.fileRepo.ReadFile(ctx, manifestPath)
	if err != nil {
		return nil, nil, fmt.Errorf("reading manifest: %w", err)
	}

	var manifest domain.SpecManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return nil, nil, fmt.Errorf("unmarshaling manifest: %w", err)
	}

	if err := manifest.Validate(); err != nil {
		return nil, nil, fmt.Errorf("manifest validation failed: %w", err)
	}

	// Load segments
	segmentsDir := filepath.Join(specDir, "segments")
	entries, err := r.fileRepo.ListDir(ctx, segmentsDir)
	if err != nil {
		return nil, nil, fmt.Errorf("listing segments: %w", err)
	}

	var segments []domain.SpecSegment
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		// Only process JSON files
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		segmentPath := filepath.Join(segmentsDir, entry.Name())
		segmentData, err := r.fileRepo.ReadFile(ctx, segmentPath)
		if err != nil {
			r.logger.Warn("failed to read segment", zap.String("name", entry.Name()), zap.Error(err))
			continue
		}

		var segment domain.SpecSegment
		if err := json.Unmarshal(segmentData, &segment); err != nil {
			r.logger.Warn("failed to unmarshal segment", zap.String("name", entry.Name()), zap.Error(err))
			continue
		}

		if err := segment.Validate(); err != nil {
			r.logger.Warn("segment validation failed", zap.String("name", entry.Name()), zap.Error(err))
			continue
		}

		segments = append(segments, segment)
	}

	return &manifest, segments, nil
}

// LoadManifestOnly retrieves only the spec manifest without loading segments.
// This is useful for quickly checking if a spec exists or reading metadata.
func (r *SpecRepository) LoadManifestOnly(ctx context.Context, manifestPath string) (*domain.SpecManifest, error) {
	r.logger.Debug("loading manifest only", zap.String("path", manifestPath))

	// Check if manifest file exists
	exists, err := r.fileRepo.Exists(ctx, manifestPath)
	if err != nil {
		return nil, fmt.Errorf("checking manifest file: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("manifest not found: %s", manifestPath)
	}

	// Load manifest
	manifestData, err := r.fileRepo.ReadFile(ctx, manifestPath)
	if err != nil {
		return nil, fmt.Errorf("reading manifest: %w", err)
	}

	var manifest domain.SpecManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return nil, fmt.Errorf("unmarshaling manifest: %w", err)
	}

	if err := manifest.Validate(); err != nil {
		return nil, fmt.Errorf("manifest validation failed: %w", err)
	}

	return &manifest, nil
}

// List returns all spec IDs in the registry, sorted alphabetically.
func (r *SpecRepository) List(ctx context.Context, registryDir string) ([]string, error) {
	r.logger.Debug("listing specs", zap.String("dir", registryDir))

	// Check if registry directory exists
	exists, err := r.fileRepo.Exists(ctx, registryDir)
	if err != nil {
		return nil, fmt.Errorf("checking registry directory: %w", err)
	}
	if !exists {
		r.logger.Debug("registry directory does not exist, returning empty list")
		return []string{}, nil
	}

	entries, err := r.fileRepo.ListDir(ctx, registryDir)
	if err != nil {
		return nil, fmt.Errorf("listing registry: %w", err)
	}

	var specIDs []string
	for _, entry := range entries {
		if entry.IsDir() {
			specIDs = append(specIDs, entry.Name())
		}
	}

	return specIDs, nil
}

// Delete removes a spec and all its segments from the registry.
func (r *SpecRepository) Delete(ctx context.Context, specID string, registryDir string) error {
	specDir := filepath.Join(registryDir, specID)

	r.logger.Debug("deleting spec", zap.String("spec_id", specID), zap.String("dir", specDir))

	// Check if spec exists
	exists, err := r.fileRepo.Exists(ctx, specDir)
	if err != nil {
		return fmt.Errorf("checking spec directory: %w", err)
	}
	if !exists {
		return fmt.Errorf("spec not found: %s", specID)
	}

	// Delete the entire spec directory
	if err := r.fileRepo.Delete(ctx, specDir); err != nil {
		return fmt.Errorf("deleting spec directory: %w", err)
	}

	return nil
}

// Update replaces an existing spec with new manifest and segments.
func (r *SpecRepository) Update(ctx context.Context, specID string, manifest *domain.SpecManifest, segments []domain.SpecSegment, registryDir string) error {
	r.logger.Debug("updating spec", zap.String("spec_id", specID))

	// Verify manifest ID matches
	if manifest.SpecID != specID {
		return fmt.Errorf("manifest spec ID (%s) does not match requested ID (%s)", manifest.SpecID, specID)
	}

	// Check if spec exists
	specDir := filepath.Join(registryDir, specID)
	exists, err := r.fileRepo.Exists(ctx, specDir)
	if err != nil {
		return fmt.Errorf("checking spec directory: %w", err)
	}
	if !exists {
		return fmt.Errorf("spec not found: %s", specID)
	}

	// Delete existing spec
	if err := r.Delete(ctx, specID, registryDir); err != nil {
		return fmt.Errorf("deleting existing spec: %w", err)
	}

	// Register new version
	if err := r.Register(ctx, manifest, segments, registryDir); err != nil {
		return fmt.Errorf("registering updated spec: %w", err)
	}

	return nil
}
