package filesystem

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestSpecRepository_Register(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		manifest    *domain.SpecManifest
		segments    []domain.SpecSegment
		wantErr     bool
		errContains string
	}{
		{
			name: "register valid spec with multiple segments",
			manifest: &domain.SpecManifest{
				SpecID:      "openapi-spec",
				Title:       "OpenAPI Specification",
				Description: "OpenAPI 3.0 specification template",
				Version:     "1.0.0",
				Author:      "Test Author",
				Tags:        []string{"api", "rest"},
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				SegmentIDs:  []string{"header", "paths", "components"},
			},
			segments: []domain.SpecSegment{
				{
					SegmentID: "header",
					Title:     "API Header",
					Content:   "OpenAPI version and info",
					Order:     1,
				},
				{
					SegmentID: "paths",
					Title:     "API Paths",
					Content:   "Endpoint definitions",
					Order:     2,
				},
				{
					SegmentID: "components",
					Title:     "API Components",
					Content:   "Reusable components",
					Order:     3,
				},
			},
			wantErr: false,
		},
		{
			name: "register spec with minimal fields",
			manifest: &domain.SpecManifest{
				SpecID:      "minimal-spec",
				Title:       "Minimal Spec",
				Description: "A minimal specification",
				Version:     "1.0.0",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				SegmentIDs:  []string{"main"},
			},
			segments: []domain.SpecSegment{
				{
					SegmentID: "main",
					Title:     "Main Section",
					Content:   "Main content",
					Order:     1,
				},
			},
			wantErr: false,
		},
		{
			name: "invalid manifest - missing spec ID",
			manifest: &domain.SpecManifest{
				Title:       "Missing ID",
				Description: "Test",
				Version:     "1.0.0",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				SegmentIDs:  []string{"main"},
			},
			segments: []domain.SpecSegment{
				{
					SegmentID: "main",
					Title:     "Main",
					Content:   "Content",
					Order:     1,
				},
			},
			wantErr:     true,
			errContains: "validation failed",
		},
		{
			name: "invalid segment - missing segment ID",
			manifest: &domain.SpecManifest{
				SpecID:      "test-spec",
				Title:       "Test Spec",
				Description: "Test",
				Version:     "1.0.0",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				SegmentIDs:  []string{"invalid"},
			},
			segments: []domain.SpecSegment{
				{
					Title:   "Missing ID",
					Content: "Content",
					Order:   1,
				},
			},
			wantErr:     true,
			errContains: "segment 0 validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewSpecRepository(fileRepo, logger)

			tmpDir := t.TempDir()

			// Execute
			err := repo.Register(ctx, tt.manifest, tt.segments, tmpDir)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)

			// Verify directory structure
			specDir := filepath.Join(tmpDir, tt.manifest.SpecID)
			_, err = os.Stat(specDir)
			require.NoError(t, err)

			// Verify manifest file
			manifestPath := filepath.Join(specDir, "manifest.json")
			_, err = os.Stat(manifestPath)
			require.NoError(t, err)

			// Verify segments directory
			segmentsDir := filepath.Join(specDir, "segments")
			_, err = os.Stat(segmentsDir)
			require.NoError(t, err)

			// Verify each segment file
			for _, segment := range tt.segments {
				segmentPath := filepath.Join(segmentsDir, segment.SegmentID+".json")
				_, err = os.Stat(segmentPath)
				require.NoError(t, err)
			}
		})
	}
}

func TestSpecRepository_Load(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setup       func(t *testing.T, dir string) string
		wantErr     bool
		errContains string
		verifySpec  func(t *testing.T, manifest *domain.SpecManifest, segments []domain.SpecSegment)
	}{
		{
			name: "load existing spec with segments",
			setup: func(t *testing.T, dir string) string {
				specID := "test-spec"
				manifest := &domain.SpecManifest{
					SpecID:      specID,
					Title:       "Test Spec",
					Description: "Test specification",
					Version:     "1.0.0",
					CreatedAt:   time.Now(),
					UpdatedAt:   time.Now(),
					SegmentIDs:  []string{"intro", "details"},
				}

				segments := []domain.SpecSegment{
					{
						SegmentID: "intro",
						Title:     "Introduction",
						Content:   "Intro content",
						Order:     1,
					},
					{
						SegmentID: "details",
						Title:     "Details",
						Content:   "Detailed content",
						Order:     2,
					},
				}

				// Create directory structure
				specDir := filepath.Join(dir, specID)
				segmentsDir := filepath.Join(specDir, "segments")
				err := os.MkdirAll(segmentsDir, 0755)
				require.NoError(t, err)

				// Write manifest
				manifestData, err := json.MarshalIndent(manifest, "", "  ")
				require.NoError(t, err)
				err = os.WriteFile(filepath.Join(specDir, "manifest.json"), manifestData, 0644)
				require.NoError(t, err)

				// Write segments
				for _, seg := range segments {
					segData, err := json.MarshalIndent(seg, "", "  ")
					require.NoError(t, err)
					err = os.WriteFile(filepath.Join(segmentsDir, seg.SegmentID+".json"), segData, 0644)
					require.NoError(t, err)
				}

				return specID
			},
			wantErr: false,
			verifySpec: func(t *testing.T, manifest *domain.SpecManifest, segments []domain.SpecSegment) {
				assert.Equal(t, "test-spec", manifest.SpecID)
				assert.Equal(t, "Test Spec", manifest.Title)
				assert.Len(t, segments, 2)

				// Verify both segments exist (order may vary)
				segmentIDs := make(map[string]bool)
				for _, seg := range segments {
					segmentIDs[seg.SegmentID] = true
				}
				assert.True(t, segmentIDs["intro"], "intro segment should exist")
				assert.True(t, segmentIDs["details"], "details segment should exist")
			},
		},
		{
			name: "spec does not exist",
			setup: func(t *testing.T, dir string) string {
				return "nonexistent-spec"
			},
			wantErr:     true,
			errContains: "spec not found",
		},
		{
			name: "invalid manifest JSON",
			setup: func(t *testing.T, dir string) string {
				specID := "invalid-spec"
				specDir := filepath.Join(dir, specID)
				err := os.MkdirAll(specDir, 0755)
				require.NoError(t, err)

				err = os.WriteFile(filepath.Join(specDir, "manifest.json"), []byte("invalid json{"), 0644)
				require.NoError(t, err)

				return specID
			},
			wantErr:     true,
			errContains: "unmarshaling manifest",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewSpecRepository(fileRepo, logger)

			tmpDir := t.TempDir()
			specID := tt.setup(t, tmpDir)

			// Execute
			manifest, segments, err := repo.Load(ctx, specID, tmpDir)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, manifest)

			if tt.verifySpec != nil {
				tt.verifySpec(t, manifest, segments)
			}
		})
	}
}

func TestSpecRepository_List(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		setup     func(t *testing.T, dir string)
		wantCount int
		wantSpecs []string
	}{
		{
			name: "list multiple specs",
			setup: func(t *testing.T, dir string) {
				specs := []string{"openapi-spec", "graphql-spec", "rest-spec"}
				for _, spec := range specs {
					specDir := filepath.Join(dir, spec)
					err := os.MkdirAll(specDir, 0755)
					require.NoError(t, err)
				}
			},
			wantCount: 3,
			wantSpecs: []string{"openapi-spec", "graphql-spec", "rest-spec"},
		},
		{
			name: "empty registry returns empty list",
			setup: func(t *testing.T, dir string) {
				err := os.MkdirAll(dir, 0755)
				require.NoError(t, err)
			},
			wantCount: 0,
		},
		{
			name: "registry does not exist returns empty list",
			setup: func(t *testing.T, dir string) {
				// Don't create directory
			},
			wantCount: 0,
		},
		{
			name: "ignores files, only lists directories",
			setup: func(t *testing.T, dir string) {
				err := os.MkdirAll(dir, 0755)
				require.NoError(t, err)

				// Create spec directories
				err = os.MkdirAll(filepath.Join(dir, "spec-1"), 0755)
				require.NoError(t, err)
				err = os.MkdirAll(filepath.Join(dir, "spec-2"), 0755)
				require.NoError(t, err)

				// Create a file (should be ignored)
				err = os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("test"), 0644)
				require.NoError(t, err)
			},
			wantCount: 2,
			wantSpecs: []string{"spec-1", "spec-2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewSpecRepository(fileRepo, logger)

			tmpDir := t.TempDir()
			tt.setup(t, tmpDir)

			// Execute
			specs, err := repo.List(ctx, tmpDir)

			// Assert
			require.NoError(t, err)
			assert.Len(t, specs, tt.wantCount)

			if tt.wantSpecs != nil {
				for _, wantSpec := range tt.wantSpecs {
					assert.Contains(t, specs, wantSpec)
				}
			}
		})
	}
}

func TestSpecRepository_Delete(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setup       func(t *testing.T, dir string) string
		wantErr     bool
		errContains string
	}{
		{
			name: "delete existing spec",
			setup: func(t *testing.T, dir string) string {
				specID := "deletable-spec"
				specDir := filepath.Join(dir, specID)
				segmentsDir := filepath.Join(specDir, "segments")
				err := os.MkdirAll(segmentsDir, 0755)
				require.NoError(t, err)

				// Create manifest
				err = os.WriteFile(filepath.Join(specDir, "manifest.json"), []byte("{}"), 0644)
				require.NoError(t, err)

				// Create segment
				err = os.WriteFile(filepath.Join(segmentsDir, "seg1.json"), []byte("{}"), 0644)
				require.NoError(t, err)

				return specID
			},
			wantErr: false,
		},
		{
			name: "delete non-existent spec",
			setup: func(t *testing.T, dir string) string {
				return "nonexistent-spec"
			},
			wantErr:     true,
			errContains: "spec not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewSpecRepository(fileRepo, logger)

			tmpDir := t.TempDir()
			specID := tt.setup(t, tmpDir)

			// Execute
			err := repo.Delete(ctx, specID, tmpDir)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)

			// Verify directory was deleted
			specDir := filepath.Join(tmpDir, specID)
			_, err = os.Stat(specDir)
			assert.True(t, os.IsNotExist(err))
		})
	}
}

func TestSpecRepository_Update(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setup       func(t *testing.T, dir string) string
		manifest    *domain.SpecManifest
		segments    []domain.SpecSegment
		wantErr     bool
		errContains string
	}{
		{
			name: "update existing spec",
			setup: func(t *testing.T, dir string) string {
				specID := "updatable-spec"

				// Create original spec
				manifest := &domain.SpecManifest{
					SpecID:      specID,
					Title:       "Original Title",
					Description: "Original description",
					Version:     "1.0.0",
					CreatedAt:   time.Now().Add(-24 * time.Hour),
					UpdatedAt:   time.Now().Add(-24 * time.Hour),
					SegmentIDs:  []string{"old"},
				}

				specDir := filepath.Join(dir, specID)
				segmentsDir := filepath.Join(specDir, "segments")
				err := os.MkdirAll(segmentsDir, 0755)
				require.NoError(t, err)

				manifestData, err := json.MarshalIndent(manifest, "", "  ")
				require.NoError(t, err)
				err = os.WriteFile(filepath.Join(specDir, "manifest.json"), manifestData, 0644)
				require.NoError(t, err)

				return specID
			},
			manifest: &domain.SpecManifest{
				SpecID:      "updatable-spec",
				Title:       "Updated Title",
				Description: "Updated description",
				Version:     "2.0.0",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				SegmentIDs:  []string{"new"},
			},
			segments: []domain.SpecSegment{
				{
					SegmentID: "new",
					Title:     "New Segment",
					Content:   "New content",
					Order:     1,
				},
			},
			wantErr: false,
		},
		{
			name: "update non-existent spec",
			setup: func(t *testing.T, dir string) string {
				return "nonexistent-spec"
			},
			manifest: &domain.SpecManifest{
				SpecID:      "nonexistent-spec",
				Title:       "Test",
				Description: "Test",
				Version:     "1.0.0",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				SegmentIDs:  []string{"test"},
			},
			segments: []domain.SpecSegment{
				{
					SegmentID: "test",
					Title:     "Test",
					Content:   "Test",
					Order:     1,
				},
			},
			wantErr:     true,
			errContains: "spec not found",
		},
		{
			name: "update with mismatched spec ID",
			setup: func(t *testing.T, dir string) string {
				specID := "original-id"
				specDir := filepath.Join(dir, specID)
				err := os.MkdirAll(specDir, 0755)
				require.NoError(t, err)
				return specID
			},
			manifest: &domain.SpecManifest{
				SpecID:      "different-id",
				Title:       "Test",
				Description: "Test",
				Version:     "1.0.0",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				SegmentIDs:  []string{"test"},
			},
			segments: []domain.SpecSegment{
				{
					SegmentID: "test",
					Title:     "Test",
					Content:   "Test",
					Order:     1,
				},
			},
			wantErr:     true,
			errContains: "does not match requested ID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewSpecRepository(fileRepo, logger)

			tmpDir := t.TempDir()
			specID := tt.setup(t, tmpDir)

			// Execute
			err := repo.Update(ctx, specID, tt.manifest, tt.segments, tmpDir)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)

			// Verify updated manifest
			manifestPath := filepath.Join(tmpDir, specID, "manifest.json")
			data, err := os.ReadFile(manifestPath)
			require.NoError(t, err)

			var loadedManifest domain.SpecManifest
			err = json.Unmarshal(data, &loadedManifest)
			require.NoError(t, err)

			assert.Equal(t, tt.manifest.Title, loadedManifest.Title)
			assert.Equal(t, tt.manifest.Version, loadedManifest.Version)
		})
	}
}

func TestSpecRepository_RoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zap.NewNop()
	fileRepo := NewFileRepository(logger)
	repo := NewSpecRepository(fileRepo, logger)

	tmpDir := t.TempDir()

	// Create spec
	originalManifest := &domain.SpecManifest{
		SpecID:      "roundtrip-spec",
		Title:       "Round Trip Spec",
		Description: "Testing complete cycle",
		Version:     "1.0.0",
		Author:      "Test Author",
		Tags:        []string{"test", "roundtrip"},
		CreatedAt:   time.Now().Truncate(time.Second),
		UpdatedAt:   time.Now().Truncate(time.Second),
		SegmentIDs:  []string{"intro", "body", "conclusion"},
	}

	originalSegments := []domain.SpecSegment{
		{
			SegmentID:   "intro",
			Title:       "Introduction",
			Content:     "Intro content here",
			Order:       1,
			Variables:   map[string]string{"author": "Test"},
			Conditional: false,
		},
		{
			SegmentID: "body",
			Title:     "Body",
			Content:   "Main content",
			Order:     2,
		},
		{
			SegmentID: "conclusion",
			Title:     "Conclusion",
			Content:   "Final thoughts",
			Order:     3,
		},
	}

	// Register
	err := repo.Register(ctx, originalManifest, originalSegments, tmpDir)
	require.NoError(t, err)

	// Load
	loadedManifest, loadedSegments, err := repo.Load(ctx, "roundtrip-spec", tmpDir)
	require.NoError(t, err)

	// Verify manifest
	assert.Equal(t, originalManifest.SpecID, loadedManifest.SpecID)
	assert.Equal(t, originalManifest.Title, loadedManifest.Title)
	assert.Equal(t, originalManifest.Description, loadedManifest.Description)
	assert.Equal(t, originalManifest.Version, loadedManifest.Version)
	assert.Equal(t, originalManifest.Author, loadedManifest.Author)
	assert.Equal(t, originalManifest.Tags, loadedManifest.Tags)
	assert.Equal(t, originalManifest.SegmentIDs, loadedManifest.SegmentIDs)

	// Verify segments
	assert.Len(t, loadedSegments, len(originalSegments))
	for i, origSeg := range originalSegments {
		found := false
		for _, loadSeg := range loadedSegments {
			if loadSeg.SegmentID == origSeg.SegmentID {
				assert.Equal(t, origSeg.Title, loadSeg.Title)
				assert.Equal(t, origSeg.Content, loadSeg.Content)
				assert.Equal(t, origSeg.Order, loadSeg.Order)
				found = true
				break
			}
		}
		assert.True(t, found, "segment %d not found in loaded segments", i)
	}

	// List
	specs, err := repo.List(ctx, tmpDir)
	require.NoError(t, err)
	assert.Contains(t, specs, "roundtrip-spec")

	// Delete
	err = repo.Delete(ctx, "roundtrip-spec", tmpDir)
	require.NoError(t, err)

	// Verify deleted
	specs, err = repo.List(ctx, tmpDir)
	require.NoError(t, err)
	assert.NotContains(t, specs, "roundtrip-spec")
}
