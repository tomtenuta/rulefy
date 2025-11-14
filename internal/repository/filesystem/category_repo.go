package filesystem

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/niklub/rulefy/internal/domain"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

// CategoryRepository implements domain.CategoryRepository for filesystem storage.
// It manages category manifests (JSON) and rule files (YAML frontmatter + markdown).
type CategoryRepository struct {
	fileRepo *FileRepository
	logger   *zap.Logger
}

// NewCategoryRepository creates a filesystem-based category repository.
func NewCategoryRepository(fileRepo *FileRepository, logger *zap.Logger) *CategoryRepository {
	return &CategoryRepository{
		fileRepo: fileRepo,
		logger:   logger,
	}
}

// SaveManifest writes the category manifest to the specified path.
// The manifest is validated before writing and formatted with 2-space indentation.
func (r *CategoryRepository) SaveManifest(ctx context.Context, manifest *domain.CategoryManifest, outputPath string) error {
	if err := manifest.Validate(); err != nil {
		return fmt.Errorf("manifest validation failed: %w", err)
	}

	r.logger.Debug("saving category manifest",
		zap.String("path", outputPath),
		zap.Int("count", len(manifest.Categories)),
	)

	// Marshal with 2-space indentation for readability
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling manifest: %w", err)
	}

	// Add trailing newline
	data = append(data, '\n')

	// Write atomically via FileRepository
	if err := r.fileRepo.WriteFile(ctx, outputPath, data, 0644); err != nil {
		return fmt.Errorf("writing manifest: %w", err)
	}

	return nil
}

// LoadManifest reads the category manifest from the given path.
// Returns an empty manifest (not an error) if the file doesn't exist, for new installations.
func (r *CategoryRepository) LoadManifest(ctx context.Context, manifestPath string) (*domain.CategoryManifest, error) {
	r.logger.Debug("loading category manifest", zap.String("path", manifestPath))

	data, err := r.fileRepo.ReadFile(ctx, manifestPath)
	if err != nil {
		// Return empty manifest if file doesn't exist (new installation)
		if strings.Contains(err.Error(), "file not found") {
			r.logger.Debug("manifest not found, returning empty manifest")
			return &domain.CategoryManifest{
				Categories: []domain.CategoryManifestEntry{},
			}, nil
		}
		return nil, fmt.Errorf("reading manifest: %w", err)
	}

	var manifest domain.CategoryManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("unmarshaling manifest: %w", err)
	}

	// Validate loaded manifest
	if err := manifest.Validate(); err != nil {
		return nil, fmt.Errorf("manifest validation failed: %w", err)
	}

	return &manifest, nil
}

// SaveRule writes a categorized rule file with YAML frontmatter and markdown body.
// File path: {outputDir}/{group}/{id}.rules.mdc
func (r *CategoryRepository) SaveRule(ctx context.Context, rule *domain.CategorizedRule, outputDir string) error {
	if err := rule.Validate(); err != nil {
		return fmt.Errorf("rule validation failed: %w", err)
	}

	// Determine file path: {outputDir}/{group}/{id}.rules.mdc
	groupDir := filepath.Join(outputDir, rule.Group)
	filename := fmt.Sprintf("%s.rules.mdc", rule.ID)
	filePath := filepath.Join(groupDir, filename)

	r.logger.Debug("saving rule",
		zap.String("id", rule.ID),
		zap.String("group", rule.Group),
		zap.String("path", filePath),
	)

	// Build frontmatter map
	frontmatter := map[string]interface{}{
		"id":                 rule.ID,
		"title":              rule.Title,
		"description":        rule.Description,
		"group":              rule.Group,
		"keyConcepts":        rule.KeyConcepts,
		"relatedCategories":  rule.RelatedCategories,
		"recommendedGlobs":   rule.RecommendedGlobs,
	}

	// Marshal frontmatter to YAML
	yamlData, err := yaml.Marshal(frontmatter)
	if err != nil {
		return fmt.Errorf("marshaling frontmatter: %w", err)
	}

	// Build complete file content: YAML frontmatter + markdown body
	var content strings.Builder
	content.WriteString("---\n")
	content.Write(yamlData)
	content.WriteString("---\n\n")
	content.WriteString(rule.RuleContent)

	// Ensure content ends with newline
	if !strings.HasSuffix(rule.RuleContent, "\n") {
		content.WriteString("\n")
	}

	// Write atomically
	if err := r.fileRepo.WriteFile(ctx, filePath, []byte(content.String()), 0644); err != nil {
		return fmt.Errorf("writing rule file: %w", err)
	}

	return nil
}

// LoadRule reads a categorized rule file and parses YAML frontmatter + markdown.
func (r *CategoryRepository) LoadRule(ctx context.Context, rulePath string) (*domain.CategorizedRule, error) {
	r.logger.Debug("loading rule", zap.String("path", rulePath))

	data, err := r.fileRepo.ReadFile(ctx, rulePath)
	if err != nil {
		return nil, fmt.Errorf("reading rule file: %w", err)
	}

	// Parse frontmatter and content
	content := string(data)

	// Verify frontmatter delimiters
	if !strings.HasPrefix(content, "---\n") {
		return nil, fmt.Errorf("invalid rule file format: missing frontmatter opening delimiter")
	}

	// Split by frontmatter closing delimiter
	parts := strings.SplitN(content[4:], "\n---\n", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid rule file format: malformed frontmatter")
	}

	frontmatterYAML := parts[0]
	ruleContent := strings.TrimSpace(parts[1])

	// Unmarshal frontmatter
	var frontmatter map[string]interface{}
	if err := yaml.Unmarshal([]byte(frontmatterYAML), &frontmatter); err != nil {
		return nil, fmt.Errorf("unmarshaling frontmatter: %w", err)
	}

	// Extract fields and build rule
	rule := &domain.CategorizedRule{
		CategoryDefinition: domain.CategoryDefinition{
			ID:                 getString(frontmatter, "id"),
			Title:              getString(frontmatter, "title"),
			Description:        getString(frontmatter, "description"),
			Group:              getString(frontmatter, "group"),
			KeyConcepts:        getStringSlice(frontmatter, "keyConcepts"),
			RelatedCategories:  getStringSlice(frontmatter, "relatedCategories"),
			RecommendedGlobs:   getStringSlice(frontmatter, "recommendedGlobs"),
		},
		RuleContent: ruleContent,
		RulePath:    rulePath,
	}

	// Validate constructed rule
	if err := rule.Validate(); err != nil {
		return nil, fmt.Errorf("rule validation failed: %w", err)
	}

	return rule, nil
}

// ListRules returns all rule file paths in the categorized directory.
// Recursively searches for *.rules.mdc files.
func (r *CategoryRepository) ListRules(ctx context.Context, categorizedDir string) ([]string, error) {
	r.logger.Debug("listing rules", zap.String("dir", categorizedDir))

	// Check if directory exists
	exists, err := r.fileRepo.Exists(ctx, categorizedDir)
	if err != nil {
		return nil, fmt.Errorf("checking directory existence: %w", err)
	}
	if !exists {
		r.logger.Debug("categorized directory does not exist, returning empty list")
		return []string{}, nil
	}

	var rulePaths []string

	// Walk directory tree to find all .rules.mdc files
	err = filepath.Walk(categorizedDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Check for .rules.mdc extension
		if strings.HasSuffix(path, ".rules.mdc") {
			rulePaths = append(rulePaths, path)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("walking directory tree: %w", err)
	}

	return rulePaths, nil
}

// Helper functions for extracting values from YAML frontmatter

// getString extracts a string value from the frontmatter map.
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// getStringSlice extracts a string slice from the frontmatter map.
func getStringSlice(m map[string]interface{}, key string) []string {
	if v, ok := m[key]; ok {
		if slice, ok := v.([]interface{}); ok {
			result := make([]string, 0, len(slice))
			for _, item := range slice {
				if s, ok := item.(string); ok {
					result = append(result, s)
				}
			}
			return result
		}
	}
	return []string{}
}
