package install

import (
	"context"
	"fmt"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/repository/filesystem"
)

// InstallerService orchestrates the complete installation process
type InstallerService interface {
	// Install executes the complete installation workflow
	Install(ctx context.Context, opts *InstallOptions) (*InstallResult, error)
}

// InstallOptions contains all options for installation
type InstallOptions struct {
	// Run selection
	RunID       string
	RunsBaseDir string
	
	// Target
	CursorRulesPath string
	
	// Filtering
	IncludeCategories []string
	IncludeGroups     []string
	CharterOnly       bool
	CategoriesOnly    bool
	
	// Strategy
	Strategy InstallStrategy
	Force    bool
	
	// Backup
	CreateBackup bool
	PruneOldBackups bool
	BackupRetentionDays int
}

// InstallResult contains the complete result of an installation
type InstallResult struct {
	Plan  *InstallPlan
	Apply *ApplyResult
	Stats *InstallStats
	
	// Overall status
	Success bool
	Error   error
}

// DefaultInstaller is the default implementation
type DefaultInstaller struct {
	planner       InstallPlanner
	backupMgr     BackupManager
	applier       RuleApplier
	collector     StatsCollector
	runRepo       *filesystem.RunRepository
}

// NewInstaller creates a new installer service
func NewInstaller(
	categoryRepo *filesystem.CategoryRepository,
	specRepo *filesystem.SpecRepository,
	fileRepo *filesystem.FileRepository,
	runRepo *filesystem.RunRepository,
) InstallerService {
	return &DefaultInstaller{
		planner:   NewPlanner(categoryRepo, specRepo, fileRepo, runRepo),
		backupMgr: NewBackupManager(fileRepo),
		applier:   NewApplier(fileRepo),
		collector: NewCollector(),
		runRepo:   runRepo,
	}
}

// Install executes the complete installation workflow
func (i *DefaultInstaller) Install(ctx context.Context, opts *InstallOptions) (*InstallResult, error) {
	result := &InstallResult{}
	
	// Phase 1: Planning
	planOpts := &PlanOptions{
		RunID:             opts.RunID,
		RunsBaseDir:       opts.RunsBaseDir,
		IncludeCategories: opts.IncludeCategories,
		IncludeGroups:     opts.IncludeGroups,
		CharterOnly:       opts.CharterOnly,
		CategoriesOnly:    opts.CategoriesOnly,
		CursorRulesPath:   opts.CursorRulesPath,
		Strategy:          opts.Strategy,
		Force:             opts.Force,
	}
	
	plan, err := i.planner.PlanInstallation(ctx, planOpts)
	if err != nil {
		result.Success = false
		result.Error = fmt.Errorf("planning failed: %w", err)
		return result, err
	}
	result.Plan = plan
	
	// Phase 2: Backup (if required and enabled)
	var backupPath string
	if plan.RequiresBackup && opts.CreateBackup {
		backupPath, err = i.backupMgr.CreateBackup(ctx, opts.CursorRulesPath)
		if err != nil {
			// Rollback not needed as we haven't modified anything yet
			result.Success = false
			result.Error = fmt.Errorf("backup failed: %w", err)
			return result, err
		}
	}
	
	// Phase 3: Apply rules
	applyResult, err := i.applier.Apply(ctx, plan)
	if err != nil {
		// Attempt rollback if we have a backup
		if backupPath != "" {
			if rollbackErr := i.backupMgr.RestoreBackup(ctx, backupPath, opts.CursorRulesPath); rollbackErr != nil {
				result.Success = false
				result.Error = fmt.Errorf("apply failed and rollback failed: %w (original error: %v)", rollbackErr, err)
				return result, result.Error
			}
		}
		
		result.Success = false
		result.Error = fmt.Errorf("apply failed: %w", err)
		return result, err
	}
	
	// Update apply result with backup info
	if backupPath != "" {
		applyResult.BackupCreated = true
		applyResult.BackupPath = backupPath
	}
	result.Apply = applyResult
	
	// Phase 4: Collect statistics
	stats, err := i.collector.CollectStats(ctx, plan, applyResult)
	if err != nil {
		// Don't fail the installation for stats collection errors
		// Just log and continue
		stats = &InstallStats{
			Success:    true,
			TotalRules: applyResult.RulesInstalled,
			RunID:      plan.RunID,
			Strategy:   plan.Strategy,
			Warnings:   []string{fmt.Sprintf("stats collection failed: %v", err)},
		}
	}
	result.Stats = stats
	
	// Phase 5: Update run manifest with installation timestamp
	if err := i.updateRunManifest(ctx, plan.RunID, opts.RunsBaseDir); err != nil {
		// Don't fail installation for manifest update errors
		result.Stats.Warnings = append(result.Stats.Warnings, 
			fmt.Sprintf("failed to update run manifest: %v", err))
	}
	
	// Phase 6: Cleanup old backups if requested
	if opts.PruneOldBackups && opts.BackupRetentionDays > 0 {
		if err := i.backupMgr.CleanupOldBackups(ctx, opts.CursorRulesPath, opts.BackupRetentionDays); err != nil {
			result.Stats.Warnings = append(result.Stats.Warnings,
				fmt.Sprintf("failed to cleanup old backups: %v", err))
		}
	}
	
	result.Success = true
	return result, nil
}

// updateRunManifest updates the run manifest with installation timestamp
func (i *DefaultInstaller) updateRunManifest(ctx context.Context, runID, runsBaseDir string) error {
	return i.runRepo.UpdateRun(ctx, runID, func(entry *domain.RunManifestEntry) error {
		entry.LastInstalledAt = time.Now().UTC()
		return nil
	})
}
