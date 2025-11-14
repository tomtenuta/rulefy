package integration_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEnvironment holds paths and configuration for parity testing
type TestEnvironment struct {
	RootDir         string
	GoBinaryPath    string
	TypeScriptEntry string
	NodeBinary      string
}

// CommandResult holds the output and exit code from running a command
type CommandResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

var testEnv *TestEnvironment

// TestMain sets up the test environment
func TestMain(m *testing.M) {
	// Determine project root (two levels up from this file)
	currentDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get working directory: %v\n", err)
		os.Exit(1)
	}

	// Navigate to project root
	rootDir := filepath.Join(currentDir, "..", "..")

	// Detect Go binary for current platform
	goBinary := detectGoBinary(rootDir)
	if goBinary == "" {
		fmt.Fprintf(os.Stderr, "Go binary not found in %s/bin\n", rootDir)
		os.Exit(1)
	}

	// Find node binary
	nodeBinary, err := exec.LookPath("node")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Node.js not found in PATH: %v\n", err)
		os.Exit(1)
	}

	testEnv = &TestEnvironment{
		RootDir:         rootDir,
		GoBinaryPath:    goBinary,
		TypeScriptEntry: filepath.Join(rootDir, "lib", "index.js"),
		NodeBinary:      nodeBinary,
	}

	// Verify TypeScript build exists
	if _, err := os.Stat(testEnv.TypeScriptEntry); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "TypeScript build not found at %s. Run 'npm run build' first.\n", testEnv.TypeScriptEntry)
		os.Exit(1)
	}

	os.Exit(m.Run())
}

// detectGoBinary finds the appropriate Go binary for the current platform
func detectGoBinary(rootDir string) string {
	binDir := filepath.Join(rootDir, "bin")
	
	// Try platform-specific binary names
	candidates := []string{
		"rulefy-darwin-arm64",
		"rulefy-darwin-amd64",
		"rulefy-linux-amd64",
		"rulefy-linux-arm64",
		"rulefy-windows-amd64.exe",
		"rulefy", // Fallback to generic name
	}

	for _, candidate := range candidates {
		path := filepath.Join(binDir, candidate)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			// Check if executable (on Unix-like systems)
			if info.Mode()&0111 != 0 || strings.HasSuffix(candidate, ".exe") {
				return path
			}
		}
	}

	return ""
}

// runGoBinary executes the Go binary with the given arguments
func runGoBinary(t *testing.T, args ...string) CommandResult {
	t.Helper()

	cmd := exec.Command(testEnv.GoBinaryPath, args...)
	cmd.Dir = testEnv.RootDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	result := CommandResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: 0,
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			// Command failed to start or other error
			t.Logf("Go binary execution failed: %v", err)
			result.ExitCode = 1
		}
	}

	return result
}

// runTypeScriptCLI executes the TypeScript CLI via node
func runTypeScriptCLI(t *testing.T, args ...string) CommandResult {
	t.Helper()

	// Create a wrapper script that calls the TypeScript CLI
	wrapperScript := fmt.Sprintf(`
import { run } from '%s';
run().catch(err => {
  console.error(err.message || err);
  process.exit(1);
});
`, testEnv.TypeScriptEntry)

	tmpFile := filepath.Join(t.TempDir(), "wrapper.mjs")
	err := os.WriteFile(tmpFile, []byte(wrapperScript), 0644)
	require.NoError(t, err, "Failed to create wrapper script")

	cmd := exec.Command(testEnv.NodeBinary, tmpFile)
	cmd.Args = append(cmd.Args, args...)
	cmd.Dir = testEnv.RootDir
	cmd.Env = append(os.Environ(), "RULEFY_USE_TYPESCRIPT=true")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	result := CommandResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: 0,
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			t.Logf("TypeScript CLI execution failed: %v", err)
			result.ExitCode = 1
		}
	}

	return result
}

// normalizeOutput removes environment-specific differences from output
func normalizeOutput(output string) string {
	// Normalize line endings
	output = strings.ReplaceAll(output, "\r\n", "\n")
	
	// Remove trailing whitespace from each line
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	output = strings.Join(lines, "\n")
	
	// Remove trailing newlines
	output = strings.TrimRight(output, "\n")
	
	// Normalize absolute paths to relative paths
	output = normalizePaths(output)
	
	// Normalize timestamps (ISO 8601 format)
	timestampPattern := regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?([+-]\d{2}:\d{2}|Z)`)
	output = timestampPattern.ReplaceAllString(output, "TIMESTAMP")
	
	// Normalize version numbers in help text
	versionPattern := regexp.MustCompile(`version \d+\.\d+\.\d+(-[a-zA-Z0-9.]+)?`)
	output = versionPattern.ReplaceAllString(output, "version X.X.X")
	
	return output
}

// normalizePaths converts absolute paths to relative paths or placeholder
func normalizePaths(text string) string {
	if testEnv == nil {
		return text
	}
	
	// Replace root directory with placeholder
	text = strings.ReplaceAll(text, testEnv.RootDir, "<ROOT>")
	
	// Replace home directory with placeholder
	homeDir, err := os.UserHomeDir()
	if err == nil {
		text = strings.ReplaceAll(text, homeDir, "<HOME>")
	}
	
	return text
}

// extractCommandName extracts the command name from help output
func extractCommandName(helpOutput string) string {
	// Look for "Usage: command-name" or "Usage: program [command]"
	lines := strings.Split(helpOutput, "\n")
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "Usage:") {
			return line
		}
	}
	return ""
}

// Commands to test for parity
var commands = []string{
	"generate",
	"categorize",
	"aggregate",
	"charter",
	"install",
	"review",
	"specs",
	"prompt",
}

// TestParityCommandHelp tests that --help produces identical output for all commands
func TestParityCommandHelp(t *testing.T) {
	for _, cmd := range commands {
		cmd := cmd // Capture range variable
		t.Run(cmd, func(t *testing.T) {
			t.Parallel()

			goResult := runGoBinary(t, cmd, "--help")
			tsResult := runTypeScriptCLI(t, cmd, "--help")

			// Both should succeed
			assert.Equal(t, 0, goResult.ExitCode, "Go binary help should succeed")
			assert.Equal(t, 0, tsResult.ExitCode, "TypeScript CLI help should succeed")

			// Normalize outputs for comparison
			goOutput := normalizeOutput(goResult.Stdout)
			tsOutput := normalizeOutput(tsResult.Stdout)

			// Compare help outputs
			if !assert.Equal(t, goOutput, tsOutput, "Help output should match for %s command", cmd) {
				t.Logf("Go output:\n%s\n", goOutput)
				t.Logf("TypeScript output:\n%s\n", tsOutput)
				
				// Show diff in a more readable format
				gLines := strings.Split(goOutput, "\n")
				tLines := strings.Split(tsOutput, "\n")
				maxLines := len(gLines)
				if len(tLines) > maxLines {
					maxLines = len(tLines)
				}
				
				t.Logf("Detailed line-by-line diff:")
				for i := 0; i < maxLines; i++ {
					goLine := ""
					tsLine := ""
					if i < len(gLines) {
						goLine = gLines[i]
					}
					if i < len(tLines) {
						tsLine = tLines[i]
					}
					if goLine != tsLine {
						t.Logf("Line %d differs:", i+1)
						t.Logf("  Go: %q", goLine)
						t.Logf("  TS: %q", tsLine)
					}
				}
			}
		})
	}
}

// TestParityRootHelp tests that root --help produces identical output
func TestParityRootHelp(t *testing.T) {
	t.Parallel()

	goResult := runGoBinary(t, "--help")
	tsResult := runTypeScriptCLI(t, "--help")

	// Both should succeed
	assert.Equal(t, 0, goResult.ExitCode, "Go binary root help should succeed")
	assert.Equal(t, 0, tsResult.ExitCode, "TypeScript CLI root help should succeed")

	// Normalize outputs
	goOutput := normalizeOutput(goResult.Stdout)
	tsOutput := normalizeOutput(tsResult.Stdout)

	if !assert.Equal(t, goOutput, tsOutput, "Root help output should match") {
		t.Logf("Go output:\n%s\n", goOutput)
		t.Logf("TypeScript output:\n%s\n", tsOutput)
	}
}

// TestParityVersion tests that version output matches
func TestParityVersion(t *testing.T) {
	t.Parallel()

	goResult := runGoBinary(t, "version")
	tsResult := runTypeScriptCLI(t, "version")

	// Both should succeed
	assert.Equal(t, 0, goResult.ExitCode, "Go binary version should succeed")
	assert.Equal(t, 0, tsResult.ExitCode, "TypeScript CLI version should succeed")

	// Both should output version information
	assert.NotEmpty(t, goResult.Stdout, "Go binary should output version")
	assert.NotEmpty(t, tsResult.Stdout, "TypeScript CLI should output version")

	// Note: Exact version strings may differ between implementations
	// Just verify both output something that looks like a version
	goVersion := strings.TrimSpace(goResult.Stdout)
	tsVersion := strings.TrimSpace(tsResult.Stdout)

	t.Logf("Go version: %s", goVersion)
	t.Logf("TypeScript version: %s", tsVersion)

	// Both should contain version information (numbers or "version" keyword)
	versionPattern := regexp.MustCompile(`(?i)version|v?\d+\.\d+`)
	assert.True(t, versionPattern.MatchString(goVersion), "Go output should contain version info")
	assert.True(t, versionPattern.MatchString(tsVersion), "TypeScript output should contain version info")
}

// TestParityInvalidFlag tests that invalid flags produce similar error behavior
func TestParityInvalidFlag(t *testing.T) {
	invalidFlags := []string{
		"--invalid-flag",
		"--unknown",
	}

	for _, flag := range invalidFlags {
		flag := flag // Capture range variable
		t.Run(flag, func(t *testing.T) {
			t.Parallel()

			goResult := runGoBinary(t, flag)
			tsResult := runTypeScriptCLI(t, flag)

			// Both should fail with non-zero exit code
			assert.NotEqual(t, 0, goResult.ExitCode, "Go binary should fail with invalid flag")
			assert.NotEqual(t, 0, tsResult.ExitCode, "TypeScript CLI should fail with invalid flag")

			// Both should output an error message
			goError := goResult.Stderr + goResult.Stdout
			tsError := tsResult.Stderr + tsResult.Stdout

			assert.Contains(t, goError, flag, "Go error should mention the invalid flag")
			assert.Contains(t, tsError, flag, "TypeScript error should mention the invalid flag")
		})
	}
}

// TestParityInvalidCommand tests that invalid commands produce similar error behavior
func TestParityInvalidCommand(t *testing.T) {
	t.Parallel()

	goResult := runGoBinary(t, "invalid-command")
	tsResult := runTypeScriptCLI(t, "invalid-command")

	// Both should fail
	assert.NotEqual(t, 0, goResult.ExitCode, "Go binary should fail with invalid command")
	assert.NotEqual(t, 0, tsResult.ExitCode, "TypeScript CLI should fail with invalid command")

	// Both should output an error message about the command
	goError := goResult.Stderr + goResult.Stdout
	tsError := tsResult.Stderr + tsResult.Stdout

	assert.NotEmpty(t, goError, "Go should output an error message")
	assert.NotEmpty(t, tsError, "TypeScript should output an error message")
}

// TestParityCommandMissingRequiredArg tests missing required arguments
func TestParityCommandMissingRequiredArg(t *testing.T) {
	// Test commands that may have required arguments
	testCases := []struct {
		command string
		args    []string
	}{
		{"specs", []string{"register"}}, // specs register requires arguments
	}

	for _, tc := range testCases {
		tc := tc // Capture range variable
		t.Run(tc.command, func(t *testing.T) {
			t.Parallel()

			args := append([]string{tc.command}, tc.args...)
			goResult := runGoBinary(t, args...)
			tsResult := runTypeScriptCLI(t, args...)

			// Both should handle missing required arguments similarly
			// (either fail or show help/prompt)
			t.Logf("Go exit code: %d", goResult.ExitCode)
			t.Logf("TypeScript exit code: %d", tsResult.ExitCode)

			// If both fail, exit codes should match
			if goResult.ExitCode != 0 && tsResult.ExitCode != 0 {
				assert.Equal(t, goResult.ExitCode, tsResult.ExitCode, 
					"Exit codes should match when both fail")
			}
		})
	}
}

// TestParitySubcommandHelp tests help for subcommands (like specs register)
func TestParitySubcommandHelp(t *testing.T) {
	subcommands := []struct {
		command    string
		subcommand string
	}{
		{"specs", "register"},
	}

	for _, sc := range subcommands {
		sc := sc // Capture range variable
		t.Run(sc.command+"_"+sc.subcommand, func(t *testing.T) {
			t.Parallel()

			goResult := runGoBinary(t, sc.command, sc.subcommand, "--help")
			tsResult := runTypeScriptCLI(t, sc.command, sc.subcommand, "--help")

			// Both should succeed or fail consistently
			if goResult.ExitCode == 0 && tsResult.ExitCode == 0 {
				goOutput := normalizeOutput(goResult.Stdout)
				tsOutput := normalizeOutput(tsResult.Stdout)

				if !assert.Equal(t, goOutput, tsOutput, 
					"Subcommand help should match for %s %s", sc.command, sc.subcommand) {
					t.Logf("Go output:\n%s\n", goOutput)
					t.Logf("TypeScript output:\n%s\n", tsOutput)
				}
			}
		})
	}
}

// TestParityExitCodeSuccess tests successful command execution exit codes
func TestParityExitCodeSuccess(t *testing.T) {
	t.Parallel()

	// Test that --help on root and commands all exit with 0
	testCases := [][]string{
		{"--help"},
		{"version"},
		{"generate", "--help"},
		{"categorize", "--help"},
	}

	for _, args := range testCases {
		args := args // Capture range variable
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			t.Parallel()

			goResult := runGoBinary(t, args...)
			tsResult := runTypeScriptCLI(t, args...)

			// Both should succeed
			assert.Equal(t, 0, goResult.ExitCode, "Go binary should exit 0")
			assert.Equal(t, 0, tsResult.ExitCode, "TypeScript CLI should exit 0")
		})
	}
}

// TestParityExitCodeError tests error exit codes
func TestParityExitCodeError(t *testing.T) {
	t.Parallel()

	// Test cases that should fail
	testCases := []struct {
		name string
		args []string
	}{
		{"invalid_command", []string{"nonexistent"}},
		{"invalid_flag", []string{"--nonexistent-flag"}},
	}

	for _, tc := range testCases {
		tc := tc // Capture range variable
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			goResult := runGoBinary(t, tc.args...)
			tsResult := runTypeScriptCLI(t, tc.args...)

			// Both should fail (non-zero exit code)
			assert.NotEqual(t, 0, goResult.ExitCode, "Go binary should fail")
			assert.NotEqual(t, 0, tsResult.ExitCode, "TypeScript CLI should fail")

			// Ideally, exit codes should match
			if goResult.ExitCode != tsResult.ExitCode {
				t.Logf("Exit codes differ: Go=%d, TypeScript=%d", 
					goResult.ExitCode, tsResult.ExitCode)
				t.Logf("This may be acceptable if both indicate failure")
			}
		})
	}
}

// TestParityCompletionCommand tests completion command behavior
func TestParityCompletionCommand(t *testing.T) {
	t.Parallel()

	// Test completion command help
	goResult := runGoBinary(t, "completion", "--help")
	tsResult := runTypeScriptCLI(t, "completion", "--help")

	t.Logf("Go completion exit code: %d", goResult.ExitCode)
	t.Logf("TypeScript completion exit code: %d", tsResult.ExitCode)

	// If one implementation has completion and the other doesn't, that's fine
	// Just log the difference
	if goResult.ExitCode == 0 && tsResult.ExitCode != 0 {
		t.Logf("Go has completion command, TypeScript does not")
	} else if goResult.ExitCode != 0 && tsResult.ExitCode == 0 {
		t.Logf("TypeScript has completion command, Go does not")
	} else if goResult.ExitCode == 0 && tsResult.ExitCode == 0 {
		// Both have completion, verify help matches
		goOutput := normalizeOutput(goResult.Stdout)
		tsOutput := normalizeOutput(tsResult.Stdout)
		
		if goOutput != tsOutput {
			t.Logf("Completion help differs between implementations")
			t.Logf("Go output:\n%s\n", goOutput)
			t.Logf("TypeScript output:\n%s\n", tsOutput)
		}
	}
}

// TestParityHelpKeywords verifies that help output contains expected keywords
func TestParityHelpKeywords(t *testing.T) {
	// Keywords that should appear in help output for specific commands
	expectedKeywords := map[string][]string{
		"generate":   {"repository", "rules", "generate"},
		"categorize": {"categorize", "insights", "rules"},
		"aggregate":  {"aggregate", "insights"},
		"charter":    {"charter", "project"},
		"install":    {"install", "rules", "cursor"},
		"review":     {"review", "effectiveness"},
		"specs":      {"specification", "manifest"},
		"prompt":     {"prompt", "natural language", "targeted"},
	}

	for cmd, keywords := range expectedKeywords {
		cmd := cmd
		keywords := keywords
		t.Run(cmd, func(t *testing.T) {
			t.Parallel()

			goResult := runGoBinary(t, cmd, "--help")
			tsResult := runTypeScriptCLI(t, cmd, "--help")

			goOutput := strings.ToLower(goResult.Stdout + goResult.Stderr)
			tsOutput := strings.ToLower(tsResult.Stdout + tsResult.Stderr)

			for _, keyword := range keywords {
				keywordLower := strings.ToLower(keyword)
				
				goHasKeyword := strings.Contains(goOutput, keywordLower)
				tsHasKeyword := strings.Contains(tsOutput, keywordLower)

				if goHasKeyword && !tsHasKeyword {
					t.Errorf("Go help contains '%s' but TypeScript doesn't", keyword)
				} else if !goHasKeyword && tsHasKeyword {
					t.Errorf("TypeScript help contains '%s' but Go doesn't", keyword)
				}
			}
		})
	}
}
