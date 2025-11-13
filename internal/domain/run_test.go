package domain

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunPaths_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		paths   RunPaths
		wantErr error
	}{
		{
			name: "valid paths",
			paths: RunPaths{
				RunID:          "run-20251113-143000",
				BaseRunDir:     "/path/to/run-20251113-143000",
				AggregationDir: "/path/to/run-20251113-143000/aggregation",
				CategorizedDir: "/path/to/run-20251113-143000/categorized",
				ManifestsDir:   "/path/to/run-20251113-143000/manifests",
				CharterDir:     "/path/to/run-20251113-143000/charter",
				PromptedDir:    "/path/to/run-20251113-143000/prompted",
			},
			wantErr: nil,
		},
		{
			name: "empty run ID",
			paths: RunPaths{
				BaseRunDir:     "/path",
				AggregationDir: "/path/aggregation",
				CategorizedDir: "/path/categorized",
				ManifestsDir:   "/path/manifests",
				CharterDir:     "/path/charter",
				PromptedDir:    "/path/prompted",
			},
			wantErr: ErrInvalidRunID,
		},
		{
			name: "invalid run ID format",
			paths: RunPaths{
				RunID:          "invalid-format",
				BaseRunDir:     "/path",
				AggregationDir: "/path/aggregation",
				CategorizedDir: "/path/categorized",
				ManifestsDir:   "/path/manifests",
				CharterDir:     "/path/charter",
				PromptedDir:    "/path/prompted",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty base run dir",
			paths: RunPaths{
				RunID:          "run-20251113-143000",
				AggregationDir: "/path/aggregation",
				CategorizedDir: "/path/categorized",
				ManifestsDir:   "/path/manifests",
				CharterDir:     "/path/charter",
				PromptedDir:    "/path/prompted",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty aggregation dir",
			paths: RunPaths{
				RunID:          "run-20251113-143000",
				BaseRunDir:     "/path",
				CategorizedDir: "/path/categorized",
				ManifestsDir:   "/path/manifests",
				CharterDir:     "/path/charter",
				PromptedDir:    "/path/prompted",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty categorized dir",
			paths: RunPaths{
				RunID:          "run-20251113-143000",
				BaseRunDir:     "/path",
				AggregationDir: "/path/aggregation",
				ManifestsDir:   "/path/manifests",
				CharterDir:     "/path/charter",
				PromptedDir:    "/path/prompted",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty manifests dir",
			paths: RunPaths{
				RunID:          "run-20251113-143000",
				BaseRunDir:     "/path",
				AggregationDir: "/path/aggregation",
				CategorizedDir: "/path/categorized",
				CharterDir:     "/path/charter",
				PromptedDir:    "/path/prompted",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty charter dir",
			paths: RunPaths{
				RunID:          "run-20251113-143000",
				BaseRunDir:     "/path",
				AggregationDir: "/path/aggregation",
				CategorizedDir: "/path/categorized",
				ManifestsDir:   "/path/manifests",
				PromptedDir:    "/path/prompted",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty prompted dir",
			paths: RunPaths{
				RunID:          "run-20251113-143000",
				BaseRunDir:     "/path",
				AggregationDir: "/path/aggregation",
				CategorizedDir: "/path/categorized",
				ManifestsDir:   "/path/manifests",
				CharterDir:     "/path/charter",
			},
			wantErr: ErrValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.paths.Validate()

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr))
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestRunPaths_JSON(t *testing.T) {
	t.Parallel()

	paths := RunPaths{
		RunID:          "run-20251113-143000",
		BaseRunDir:     "/output/run-20251113-143000",
		AggregationDir: "/output/run-20251113-143000/aggregation",
		CategorizedDir: "/output/run-20251113-143000/categorized",
		ManifestsDir:   "/output/run-20251113-143000/manifests",
		CharterDir:     "/output/run-20251113-143000/charter",
		PromptedDir:    "/output/run-20251113-143000/prompted",
	}

	// Marshal to JSON
	data, err := json.Marshal(paths)
	require.NoError(t, err)

	// Unmarshal back
	var decoded RunPaths
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, paths.RunID, decoded.RunID)
	assert.Equal(t, paths.BaseRunDir, decoded.BaseRunDir)
	assert.Equal(t, paths.AggregationDir, decoded.AggregationDir)
	assert.Equal(t, paths.CategorizedDir, decoded.CategorizedDir)
	assert.Equal(t, paths.ManifestsDir, decoded.ManifestsDir)
	assert.Equal(t, paths.CharterDir, decoded.CharterDir)
	assert.Equal(t, paths.PromptedDir, decoded.PromptedDir)
}

func TestPromptedRuleSummary_JSON(t *testing.T) {
	t.Parallel()

	now := time.Date(2025, 11, 13, 14, 30, 0, 0, time.UTC)

	summary := PromptedRuleSummary{
		RuleID:      "prompted-rule-1",
		GeneratedAt: now,
		CategoryID:  "error-handling",
		TargetPath:  "/path/to/rule.mdc",
		Provider:    "claude-opus-4",
		TokensUsed:  1500,
	}

	// Marshal to JSON
	data, err := json.Marshal(summary)
	require.NoError(t, err)

	// Verify ISO 8601 format with milliseconds
	assert.Contains(t, string(data), "2025-11-13T14:30:00.000Z")

	// Unmarshal back
	var decoded PromptedRuleSummary
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, summary.RuleID, decoded.RuleID)
	assert.True(t, now.Equal(decoded.GeneratedAt))
	assert.Equal(t, summary.CategoryID, decoded.CategoryID)
	assert.Equal(t, summary.TargetPath, decoded.TargetPath)
	assert.Equal(t, summary.Provider, decoded.Provider)
	assert.Equal(t, summary.TokensUsed, decoded.TokensUsed)
}

func TestRunManifestEntry_Validate(t *testing.T) {
	t.Parallel()

	now := time.Now()

	tests := []struct {
		name    string
		entry   RunManifestEntry
		wantErr error
	}{
		{
			name: "valid entry with all fields",
			entry: RunManifestEntry{
				RunID:              "run-20251113-143000",
				CreatedAt:          now,
				ChunkCount:         15,
				CategoriesCount:    8,
				RawSourceCount:     120,
				CriticalCount:      5,
				ConflictCount:      2,
				ReviewStatus:       "pending",
				Notes:              []string{"note 1", "note 2"},
				OutputDir:          "run-20251113-143000",
				AggregationEnabled: true,
				Options: map[string]interface{}{
					"provider":       "claude-opus-4",
					"synthesisLevel": 8,
				},
				CharterGenerated: true,
				CharterPath:      "/path/to/charter.mdc",
				CharterProvider:  "claude-opus-4",
				CharterUpdatedAt: now,
				LastInstalledAt:  now,
			},
			wantErr: nil,
		},
		{
			name: "valid entry with minimal fields",
			entry: RunManifestEntry{
				RunID:              "run-20251113-143000",
				CreatedAt:          now,
				ChunkCount:         5,
				CategoriesCount:    3,
				OutputDir:          "run-20251113-143000",
				AggregationEnabled: false,
				Options:            map[string]interface{}{},
			},
			wantErr: nil,
		},
		{
			name: "empty run ID",
			entry: RunManifestEntry{
				CreatedAt:          now,
				ChunkCount:         5,
				CategoriesCount:    3,
				OutputDir:          "output",
				AggregationEnabled: false,
				Options:            map[string]interface{}{},
			},
			wantErr: ErrInvalidRunID,
		},
		{
			name: "invalid run ID format",
			entry: RunManifestEntry{
				RunID:              "invalid-id",
				CreatedAt:          now,
				ChunkCount:         5,
				CategoriesCount:    3,
				OutputDir:          "output",
				AggregationEnabled: false,
				Options:            map[string]interface{}{},
			},
			wantErr: ErrValidation,
		},
		{
			name: "zero created at",
			entry: RunManifestEntry{
				RunID:              "run-20251113-143000",
				ChunkCount:         5,
				CategoriesCount:    3,
				OutputDir:          "output",
				AggregationEnabled: false,
				Options:            map[string]interface{}{},
			},
			wantErr: ErrValidation,
		},
		{
			name: "negative chunk count",
			entry: RunManifestEntry{
				RunID:              "run-20251113-143000",
				CreatedAt:          now,
				ChunkCount:         -1,
				CategoriesCount:    3,
				OutputDir:          "output",
				AggregationEnabled: false,
				Options:            map[string]interface{}{},
			},
			wantErr: ErrValidation,
		},
		{
			name: "negative categories count",
			entry: RunManifestEntry{
				RunID:              "run-20251113-143000",
				CreatedAt:          now,
				ChunkCount:         5,
				CategoriesCount:    -1,
				OutputDir:          "output",
				AggregationEnabled: false,
				Options:            map[string]interface{}{},
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty output dir",
			entry: RunManifestEntry{
				RunID:              "run-20251113-143000",
				CreatedAt:          now,
				ChunkCount:         5,
				CategoriesCount:    3,
				AggregationEnabled: false,
				Options:            map[string]interface{}{},
			},
			wantErr: ErrMissingOutputDir,
		},
		{
			name: "invalid review status",
			entry: RunManifestEntry{
				RunID:              "run-20251113-143000",
				CreatedAt:          now,
				ChunkCount:         5,
				CategoriesCount:    3,
				ReviewStatus:       "invalid",
				OutputDir:          "output",
				AggregationEnabled: false,
				Options:            map[string]interface{}{},
			},
			wantErr: ErrInvalidRunStatus,
		},
		{
			name: "nil options map",
			entry: RunManifestEntry{
				RunID:              "run-20251113-143000",
				CreatedAt:          now,
				ChunkCount:         5,
				CategoriesCount:    3,
				OutputDir:          "output",
				AggregationEnabled: false,
				Options:            nil,
			},
			wantErr: ErrValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.entry.Validate()

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr))
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestRunManifestEntry_JSON_WithAllFields(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2025, 11, 13, 14, 30, 0, 0, time.UTC)
	updatedAt := time.Date(2025, 11, 13, 15, 0, 0, 0, time.UTC)
	installedAt := time.Date(2025, 11, 13, 16, 0, 0, 0, time.UTC)

	entry := RunManifestEntry{
		RunID:              "run-20251113-143000",
		CreatedAt:          createdAt,
		ChunkCount:         15,
		CategoriesCount:    8,
		RawSourceCount:     120,
		CriticalCount:      5,
		ConflictCount:      2,
		ReviewStatus:       "pending",
		Notes:              []string{"Initial run", "Needs review"},
		OutputDir:          "run-20251113-143000",
		AggregationEnabled: true,
		Options: map[string]interface{}{
			"provider":       "claude-opus-4",
			"synthesisLevel": float64(8),
		},
		CharterGenerated: true,
		CharterPath:      "/path/to/charter.mdc",
		CharterProvider:  "claude-opus-4",
		CharterUpdatedAt: updatedAt,
		LastInstalledAt:  installedAt,
		PromptedRules: []PromptedRuleSummary{
			{
				RuleID:      "rule-1",
				GeneratedAt: createdAt,
				CategoryID:  "error-handling",
				TargetPath:  "/path/to/rule.mdc",
				Provider:    "claude-opus-4",
				TokensUsed:  1500,
			},
		},
	}

	// Marshal to JSON
	data, err := json.Marshal(entry)
	require.NoError(t, err)

	// Verify ISO 8601 format with milliseconds and Z
	jsonStr := string(data)
	assert.Contains(t, jsonStr, "2025-11-13T14:30:00.000Z")
	assert.Contains(t, jsonStr, "2025-11-13T15:00:00.000Z")
	assert.Contains(t, jsonStr, "2025-11-13T16:00:00.000Z")

	// Verify field names are camelCase
	assert.Contains(t, jsonStr, `"runId"`)
	assert.Contains(t, jsonStr, `"createdAt"`)
	assert.Contains(t, jsonStr, `"chunkCount"`)
	assert.Contains(t, jsonStr, `"categoriesCount"`)
	assert.Contains(t, jsonStr, `"outputDir"`)
	assert.Contains(t, jsonStr, `"aggregationEnabled"`)

	// Unmarshal back
	var decoded RunManifestEntry
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	// Verify all fields
	assert.Equal(t, entry.RunID, decoded.RunID)
	assert.True(t, createdAt.Equal(decoded.CreatedAt))
	assert.Equal(t, entry.ChunkCount, decoded.ChunkCount)
	assert.Equal(t, entry.CategoriesCount, decoded.CategoriesCount)
	assert.Equal(t, entry.RawSourceCount, decoded.RawSourceCount)
	assert.Equal(t, entry.OutputDir, decoded.OutputDir)
	assert.Equal(t, entry.AggregationEnabled, decoded.AggregationEnabled)
	assert.True(t, updatedAt.Equal(decoded.CharterUpdatedAt))
	assert.True(t, installedAt.Equal(decoded.LastInstalledAt))
	assert.Equal(t, len(entry.PromptedRules), len(decoded.PromptedRules))
}

func TestRunManifestEntry_JSON_MinimalFields(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2025, 11, 13, 14, 30, 0, 0, time.UTC)

	entry := RunManifestEntry{
		RunID:              "run-20251113-143000",
		CreatedAt:          createdAt,
		ChunkCount:         5,
		CategoriesCount:    3,
		OutputDir:          "run-20251113-143000",
		AggregationEnabled: false,
		Options:            map[string]interface{}{},
	}

	// Marshal to JSON
	data, err := json.Marshal(entry)
	require.NoError(t, err)

	// Verify optional fields are omitted when zero/false/empty
	jsonStr := string(data)

	// These should not appear (omitempty)
	assert.NotContains(t, jsonStr, `"rawSourceCount"`)
	assert.NotContains(t, jsonStr, `"criticalCount"`)
	assert.NotContains(t, jsonStr, `"conflictCount"`)
	assert.NotContains(t, jsonStr, `"reviewStatus"`)
	assert.NotContains(t, jsonStr, `"notes"`)
	assert.NotContains(t, jsonStr, `"charterGenerated"`)
	assert.NotContains(t, jsonStr, `"charterPath"`)
	assert.NotContains(t, jsonStr, `"charterUpdatedAt"`)
	assert.NotContains(t, jsonStr, `"lastInstalledAt"`)
	assert.NotContains(t, jsonStr, `"promptedRules"`)

	// Unmarshal back
	var decoded RunManifestEntry
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, entry.RunID, decoded.RunID)
	assert.True(t, createdAt.Equal(decoded.CreatedAt))
	assert.Equal(t, entry.ChunkCount, decoded.ChunkCount)
}

func TestRunManifestEntry_JSON_InvalidTimestamp(t *testing.T) {
	t.Parallel()

	jsonData := `{
		"runId": "run-20251113-143000",
		"createdAt": "invalid-timestamp",
		"chunkCount": 5,
		"categoriesCount": 3,
		"outputDir": "output",
		"aggregationEnabled": false,
		"options": {}
	}`

	var entry RunManifestEntry
	err := json.Unmarshal([]byte(jsonData), &entry)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid createdAt timestamp")
}

func TestRunManifest_Validate(t *testing.T) {
	t.Parallel()

	now := time.Now()

	tests := []struct {
		name     string
		manifest RunManifest
		wantErr  error
	}{
		{
			name: "valid manifest with multiple runs",
			manifest: RunManifest{
				Runs: []RunManifestEntry{
					{
						RunID:              "run-20251113-143000",
						CreatedAt:          now,
						ChunkCount:         15,
						CategoriesCount:    8,
						OutputDir:          "run-20251113-143000",
						AggregationEnabled: true,
						Options:            map[string]interface{}{},
					},
					{
						RunID:              "run-20251113-150000",
						CreatedAt:          now,
						ChunkCount:         10,
						CategoriesCount:    5,
						OutputDir:          "run-20251113-150000",
						AggregationEnabled: false,
						Options:            map[string]interface{}{},
					},
				},
			},
			wantErr: nil,
		},
		{
			name: "valid manifest with single run",
			manifest: RunManifest{
				Runs: []RunManifestEntry{
					{
						RunID:              "run-20251113-143000",
						CreatedAt:          now,
						ChunkCount:         5,
						CategoriesCount:    3,
						OutputDir:          "output",
						AggregationEnabled: false,
						Options:            map[string]interface{}{},
					},
				},
			},
			wantErr: nil,
		},
		{
			name: "empty runs array",
			manifest: RunManifest{
				Runs: []RunManifestEntry{},
			},
			wantErr: ErrValidation,
		},
		{
			name: "nil runs array",
			manifest: RunManifest{
				Runs: nil,
			},
			wantErr: ErrValidation,
		},
		{
			name: "duplicate run IDs",
			manifest: RunManifest{
				Runs: []RunManifestEntry{
					{
						RunID:              "run-20251113-143000",
						CreatedAt:          now,
						ChunkCount:         5,
						CategoriesCount:    3,
						OutputDir:          "output1",
						AggregationEnabled: false,
						Options:            map[string]interface{}{},
					},
					{
						RunID:              "run-20251113-143000",
						CreatedAt:          now,
						ChunkCount:         10,
						CategoriesCount:    5,
						OutputDir:          "output2",
						AggregationEnabled: false,
						Options:            map[string]interface{}{},
					},
				},
			},
			wantErr: ErrValidation,
		},
		{
			name: "invalid run entry",
			manifest: RunManifest{
				Runs: []RunManifestEntry{
					{
						RunID:              "run-20251113-143000",
						CreatedAt:          now,
						ChunkCount:         5,
						CategoriesCount:    3,
						OutputDir:          "output",
						AggregationEnabled: false,
						Options:            map[string]interface{}{},
					},
					{
						RunID:              "run-20251113-150000",
						CreatedAt:          now,
						ChunkCount:         -1, // Invalid
						CategoriesCount:    5,
						OutputDir:          "output",
						AggregationEnabled: false,
						Options:            map[string]interface{}{},
					},
				},
			},
			wantErr: ErrValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.manifest.Validate()

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr))
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestRunManifest_JSON(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2025, 11, 13, 14, 30, 0, 0, time.UTC)

	manifest := RunManifest{
		Runs: []RunManifestEntry{
			{
				RunID:              "run-20251113-143000",
				CreatedAt:          createdAt,
				ChunkCount:         15,
				CategoriesCount:    8,
				OutputDir:          "run-20251113-143000",
				AggregationEnabled: true,
				Options: map[string]interface{}{
					"provider": "claude-opus-4",
				},
			},
		},
	}

	// Marshal to JSON
	data, err := json.Marshal(manifest)
	require.NoError(t, err)

	// Verify structure
	jsonStr := string(data)
	assert.Contains(t, jsonStr, `"runs"`)
	assert.Contains(t, jsonStr, `"runId"`)

	// Unmarshal back
	var decoded RunManifest
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, len(manifest.Runs), len(decoded.Runs))
	assert.Equal(t, manifest.Runs[0].RunID, decoded.Runs[0].RunID)
}
