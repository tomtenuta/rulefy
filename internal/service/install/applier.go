package install

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/niklub/rulefy/internal/repository/filesystem"
	"github.com/niklub/rulefy/internal/domain"
)

// RuleApplier applies installation plans to .cursorrules files
type RuleApplier interface {
	// Apply applies the installation plan to the target file
	Apply(ctx context.Context, plan *InstallPlan) (*ApplyResult, error)
}

// ApplyResult contains the results of applying an installation
type ApplyResult struct {
	// Statistics
	LinesAdded    int
	LinesModified int
	LinesRemoved  int
	RulesInstalled int
	
	// File info
	FinalSize     int64
	Strategy      InstallStrategy
	BackupCreated bool
	BackupPath    string
	
	// Timing
	Duration time.Duration
}

// DefaultApplier is the default implementation
type DefaultApplier struct {
	fileRepo *filesystem.FileRepository
}

// NewApplier creates a new rule applier
func NewApplier(fileRepo *filesystem.FileRepository) RuleApplier {
	return &DefaultApplier{
		fileRepo: fileRepo,
	}
}

// Apply applies the installation plan
func (a *DefaultApplier) Apply(ctx context.Context, plan *InstallPlan) (*ApplyResult, error) {
	startTime := time.Now()
	
	result := &ApplyResult{
		Strategy: plan.Strategy,
	}
	
	// Read existing content if file exists
	var existingContent string
	exists, err := a.fileRepo.Exists(ctx, plan.TargetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to check target file: %w", err)
	}
	
	if exists {
		content, err := a.fileRepo.ReadFile(ctx, plan.TargetPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read existing file: %w", err)
		}
		existingContent = string(content)
	}
	
	// Build new content based on strategy
	var newContent string
	switch plan.Strategy {
	case StrategyReplace:
		newContent = a.buildReplaceContent(plan)
		result.LinesRemoved = countLines(existingContent)
		result.LinesAdded = countLines(newContent)
		
	case StrategyAppend:
		newContent = a.buildAppendContent(existingContent, plan)
		appendedContent := strings.TrimPrefix(newContent, existingContent)
		result.LinesAdded = countLines(appendedContent)
		
	case StrategyMerge:
		newContent, err = a.buildMergeContent(existingContent, plan)
		if err != nil {
			return nil, fmt.Errorf("failed to merge content: %w", err)
		}
		// Calculate diff statistics (approximate)
		result.LinesAdded, result.LinesModified = a.calculateDiff(existingContent, newContent)
		
	default:
		return nil, fmt.Errorf("unsupported strategy: %s", plan.Strategy)
	}
	
	// Write new content
	if err := a.fileRepo.WriteFile(ctx, plan.TargetPath, []byte(newContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write file: %w", err)
	}
	
	// Calculate final statistics
	result.FinalSize = int64(len(newContent))
	result.RulesInstalled = len(plan.CategoryRules)
	if plan.CharterRule != nil {
		result.RulesInstalled++
	}
	result.Duration = time.Since(startTime)
	
	return result, nil
}

// buildReplaceContent builds content for replace strategy
func (a *DefaultApplier) buildReplaceContent(plan *InstallPlan) string {
	var builder strings.Builder
	
	// Add header comment
	builder.WriteString(a.buildHeader(plan))
	builder.WriteString("\n\n")
	
	// Add charter if present
	if plan.CharterRule != nil {
		builder.WriteString("# Project Charter\n\n")
		builder.WriteString(plan.CharterRule.Content)
		if !strings.HasSuffix(plan.CharterRule.Content, "\n\n") {
			if !strings.HasSuffix(plan.CharterRule.Content, "\n") {
				builder.WriteString("\n")
			}
			builder.WriteString("\n")
		}
	}
	
	// Add categorized rules grouped by group
	if len(plan.CategoryRules) > 0 {
		builder.WriteString("# Categorized Rules\n\n")
		
		// Group rules by group
		groups := a.groupRules(plan.CategoryRules)
		
		for groupName, rules := range groups {
			builder.WriteString(fmt.Sprintf("## %s\n\n", groupName))
			
			for _, rule := range rules {
				builder.WriteString(fmt.Sprintf("### %s\n\n", rule.Title))
				builder.WriteString(rule.RuleContent)
				if !strings.HasSuffix(rule.RuleContent, "\n\n") {
					if !strings.HasSuffix(rule.RuleContent, "\n") {
						builder.WriteString("\n")
					}
					builder.WriteString("\n")
				}
			}
		}
	}
	
	return builder.String()
}

// buildAppendContent builds content for append strategy
func (a *DefaultApplier) buildAppendContent(existing string, plan *InstallPlan) string {
	var builder strings.Builder
	
	// Start with existing content
	builder.WriteString(existing)
	
	// Ensure separation
	if !strings.HasSuffix(existing, "\n\n") {
		if !strings.HasSuffix(existing, "\n") {
			builder.WriteString("\n")
		}
		builder.WriteString("\n")
	}
	
	// Add separator comment
	builder.WriteString(fmt.Sprintf("<!-- Rulefy: Rules added from run %s at %s -->\n\n",
		plan.RunID, time.Now().UTC().Format(time.RFC3339)))
	
	// Add charter if present
	if plan.CharterRule != nil {
		builder.WriteString("# Project Charter\n\n")
		builder.WriteString(plan.CharterRule.Content)
		if !strings.HasSuffix(plan.CharterRule.Content, "\n\n") {
			if !strings.HasSuffix(plan.CharterRule.Content, "\n") {
				builder.WriteString("\n")
			}
			builder.WriteString("\n")
		}
	}
	
	// Add categorized rules
	if len(plan.CategoryRules) > 0 {
		groups := a.groupRules(plan.CategoryRules)
		
		for groupName, rules := range groups {
			builder.WriteString(fmt.Sprintf("## %s\n\n", groupName))
			
			for _, rule := range rules {
				builder.WriteString(fmt.Sprintf("### %s\n\n", rule.Title))
				builder.WriteString(rule.RuleContent)
				if !strings.HasSuffix(rule.RuleContent, "\n\n") {
					if !strings.HasSuffix(rule.RuleContent, "\n") {
						builder.WriteString("\n")
					}
					builder.WriteString("\n")
				}
			}
		}
	}
	
	return builder.String()
}

// buildMergeContent builds content for merge strategy
func (a *DefaultApplier) buildMergeContent(existing string, plan *InstallPlan) (string, error) {
	var builder strings.Builder
	
	// Start with header
	builder.WriteString(a.buildHeader(plan))
	builder.WriteString("\n\n")
	
	// Try to preserve existing content structure
	// For now, implement as smart append that preserves existing sections
	if existing != "" {
		// Remove any existing Rulefy headers
		cleaned := a.removeRulefyHeaders(existing)
		builder.WriteString(cleaned)
		
		// Ensure separation
		if !strings.HasSuffix(cleaned, "\n\n") {
			if !strings.HasSuffix(cleaned, "\n") {
				builder.WriteString("\n")
			}
			builder.WriteString("\n")
		}
	}
	
	// Add new rules section
	builder.WriteString(fmt.Sprintf("<!-- Rulefy: Merged rules from run %s -->\n\n",
		plan.RunID))
	
	// Add charter if present
	if plan.CharterRule != nil {
		builder.WriteString("# Project Charter\n\n")
		builder.WriteString(plan.CharterRule.Content)
		if !strings.HasSuffix(plan.CharterRule.Content, "\n\n") {
			if !strings.HasSuffix(plan.CharterRule.Content, "\n") {
				builder.WriteString("\n")
			}
			builder.WriteString("\n")
		}
	}
	
	// Add categorized rules
	if len(plan.CategoryRules) > 0 {
		groups := a.groupRules(plan.CategoryRules)
		
		for groupName, rules := range groups {
			builder.WriteString(fmt.Sprintf("## %s\n\n", groupName))
			
			for _, rule := range rules {
				builder.WriteString(fmt.Sprintf("### %s\n\n", rule.Title))
				builder.WriteString(rule.RuleContent)
				if !strings.HasSuffix(rule.RuleContent, "\n\n") {
					if !strings.HasSuffix(rule.RuleContent, "\n") {
						builder.WriteString("\n")
					}
					builder.WriteString("\n")
				}
			}
		}
	}
	
	return builder.String(), nil
}

// buildHeader builds the file header comment
func (a *DefaultApplier) buildHeader(plan *InstallPlan) string {
	return fmt.Sprintf("<!-- Rulefy: Generated from run %s at %s -->",
		plan.RunID, time.Now().UTC().Format(time.RFC3339))
}

// removeRulefyHeaders removes existing Rulefy comment headers
func (a *DefaultApplier) removeRulefyHeaders(content string) string {
	lines := strings.Split(content, "\n")
	var result []string
	
	for _, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), "<!-- Rulefy:") {
			result = append(result, line)
		}
	}
	
	return strings.Join(result, "\n")
}

// groupRules groups rules by their group field
func (a *DefaultApplier) groupRules(rules []*domain.CategorizedRule) map[string][]*domain.CategorizedRule {
	groups := make(map[string][]*domain.CategorizedRule)
	
	for _, rule := range rules {
		groups[rule.Group] = append(groups[rule.Group], rule)
	}
	
	return groups
}

// calculateDiff calculates approximate diff statistics
func (a *DefaultApplier) calculateDiff(old, new string) (added, modified int) {
	oldLines := strings.Split(old, "\n")
	newLines := strings.Split(new, "\n")
	
	// Simple heuristic: lines only in new = added
	// Lines in both but different context = modified
	oldSet := make(map[string]bool)
	for _, line := range oldLines {
		oldSet[line] = true
	}
	
	for _, line := range newLines {
		if !oldSet[line] {
			added++
		}
	}
	
	// Modified is harder to detect, use simple heuristic
	if len(newLines) > len(oldLines) {
		modified = len(oldLines) - (len(newLines) - added)
		if modified < 0 {
			modified = 0
		}
	}
	
	return added, modified
}

// countLines counts non-empty lines in content
func countLines(content string) int {
	if content == "" {
		return 0
	}
	
	lines := strings.Split(content, "\n")
	count := 0
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}
