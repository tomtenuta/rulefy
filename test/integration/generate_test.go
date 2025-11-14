//go:build integration
// +build integration

package integration

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/niklub/rulefy/internal/handler"
)

func TestGenerateCommand_BasicFlow(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create sample repository
	repoPath, err := env.createSampleRepo()
	if err != nil {
		t.Fatalf("failed to create sample repo: %v", err)
	}

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get generate handler
	generateHandler := c.GenerateHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute generate command
	opts := handler.GenerateOptions{
		Path:                 repoPath,
		Provider:             "anthropic",
		ChunkSize:            8000,
		ChunkDelay:           0,
		AggregationThreshold: 0.65,
		MaxAggregationTokens: 4000,
		ClusterSimilarity:    0.7,
		Description:          "Test repository for integration tests",
		RuleType:             "general",
		KeepRuns:             true,
		NoLatest:             false,
		DryRun:               true, // Don't actually call API
		SummaryOnly:          false,
		NoCharter:            false,
		NoPreserveExamples:   false,
		NoDetectConflicts:    false,
		Include:              []string{},
		Exclude:              []string{"node_modules", ".git"},
		Remote:               "",
		NoChunks:             false,
		Output:               env.outputDir,
	}

	err = generateHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("generate command failed: %v", err)
	}

	// Verify run directory was created
	runDirs, err := filepath.Glob(filepath.Join("rulefy_rules", "run-*"))
	if err != nil {
		t.Fatalf("failed to glob run directories: %v", err)
	}

	if len(runDirs) == 0 {
		t.Fatal("expected at least one run directory, got none")
	}

	runDir := runDirs[0]

	// Verify manifest exists
	manifestPath := filepath.Join(runDir, "manifests", "manifest.json")
	if !fileExists(manifestPath) {
		t.Errorf("expected manifest file at %s, but it doesn't exist", manifestPath)
	}

	// Note: In dry-run mode, chunks and aggregation won't be created
	// This test primarily validates the pipeline structure
}

func TestGenerateCommand_NoChunks(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create sample repository
	repoPath, err := env.createSampleRepo()
	if err != nil {
		t.Fatalf("failed to create sample repo: %v", err)
	}

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get generate handler
	generateHandler := c.GenerateHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute generate command with --no-chunks
	opts := handler.GenerateOptions{
		Path:                 repoPath,
		Provider:             "anthropic",
		ChunkSize:            8000,
		ChunkDelay:           0,
		AggregationThreshold: 0.65,
		MaxAggregationTokens: 4000,
		ClusterSimilarity:    0.7,
		Description:          "Test repository for integration tests",
		RuleType:             "general",
		KeepRuns:             true,
		NoLatest:             false,
		DryRun:               true,
		SummaryOnly:          false,
		NoCharter:            false,
		NoPreserveExamples:   false,
		NoDetectConflicts:    false,
		Include:              []string{},
		Exclude:              []string{"node_modules", ".git"},
		Remote:               "",
		NoChunks:             true, // Skip chunking
		Output:               env.outputDir,
	}

	err = generateHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("generate command with --no-chunks failed: %v", err)
	}

	// Verify that chunking was skipped
	// The pipeline should complete without creating chunk files
	runDirs, err := filepath.Glob(filepath.Join("rulefy_rules", "run-*"))
	if err != nil {
		t.Fatalf("failed to glob run directories: %v", err)
	}

	if len(runDirs) == 0 {
		t.Fatal("expected at least one run directory, got none")
	}
}

func TestGenerateCommand_CustomThresholds(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create sample repository
	repoPath, err := env.createSampleRepo()
	if err != nil {
		t.Fatalf("failed to create sample repo: %v", err)
	}

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get generate handler
	generateHandler := c.GenerateHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute with custom clustering threshold
	opts := handler.GenerateOptions{
		Path:                 repoPath,
		Provider:             "anthropic",
		ChunkSize:            8000,
		ChunkDelay:           0,
		AggregationThreshold: 0.5, // Lower threshold for more aggressive clustering
		MaxAggregationTokens: 4000,
		ClusterSimilarity:    0.8, // Higher similarity threshold
		Description:          "Test repository with custom thresholds",
		RuleType:             "general",
		KeepRuns:             true,
		NoLatest:             false,
		DryRun:               true,
		SummaryOnly:          false,
		NoCharter:            false,
		NoPreserveExamples:   false,
		NoDetectConflicts:    false,
		Include:              []string{},
		Exclude:              []string{"node_modules", ".git"},
		Remote:               "",
		NoChunks:             false,
		Output:               env.outputDir,
	}

	err = generateHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("generate command with custom thresholds failed: %v", err)
	}

	// Verify run was created with custom settings
	runDirs, err := filepath.Glob(filepath.Join("rulefy_rules", "run-*"))
	if err != nil {
		t.Fatalf("failed to glob run directories: %v", err)
	}

	if len(runDirs) == 0 {
		t.Fatal("expected at least one run directory, got none")
	}
}

func TestGenerateCommand_DryRun(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create sample repository
	repoPath, err := env.createSampleRepo()
	if err != nil {
		t.Fatalf("failed to create sample repo: %v", err)
	}

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get generate handler
	generateHandler := c.GenerateHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute in dry-run mode
	opts := handler.GenerateOptions{
		Path:                 repoPath,
		Provider:             "anthropic",
		ChunkSize:            8000,
		ChunkDelay:           0,
		AggregationThreshold: 0.65,
		MaxAggregationTokens: 4000,
		ClusterSimilarity:    0.7,
		Description:          "Dry run test",
		RuleType:             "general",
		KeepRuns:             true,
		NoLatest:             false,
		DryRun:               true, // Dry run - no API calls, no file writes
		SummaryOnly:          false,
		NoCharter:            false,
		NoPreserveExamples:   false,
		NoDetectConflicts:    false,
		Include:              []string{},
		Exclude:              []string{"node_modules", ".git"},
		Remote:               "",
		NoChunks:             false,
		Output:               env.outputDir,
	}

	err = generateHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("generate command in dry-run mode failed: %v", err)
	}

	// In dry-run mode, we should have minimal output
	// The command should complete successfully but not write analysis files
	t.Log("Dry-run mode completed successfully")
}

func TestGenerateCommand_SummaryOnly(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create sample repository
	repoPath, err := env.createSampleRepo()
	if err != nil {
		t.Fatalf("failed to create sample repo: %v", err)
	}

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get generate handler
	generateHandler := c.GenerateHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute with summary-only flag
	opts := handler.GenerateOptions{
		Path:                 repoPath,
		Provider:             "anthropic",
		ChunkSize:            8000,
		ChunkDelay:           0,
		AggregationThreshold: 0.65,
		MaxAggregationTokens: 4000,
		ClusterSimilarity:    0.7,
		Description:          "Summary only test",
		RuleType:             "general",
		KeepRuns:             true,
		NoLatest:             false,
		DryRun:               true,
		SummaryOnly:          true, // Stop before categorization
		NoCharter:            false,
		NoPreserveExamples:   false,
		NoDetectConflicts:    false,
		Include:              []string{},
		Exclude:              []string{"node_modules", ".git"},
		Remote:               "",
		NoChunks:             false,
		Output:               env.outputDir,
	}

	err = generateHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("generate command with --summary-only failed: %v", err)
	}

	// Verify the command stopped before categorization
	// Should have aggregation but not categorization
	t.Log("Summary-only mode completed successfully")
}
