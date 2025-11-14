//go:build integration
// +build integration

package integration

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/config"
)

var (
	updateGolden = flag.Bool("update", false, "update golden files")
	shortTests   = flag.Bool("short", false, "run only fast tests")
)

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(m.Run())
}

// testEnv manages test environment with temp directories
type testEnv struct {
	tempDir    string
	runsDir    string
	outputDir  string
	cursorDir  string
	specsDir   string
	config     *config.Config
	t          *testing.T
	cleanupFns []func()
}

// newTestEnv creates a new test environment with temp directories
func newTestEnv(t *testing.T) *testEnv {
	t.Helper()

	// Create temp directory
	tempDir, err := os.MkdirTemp("", "rulefy-integration-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	// Create subdirectories
	runsDir := filepath.Join(tempDir, "rulefy_rules")
	outputDir := filepath.Join(tempDir, "output")
	cursorDir := filepath.Join(tempDir, ".cursor")
	specsDir := filepath.Join(outputDir, "specs")

	for _, dir := range []string{runsDir, outputDir, cursorDir, specsDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			os.RemoveAll(tempDir)
			t.Fatalf("failed to create dir %s: %v", dir, err)
		}
	}

	// Create test config
	cfg := &config.Config{
		LogLevel:    "info",
		Environment: "test",
		OutputDir:   outputDir,
		Providers: config.ProviderConfig{
			DefaultProvider: "anthropic",
			AnthropicAPIKey: "test-api-key-12345",
			OpenAIAPIKey:    "test-openai-key",
			Timeout:         30 * time.Second,
		},
		Pipeline: config.PipelineConfig{
			DefaultChunkSize:   8000,
			MaxConcurrency:     3,
			ChunkDelay:         0,
			AggregationEnabled: true,
		},
		Analysis: config.AnalysisConfig{
			ChunkSize:        8000,
			ChunkOverlap:     200,
			MaxKeywords:      50,
			MinKeywordLength: 3,
			StopWordsEnabled: true,
		},
		Clustering: config.ClusteringConfig{
			SimilarityThreshold: 0.65,
			MaxClusterSize:      100,
		},
		Aggregation: config.AggregationConfig{
			ChunkThreshold:    10,
			MaxOutputTokens:   4000,
			PreserveExamples:  true,
			ConflictDetection: true,
			IncludeRawSources: true,
		},
		LLM: config.LLMConfig{
			DefaultModel:  "claude-3-5-sonnet-20241022",
			MaxTokens:     4000,
			Temperature:   0.3,
			ContextWindow: 200000,
			CostCeiling:   10.0,
			Cache: config.CacheConfig{
				Enabled:    false,
				MaxSize:    100,
				DefaultTTL: 1 * time.Hour,
			},
			RateLimit: config.RateLimitConfig{
				Enabled:           false,
				RequestsPerMinute: 60,
				TokensPerMinute:   100000,
			},
			Retry: config.RetryConfig{
				MaxRetries:     3,
				InitialBackoff: 1 * time.Second,
				MaxBackoff:     30 * time.Second,
				Multiplier:     2.0,
			},
		},
		Telemetry: config.TelemetryConfig{
			Enabled:      false,
			OTLPEndpoint: "",
			ServiceName:  "rulefy-test",
		},
	}

	env := &testEnv{
		tempDir:    tempDir,
		runsDir:    runsDir,
		outputDir:  outputDir,
		cursorDir:  cursorDir,
		specsDir:   specsDir,
		config:     cfg,
		t:          t,
		cleanupFns: []func(){},
	}

	return env
}

// cleanup removes temp directories and runs cleanup functions
func (e *testEnv) cleanup() {
	e.t.Helper()

	// Run registered cleanup functions
	for i := len(e.cleanupFns) - 1; i >= 0; i-- {
		e.cleanupFns[i]()
	}

	// Remove temp directory
	if err := os.RemoveAll(e.tempDir); err != nil {
		e.t.Logf("warning: failed to cleanup temp dir: %v", err)
	}
}

// addCleanup registers a cleanup function
func (e *testEnv) addCleanup(fn func()) {
	e.cleanupFns = append(e.cleanupFns, fn)
}

// copyFixture copies test fixture to working directory
func (e *testEnv) copyFixture(src, dest string) error {
	e.t.Helper()

	// Get absolute paths
	if !filepath.IsAbs(src) {
		// Fixtures are relative to test/integration/testdata/fixtures
		testDir := getTestDataDir()
		src = filepath.Join(testDir, "fixtures", src)
	}

	if !filepath.IsAbs(dest) {
		dest = filepath.Join(e.tempDir, dest)
	}

	return copyDir(src, dest)
}

// createSampleRepo creates a minimal test repository
func (e *testEnv) createSampleRepo() (string, error) {
	e.t.Helper()

	repoPath := filepath.Join(e.tempDir, "sample-repo")
	if err := os.MkdirAll(repoPath, 0755); err != nil {
		return "", fmt.Errorf("creating repo dir: %w", err)
	}

	// Create basic file structure
	files := map[string]string{
		"README.md": `# Sample Repository
This is a test repository for integration tests.
`,
		"main.go": `package main

import "fmt"

func main() {
	fmt.Println("Hello, Rulefy!")
}
`,
		"go.mod": `module github.com/test/sample-repo

go 1.21
`,
		"pkg/api/handler.go": `package api

// Handler handles HTTP requests
type Handler struct {
	db Database
}

// Database interface for data access
type Database interface {
	Get(id string) (interface{}, error)
	Save(data interface{}) error
}
`,
		"pkg/api/response.go": `package api

// Response represents API response
type Response struct {
	Status  string      ` + "`json:\"status\"`" + `
	Data    interface{} ` + "`json:\"data\"`" + `
	Message string      ` + "`json:\"message,omitempty\"`" + `
}
`,
	}

	for path, content := range files {
		fullPath := filepath.Join(repoPath, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			return "", fmt.Errorf("creating dir for %s: %w", path, err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			return "", fmt.Errorf("writing %s: %w", path, err)
		}
	}

	return repoPath, nil
}

// compareGoldenFile compares output with golden file
func compareGoldenFile(t *testing.T, actual, goldenPath string) {
	t.Helper()

	// Get absolute golden path
	if !filepath.IsAbs(goldenPath) {
		testDir := getTestDataDir()
		goldenPath = filepath.Join(testDir, "golden", goldenPath)
	}

	if *updateGolden {
		// Update golden file
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0755); err != nil {
			t.Fatalf("failed to create golden dir: %v", err)
		}
		if err := os.WriteFile(goldenPath, []byte(actual), 0644); err != nil {
			t.Fatalf("failed to update golden file %s: %v", goldenPath, err)
		}
		t.Logf("Updated golden file: %s", goldenPath)
		return
	}

	// Read golden file
	golden, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("failed to read golden file %s: %v", goldenPath, err)
	}

	// Normalize both
	actualNorm := normalizeContent(actual)
	goldenNorm := normalizeContent(string(golden))

	if actualNorm != goldenNorm {
		t.Errorf("Output does not match golden file %s\nGot:\n%s\n\nExpected:\n%s\n\nDiff:\n%s",
			goldenPath, actual, string(golden), diff(goldenNorm, actualNorm))
	}
}

// compareGoldenJSON compares JSON output with golden file
func compareGoldenJSON(t *testing.T, actual interface{}, goldenPath string) {
	t.Helper()

	// Marshal actual to pretty JSON
	actualJSON, err := json.MarshalIndent(actual, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal actual JSON: %v", err)
	}

	compareGoldenFile(t, string(actualJSON), goldenPath)
}

// normalizeContent normalizes content for comparison
func normalizeContent(content string) string {
	// Replace timestamps
	content = replaceTimestamps(content)

	// Replace run IDs
	content = replaceRunIDs(content)

	// Normalize line endings
	content = strings.ReplaceAll(content, "\r\n", "\n")

	// Trim trailing whitespace
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	content = strings.Join(lines, "\n")

	return strings.TrimSpace(content)
}

// replaceTimestamps replaces ISO 8601 timestamps with placeholders
func replaceTimestamps(content string) string {
	// Match ISO 8601 timestamps
	re := regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{3})?Z?`)
	return re.ReplaceAllString(content, "TIMESTAMP")
}

// replaceRunIDs replaces run IDs with placeholders
func replaceRunIDs(content string) string {
	// Match run-YYYY-MM-DDTHH-MM-SS-MMMZ format
	re := regexp.MustCompile(`run-\d{4}-\d{2}-\d{2}T\d{2}-\d{2}-\d{2}-\d{3}Z`)
	return re.ReplaceAllString(content, "RUN_ID")
}

// diff returns a simple diff of two strings
func diff(expected, actual string) string {
	expLines := strings.Split(expected, "\n")
	actLines := strings.Split(actual, "\n")

	var result []string
	maxLines := len(expLines)
	if len(actLines) > maxLines {
		maxLines = len(actLines)
	}

	for i := 0; i < maxLines; i++ {
		var expLine, actLine string
		if i < len(expLines) {
			expLine = expLines[i]
		}
		if i < len(actLines) {
			actLine = actLines[i]
		}

		if expLine != actLine {
			result = append(result, fmt.Sprintf("Line %d:", i+1))
			result = append(result, fmt.Sprintf("  - %s", expLine))
			result = append(result, fmt.Sprintf("  + %s", actLine))
		}
	}

	if len(result) == 0 {
		return "No differences found"
	}

	return strings.Join(result, "\n")
}

// getTestDataDir returns the testdata directory path
func getTestDataDir() string {
	// Get current working directory
	cwd, _ := os.Getwd()
	return filepath.Join(cwd, "test", "integration", "testdata")
}

// copyDir recursively copies a directory
func copyDir(src, dst string) error {
	// Get source info
	srcInfo, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("stat source: %w", err)
	}

	// Create destination
	if err := os.MkdirAll(dst, srcInfo.Mode()); err != nil {
		return fmt.Errorf("create destination: %w", err)
	}

	// Read directory contents
	entries, err := os.ReadDir(src)
	if err != nil {
		return fmt.Errorf("read directory: %w", err)
	}

	// Copy each entry
	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// copyFile copies a single file
func copyFile(src, dst string) error {
	srcFile, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read source: %w", err)
	}

	srcInfo, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("stat source: %w", err)
	}

	if err := os.WriteFile(dst, srcFile, srcInfo.Mode()); err != nil {
		return fmt.Errorf("write destination: %w", err)
	}

	return nil
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// readFile reads a file and returns its content
func readFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file %s: %v", path, err)
	}

	return string(content)
}

// writeFile writes content to a file
func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("failed to create dir for %s: %v", path, err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write file %s: %v", path, err)
	}
}

// createMockContext creates a mock context for testing
func createMockContext(t *testing.T) context.Context {
	t.Helper()
	return context.Background()
}
