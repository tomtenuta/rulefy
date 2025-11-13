package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSpecManifest_Validate(t *testing.T) {
	t.Parallel()

	now := time.Now()
	later := now.Add(time.Hour)

	tests := []struct {
		name     string
		manifest SpecManifest
		wantErr  bool
		errMsg   string
	}{
		{
			name: "valid manifest with all fields",
			manifest: SpecManifest{
				SpecID:      "clean-architecture-v1",
				Title:       "Clean Architecture Patterns",
				Description: "Guidelines for implementing clean architecture in Go",
				Version:     "1.0.0",
				Author:      "Engineering Team",
				Tags:        []string{"architecture", "patterns", "best-practices"},
				CreatedAt:   now,
				UpdatedAt:   later,
				SegmentIDs:  []string{"intro", "layers", "dependencies"},
			},
			wantErr: false,
		},
		{
			name: "valid manifest with minimal fields",
			manifest: SpecManifest{
				SpecID:      "error-handling",
				Title:       "Error Handling",
				Description: "Error handling patterns",
				Version:     "1.0",
				CreatedAt:   now,
				UpdatedAt:   now,
				SegmentIDs:  []string{"basics"},
			},
			wantErr: false,
		},
		{
			name: "missing spec ID",
			manifest: SpecManifest{
				Title:       "Test Spec",
				Description: "Test description",
				Version:     "1.0",
				CreatedAt:   now,
				UpdatedAt:   now,
				SegmentIDs:  []string{"seg1"},
			},
			wantErr: true,
			errMsg:  "spec ID",
		},
		{
			name: "missing title",
			manifest: SpecManifest{
				SpecID:      "test-spec",
				Description: "Test description",
				Version:     "1.0",
				CreatedAt:   now,
				UpdatedAt:   now,
				SegmentIDs:  []string{"seg1"},
			},
			wantErr: true,
			errMsg:  "spec title",
		},
		{
			name: "missing description",
			manifest: SpecManifest{
				SpecID:     "test-spec",
				Title:      "Test Spec",
				Version:    "1.0",
				CreatedAt:  now,
				UpdatedAt:  now,
				SegmentIDs: []string{"seg1"},
			},
			wantErr: true,
			errMsg:  "description",
		},
		{
			name: "missing version",
			manifest: SpecManifest{
				SpecID:      "test-spec",
				Title:       "Test Spec",
				Description: "Test description",
				CreatedAt:   now,
				UpdatedAt:   now,
				SegmentIDs:  []string{"seg1"},
			},
			wantErr: true,
			errMsg:  "version",
		},
		{
			name: "empty segment IDs",
			manifest: SpecManifest{
				SpecID:      "test-spec",
				Title:       "Test Spec",
				Description: "Test description",
				Version:     "1.0",
				CreatedAt:   now,
				UpdatedAt:   now,
				SegmentIDs:  []string{},
			},
			wantErr: true,
			errMsg:  "at least one",
		},
		{
			name: "zero created timestamp",
			manifest: SpecManifest{
				SpecID:      "test-spec",
				Title:       "Test Spec",
				Description: "Test description",
				Version:     "1.0",
				UpdatedAt:   now,
				SegmentIDs:  []string{"seg1"},
			},
			wantErr: true,
			errMsg:  "created timestamp",
		},
		{
			name: "zero updated timestamp",
			manifest: SpecManifest{
				SpecID:      "test-spec",
				Title:       "Test Spec",
				Description: "Test description",
				Version:     "1.0",
				CreatedAt:   now,
				SegmentIDs:  []string{"seg1"},
			},
			wantErr: true,
			errMsg:  "updated timestamp",
		},
		{
			name: "updated before created",
			manifest: SpecManifest{
				SpecID:      "test-spec",
				Title:       "Test Spec",
				Description: "Test description",
				Version:     "1.0",
				CreatedAt:   later,
				UpdatedAt:   now,
				SegmentIDs:  []string{"seg1"},
			},
			wantErr: true,
			errMsg:  "cannot be before created",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.manifest.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSpecSegment_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		segment SpecSegment
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid segment with all fields",
			segment: SpecSegment{
				SegmentID: "architecture-intro",
				Title:     "Introduction to Clean Architecture",
				Content:   "Clean architecture separates concerns into distinct layers...",
				Order:     1,
				Variables: map[string]string{
					"language": "Go",
					"version":  "1.21+",
				},
				Conditional: false,
			},
			wantErr: false,
		},
		{
			name: "valid segment with minimal fields",
			segment: SpecSegment{
				SegmentID: "basic-segment",
				Title:     "Basic Segment",
				Content:   "Some content here",
				Order:     0,
			},
			wantErr: false,
		},
		{
			name: "valid conditional segment",
			segment: SpecSegment{
				SegmentID:   "optional-section",
				Title:       "Optional Section",
				Content:     "This may be included conditionally",
				Order:       5,
				Conditional: true,
			},
			wantErr: false,
		},
		{
			name: "missing segment ID",
			segment: SpecSegment{
				Title:   "Test Segment",
				Content: "Test content",
				Order:   1,
			},
			wantErr: true,
			errMsg:  "segment ID",
		},
		{
			name: "missing title",
			segment: SpecSegment{
				SegmentID: "test-segment",
				Content:   "Test content",
				Order:     1,
			},
			wantErr: true,
			errMsg:  "title",
		},
		{
			name: "missing content",
			segment: SpecSegment{
				SegmentID: "test-segment",
				Title:     "Test Segment",
				Order:     1,
			},
			wantErr: true,
			errMsg:  "content",
		},
		{
			name: "negative order",
			segment: SpecSegment{
				SegmentID: "test-segment",
				Title:     "Test Segment",
				Content:   "Test content",
				Order:     -1,
			},
			wantErr: true,
			errMsg:  "order cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.segment.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSpecRegistry_Validate(t *testing.T) {
	t.Parallel()

	now := time.Now()

	validSpec1 := SpecManifest{
		SpecID:      "spec-1",
		Title:       "Spec One",
		Description: "First specification",
		Version:     "1.0",
		CreatedAt:   now,
		UpdatedAt:   now,
		SegmentIDs:  []string{"seg1"},
	}

	validSpec2 := SpecManifest{
		SpecID:      "spec-2",
		Title:       "Spec Two",
		Description: "Second specification",
		Version:     "1.0",
		CreatedAt:   now,
		UpdatedAt:   now,
		SegmentIDs:  []string{"seg2"},
	}

	tests := []struct {
		name     string
		registry SpecRegistry
		wantErr  bool
		errMsg   string
	}{
		{
			name: "valid registry with multiple specs",
			registry: SpecRegistry{
				Specs: []SpecManifest{
					validSpec1,
					validSpec2,
				},
				LastUpdated: now,
			},
			wantErr: false,
		},
		{
			name: "valid registry with single spec",
			registry: SpecRegistry{
				Specs: []SpecManifest{
					validSpec1,
				},
				LastUpdated: now,
			},
			wantErr: false,
		},
		{
			name: "valid empty registry",
			registry: SpecRegistry{
				Specs:       []SpecManifest{},
				LastUpdated: now,
			},
			wantErr: false,
		},
		{
			name: "invalid spec in registry",
			registry: SpecRegistry{
				Specs: []SpecManifest{
					{
						SpecID:      "",
						Title:       "Invalid",
						Description: "Test",
						Version:     "1.0",
						CreatedAt:   now,
						UpdatedAt:   now,
						SegmentIDs:  []string{"seg1"},
					},
				},
				LastUpdated: now,
			},
			wantErr: true,
			errMsg:  "spec 0 validation failed",
		},
		{
			name: "duplicate spec IDs",
			registry: SpecRegistry{
				Specs: []SpecManifest{
					validSpec1,
					{
						SpecID:      "spec-1",
						Title:       "Duplicate Spec",
						Description: "Has same ID as first spec",
						Version:     "2.0",
						CreatedAt:   now,
						UpdatedAt:   now,
						SegmentIDs:  []string{"seg3"},
					},
				},
				LastUpdated: now,
			},
			wantErr: true,
			errMsg:  "duplicate spec ID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.registry.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
