package domain

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryDefinition_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cat     CategoryDefinition
		wantErr error
	}{
		{
			name: "valid category with all fields",
			cat: CategoryDefinition{
				ID:                 "error-handling",
				Title:              "Error Handling",
				Description:        "Best practices for error handling",
				Group:              "core",
				KeyConcepts:        []string{"errors", "recovery", "logging"},
				InsightIDs:         []int{1, 2, 3},
				RelatedCategories:  []string{"logging", "resilience"},
				RecommendedGlobs:   []string{"**/*.go", "internal/**"},
			},
			wantErr: nil,
		},
		{
			name: "valid category with minimal fields",
			cat: CategoryDefinition{
				ID:          "testing",
				Title:       "Testing",
				Description: "Testing practices",
				Group:       "quality",
			},
			wantErr: nil,
		},
		{
			name: "empty ID",
			cat: CategoryDefinition{
				Title:       "Test",
				Description: "Description",
				Group:       "group",
			},
			wantErr: ErrValidation,
		},
		{
			name: "invalid ID with uppercase",
			cat: CategoryDefinition{
				ID:          "Error-Handling",
				Title:       "Error Handling",
				Description: "Description",
				Group:       "core",
			},
			wantErr: ErrValidation,
		},
		{
			name: "invalid ID with spaces",
			cat: CategoryDefinition{
				ID:          "error handling",
				Title:       "Error Handling",
				Description: "Description",
				Group:       "core",
			},
			wantErr: ErrValidation,
		},
		{
			name: "invalid ID with special chars",
			cat: CategoryDefinition{
				ID:          "error_handling",
				Title:       "Error Handling",
				Description: "Description",
				Group:       "core",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty title",
			cat: CategoryDefinition{
				ID:          "test",
				Description: "Description",
				Group:       "group",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty description",
			cat: CategoryDefinition{
				ID:    "test",
				Title: "Test",
				Group: "group",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty group",
			cat: CategoryDefinition{
				ID:          "test",
				Title:       "Test",
				Description: "Description",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty key concept",
			cat: CategoryDefinition{
				ID:          "test",
				Title:       "Test",
				Description: "Description",
				Group:       "group",
				KeyConcepts: []string{"valid", "", "another"},
			},
			wantErr: ErrValidation,
		},
		{
			name: "negative insight ID",
			cat: CategoryDefinition{
				ID:          "test",
				Title:       "Test",
				Description: "Description",
				Group:       "group",
				InsightIDs:  []int{1, -1, 3},
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty related category",
			cat: CategoryDefinition{
				ID:                "test",
				Title:             "Test",
				Description:       "Description",
				Group:             "group",
				RelatedCategories: []string{"valid", ""},
			},
			wantErr: ErrValidation,
		},
		{
			name: "invalid related category ID",
			cat: CategoryDefinition{
				ID:                "test",
				Title:             "Test",
				Description:       "Description",
				Group:             "group",
				RelatedCategories: []string{"Invalid_ID"},
			},
			wantErr: ErrValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.cat.Validate()

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "error should be of type %v, got %v", tt.wantErr, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestCategoryDefinition_JSON(t *testing.T) {
	t.Parallel()

	cat := CategoryDefinition{
		ID:                 "error-handling",
		Title:              "Error Handling",
		Description:        "Best practices for error handling in Go",
		Group:              "core",
		KeyConcepts:        []string{"errors", "recovery", "logging"},
		InsightIDs:         []int{1, 2, 3},
		RelatedCategories:  []string{"logging", "resilience"},
		RecommendedGlobs:   []string{"**/*.go"},
	}

	// Marshal to JSON
	data, err := json.Marshal(cat)
	require.NoError(t, err)

	// Unmarshal back
	var decoded CategoryDefinition
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	// Verify all fields
	assert.Equal(t, cat.ID, decoded.ID)
	assert.Equal(t, cat.Title, decoded.Title)
	assert.Equal(t, cat.Description, decoded.Description)
	assert.Equal(t, cat.Group, decoded.Group)
	assert.Equal(t, cat.KeyConcepts, decoded.KeyConcepts)
	assert.Equal(t, cat.InsightIDs, decoded.InsightIDs)
	assert.Equal(t, cat.RelatedCategories, decoded.RelatedCategories)
	assert.Equal(t, cat.RecommendedGlobs, decoded.RecommendedGlobs)
}

func TestCategoryManifestEntry_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		entry   CategoryManifestEntry
		wantErr error
	}{
		{
			name: "valid entry",
			entry: CategoryManifestEntry{
				ID:                "error-handling",
				Title:             "Error Handling",
				Description:       "Best practices",
				Group:             "core",
				KeyConcepts:       []string{"errors"},
				RelatedCategories: []string{"logging"},
				RecommendedGlobs:  []string{"**/*.go"},
				RulePath:          "/path/to/rule.mdc",
			},
			wantErr: nil,
		},
		{
			name: "empty ID",
			entry: CategoryManifestEntry{
				Title:       "Test",
				Description: "Description",
				Group:       "group",
				RulePath:    "/path",
			},
			wantErr: ErrValidation,
		},
		{
			name: "invalid ID",
			entry: CategoryManifestEntry{
				ID:          "Invalid_ID",
				Title:       "Test",
				Description: "Description",
				Group:       "group",
				RulePath:    "/path",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty title",
			entry: CategoryManifestEntry{
				ID:          "test",
				Description: "Description",
				Group:       "group",
				RulePath:    "/path",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty description",
			entry: CategoryManifestEntry{
				ID:       "test",
				Title:    "Test",
				Group:    "group",
				RulePath: "/path",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty group",
			entry: CategoryManifestEntry{
				ID:          "test",
				Title:       "Test",
				Description: "Description",
				RulePath:    "/path",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty rule path",
			entry: CategoryManifestEntry{
				ID:          "test",
				Title:       "Test",
				Description: "Description",
				Group:       "group",
			},
			wantErr: ErrValidation,
		},
		{
			name: "invalid related category",
			entry: CategoryManifestEntry{
				ID:                "test",
				Title:             "Test",
				Description:       "Description",
				Group:             "group",
				RulePath:          "/path",
				RelatedCategories: []string{"Invalid_Cat"},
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

func TestCategoryManifestEntry_FromDefinition(t *testing.T) {
	t.Parallel()

	def := &CategoryDefinition{
		ID:                 "error-handling",
		Title:              "Error Handling",
		Description:        "Best practices for error handling",
		Group:              "core",
		KeyConcepts:        []string{"errors", "recovery"},
		InsightIDs:         []int{1, 2, 3},
		RelatedCategories:  []string{"logging"},
		RecommendedGlobs:   []string{"**/*.go"},
	}

	var entry CategoryManifestEntry
	entry.FromDefinition(def, "/path/to/error-handling.rules.mdc")

	assert.Equal(t, def.ID, entry.ID)
	assert.Equal(t, def.Title, entry.Title)
	assert.Equal(t, def.Description, entry.Description)
	assert.Equal(t, def.Group, entry.Group)
	assert.Equal(t, def.KeyConcepts, entry.KeyConcepts)
	assert.Equal(t, def.RelatedCategories, entry.RelatedCategories)
	assert.Equal(t, def.RecommendedGlobs, entry.RecommendedGlobs)
	assert.Equal(t, "/path/to/error-handling.rules.mdc", entry.RulePath)

	// CategoryManifestEntry doesn't have InsightIDs field, which is correct
	// (InsightIDs are only in CategoryDefinition, not in the manifest)
}

func TestCategoryManifest_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		manifest CategoryManifest
		wantErr  error
	}{
		{
			name: "valid manifest",
			manifest: CategoryManifest{
				GeneratedAt: time.Now(),
				Categories: []CategoryManifestEntry{
					{
						ID:          "error-handling",
						Title:       "Error Handling",
						Description: "Best practices",
						Group:       "core",
						RulePath:    "/path/to/rule1.mdc",
					},
					{
						ID:          "testing",
						Title:       "Testing",
						Description: "Testing practices",
						Group:       "quality",
						RulePath:    "/path/to/rule2.mdc",
					},
				},
			},
			wantErr: nil,
		},
		{
			name: "empty categories",
			manifest: CategoryManifest{
				Categories: []CategoryManifestEntry{},
			},
			wantErr: ErrValidation,
		},
		{
			name: "nil categories",
			manifest: CategoryManifest{
				Categories: nil,
			},
			wantErr: ErrValidation,
		},
		{
			name: "duplicate category ID",
			manifest: CategoryManifest{
				Categories: []CategoryManifestEntry{
					{
						ID:          "test",
						Title:       "Test 1",
						Description: "Description",
						Group:       "group",
						RulePath:    "/path1",
					},
					{
						ID:          "test",
						Title:       "Test 2",
						Description: "Description",
						Group:       "group",
						RulePath:    "/path2",
					},
				},
			},
			wantErr: ErrValidation,
		},
		{
			name: "invalid category entry",
			manifest: CategoryManifest{
				Categories: []CategoryManifestEntry{
					{
						ID:          "valid",
						Title:       "Valid",
						Description: "Description",
						Group:       "group",
						RulePath:    "/path",
					},
					{
						ID:          "invalid",
						Title:       "", // Empty title
						Description: "Description",
						Group:       "group",
						RulePath:    "/path",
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

func TestCategoryManifest_JSON_WithTimestamp(t *testing.T) {
	t.Parallel()

	now := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	manifest := CategoryManifest{
		GeneratedAt: now,
		Categories: []CategoryManifestEntry{
			{
				ID:          "error-handling",
				Title:       "Error Handling",
				Description: "Best practices",
				Group:       "core",
				RulePath:    "/path/to/rule.mdc",
			},
		},
	}

	// Marshal to JSON
	data, err := json.Marshal(manifest)
	require.NoError(t, err)

	// Verify ISO 8601 format with milliseconds
	assert.Contains(t, string(data), "2024-01-15T10:30:00.000Z")

	// Unmarshal back
	var decoded CategoryManifest
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	// Verify timestamp is preserved
	assert.True(t, now.Equal(decoded.GeneratedAt), "timestamps should be equal")
	assert.Equal(t, len(manifest.Categories), len(decoded.Categories))
}

func TestCategoryManifest_JSON_WithoutTimestamp(t *testing.T) {
	t.Parallel()

	manifest := CategoryManifest{
		Categories: []CategoryManifestEntry{
			{
				ID:          "testing",
				Title:       "Testing",
				Description: "Testing practices",
				Group:       "quality",
				RulePath:    "/path/to/rule.mdc",
			},
		},
	}

	// Marshal to JSON
	data, err := json.Marshal(manifest)
	require.NoError(t, err)

	// Verify no generatedAt field when zero
	var raw map[string]interface{}
	err = json.Unmarshal(data, &raw)
	require.NoError(t, err)

	_, hasGeneratedAt := raw["generatedAt"]
	assert.False(t, hasGeneratedAt, "generatedAt should be omitted when zero")

	// Unmarshal back
	var decoded CategoryManifest
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.True(t, decoded.GeneratedAt.IsZero())
}

func TestCategoryManifest_JSON_InvalidTimestamp(t *testing.T) {
	t.Parallel()

	jsonData := `{
		"generatedAt": "invalid-timestamp",
		"categories": [
			{
				"id": "test",
				"title": "Test",
				"description": "Description",
				"group": "group",
				"keyConcepts": [],
				"relatedCategories": [],
				"recommendedGlobs": [],
				"rulePath": "/path"
			}
		]
	}`

	var manifest CategoryManifest
	err := json.Unmarshal([]byte(jsonData), &manifest)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid generatedAt timestamp")
}

func TestCategorizedRule_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		rule    CategorizedRule
		wantErr error
	}{
		{
			name: "valid rule",
			rule: CategorizedRule{
				CategoryDefinition: CategoryDefinition{
					ID:          "error-handling",
					Title:       "Error Handling",
					Description: "Best practices",
					Group:       "core",
				},
				RuleContent: "# Error Handling\n\nAlways handle errors explicitly.",
				RulePath:    "/path/to/error-handling.rules.mdc",
			},
			wantErr: nil,
		},
		{
			name: "invalid category definition",
			rule: CategorizedRule{
				CategoryDefinition: CategoryDefinition{
					ID:          "", // Invalid
					Title:       "Test",
					Description: "Description",
					Group:       "group",
				},
				RuleContent: "Content",
				RulePath:    "/path",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty rule content",
			rule: CategorizedRule{
				CategoryDefinition: CategoryDefinition{
					ID:          "test",
					Title:       "Test",
					Description: "Description",
					Group:       "group",
				},
				RuleContent: "",
				RulePath:    "/path",
			},
			wantErr: ErrValidation,
		},
		{
			name: "whitespace only rule content",
			rule: CategorizedRule{
				CategoryDefinition: CategoryDefinition{
					ID:          "test",
					Title:       "Test",
					Description: "Description",
					Group:       "group",
				},
				RuleContent: "   \n\t  ",
				RulePath:    "/path",
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty rule path",
			rule: CategorizedRule{
				CategoryDefinition: CategoryDefinition{
					ID:          "test",
					Title:       "Test",
					Description: "Description",
					Group:       "group",
				},
				RuleContent: "Content",
				RulePath:    "",
			},
			wantErr: ErrValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.rule.Validate()

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr))
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestCategorizedRule_JSON(t *testing.T) {
	t.Parallel()

	rule := CategorizedRule{
		CategoryDefinition: CategoryDefinition{
			ID:               "error-handling",
			Title:            "Error Handling",
			Description:      "Best practices for error handling",
			Group:            "core",
			KeyConcepts:      []string{"errors", "recovery"},
			InsightIDs:       []int{1, 2, 3},
			RelatedCategories: []string{"logging"},
			RecommendedGlobs: []string{"**/*.go"},
		},
		RuleContent: "# Error Handling\n\nAlways wrap errors with context.",
		RulePath:    "/path/to/error-handling.rules.mdc",
	}

	// Marshal to JSON
	data, err := json.Marshal(rule)
	require.NoError(t, err)

	// Unmarshal back
	var decoded CategorizedRule
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	// Verify all fields
	assert.Equal(t, rule.ID, decoded.ID)
	assert.Equal(t, rule.Title, decoded.Title)
	assert.Equal(t, rule.Description, decoded.Description)
	assert.Equal(t, rule.Group, decoded.Group)
	assert.Equal(t, rule.RuleContent, decoded.RuleContent)
	assert.Equal(t, rule.RulePath, decoded.RulePath)
}

func TestIsValidCategoryID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		id    string
		valid bool
	}{
		{"lowercase letters", "errorhandling", true},
		{"lowercase with hyphens", "error-handling", true},
		{"with numbers", "error-handling-101", true},
		{"starts with number", "101-errors", true},
		{"uppercase letter", "Error-Handling", false},
		{"underscore", "error_handling", false},
		{"space", "error handling", false},
		{"special char", "error@handling", false},
		{"dot", "error.handling", false},
		{"empty string", "", false},
		{"hyphen only", "-", true},
		{"number only", "123", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := isValidCategoryID(tt.id)
			assert.Equal(t, tt.valid, result, "isValidCategoryID(%q) = %v, want %v", tt.id, result, tt.valid)
		})
	}
}
