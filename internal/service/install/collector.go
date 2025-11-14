package install

import (
	"context"
	"fmt"
	"time"
)

// StatsCollector collects installation statistics
type StatsCollector interface {
	// CollectStats gathers statistics from plan and result
	CollectStats(ctx context.Context, plan *InstallPlan, result *ApplyResult) (*InstallStats, error)
}

// InstallStats contains comprehensive installation statistics
type InstallStats struct {
	// Summary
	Success        bool
	TotalRules     int
	CategoryRules  int
	CharterIncluded bool
	
	// File changes
	LinesAdded     int
	LinesModified  int
	LinesRemoved   int
	FinalFileSize  int64
	
	// Backup info
	BackupCreated  bool
	BackupPath     string
	
	// Run info
	RunID          string
	Strategy       InstallStrategy
	
	// Filters applied
	FilteredGroups []string
	FilteredIDs    []string
	
	// Warnings
	Conflicts      []string
	Warnings       []string
	
	// Timing
	Duration       time.Duration
	Timestamp      time.Time
}

// DefaultCollector is the default implementation
type DefaultCollector struct{}

// NewCollector creates a new stats collector
func NewCollector() StatsCollector {
	return &DefaultCollector{}
}

// CollectStats gathers installation statistics
func (c *DefaultCollector) CollectStats(ctx context.Context, plan *InstallPlan, result *ApplyResult) (*InstallStats, error) {
	if plan == nil {
		return nil, fmt.Errorf("plan cannot be nil")
	}
	
	if result == nil {
		return nil, fmt.Errorf("result cannot be nil")
	}
	
	stats := &InstallStats{
		Success:         true,
		TotalRules:      result.RulesInstalled,
		CategoryRules:   len(plan.CategoryRules),
		CharterIncluded: plan.CharterRule != nil,
		LinesAdded:      result.LinesAdded,
		LinesModified:   result.LinesModified,
		LinesRemoved:    result.LinesRemoved,
		FinalFileSize:   result.FinalSize,
		BackupCreated:   result.BackupCreated,
		BackupPath:      result.BackupPath,
		RunID:           plan.RunID,
		Strategy:        plan.Strategy,
		FilteredGroups:  plan.FilterGroups,
		FilteredIDs:     plan.FilterInclude,
		Conflicts:       plan.Conflicts,
		Warnings:        plan.Warnings,
		Duration:        result.Duration,
		Timestamp:       time.Now().UTC(),
	}
	
	return stats, nil
}

// FormatSummary formats statistics as a human-readable summary
func (s *InstallStats) FormatSummary() string {
	var summary string
	
	if s.Success {
		summary += fmt.Sprintf("Successfully installed %d rule(s)\n", s.TotalRules)
	} else {
		summary += "Installation failed\n"
	}
	
	if s.CategoryRules > 0 {
		summary += fmt.Sprintf("  - %d categorized rules\n", s.CategoryRules)
	}
	
	if s.CharterIncluded {
		summary += "  - 1 charter rule\n"
	}
	
	summary += fmt.Sprintf("\nFile changes:\n")
	summary += fmt.Sprintf("  - Lines added: %d\n", s.LinesAdded)
	if s.LinesModified > 0 {
		summary += fmt.Sprintf("  - Lines modified: %d\n", s.LinesModified)
	}
	if s.LinesRemoved > 0 {
		summary += fmt.Sprintf("  - Lines removed: %d\n", s.LinesRemoved)
	}
	summary += fmt.Sprintf("  - Final size: %d bytes\n", s.FinalFileSize)
	
	if s.BackupCreated {
		summary += fmt.Sprintf("\nBackup created: %s\n", s.BackupPath)
	}
	
	summary += fmt.Sprintf("\nRun: %s\n", s.RunID)
	summary += fmt.Sprintf("Strategy: %s\n", s.Strategy)
	summary += fmt.Sprintf("Duration: %v\n", s.Duration)
	
	if len(s.FilteredGroups) > 0 {
		summary += fmt.Sprintf("Filtered groups: %v\n", s.FilteredGroups)
	}
	
	if len(s.Conflicts) > 0 {
		summary += fmt.Sprintf("\nWarning: %d potential conflicts detected\n", len(s.Conflicts))
	}
	
	if len(s.Warnings) > 0 {
		summary += fmt.Sprintf("Warning: %d warnings\n", len(s.Warnings))
	}
	
	return summary
}
