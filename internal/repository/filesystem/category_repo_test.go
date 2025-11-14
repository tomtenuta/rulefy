package filesystem

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestCategoryRepository_SaveManifest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		manifest    *domain.CategoryManifest
		wantErr     bool
		errContains string
	}{
		{
			name: "valid manifest with single category",
			manifest: &domain.CategoryManifest{
				GeneratedAt: time.Now(),
				Categories: []domain.CategoryManifestEntry{
					{
						ID:                "api-design",
						Title:             "API Design",
						Description:       "Guidelines for API design",
						Group:             "architecture",
						KeyConcepts:       []string{"REST", "GraphQL"},
						RelatedCategories: []string{"data-modeling"},
						RecommendedGlobs:  []string{"*.api.json"},
						RulePath:          "architecture/api-design.rules.mdc",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "valid manifest with multiple categories",
			manifest: &domain.CategoryManifest{
				GeneratedAt: time.Now(),
				Categories: []domain.CategoryManifestEntry{
					{
						ID:          "security-auth",
						Title:       "Authentication",
						Description: "Auth best practices",
						Group:       "security",
						RulePath:    "security/security-auth.rules.mdc",
					},
					{
						ID:          "security-crypto",
						Title:       "Cryptography",
						Description: "Crypto guidelines",
						Group:       "security",
						RulePath:    "security/security-crypto.rules.mdc",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid manifest - empty categories",
			manifest: &domain.CategoryManifest{
				Categories: []domain.CategoryManifestEntry{},
			},
			wantErr:     true,
			errContains: "manifest must contain at least one category",
		},
		{
			name: "invalid manifest - missing category ID",
			manifest: &domain.CategoryManifest{
				Categories: []domain.CategoryManifestEntry{
					{
						Title:       "Missing ID",
						Description: "Test",
						Group:       "test",
						RulePath:    "test/test.rules.mdc",
					},
				},
			},
			wantErr:     true,
			errContains: "validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewCategoryRepository(fileRepo, logger)

			// Create temp directory
			tmpDir := t.TempDir()
			manifestPath := filepath.Join(tmpDir, "manifest.json")

			// Execute
			err := repo.SaveManifest(ctx, tt.manifest, manifestPath)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)

			// Verify file exists and is valid JSON
			data, err := os.ReadFile(manifestPath)
			require.NoError(t, err)

			var loaded domain.CategoryManifest
			err = json.Unmarshal(data, &loaded)
			require.NoError(t, err)

			// Verify content matches
			assert.Equal(t, len(tt.manifest.Categories), len(loaded.Categories))

			// Verify trailing newline
			assert.True(t, strings.HasSuffix(string(data), "\n"))
		})
	}
}

func TestCategoryRepository_LoadManifest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setup       func(t *testing.T, path string)
		wantEmpty   bool
		wantErr     bool
		errContains string
	}{
		{
			name: "load existing valid manifest",
			setup: func(t *testing.T, path string) {
				manifest := &domain.CategoryManifest{
					GeneratedAt: time.Now(),
					Categories: []domain.CategoryManifestEntry{
						{
							ID:          "test-category",
							Title:       "Test Category",
							Description: "Test description",
							Group:       "test",
							RulePath:    "test/test-category.rules.mdc",
						},
					},
				}

				data, err := json.MarshalIndent(manifest, "", "  ")
				require.NoError(t, err)

				err = os.WriteFile(path, data, 0644)
				require.NoError(t, err)
			},
			wantEmpty: false,
			wantErr:   false,
		},
		{
			name:      "manifest does not exist - returns empty",
			setup:     func(t *testing.T, path string) {},
			wantEmpty: true,
			wantErr:   false,
		},
		{
			name: "invalid JSON format",
			setup: func(t *testing.T, path string) {
				err := os.WriteFile(path, []byte("invalid json{"), 0644)
				require.NoError(t, err)
			},
			wantErr:     true,
			errContains: "unmarshaling manifest",
		},
		{
			name: "invalid manifest - missing required fields",
			setup: func(t *testing.T, path string) {
				data := []byte(`{"categories": [{"id": "test"}]}`)
				err := os.WriteFile(path, data, 0644)
				require.NoError(t, err)
			},
			wantErr:     true,
			errContains: "validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewCategoryRepository(fileRepo, logger)

			// Create temp directory
			tmpDir := t.TempDir()
			manifestPath := filepath.Join(tmpDir, "manifest.json")

			// Setup
			tt.setup(t, manifestPath)

			// Execute
			manifest, err := repo.LoadManifest(ctx, manifestPath)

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

			if tt.wantEmpty {
				assert.Empty(t, manifest.Categories)
			} else {
				assert.NotEmpty(t, manifest.Categories)
			}
		})
	}
}

func TestCategoryRepository_SaveRule(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		rule        *domain.CategorizedRule
		wantErr     bool
		errContains string
	}{
		{
			name: "valid rule with all fields",
			rule: &domain.CategorizedRule{
				CategoryDefinition: domain.CategoryDefinition{
					ID:                 "api-design",
					Title:              "API Design",
					Description:        "Guidelines for API design",
					Group:              "architecture",
					KeyConcepts:        []string{"REST", "GraphQL", "OpenAPI"},
					RelatedCategories:  []string{"data-modeling", "security-auth"},
					RecommendedGlobs:   []string{"*.api.json", "*.openapi.yaml"},
				},
				RuleContent: "# API Design Guidelines\n\nAlways use semantic versioning.",
				RulePath:    "architecture/api-design.rules.mdc",
			},
			wantErr: false,
		},
		{
			name: "valid rule with minimal fields",
			rule: &domain.CategorizedRule{
				CategoryDefinition: domain.CategoryDefinition{
					ID:          "simple-rule",
					Title:       "Simple Rule",
					Description: "A simple test rule",
					Group:       "test",
				},
				RuleContent: "Content here",
				RulePath:    "test/simple-rule.rules.mdc",
			},
			wantErr: false,
		},
		{
			name: "invalid rule - missing ID",
			rule: &domain.CategorizedRule{
				CategoryDefinition: domain.CategoryDefinition{
					Title:       "Missing ID",
					Description: "Test",
					Group:       "test",
				},
				RuleContent: "Content",
				RulePath:    "test/test.rules.mdc",
			},
			wantErr:     true,
			errContains: "validation failed",
		},
		{
			name: "invalid rule - empty content",
			rule: &domain.CategorizedRule{
				CategoryDefinition: domain.CategoryDefinition{
					ID:          "empty-content",
					Title:       "Empty Content",
					Description: "Test",
					Group:       "test",
				},
				RuleContent: "   ",
				RulePath:    "test/empty-content.rules.mdc",
			},
			wantErr:     true,
			errContains: "rule content cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewCategoryRepository(fileRepo, logger)

			// Create temp directory
			tmpDir := t.TempDir()

			// Execute
			err := repo.SaveRule(ctx, tt.rule, tmpDir)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)

			// Verify file was created
			expectedPath := filepath.Join(tmpDir, tt.rule.Group, tt.rule.ID+".rules.mdc")
			_, err = os.Stat(expectedPath)
			require.NoError(t, err)

			// Read and verify content
			data, err := os.ReadFile(expectedPath)
			require.NoError(t, err)

			content := string(data)

			// Verify frontmatter delimiters
			assert.True(t, strings.HasPrefix(content, "---\n"))
			assert.Contains(t, content, "\n---\n")

			// Verify frontmatter contains expected fields
			assert.Contains(t, content, "id: "+tt.rule.ID)
			assert.Contains(t, content, "title: "+tt.rule.Title)
			assert.Contains(t, content, "group: "+tt.rule.Group)

			// Verify markdown content is present
			assert.Contains(t, content, tt.rule.RuleContent)
		})
	}
}

func TestCategoryRepository_LoadRule(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setup       func(t *testing.T, path string)
		wantErr     bool
		errContains string
		verifyRule  func(t *testing.T, rule *domain.CategorizedRule)
	}{
		{
			name: "load valid rule with all fields",
			setup: func(t *testing.T, path string) {
				content := `---
id: test-rule
title: Test Rule
description: A test rule for validation
group: testing
keyConcepts:
  - unit-testing
  - integration-testing
relatedCategories:
  - code-quality
recommendedGlobs:
  - "*.test.go"
---

# Test Rule

This is the rule content in markdown format.
`
				err := os.MkdirAll(filepath.Dir(path), 0755)
				require.NoError(t, err)
				err = os.WriteFile(path, []byte(content), 0644)
				require.NoError(t, err)
			},
			wantErr: false,
			verifyRule: func(t *testing.T, rule *domain.CategorizedRule) {
				assert.Equal(t, "test-rule", rule.ID)
				assert.Equal(t, "Test Rule", rule.Title)
				assert.Equal(t, "A test rule for validation", rule.Description)
				assert.Equal(t, "testing", rule.Group)
				assert.Equal(t, []string{"unit-testing", "integration-testing"}, rule.KeyConcepts)
				assert.Equal(t, []string{"code-quality"}, rule.RelatedCategories)
				assert.Equal(t, []string{"*.test.go"}, rule.RecommendedGlobs)
				assert.Contains(t, rule.RuleContent, "# Test Rule")
				assert.Contains(t, rule.RuleContent, "This is the rule content")
			},
		},
		{
			name: "load valid rule with minimal fields",
			setup: func(t *testing.T, path string) {
				content := `---
id: minimal-rule
title: Minimal Rule
description: Minimal test
group: test
---

Simple content.
`
				err := os.MkdirAll(filepath.Dir(path), 0755)
				require.NoError(t, err)
				err = os.WriteFile(path, []byte(content), 0644)
				require.NoError(t, err)
			},
			wantErr: false,
			verifyRule: func(t *testing.T, rule *domain.CategorizedRule) {
				assert.Equal(t, "minimal-rule", rule.ID)
				assert.Equal(t, "Minimal Rule", rule.Title)
				assert.Equal(t, "test", rule.Group)
				assert.Contains(t, rule.RuleContent, "Simple content")
			},
		},
		{
			name: "file does not exist",
			setup: func(t *testing.T, path string) {
				// Don't create file
			},
			wantErr:     true,
			errContains: "file not found",
		},
		{
			name: "missing frontmatter opening delimiter",
			setup: func(t *testing.T, path string) {
				content := `id: test
title: Test
---

Content
`
				err := os.MkdirAll(filepath.Dir(path), 0755)
				require.NoError(t, err)
				err = os.WriteFile(path, []byte(content), 0644)
				require.NoError(t, err)
			},
			wantErr:     true,
			errContains: "missing frontmatter opening delimiter",
		},
		{
			name: "malformed frontmatter - missing closing delimiter",
			setup: func(t *testing.T, path string) {
				content := `---
id: test
title: Test

Content without closing delimiter
`
				err := os.MkdirAll(filepath.Dir(path), 0755)
				require.NoError(t, err)
				err = os.WriteFile(path, []byte(content), 0644)
				require.NoError(t, err)
			},
			wantErr:     true,
			errContains: "malformed frontmatter",
		},
		{
			name: "invalid YAML in frontmatter",
			setup: func(t *testing.T, path string) {
				content := `---
id: test
title: [invalid yaml
---

Content
`
				err := os.MkdirAll(filepath.Dir(path), 0755)
				require.NoError(t, err)
				err = os.WriteFile(path, []byte(content), 0644)
				require.NoError(t, err)
			},
			wantErr:     true,
			errContains: "unmarshaling frontmatter",
		},
		{
			name: "missing required fields in frontmatter",
			setup: func(t *testing.T, path string) {
				content := `---
id: test
---

Content
`
				err := os.MkdirAll(filepath.Dir(path), 0755)
				require.NoError(t, err)
				err = os.WriteFile(path, []byte(content), 0644)
				require.NoError(t, err)
			},
			wantErr:     true,
			errContains: "validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewCategoryRepository(fileRepo, logger)

			// Create temp directory
			tmpDir := t.TempDir()
			rulePath := filepath.Join(tmpDir, "test-group", "test-rule.rules.mdc")

			// Setup
			tt.setup(t, rulePath)

			// Execute
			rule, err := repo.LoadRule(ctx, rulePath)

			// Assert
			if tt.wantErr {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, rule)

			if tt.verifyRule != nil {
				tt.verifyRule(t, rule)
			}
		})
	}
}

func TestCategoryRepository_ListRules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		setup     func(t *testing.T, dir string)
		wantCount int
		wantPaths []string
	}{
		{
			name: "list multiple rules in different groups",
			setup: func(t *testing.T, dir string) {
				rules := []string{
					"architecture/api-design.rules.mdc",
					"architecture/data-modeling.rules.mdc",
					"security/authentication.rules.mdc",
					"testing/unit-tests.rules.mdc",
				}
				for _, rule := range rules {
					path := filepath.Join(dir, rule)
					err := os.MkdirAll(filepath.Dir(path), 0755)
					require.NoError(t, err)
					err = os.WriteFile(path, []byte("test content"), 0644)
					require.NoError(t, err)
				}
			},
			wantCount: 4,
			wantPaths: []string{
				"api-design.rules.mdc",
				"data-modeling.rules.mdc",
				"authentication.rules.mdc",
				"unit-tests.rules.mdc",
			},
		},
		{
			name: "empty directory returns empty list",
			setup: func(t *testing.T, dir string) {
				err := os.MkdirAll(dir, 0755)
				require.NoError(t, err)
			},
			wantCount: 0,
		},
		{
			name: "directory does not exist returns empty list",
			setup: func(t *testing.T, dir string) {
				// Don't create directory
			},
			wantCount: 0,
		},
		{
			name: "ignores non-rule files",
			setup: func(t *testing.T, dir string) {
				files := map[string]string{
					"test/valid.rules.mdc":   "rule content",
					"test/readme.md":         "readme",
					"test/data.json":         "{}",
					"test/another.rules.mdc": "another rule",
				}
				for path, content := range files {
					fullPath := filepath.Join(dir, path)
					err := os.MkdirAll(filepath.Dir(fullPath), 0755)
					require.NoError(t, err)
					err = os.WriteFile(fullPath, []byte(content), 0644)
					require.NoError(t, err)
				}
			},
			wantCount: 2,
			wantPaths: []string{
				"valid.rules.mdc",
				"another.rules.mdc",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			logger := zap.NewNop()
			fileRepo := NewFileRepository(logger)
			repo := NewCategoryRepository(fileRepo, logger)

			// Create temp directory
			tmpDir := t.TempDir()

			// Setup
			tt.setup(t, tmpDir)

			// Execute
			rules, err := repo.ListRules(ctx, tmpDir)

			// Assert
			require.NoError(t, err)
			assert.Len(t, rules, tt.wantCount)

			if tt.wantPaths != nil {
				for _, wantPath := range tt.wantPaths {
					found := false
					for _, gotPath := range rules {
						if strings.Contains(gotPath, wantPath) {
							found = true
							break
						}
					}
					assert.True(t, found, "expected to find path containing %s", wantPath)
				}
			}
		})
	}
}

func TestCategoryRepository_RoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zap.NewNop()
	fileRepo := NewFileRepository(logger)
	repo := NewCategoryRepository(fileRepo, logger)

	tmpDir := t.TempDir()

	// Create and save a rule
	originalRule := &domain.CategorizedRule{
		CategoryDefinition: domain.CategoryDefinition{
			ID:                 "round-trip-test",
			Title:              "Round Trip Test",
			Description:        "Testing save and load cycle",
			Group:              "testing",
			KeyConcepts:        []string{"persistence", "serialization"},
			RelatedCategories:  []string{"data-integrity"},
			RecommendedGlobs:   []string{"*.test.go"},
		},
		RuleContent: "# Round Trip Test\n\nThis tests the complete save/load cycle.",
		RulePath:    "testing/round-trip-test.rules.mdc",
	}

	// Save
	err := repo.SaveRule(ctx, originalRule, tmpDir)
	require.NoError(t, err)

	// Load
	loadedPath := filepath.Join(tmpDir, originalRule.Group, originalRule.ID+".rules.mdc")
	loadedRule, err := repo.LoadRule(ctx, loadedPath)
	require.NoError(t, err)

	// Verify all fields match
	assert.Equal(t, originalRule.ID, loadedRule.ID)
	assert.Equal(t, originalRule.Title, loadedRule.Title)
	assert.Equal(t, originalRule.Description, loadedRule.Description)
	assert.Equal(t, originalRule.Group, loadedRule.Group)
	assert.Equal(t, originalRule.KeyConcepts, loadedRule.KeyConcepts)
	assert.Equal(t, originalRule.RelatedCategories, loadedRule.RelatedCategories)
	assert.Equal(t, originalRule.RecommendedGlobs, loadedRule.RecommendedGlobs)
	assert.Equal(t, originalRule.RuleContent, loadedRule.RuleContent)
}

func TestCategoryRepository_ManifestRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	logger := zap.NewNop()
	fileRepo := NewFileRepository(logger)
	repo := NewCategoryRepository(fileRepo, logger)

	tmpDir := t.TempDir()
	manifestPath := filepath.Join(tmpDir, "manifest.json")

	// Create manifest
	originalManifest := &domain.CategoryManifest{
		GeneratedAt: time.Now().Truncate(time.Second), // Truncate for comparison
		Categories: []domain.CategoryManifestEntry{
			{
				ID:                "api-design",
				Title:             "API Design",
				Description:       "API design guidelines",
				Group:             "architecture",
				KeyConcepts:       []string{"REST", "GraphQL"},
				RelatedCategories: []string{"data-modeling"},
				RecommendedGlobs:  []string{"*.api.json"},
				RulePath:          "architecture/api-design.rules.mdc",
			},
			{
				ID:          "security",
				Title:       "Security",
				Description: "Security best practices",
				Group:       "security",
				RulePath:    "security/security.rules.mdc",
			},
		},
	}

	// Save
	err := repo.SaveManifest(ctx, originalManifest, manifestPath)
	require.NoError(t, err)

	// Load
	loadedManifest, err := repo.LoadManifest(ctx, manifestPath)
	require.NoError(t, err)

	// Verify
	assert.Equal(t, len(originalManifest.Categories), len(loadedManifest.Categories))
	assert.Equal(t, originalManifest.Categories[0].ID, loadedManifest.Categories[0].ID)
	assert.Equal(t, originalManifest.Categories[0].Title, loadedManifest.Categories[0].Title)
	assert.Equal(t, originalManifest.Categories[0].KeyConcepts, loadedManifest.Categories[0].KeyConcepts)
}
