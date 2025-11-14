package handler

import (
	"github.com/niklub/rulefy/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPromptHandler_validateOptions(t *testing.T) {
	tests := []struct {
		name    string
		opts    PromptOptions
		wantErr bool
	}{
		{
			name: "valid options with request",
			opts: PromptOptions{
				Request: "Add error handling",
			},
			wantErr: false,
		},
		{
			name: "missing request",
			opts: PromptOptions{
				Request: "",
			},
			wantErr: true,
		},
		{
			name: "applies defaults for token limits",
			opts: PromptOptions{
				Request:          "Add logging",
				MaxContextTokens: 0,
				MaxOutputTokens:  0,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &PromptHandler{}
			err := h.validateOptions(&tt.opts)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				// Check defaults are applied
				assert.Greater(t, tt.opts.MaxContextTokens, 0)
				assert.Greater(t, tt.opts.MaxOutputTokens, 0)
				assert.Greater(t, tt.opts.MaxSegmentsPerType, 0)
				assert.Greater(t, tt.opts.SpecMaxSegments, 0)
			}
		})
	}
}

func TestPromptHandler_countLoadedArtifacts(t *testing.T) {
	h := &PromptHandler{}

	tests := []struct {
		name      string
		artifacts *artifactBundle
		want      int
	}{
		{
			name: "no artifacts loaded",
			artifacts: &artifactBundle{
				RunID: "test-run",
			},
			want: 0,
		},
		{
			name: "all artifacts loaded",
			artifacts: &artifactBundle{
				RunID:            "test-run",
				Aggregation:      &domain.AggregatedSummary{},
				Categories:       &domain.CategoryManifest{},
				Charter:          &domain.SpecManifest{},
				CursorRulesExist: true,
			},
			want: 4,
		},
		{
			name: "some artifacts loaded",
			artifacts: &artifactBundle{
				RunID:      "test-run",
				Categories: &domain.CategoryManifest{},
				Charter:    &domain.SpecManifest{},
			},
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := h.countLoadedArtifacts(tt.artifacts)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPromptOptions_defaults(t *testing.T) {
	// Test that validateOptions properly applies defaults
	h := &PromptHandler{}
	
	opts := PromptOptions{
		Request: "Test request",
	}

	err := h.validateOptions(&opts)
	assert.NoError(t, err)

	// Verify defaults
	assert.Equal(t, 50000, opts.MaxContextTokens, "MaxContextTokens should default to 50000")
	assert.Equal(t, 4096, opts.MaxOutputTokens, "MaxOutputTokens should default to 4096")
	assert.Equal(t, 3, opts.MaxSegmentsPerType, "MaxSegmentsPerType should default to 3")
	assert.Equal(t, 2, opts.SpecMaxSegments, "SpecMaxSegments should default to 2")
	assert.Equal(t, "claude-opus-4-1-20250805", opts.Provider, "Provider should have default value")
}
