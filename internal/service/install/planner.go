package install

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/repository/filesystem"
)

// InstallStrategy defines how rules should be installed
type InstallStrategy string

const (
	// StrategyMerge intelligently merges new rules with existing content
	StrategyMerge InstallStrategy = "merge"
	// StrategyReplace completely replaces existing .cursorrules with backup
	StrategyReplace InstallStrategy = "replace"
	// StrategyAppend adds new rules to the end of existing file
	StrategyAppend InstallStrategy = "append"
)

// InstallPlan represents the plan for installing rules
type InstallPlan struct {
	// Rules to install
	CategoryRules []*domain.CategorizedRule
	CharterRule   *CharterRule
	
	// Installation details
	TargetPath     string
	Strategy       InstallStrategy
	RequiresBackup bool
	
	// Metadata
	RunID         string
	FilterGroups  []string
	FilterInclude []string
	
	// Warnings
	Conflicts []string
	Warnings  []string
}

// CharterRule represents a charter rule to install
type CharterRule struct {
	Content string
	Path    string
}

// InstallPlanner plans rule installations
type InstallPlanner interface {
	// PlanInstallation creates an installation plan based on options
	PlanInstallation(ctx context.Context, opts *PlanOptions) (*InstallPlan, error)
}

// PlanOptions contains options for planning installation
type PlanOptions struct {
	// Run selection
	RunID       string
	RunsBaseDir string
	
	// Filtering
	IncludeCategories []string
	IncludeGroups     []string
	CharterOnly       bool
	CategoriesOnly    bool
	
	// Target
	CursorRulesPath string
	
	// Strategy
	Strategy InstallStrategy
	Force    bool
}

// DefaultPlanner is the default implementation of InstallPlanner
type DefaultPlanner struct {
	categoryRepo *filesystem.CategoryRepository
	specRepo     *filesystem.SpecRepository
	fileRepo     *filesystem.FileRepository
	runRepo      *filesystem.RunRepository
}

// NewPlanner creates a new install planner
func NewPlanner(
	categoryRepo *filesystem.CategoryRepository,
	specRepo *filesystem.SpecRepository,
	fileRepo *filesystem.FileRepository,
	runRepo *filesystem.RunRepository,
) InstallPlanner {
	return &DefaultPlanner{
		categoryRepo: categoryRepo,
		specRepo:     specRepo,
		fileRepo:     fileRepo,
		runRepo:      runRepo,
	}
}

// PlanInstallation creates an installation plan
func (p *DefaultPlanner) PlanInstallation(ctx context.Context, opts *PlanOptions) (*InstallPlan, error) {
	// Validate options
	if err := p.validateOptions(opts); err != nil {
		return nil, fmt.Errorf("invalid options: %w", err)
	}
	
	// Resolve run ID if not specified (use latest)
	runID := opts.RunID
	if runID == "" {
		latest, err := p.runRepo.GetLatestRunID(ctx, opts.RunsBaseDir)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve latest run: %w", err)
		}
		runID = latest
	}
	
	// Verify run exists
	exists, err := p.runRepo.RunExists(ctx, runID, opts.RunsBaseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to check run existence: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("run %s not found", runID)
	}
	
	plan := &InstallPlan{
		TargetPath:    opts.CursorRulesPath,
		Strategy:      opts.Strategy,
		RunID:         runID,
		FilterGroups:  opts.IncludeGroups,
		FilterInclude: opts.IncludeCategories,
		Conflicts:     []string{},
		Warnings:      []string{},
	}
	
	// Load categorized rules if not charter-only
	if !opts.CharterOnly {
		categoryRules, err := p.loadCategoryRules(ctx, runID, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to load category rules: %w", err)
		}
		plan.CategoryRules = categoryRules
	}
	
	// Load charter if not categories-only
	if !opts.CategoriesOnly {
		charterRule, err := p.loadCharterRule(ctx, runID, opts.RunsBaseDir)
		if err != nil {
			// Charter is optional, just log warning
			if err.Error() != "charter not found" {
				plan.Warnings = append(plan.Warnings, fmt.Sprintf("charter load warning: %v", err))
			}
		} else {
			plan.CharterRule = charterRule
		}
	}
	
	// Check if we have anything to install
	if len(plan.CategoryRules) == 0 && plan.CharterRule == nil {
		return nil, fmt.Errorf("no rules found to install")
	}
	
	// Determine if backup is required
	exists, err = p.fileRepo.Exists(ctx, opts.CursorRulesPath)
	if err != nil {
		return nil, fmt.Errorf("failed to check target file: %w", err)
	}
	plan.RequiresBackup = exists && (opts.Strategy == StrategyReplace || !opts.Force)
	
	// Detect potential conflicts (if existing file and merge strategy)
	if exists && opts.Strategy == StrategyMerge {
		conflicts, err := p.detectConflicts(ctx, plan)
		if err != nil {
			plan.Warnings = append(plan.Warnings, fmt.Sprintf("conflict detection failed: %v", err))
		} else {
			plan.Conflicts = conflicts
		}
	}
	
	return plan, nil
}

// validateOptions validates plan options
func (p *DefaultPlanner) validateOptions(opts *PlanOptions) error {
	if opts.CursorRulesPath == "" {
		return fmt.Errorf("cursor rules path is required")
	}
	
	if opts.RunsBaseDir == "" {
		return fmt.Errorf("runs base directory is required")
	}
	
	// Validate strategy
	switch opts.Strategy {
	case StrategyMerge, StrategyReplace, StrategyAppend:
		// Valid
	default:
		return fmt.Errorf("invalid strategy: %s", opts.Strategy)
	}
	
	// Can't specify both charter-only and categories-only
	if opts.CharterOnly && opts.CategoriesOnly {
		return fmt.Errorf("cannot specify both charter-only and categories-only")
	}
	
	return nil
}

// loadCategoryRules loads categorized rules based on filters
func (p *DefaultPlanner) loadCategoryRules(ctx context.Context, runID string, opts *PlanOptions) ([]*domain.CategorizedRule, error) {
	// Construct path to categorized directory
	categorizedDir := filepath.Join(opts.RunsBaseDir, runID, "categorized")
	
	// List all rule files
	rulePaths, err := p.categoryRepo.ListRules(ctx, categorizedDir)
	if err != nil {
		return nil, fmt.Errorf("failed to list rules: %w", err)
	}
	
	if len(rulePaths) == 0 {
		return nil, fmt.Errorf("no categorized rules found in run %s", runID)
	}
	
	// Load and filter rules
	var rules []*domain.CategorizedRule
	for _, rulePath := range rulePaths {
		rule, err := p.categoryRepo.LoadRule(ctx, rulePath)
		if err != nil {
			return nil, fmt.Errorf("failed to load rule %s: %w", rulePath, err)
		}
		
		// Apply filters
		if p.shouldIncludeRule(rule, opts) {
			rules = append(rules, rule)
		}
	}
	
	if len(rules) == 0 {
		return nil, fmt.Errorf("no rules matched filters")
	}
	
	return rules, nil
}

// shouldIncludeRule checks if a rule passes filters
func (p *DefaultPlanner) shouldIncludeRule(rule *domain.CategorizedRule, opts *PlanOptions) bool {
	// Check group filter
	if len(opts.IncludeGroups) > 0 {
		matched := false
		for _, group := range opts.IncludeGroups {
			if rule.Group == group {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	
	// Check category ID filter
	if len(opts.IncludeCategories) > 0 {
		matched := false
		for _, cat := range opts.IncludeCategories {
			if rule.ID == cat {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	
	return true
}

// loadCharterRule loads the charter rule if it exists
func (p *DefaultPlanner) loadCharterRule(ctx context.Context, runID, runsBaseDir string) (*CharterRule, error) {
	charterPath := filepath.Join(runsBaseDir, runID, "charter", "charter.md")
	
	exists, err := p.fileRepo.Exists(ctx, charterPath)
	if err != nil {
		return nil, fmt.Errorf("failed to check charter: %w", err)
	}
	
	if !exists {
		return nil, fmt.Errorf("charter not found")
	}
	
	content, err := p.fileRepo.ReadFile(ctx, charterPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read charter: %w", err)
	}
	
	return &CharterRule{
		Content: string(content),
		Path:    charterPath,
	}, nil
}

// detectConflicts detects potential conflicts with existing content
func (p *DefaultPlanner) detectConflicts(ctx context.Context, plan *InstallPlan) ([]string, error) {
	// Read existing file
	content, err := p.fileRepo.ReadFile(ctx, plan.TargetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read existing file: %w", err)
	}
	
	existingContent := string(content)
	conflicts := []string{}
	
	// Check for section conflicts (simple check for duplicate headers)
	for _, rule := range plan.CategoryRules {
		if containsSection(existingContent, rule.Title) {
			conflicts = append(conflicts, fmt.Sprintf("Section '%s' may already exist", rule.Title))
		}
	}
	
	return conflicts, nil
}

// containsSection checks if content contains a section with the given title
func containsSection(content, title string) bool {
	// Simple check for markdown headers containing the title
	patterns := []string{
		fmt.Sprintf("# %s", title),
		fmt.Sprintf("## %s", title),
		fmt.Sprintf("### %s", title),
	}
	
	for _, pattern := range patterns {
		if len(content) > 0 && len(pattern) > 0 {
			// Simple string contains check
			for i := 0; i <= len(content)-len(pattern); i++ {
				if content[i:i+len(pattern)] == pattern {
					return true
				}
			}
		}
	}
	
	return false
}
