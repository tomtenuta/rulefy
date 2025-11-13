package domain

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChunkInsight_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chunk   ChunkInsight
		wantErr error
	}{
		{
			name: "valid chunk with all fields",
			chunk: ChunkInsight{
				ChunkID:         1,
				SourceFile:      "test.md",
				SourcePath:      "/path/to/test.md",
				Summary:         "This is a valid summary",
				BulletPoints:    []string{"point 1", "point 2"},
				Keywords:        []string{"test", "valid"},
				RawContent:      "raw content",
				ModifiedAt:      time.Now(),
				ImportanceScore: 0.5,
			},
			wantErr: nil,
		},
		{
			name: "valid chunk with minimal fields",
			chunk: ChunkInsight{
				ChunkID:    0,
				SourceFile: "test.md",
				Summary:    "Summary",
			},
			wantErr: nil,
		},
		{
			name: "invalid chunk ID (negative)",
			chunk: ChunkInsight{
				ChunkID:    -1,
				SourceFile: "test.md",
				Summary:    "Summary",
			},
			wantErr: ErrInvalidChunkID,
		},
		{
			name: "missing source file",
			chunk: ChunkInsight{
				ChunkID:    1,
				SourceFile: "",
				Summary:    "Summary",
			},
			wantErr: ErrMissingSourceFile,
		},
		{
			name: "whitespace-only source file",
			chunk: ChunkInsight{
				ChunkID:    1,
				SourceFile: "   ",
				Summary:    "Summary",
			},
			wantErr: ErrMissingSourceFile,
		},
		{
			name: "missing summary",
			chunk: ChunkInsight{
				ChunkID:    1,
				SourceFile: "test.md",
				Summary:    "",
			},
			wantErr: ErrMissingSummary,
		},
		{
			name: "whitespace-only summary",
			chunk: ChunkInsight{
				ChunkID:    1,
				SourceFile: "test.md",
				Summary:    "   ",
			},
			wantErr: ErrMissingSummary,
		},
		{
			name: "invalid importance score (negative)",
			chunk: ChunkInsight{
				ChunkID:         1,
				SourceFile:      "test.md",
				Summary:         "Summary",
				ImportanceScore: -0.1,
			},
			wantErr: ErrInvalidImportanceScore,
		},
		{
			name: "invalid importance score (too high)",
			chunk: ChunkInsight{
				ChunkID:         1,
				SourceFile:      "test.md",
				Summary:         "Summary",
				ImportanceScore: 1.1,
			},
			wantErr: ErrInvalidImportanceScore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.chunk.Validate()

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected error %v, got %v", tt.wantErr, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestChunkInsight_CalculateImportanceScore(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		chunk     ChunkInsight
		wantScore float64
		wantRange [2]float64 // min, max for approximate comparisons
	}{
		{
			name: "chunk with no content",
			chunk: ChunkInsight{
				ChunkID:    1,
				SourceFile: "test.md",
				Summary:    "Summary",
			},
			wantRange: [2]float64{0.0, 0.1},
		},
		{
			name: "chunk with many keywords",
			chunk: ChunkInsight{
				ChunkID:    1,
				SourceFile: "test.md",
				Summary:    "Summary",
				Keywords:   []string{"k1", "k2", "k3", "k4", "k5", "k6", "k7", "k8", "k9", "k10"},
			},
			wantRange: [2]float64{0.35, 0.45},
		},
		{
			name: "chunk with many bullet points",
			chunk: ChunkInsight{
				ChunkID:      1,
				SourceFile:   "test.md",
				Summary:      "Summary",
				BulletPoints: []string{"b1", "b2", "b3", "b4", "b5", "b6", "b7", "b8", "b9", "b10"},
			},
			wantRange: [2]float64{0.35, 0.45},
		},
		{
			name: "chunk with long summary",
			chunk: ChunkInsight{
				ChunkID:    1,
				SourceFile: "test.md",
				Summary:    string(make([]byte, 2000)), // Very long summary
			},
			wantRange: [2]float64{0.15, 0.25},
		},
		{
			name: "chunk with everything",
			chunk: ChunkInsight{
				ChunkID:      1,
				SourceFile:   "test.md",
				Summary:      string(make([]byte, 2000)),
				BulletPoints: []string{"b1", "b2", "b3", "b4", "b5", "b6", "b7", "b8", "b9", "b10"},
				Keywords:     []string{"k1", "k2", "k3", "k4", "k5", "k6", "k7", "k8", "k9", "k10"},
			},
			wantScore: 1.0, // Capped at 1.0
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			score := tt.chunk.CalculateImportanceScore()

			if tt.wantScore > 0 {
				assert.Equal(t, tt.wantScore, score)
			} else {
				assert.GreaterOrEqual(t, score, tt.wantRange[0])
				assert.LessOrEqual(t, score, tt.wantRange[1])
			}

			// Verify the score was stored in the struct
			assert.Equal(t, score, tt.chunk.ImportanceScore)
		})
	}
}

func TestChunkInsight_MarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chunk   ChunkInsight
		want    map[string]interface{}
		wantErr bool
	}{
		{
			name: "marshal with timestamp",
			chunk: ChunkInsight{
				ChunkID:      1,
				SourceFile:   "test.md",
				SourcePath:   "/path/test.md",
				Summary:      "Summary",
				BulletPoints: []string{"point1", "point2"},
				Keywords:     []string{"keyword1", "keyword2"},
				RawContent:   "raw",
				ModifiedAt:   time.Date(2025, 11, 13, 12, 0, 0, 0, time.UTC),
			},
			want: map[string]interface{}{
				"chunkId":      float64(1),
				"sourceFile":   "test.md",
				"sourcePath":   "/path/test.md",
				"summary":      "Summary",
				"bulletPoints": []interface{}{"point1", "point2"},
				"keywords":     []interface{}{"keyword1", "keyword2"},
				"rawContent":   "raw",
				"modifiedAt":   "2025-11-13T12:00:00Z",
			},
		},
		{
			name: "marshal without timestamp",
			chunk: ChunkInsight{
				ChunkID:    1,
				SourceFile: "test.md",
				Summary:    "Summary",
			},
			want: map[string]interface{}{
				"chunkId":      float64(1),
				"sourceFile":   "test.md",
				"summary":      "Summary",
				"bulletPoints": nil,
				"keywords":     nil,
				"rawContent":   "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			data, err := json.Marshal(&tt.chunk)
			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)

			var got map[string]interface{}
			err = json.Unmarshal(data, &got)
			require.NoError(t, err)

			for key, expectedVal := range tt.want {
				actualVal, exists := got[key]
				assert.True(t, exists, "key %s should exist", key)
				assert.Equal(t, expectedVal, actualVal, "key %s should match", key)
			}
		})
	}
}

func TestChunkInsight_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    ChunkInsight
		wantErr bool
	}{
		{
			name: "unmarshal with all fields",
			input: `{
				"chunkId": 1,
				"sourceFile": "test.md",
				"sourcePath": "/path/test.md",
				"summary": "Summary",
				"bulletPoints": ["point1", "point2"],
				"keywords": ["keyword1", "keyword2"],
				"rawContent": "raw",
				"modifiedAt": "2025-11-13T12:00:00Z",
				"importanceScore": 0.75
			}`,
			want: ChunkInsight{
				ChunkID:         1,
				SourceFile:      "test.md",
				SourcePath:      "/path/test.md",
				Summary:         "Summary",
				BulletPoints:    []string{"point1", "point2"},
				Keywords:        []string{"keyword1", "keyword2"},
				RawContent:      "raw",
				ModifiedAt:      time.Date(2025, 11, 13, 12, 0, 0, 0, time.UTC),
				ImportanceScore: 0.75,
			},
		},
		{
			name: "unmarshal without optional fields",
			input: `{
				"chunkId": 2,
				"sourceFile": "test2.md",
				"summary": "Summary 2",
				"bulletPoints": [],
				"keywords": [],
				"rawContent": ""
			}`,
			want: ChunkInsight{
				ChunkID:      2,
				SourceFile:   "test2.md",
				Summary:      "Summary 2",
				BulletPoints: []string{},
				Keywords:     []string{},
				RawContent:   "",
			},
		},
		{
			name:    "unmarshal invalid JSON",
			input:   `{invalid json}`,
			wantErr: true,
		},
		{
			name: "unmarshal invalid timestamp",
			input: `{
				"chunkId": 1,
				"sourceFile": "test.md",
				"summary": "Summary",
				"bulletPoints": [],
				"keywords": [],
				"rawContent": "",
				"modifiedAt": "invalid-timestamp"
			}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got ChunkInsight
			err := json.Unmarshal([]byte(tt.input), &got)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want.ChunkID, got.ChunkID)
			assert.Equal(t, tt.want.SourceFile, got.SourceFile)
			assert.Equal(t, tt.want.SourcePath, got.SourcePath)
			assert.Equal(t, tt.want.Summary, got.Summary)
			assert.Equal(t, tt.want.BulletPoints, got.BulletPoints)
			assert.Equal(t, tt.want.Keywords, got.Keywords)
			assert.Equal(t, tt.want.RawContent, got.RawContent)
			assert.Equal(t, tt.want.ImportanceScore, got.ImportanceScore)

			if !tt.want.ModifiedAt.IsZero() {
				assert.True(t, tt.want.ModifiedAt.Equal(got.ModifiedAt))
			}
		})
	}
}

func TestChunkInsight_HasKeyword(t *testing.T) {
	t.Parallel()

	chunk := ChunkInsight{
		ChunkID:    1,
		SourceFile: "test.md",
		Summary:    "Summary",
		Keywords:   []string{"GoLang", "Testing", "Domain"},
	}

	tests := []struct {
		name    string
		keyword string
		want    bool
	}{
		{"exact match", "GoLang", true},
		{"case insensitive", "golang", true},
		{"uppercase", "GOLANG", true},
		{"with spaces", " GoLang ", true},
		{"not present", "Python", false},
		{"partial match", "Go", false},
		{"empty keyword", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := chunk.HasKeyword(tt.keyword)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestChunkInsight_KeywordSet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		keywords []string
		wantSize int
		wantKeys []string
	}{
		{
			name:     "unique keywords",
			keywords: []string{"go", "testing", "domain"},
			wantSize: 3,
			wantKeys: []string{"go", "testing", "domain"},
		},
		{
			name:     "duplicate keywords (different case)",
			keywords: []string{"Go", "go", "GO", "Testing"},
			wantSize: 2,
			wantKeys: []string{"go", "testing"},
		},
		{
			name:     "keywords with spaces",
			keywords: []string{" go ", "testing  ", "  domain"},
			wantSize: 3,
			wantKeys: []string{"go", "testing", "domain"},
		},
		{
			name:     "empty keywords",
			keywords: []string{"", "  ", "go"},
			wantSize: 1,
			wantKeys: []string{"go"},
		},
		{
			name:     "no keywords",
			keywords: []string{},
			wantSize: 0,
			wantKeys: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			chunk := ChunkInsight{
				ChunkID:    1,
				SourceFile: "test.md",
				Summary:    "Summary",
				Keywords:   tt.keywords,
			}

			got := chunk.KeywordSet()

			assert.Equal(t, tt.wantSize, len(got))

			for _, key := range tt.wantKeys {
				_, exists := got[key]
				assert.True(t, exists, "keyword %s should exist in set", key)
			}
		})
	}
}

func TestChunkInsight_RoundTrip(t *testing.T) {
	t.Parallel()

	original := ChunkInsight{
		ChunkID:         42,
		SourceFile:      "example.md",
		SourcePath:      "/repo/docs/example.md",
		Summary:         "Comprehensive test of round-trip serialization",
		BulletPoints:    []string{"Point A", "Point B", "Point C"},
		Keywords:        []string{"serialization", "testing", "json"},
		RawContent:      "This is the raw content of the chunk",
		ModifiedAt:      time.Date(2025, 11, 13, 14, 30, 45, 0, time.UTC),
		ImportanceScore: 0.85,
	}

	// Marshal to JSON
	data, err := json.Marshal(&original)
	require.NoError(t, err)

	// Unmarshal back
	var decoded ChunkInsight
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	// Verify all fields match
	assert.Equal(t, original.ChunkID, decoded.ChunkID)
	assert.Equal(t, original.SourceFile, decoded.SourceFile)
	assert.Equal(t, original.SourcePath, decoded.SourcePath)
	assert.Equal(t, original.Summary, decoded.Summary)
	assert.Equal(t, original.BulletPoints, decoded.BulletPoints)
	assert.Equal(t, original.Keywords, decoded.Keywords)
	assert.Equal(t, original.RawContent, decoded.RawContent)
	assert.Equal(t, original.ImportanceScore, decoded.ImportanceScore)
	assert.True(t, original.ModifiedAt.Equal(decoded.ModifiedAt))
}
