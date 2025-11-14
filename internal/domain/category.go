package domain

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// CategoryDefinition represents a single category with its metadata and relationships.
// This is the complete category definition used during synthesis and rule generation.
type CategoryDefinition struct {
	ID                 string   `json:"id"`
	Title              string   `json:"title"`
	Description        string   `json:"description"`
	Group              string   `json:"group"`
	KeyConcepts        []string `json:"keyConcepts"`
	InsightIDs         []int    `json:"insightIds"`
	RelatedCategories  []string `json:"relatedCategories"`
	RecommendedGlobs   []string `json:"recommendedGlobs"`
}

// Validate ensures the CategoryDefinition has all required fields and valid values.
func (c *CategoryDefinition) Validate() error {
	if c.ID == "" {
		return NewValidationError("ID", c.ID, ErrInvalidCategoryID)
	}

	// Validate ID format: lowercase, alphanumeric with hyphens
	if !isValidCategoryID(c.ID) {
		return NewValidationError("ID", c.ID, fmt.Errorf("must be lowercase alphanumeric with hyphens: %w", ErrValidation))
	}

	if c.Title == "" {
		return NewValidationError("Title", c.Title, ErrMissingCategoryTitle)
	}

	if c.Description == "" {
		return NewValidationError("Description", c.Description, fmt.Errorf("description cannot be empty: %w", ErrValidation))
	}

	if c.Group == "" {
		return NewValidationError("Group", c.Group, ErrMissingCategoryGroup)
	}

	// KeyConcepts is optional but if provided, items shouldn't be empty
	for i, concept := range c.KeyConcepts {
		if strings.TrimSpace(concept) == "" {
			return NewValidationError(fmt.Sprintf("KeyConcepts[%d]", i), concept, fmt.Errorf("key concept cannot be empty: %w", ErrValidation))
		}
	}

	// InsightIDs is optional but if provided, must have non-negative values
	for i, id := range c.InsightIDs {
		if id < 0 {
			return NewValidationError(fmt.Sprintf("InsightIDs[%d]", i), id, fmt.Errorf("insight ID cannot be negative: %w", ErrValidation))
		}
	}

	// RelatedCategories is optional but items should be valid IDs if provided
	for i, relID := range c.RelatedCategories {
		if strings.TrimSpace(relID) == "" {
			return NewValidationError(fmt.Sprintf("RelatedCategories[%d]", i), relID, fmt.Errorf("related category cannot be empty: %w", ErrValidation))
		}
		if !isValidCategoryID(relID) {
			return NewValidationError(fmt.Sprintf("RelatedCategories[%d]", i), relID, fmt.Errorf("invalid category ID format: %w", ErrValidation))
		}
	}

	return nil
}

// CategoryManifest represents the manifest.json file in the categorized directory.
// It contains metadata about all categories in a run.
type CategoryManifest struct {
	GeneratedAt time.Time               `json:"generatedAt,omitempty"`
	Categories  []CategoryManifestEntry `json:"categories"`
}

// Validate ensures the CategoryManifest has valid structure and entries.
func (cm *CategoryManifest) Validate() error {
	if len(cm.Categories) == 0 {
		return NewValidationError("Categories", cm.Categories, fmt.Errorf("manifest must contain at least one category: %w", ErrValidation))
	}

	// Check for duplicate IDs
	seen := make(map[string]bool)
	for i, cat := range cm.Categories {
		if err := cat.Validate(); err != nil {
			return fmt.Errorf("categories[%d]: %w", i, err)
		}

		if seen[cat.ID] {
			return NewValidationError(fmt.Sprintf("Categories[%d]", i), cat.ID, fmt.Errorf("duplicate category ID %s: %w", cat.ID, ErrValidation))
		}
		seen[cat.ID] = true
	}

	return nil
}

// MarshalJSON customizes JSON marshaling to format GeneratedAt as ISO 8601.
// Uses value receiver to ensure it's called when marshaling both values and pointers.
func (cm CategoryManifest) MarshalJSON() ([]byte, error) {
	// Prepare optional timestamp
	var generatedAt *string
	if !cm.GeneratedAt.IsZero() {
		ts := cm.GeneratedAt.UTC()
		formatted := fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d.%03dZ",
			ts.Year(), int(ts.Month()), ts.Day(),
			ts.Hour(), ts.Minute(), ts.Second(),
			ts.Nanosecond()/1_000_000)
		generatedAt = &formatted
	}

	return json.Marshal(&struct {
		GeneratedAt *string                 `json:"generatedAt,omitempty"`
		Categories  []CategoryManifestEntry `json:"categories"`
	}{
		GeneratedAt: generatedAt,
		Categories:  cm.Categories,
	})
}

// UnmarshalJSON customizes JSON unmarshaling to parse ISO 8601 timestamps.
func (cm *CategoryManifest) UnmarshalJSON(data []byte) error {
	type Alias CategoryManifest

	temp := &struct {
		GeneratedAt string `json:"generatedAt,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(cm),
	}

	if err := json.Unmarshal(data, temp); err != nil {
		return err
	}

	// Parse ISO 8601 timestamp if present
	if temp.GeneratedAt != "" {
		t, err := time.Parse(time.RFC3339, temp.GeneratedAt)
		if err != nil {
			return fmt.Errorf("invalid generatedAt timestamp: %w", err)
		}
		cm.GeneratedAt = t
	}

	return nil
}

// CategoryManifestEntry represents a single category entry in the manifest.
// This is a simplified version without InsightIDs, used for manifest output.
type CategoryManifestEntry struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	Group             string   `json:"group"`
	KeyConcepts       []string `json:"keyConcepts"`
	RelatedCategories []string `json:"relatedCategories"`
	RecommendedGlobs  []string `json:"recommendedGlobs"`
	RulePath          string   `json:"rulePath"`
}

// Validate ensures the CategoryManifestEntry has all required fields.
func (cme *CategoryManifestEntry) Validate() error {
	if cme.ID == "" {
		return NewValidationError("ID", cme.ID, ErrInvalidCategoryID)
	}

	if !isValidCategoryID(cme.ID) {
		return NewValidationError("ID", cme.ID, fmt.Errorf("must be lowercase alphanumeric with hyphens: %w", ErrValidation))
	}

	if cme.Title == "" {
		return NewValidationError("Title", cme.Title, ErrMissingCategoryTitle)
	}

	if cme.Description == "" {
		return NewValidationError("Description", cme.Description, fmt.Errorf("description cannot be empty: %w", ErrValidation))
	}

	if cme.Group == "" {
		return NewValidationError("Group", cme.Group, ErrMissingCategoryGroup)
	}

	if cme.RulePath == "" {
		return NewValidationError("RulePath", cme.RulePath, fmt.Errorf("rule path cannot be empty: %w", ErrValidation))
	}

	// Validate related categories
	for i, relID := range cme.RelatedCategories {
		if !isValidCategoryID(relID) {
			return NewValidationError(fmt.Sprintf("RelatedCategories[%d]", i), relID, fmt.Errorf("invalid category ID format: %w", ErrValidation))
		}
	}

	return nil
}

// FromDefinition creates a CategoryManifestEntry from a CategoryDefinition.
// The rulePath must be provided separately as it's determined during file writing.
func (cme *CategoryManifestEntry) FromDefinition(def *CategoryDefinition, rulePath string) {
	cme.ID = def.ID
	cme.Title = def.Title
	cme.Description = def.Description
	cme.Group = def.Group
	cme.KeyConcepts = def.KeyConcepts
	cme.RelatedCategories = def.RelatedCategories
	cme.RecommendedGlobs = def.RecommendedGlobs
	cme.RulePath = rulePath
}

// CategorizedRule represents a complete category rule with its content.
// This combines the category definition with the actual rule content.
type CategorizedRule struct {
	CategoryDefinition
	RuleContent string `json:"ruleContent"`
	RulePath    string `json:"rulePath"`
}

// Validate ensures the CategorizedRule has valid definition and content.
func (cr *CategorizedRule) Validate() error {
	if err := cr.CategoryDefinition.Validate(); err != nil {
		return err
	}

	if strings.TrimSpace(cr.RuleContent) == "" {
		return NewValidationError("RuleContent", cr.RuleContent, fmt.Errorf("rule content cannot be empty: %w", ErrValidation))
	}

	if cr.RulePath == "" {
		return NewValidationError("RulePath", cr.RulePath, fmt.Errorf("rule path cannot be empty: %w", ErrValidation))
	}

	return nil
}

// isValidCategoryID checks if an ID follows the naming convention:
// lowercase letters, numbers, and hyphens only.
func isValidCategoryID(id string) bool {
	if id == "" {
		return false
	}

	for _, ch := range id {
		if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-') {
			return false
		}
	}

	return true
}
