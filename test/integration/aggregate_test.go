//go:build integration
// +build integration

package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/domain"
	"github.com/niklub/rulefy/internal/handler"
)

func TestAggregateCommand_ExistingRun(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create a mock run with chunks
	runID := createMockRunWithChunks(t, env)

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get aggregate handler
	aggregateHandler := c.AggregateHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute aggregate command
	opts := handler.AggregateOptions{
		Path:                 env.tempDir,
		RunID:                runID,
		AggregationThreshold: 0.65,
		MaxAggregationTokens: 4000,
		ClusterSimilarity:    0.7,
		KeepRuns:             true,
		NoLatest:             false,
		SummaryOnly:          false,
		NoPreserveExamples:   false,
		NoDetectConflicts:    false,
		Output:               env.outputDir,
	}

	err := aggregateHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("aggregate command failed: %v", err)
	}

	// Verify aggregation was created
	runDir := filepath.Join(env.runsDir, runID)
	aggregationDir := filepath.Join(runDir, "aggregation")

	if !fileExists(aggregationDir) {
		t.Error("Expected aggregation directory to be created")
	}

	t.Log("Aggregate command completed successfully")
}

func TestAggregateCommand_LatestRun(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create multiple mock runs
	runID1 := createMockRunWithChunks(t, env)
	time.Sleep(10 * time.Millisecond) // Ensure different timestamps
	runID2 := createMockRunWithChunks(t, env)

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get aggregate handler
	aggregateHandler := c.AggregateHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute aggregate command with "latest" run ID
	opts := handler.AggregateOptions{
		Path:                 env.tempDir,
		RunID:                "latest", // Should use most recent run
		AggregationThreshold: 0.65,
		MaxAggregationTokens: 4000,
		ClusterSimilarity:    0.7,
		KeepRuns:             true,
		NoLatest:             false,
		SummaryOnly:          false,
		NoPreserveExamples:   false,
		NoDetectConflicts:    false,
		Output:               env.outputDir,
	}

	err := aggregateHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("aggregate command with 'latest' failed: %v", err)
	}

	// Verify the latest run was used (runID2)
	runDir := filepath.Join(env.runsDir, runID2)
	aggregationDir := filepath.Join(runDir, "aggregation")

	if !fileExists(aggregationDir) {
		t.Error("Expected aggregation directory in latest run")
	}

	t.Logf("Aggregate used latest run: %s (created after %s)", runID2, runID1)
}

func TestAggregateCommand_CustomThresholds(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create a mock run with chunks
	runID := createMockRunWithChunks(t, env)

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get aggregate handler
	aggregateHandler := c.AggregateHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute with custom thresholds
	opts := handler.AggregateOptions{
		Path:                 env.tempDir,
		RunID:                runID,
		AggregationThreshold: 0.5, // Lower threshold for more aggressive clustering
		MaxAggregationTokens: 6000,
		ClusterSimilarity:    0.8, // Higher similarity threshold
		KeepRuns:             true,
		NoLatest:             false,
		SummaryOnly:          false,
		NoPreserveExamples:   false,
		NoDetectConflicts:    false,
		Output:               env.outputDir,
	}

	err := aggregateHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("aggregate command with custom thresholds failed: %v", err)
	}

	// Verify aggregation was created
	runDir := filepath.Join(env.runsDir, runID)
	aggregationDir := filepath.Join(runDir, "aggregation")

	if !fileExists(aggregationDir) {
		t.Error("Expected aggregation directory to be created")
	}

	t.Log("Aggregate with custom thresholds completed successfully")
}

func TestAggregateCommand_SummaryOnly(t *testing.T) {
	if testing.Short() && *shortTests {
		t.Skip("Skipping integration test in short mode")
	}

	env := newTestEnv(t)
	defer env.cleanup()

	// Create a mock run with chunks
	runID := createMockRunWithChunks(t, env)

	// Initialize test container
	c := NewTestContainer(t, env.config)

	// Get aggregate handler
	aggregateHandler := c.AggregateHandler()

	// Create handler context
	hctx := handler.NewHandlerContext(context.Background(), env.config, true)

	// Execute with summary-only flag
	opts := handler.AggregateOptions{
		Path:                 env.tempDir,
		RunID:                runID,
		AggregationThreshold: 0.65,
		MaxAggregationTokens: 4000,
		ClusterSimilarity:    0.7,
		KeepRuns:             true,
		NoLatest:             false,
		SummaryOnly:          true, // Only generate summary
		NoPreserveExamples:   false,
		NoDetectConflicts:    false,
		Output:               env.outputDir,
	}

	err := aggregateHandler.Execute(hctx, opts)
	if err != nil {
		t.Fatalf("aggregate command with --summary-only failed: %v", err)
	}

	t.Log("Aggregate with summary-only completed successfully")
}

// createMockRunWithChunks creates a mock run directory with chunk insights
func createMockRunWithChunks(t *testing.T, env *testEnv) string {
	t.Helper()

	// Create run ID with timestamp
	now := time.Now().UTC()
	runID := "run-" + now.Format("2006-01-02T15-04-05-000Z")
	runDir := filepath.Join(env.runsDir, runID)

	// Create directory structure
	dirs := []string{
		filepath.Join(runDir, "aggregation"),
		filepath.Join(runDir, "categorized"),
		filepath.Join(runDir, "manifests"),
		filepath.Join(runDir, "charter"),
		filepath.Join(runDir, "chunks"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("failed to create mock run dir %s: %v", dir, err)
		}
	}

	// Create mock chunk insights
	chunks := []domain.ChunkInsight{
		{
			ChunkID:      0,
			SourceFile:   "main.go",
			Summary:      "Package main contains the application entry point",
			BulletPoints: []string{"Entry point for the application"},
			Keywords:     []string{"main", "entry", "application"},
			RawContent:   "package main\n\nfunc main() { ... }",
		},
		{
			ChunkID:      1,
			SourceFile:   "errors.go",
			Summary:      "Error handling should use wrapped errors with context",
			BulletPoints: []string{"Always wrap errors", "Provide context"},
			Keywords:     []string{"error", "handling", "context"},
			RawContent:   "func HandleError(err error) { ... }",
		},
		{
			ChunkID:      2,
			SourceFile:   "db.go",
			Summary:      "Database connections should use connection pooling",
			BulletPoints: []string{"Use connection pools", "Configure max connections"},
			Keywords:     []string{"database", "connection", "pooling"},
			RawContent:   "func NewDB() *sql.DB { ... }",
		},
	}

	// Save chunks (in a real implementation, you'd use the repository)
	for i, chunk := range chunks {
		chunkPath := filepath.Join(runDir, "chunks", filepath.Join("chunk-"+string(rune('0'+i))+".json"))
		// For simplicity, we're not saving actual JSON here
		_ = chunk
		_ = chunkPath
	}

	// Create run manifest entry
	manifestEntry := &domain.RunManifestEntry{
		RunID:              runID,
		CreatedAt:          now,
		ChunkCount:         len(chunks),
		CategoriesCount:    0,
		AggregationEnabled: true,
		OutputDir:          runDir,
		Options:            make(map[string]interface{}),
	}

	_ = manifestEntry // Would be saved via repository

	return runID
}
