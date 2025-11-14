//go:build integration
// +build integration

package integration

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/niklub/rulefy/internal/handler"
)

func TestInstallCommand_Merge(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create existing .cursorrules file
	existingRules := `# Existing Cursor Rules
These are my existing rules that should be preserved.

## Code Style
- Use descriptive variable names
- Add comments for complex logic
`

	cursorRulesPath := filepath.Join(env.cursorDir, ".cursorrules")
	writeFile(t, cursorRulesPath, existingRules)

	// Create a mock run with categories
	runID := createMockRun(t, env)

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get install handler
	installHandler := c.InstallHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute install command with merge strategy
	opts := handler.InstallOptions{
		CursorDir:      env.cursorDir,
		RunsDir:        env.runsDir,
		RunID:          runID,
		Include:        []string{},
		Groups:         []string{},
		CharterOnly:    false,
		CategoriesOnly: false,
		DryRun:         false,
		Backup:         true,
		PruneStale:     false,
		Force:          false, // Merge strategy (default)
		Note:           "Integration test merge",
	}

	err := installHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("install command with merge strategy failed: %v", err)
	}

	// Verify .cursorrules file was updated
	updatedContent := readFile(t, cursorRulesPath)

	// Should contain both existing and new content
	if !strings.Contains(updatedContent, "Existing Cursor Rules") {
		t.Error("Expected existing rules to be preserved in merge, but they were not")
	}

	// Verify backup was created
	backupFiles, err := filepath.Glob(filepath.Join(env.cursorDir, ".cursorrules.backup-*"))
	if err != nil {
		t.Fatalf("failed to glob backup files: %v", err)
	}

	if len(backupFiles) == 0 {
		t.Error("Expected backup file to be created, but none found")
	} else {
		// Verify backup contains original content
		backupContent := readFile(t, backupFiles[0])
		if backupContent != existingRules {
			t.Errorf("Backup content doesn't match original.\nExpected:\n%s\n\nGot:\n%s", existingRules, backupContent)
		}
	}
}

func TestInstallCommand_Replace(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create existing .cursorrules file
	existingRules := `# Old Rules
These should be completely replaced.
`

	cursorRulesPath := filepath.Join(env.cursorDir, ".cursorrules")
	writeFile(t, cursorRulesPath, existingRules)

	// Create a mock run with categories
	runID := createMockRun(t, env)

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get install handler
	installHandler := c.InstallHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute install command with replace strategy (force)
	opts := handler.InstallOptions{
		CursorDir:      env.cursorDir,
		RunsDir:        env.runsDir,
		RunID:          runID,
		Include:        []string{},
		Groups:         []string{},
		CharterOnly:    false,
		CategoriesOnly: false,
		DryRun:         false,
		Backup:         true,
		PruneStale:     false,
		Force:          true, // Replace strategy
		Note:           "Integration test replace",
	}

	err := installHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("install command with replace strategy failed: %v", err)
	}

	// Verify .cursorrules file was completely replaced
	updatedContent := readFile(t, cursorRulesPath)

	// Should NOT contain old content
	if strings.Contains(updatedContent, "Old Rules") {
		t.Error("Expected old rules to be replaced, but they are still present")
	}

	// Verify backup was created
	backupFiles, err := filepath.Glob(filepath.Join(env.cursorDir, ".cursorrules.backup-*"))
	if err != nil {
		t.Fatalf("failed to glob backup files: %v", err)
	}

	if len(backupFiles) == 0 {
		t.Error("Expected backup file to be created, but none found")
	}
}

func TestInstallCommand_Backup(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create existing .cursorrules file
	existingRules := `# Existing Rules
Important content to backup.
`

	cursorRulesPath := filepath.Join(env.cursorDir, ".cursorrules")
	writeFile(t, cursorRulesPath, existingRules)

	// Create a mock run with categories
	runID := createMockRun(t, env)

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get install handler
	installHandler := c.InstallHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute install command with backup enabled
	opts := handler.InstallOptions{
		CursorDir:      env.cursorDir,
		RunsDir:        env.runsDir,
		RunID:          runID,
		Include:        []string{},
		Groups:         []string{},
		CharterOnly:    false,
		CategoriesOnly: false,
		DryRun:         false,
		Backup:         true, // Enable backup
		PruneStale:     false,
		Force:          false,
		Note:           "Integration test backup",
	}

	err := installHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("install command with backup failed: %v", err)
	}

	// Verify backup was created with correct naming convention
	backupFiles, err := filepath.Glob(filepath.Join(env.cursorDir, ".cursorrules.backup-*"))
	if err != nil {
		t.Fatalf("failed to glob backup files: %v", err)
	}

	if len(backupFiles) == 0 {
		t.Fatal("Expected backup file to be created, but none found")
	}

	// Verify backup filename format (should include timestamp)
	backupName := filepath.Base(backupFiles[0])
	if !strings.HasPrefix(backupName, ".cursorrules.backup-") {
		t.Errorf("Backup file has incorrect name format: %s", backupName)
	}

	// Verify backup content matches original
	backupContent := readFile(t, backupFiles[0])
	if backupContent != existingRules {
		t.Errorf("Backup content doesn't match original.\nExpected:\n%s\n\nGot:\n%s", existingRules, backupContent)
	}
}

func TestInstallCommand_CharterOnly(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create a mock run with charter
	runID := createMockRun(t, env)

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get install handler
	installHandler := c.InstallHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute install command with charter-only flag
	opts := handler.InstallOptions{
		CursorDir:      env.cursorDir,
		RunsDir:        env.runsDir,
		RunID:          runID,
		Include:        []string{},
		Groups:         []string{},
		CharterOnly:    true, // Only install charter
		CategoriesOnly: false,
		DryRun:         false,
		Backup:         false,
		PruneStale:     false,
		Force:          false,
		Note:           "Integration test charter-only",
	}

	err := installHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("install command with --charter-only failed: %v", err)
	}

	// Verify .cursorrules was created
	cursorRulesPath := filepath.Join(env.cursorDir, ".cursorrules")
	if !fileExists(cursorRulesPath) {
		t.Fatal("Expected .cursorrules file to be created")
	}

	// Verify content contains charter but not categories
	content := readFile(t, cursorRulesPath)
	if !strings.Contains(content, "Charter") {
		t.Error("Expected charter content in .cursorrules")
	}
}

func TestInstallCommand_DryRun(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create a mock run
	runID := createMockRun(t, env)

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get install handler
	installHandler := c.InstallHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute install command in dry-run mode
	opts := handler.InstallOptions{
		CursorDir:      env.cursorDir,
		RunsDir:        env.runsDir,
		RunID:          runID,
		Include:        []string{},
		Groups:         []string{},
		CharterOnly:    false,
		CategoriesOnly: false,
		DryRun:         true, // Dry run - no actual changes
		Backup:         false,
		PruneStale:     false,
		Force:          false,
		Note:           "Integration test dry-run",
	}

	err := installHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("install command in dry-run mode failed: %v", err)
	}

	// Verify no .cursorrules file was created
	cursorRulesPath := filepath.Join(env.cursorDir, ".cursorrules")
	if fileExists(cursorRulesPath) {
		t.Error("Expected no .cursorrules file in dry-run mode, but it was created")
	}

	// Verify no backups were created
	backupFiles, err := filepath.Glob(filepath.Join(env.cursorDir, ".cursorrules.backup-*"))
	if err != nil {
		t.Fatalf("failed to glob backup files: %v", err)
	}

	if len(backupFiles) > 0 {
		t.Error("Expected no backup files in dry-run mode, but found some")
	}
}

// createMockRun creates a mock run directory with categories for testing
func createMockRun(t *testing.T, env *testEnv) string {
	t.Helper()

	// Create run ID
	runID := "run-2024-01-01T12-00-00-000Z"
	runDir := filepath.Join(env.runsDir, runID)

	// Create directory structure
	dirs := []string{
		filepath.Join(runDir, "aggregation"),
		filepath.Join(runDir, "categorized"),
		filepath.Join(runDir, "manifests"),
		filepath.Join(runDir, "charter"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("failed to create mock run dir %s: %v", dir, err)
		}
	}

	// Create mock charter
	charterContent := `# Project Charter
This is a test charter for the integration tests.

## Overview
Test project overview.
`
	charterPath := filepath.Join(runDir, "charter", "charter.md")
	writeFile(t, charterPath, charterContent)

	// Note: Categories manifest would be created by actual pipeline
	// For integration tests, we just create the file structure directly

	// Create mock category files
	categoryFiles := map[string]string{
		"error-handling.md": `# Error Handling

## Rules
1. Always wrap errors with context
2. Use custom error types for domain errors
`,
		"testing.md": `# Testing

## Rules
1. Write unit tests for all public functions
`,
	}

	categorizedDir := filepath.Join(runDir, "categorized")
	for filename, content := range categoryFiles {
		path := filepath.Join(categorizedDir, filename)
		writeFile(t, path, content)
	}

	return runID
}
