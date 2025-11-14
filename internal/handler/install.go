package handler

import (
	"fmt"
	"path/filepath"

	"github.com/niklub/rulefy/internal/repository/filesystem"
	"github.com/niklub/rulefy/internal/service/install"
)

// InstallHandler handles the install command
type InstallHandler struct {
	categoryRepo *filesystem.CategoryRepository
	specRepo     *filesystem.SpecRepository
	fileRepo     *filesystem.FileRepository
	runRepo      *filesystem.RunRepository
}

// NewInstallHandler creates a new install handler
func NewInstallHandler(
	categoryRepo *filesystem.CategoryRepository,
	specRepo *filesystem.SpecRepository,
	fileRepo *filesystem.FileRepository,
	runRepo *filesystem.RunRepository,
) *InstallHandler {
	return &InstallHandler{
		categoryRepo: categoryRepo,
		specRepo:     specRepo,
		fileRepo:     fileRepo,
		runRepo:      runRepo,
	}
}

// Execute runs the install command
func (h *InstallHandler) Execute(hctx *HandlerContext, opts InstallOptions) error {
	reporter := hctx.Reporter

	// Print banner
	PrintBanner(reporter, "Installing Cursor rules")

	// Validate options
	if err := h.validateOptions(&opts); err != nil {
		return fmt.Errorf("invalid options: %w", err)
	}

	// Resolve defaults
	if opts.CursorDir == "" {
		opts.CursorDir = ".cursor"
	}

	if opts.RunsDir == "" {
		opts.RunsDir = filepath.Join(opts.CursorDir, "runs")
	}

	cursorRulesPath := filepath.Join(opts.CursorDir, ".cursorrules")

	// Determine strategy
	strategy := install.StrategyMerge
	if opts.Force {
		strategy = install.StrategyReplace
	}

	// Create installer service
	installer := install.NewInstaller(
		h.categoryRepo,
		h.specRepo,
		h.fileRepo,
		h.runRepo,
	)

	// Build installer options
	installOpts := &install.InstallOptions{
		RunID:               opts.RunID,
		RunsBaseDir:         opts.RunsDir,
		CursorRulesPath:     cursorRulesPath,
		IncludeCategories:   opts.Include,
		IncludeGroups:       opts.Groups,
		CharterOnly:         opts.CharterOnly,
		CategoriesOnly:      opts.CategoriesOnly,
		Strategy:            strategy,
		Force:               opts.Force,
		CreateBackup:        opts.Backup,
		PruneOldBackups:     opts.PruneStale,
		BackupRetentionDays: 30, // Default 30 days retention
	}

	// Phase 1: Planning
	reporter.Start("Stage 1/4: Planning installation")

	result, err := installer.Install(hctx.Ctx, installOpts)
	if err != nil {
		reporter.Fail(err)
		return fmt.Errorf("installation failed: %w", err)
	}

	if !result.Success {
		reporter.Fail(result.Error)
		return result.Error
	}

	reporter.Complete(fmt.Sprintf("Planned installation of %d rule(s)", result.Stats.TotalRules))

	// Phase 2: Backup (reported by installer)
	if result.Stats.BackupCreated {
		reporter.Start("Stage 2/4: Creating backup")
		reporter.Complete(fmt.Sprintf("Backup created: %s", filepath.Base(result.Stats.BackupPath)))
	} else {
		reporter.Start("Stage 2/4: Creating backup")
		reporter.Complete("No backup needed (new file)")
	}

	// Phase 3: Applying rules
	reporter.Start("Stage 3/4: Applying rules")
	reporter.Complete(fmt.Sprintf("Applied %d rule(s) using %s strategy", 
		result.Stats.TotalRules, result.Stats.Strategy))

	// Phase 4: Collecting statistics
	reporter.Start("Stage 4/4: Finalizing")
	reporter.Complete(fmt.Sprintf("Installation complete in %v", result.Stats.Duration))

	// Print summary
	h.printSummary(reporter, result, cursorRulesPath)

	// Print warnings if any
	if len(result.Stats.Warnings) > 0 {
		reporter.Warning("Warnings occurred during installation:")
		for _, warning := range result.Stats.Warnings {
			reporter.Warning(fmt.Sprintf("  - %s", warning))
		}
	}

	// Print conflicts if any
	if len(result.Stats.Conflicts) > 0 {
		reporter.Warning("Potential conflicts detected:")
		for _, conflict := range result.Stats.Conflicts {
			reporter.Warning(fmt.Sprintf("  - %s", conflict))
		}
	}

	// Print note if provided
	if opts.Note != "" {
		reporter.Info(fmt.Sprintf("Note: %s", opts.Note))
	}

	// Dry run message
	if opts.DryRun {
		reporter.Warning("DRY RUN: No changes were made")
	}

	return nil
}

// validateOptions validates install options
func (h *InstallHandler) validateOptions(opts *InstallOptions) error {
	// At least one source must be specified
	if opts.CharterOnly && opts.CategoriesOnly {
		return fmt.Errorf("cannot specify both --charter-only and --categories-only")
	}

	// Validate filters
	if opts.CharterOnly && (len(opts.Include) > 0 || len(opts.Groups) > 0) {
		return fmt.Errorf("cannot use category filters with --charter-only")
	}

	return nil
}

// printSummary prints installation summary
func (h *InstallHandler) printSummary(reporter ProgressReporter, result *install.InstallResult, targetPath string) {
	stats := result.Stats

	reporter.Info("")
	reporter.Info("=== Installation Summary ===")
	reporter.Info("")

	// Rules installed
	reporter.Info(fmt.Sprintf("Total rules installed: %d", stats.TotalRules))
	if stats.CategoryRules > 0 {
		reporter.Info(fmt.Sprintf("  - Categorized rules: %d", stats.CategoryRules))
	}
	if stats.CharterIncluded {
		reporter.Info("  - Charter: included")
	}

	// File changes
	reporter.Info("")
	reporter.Info("File changes:")
	if stats.LinesAdded > 0 {
		reporter.Info(fmt.Sprintf("  - Lines added: %d", stats.LinesAdded))
	}
	if stats.LinesModified > 0 {
		reporter.Info(fmt.Sprintf("  - Lines modified: %d", stats.LinesModified))
	}
	if stats.LinesRemoved > 0 {
		reporter.Info(fmt.Sprintf("  - Lines removed: %d", stats.LinesRemoved))
	}
	reporter.Info(fmt.Sprintf("  - Final size: %s", FormatFileSize(stats.FinalFileSize)))

	// Target and backup
	reporter.Info("")
	reporter.Info(fmt.Sprintf("Target: %s", targetPath))
	if stats.BackupCreated {
		reporter.Complete(fmt.Sprintf("Backup: %s", stats.BackupPath))
	}

	// Run info
	reporter.Info("")
	reporter.Info(fmt.Sprintf("Run: %s", stats.RunID))
	reporter.Info(fmt.Sprintf("Strategy: %s", stats.Strategy))

	// Filters
	if len(stats.FilteredGroups) > 0 {
		reporter.Info(fmt.Sprintf("Filtered groups: %v", stats.FilteredGroups))
	}
	if len(stats.FilteredIDs) > 0 {
		reporter.Info(fmt.Sprintf("Filtered categories: %v", stats.FilteredIDs))
	}

	reporter.Info("")
	reporter.Complete(fmt.Sprintf("Installation completed successfully in %v", stats.Duration))
}
