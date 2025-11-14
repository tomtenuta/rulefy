package ingestion

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// RepomixService provides integration with the Repomix CLI tool.
// It handles repository processing, including remote cloning and local analysis.
type RepomixService interface {
	// Process executes repomix on the specified repository with the given options.
	// Returns the processed output and any errors encountered.
	Process(ctx context.Context, opts RepomixOptions) (*RepomixOutput, error)

	// IsInstalled checks if the repomix CLI is available in the system PATH.
	IsInstalled(ctx context.Context) bool

	// Version returns the installed repomix version.
	Version(ctx context.Context) (string, error)
}

// RepomixOptions configures how repomix should process a repository.
type RepomixOptions struct {
	// RepositoryPath is the local path to the repository.
	// Required if Remote is nil.
	RepositoryPath string

	// OutputPath is where repomix should write the processed output.
	// If empty, output is written to a default location.
	OutputPath string

	// Include specifies file patterns to include in processing.
	// Uses glob patterns like "**/*.go" or "src/**/*.ts"
	Include []string

	// Ignore specifies file patterns to exclude from processing.
	// Common patterns: "node_modules/**", ".git/**", "vendor/**"
	Ignore []string

	// ConfigFile is the path to a repomix configuration file.
	// If specified, overrides other options.
	ConfigFile string

	// Remote specifies a remote repository to clone and process.
	// If set, RepositoryPath is ignored.
	Remote *RemoteRepo

	// Timeout is the maximum duration for the repomix operation.
	// Defaults to 5 minutes if not specified.
	Timeout time.Duration

	// Verbose enables detailed logging output.
	Verbose bool
}

// RemoteRepo specifies a remote Git repository to process.
type RemoteRepo struct {
	// URL is the Git repository URL (https or git protocol).
	URL string

	// Branch is the branch or tag to checkout.
	// Defaults to the repository's default branch if empty.
	Branch string

	// Auth provides authentication credentials for private repositories.
	// Optional - only needed for private repos.
	Auth *GitAuth
}

// GitAuth provides credentials for accessing private repositories.
type GitAuth struct {
	// Username for HTTPS authentication.
	Username string

	// Password or personal access token.
	Password string

	// SSHKeyPath for SSH authentication (alternative to username/password).
	SSHKeyPath string
}

// RepomixOutput represents the result of processing a repository with repomix.
type RepomixOutput struct {
	// OutputPath is the absolute path to the generated output file.
	OutputPath string

	// Content is the raw content from repomix (if available).
	Content string

	// Metadata contains information about the processed repository.
	Metadata RepomixMetadata

	// ExecutionTime is how long the repomix operation took.
	ExecutionTime time.Duration
}

// RepomixMetadata contains information about the repomix processing.
type RepomixMetadata struct {
	// FileCount is the number of files processed.
	FileCount int

	// TotalSize is the total size of processed content in bytes.
	TotalSize int64

	// Timestamp is when the processing occurred.
	Timestamp time.Time

	// Version is the repomix version used.
	Version string
}

// cliRepomixService implements RepomixService using the repomix CLI.
type cliRepomixService struct {
	cliPath string // Path to repomix executable
}

// NewRepomixService creates a new Repomix service instance.
// It automatically detects the repomix CLI in the system PATH.
func NewRepomixService() RepomixService {
	return &cliRepomixService{
		cliPath: "repomix", // Assumes repomix is in PATH
	}
}

// IsInstalled checks if repomix is available in the system PATH.
func (s *cliRepomixService) IsInstalled(ctx context.Context) bool {
	_, err := exec.LookPath(s.cliPath)
	return err == nil
}

// Version returns the installed repomix version.
func (s *cliRepomixService) Version(ctx context.Context) (string, error) {
	if !s.IsInstalled(ctx) {
		return "", fmt.Errorf("repomix is not installed or not in PATH")
	}

	cmd := exec.CommandContext(ctx, s.cliPath, "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get repomix version: %w", err)
	}

	version := strings.TrimSpace(string(output))
	return version, nil
}

// Process executes repomix with the specified options.
func (s *cliRepomixService) Process(ctx context.Context, opts RepomixOptions) (*RepomixOutput, error) {
	startTime := time.Now()

	// Validate options
	if err := s.validateOptions(opts); err != nil {
		return nil, fmt.Errorf("invalid options: %w", err)
	}

	// Check if repomix is installed
	if !s.IsInstalled(ctx) {
		return nil, fmt.Errorf("repomix is not installed: please install from https://github.com/yamadashy/repomix")
	}

	// Handle remote repository if specified
	var workDir string
	var cleanupFunc func() error
	if opts.Remote != nil {
		dir, cleanup, err := s.cloneRemoteRepo(ctx, opts.Remote)
		if err != nil {
			return nil, fmt.Errorf("failed to clone remote repository: %w", err)
		}
		workDir = dir
		cleanupFunc = cleanup
		defer cleanupFunc()
	} else {
		workDir = opts.RepositoryPath
	}

	// Determine output path
	outputPath := opts.OutputPath
	if outputPath == "" {
		outputPath = filepath.Join(workDir, "repomix-output.txt")
	}

	// Build repomix command
	args := s.buildCommandArgs(workDir, outputPath, opts)

	// Set timeout
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 5 * time.Minute
	}

	cmdCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Execute repomix
	cmd := exec.CommandContext(cmdCtx, s.cliPath, args...)
	cmd.Dir = workDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("repomix execution failed: %w\nstderr: %s", err, stderr.String())
	}

	// Read output file
	content, err := os.ReadFile(outputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read repomix output: %w", err)
	}

	// Get version for metadata
	version, _ := s.Version(ctx)

	// Build output
	output := &RepomixOutput{
		OutputPath:    outputPath,
		Content:       string(content),
		ExecutionTime: time.Since(startTime),
		Metadata: RepomixMetadata{
			TotalSize: int64(len(content)),
			Timestamp: time.Now(),
			Version:   version,
		},
	}

	return output, nil
}

// validateOptions checks if the provided options are valid.
func (s *cliRepomixService) validateOptions(opts RepomixOptions) error {
	if opts.Remote == nil && opts.RepositoryPath == "" {
		return fmt.Errorf("either RepositoryPath or Remote must be specified")
	}

	if opts.Remote != nil && opts.Remote.URL == "" {
		return fmt.Errorf("remote URL cannot be empty")
	}

	if opts.RepositoryPath != "" {
		if _, err := os.Stat(opts.RepositoryPath); err != nil {
			return fmt.Errorf("repository path does not exist: %s", opts.RepositoryPath)
		}
	}

	return nil
}

// buildCommandArgs constructs the command-line arguments for repomix.
func (s *cliRepomixService) buildCommandArgs(workDir, outputPath string, opts RepomixOptions) []string {
	args := []string{}

	// Output path
	if outputPath != "" {
		args = append(args, "--output", outputPath)
	}

	// Config file
	if opts.ConfigFile != "" {
		args = append(args, "--config", opts.ConfigFile)
	}

	// Include patterns
	for _, pattern := range opts.Include {
		args = append(args, "--include", pattern)
	}

	// Ignore patterns
	for _, pattern := range opts.Ignore {
		args = append(args, "--ignore", pattern)
	}

	// Verbose mode
	if opts.Verbose {
		args = append(args, "--verbose")
	}

	// Add the repository path as the last argument
	args = append(args, workDir)

	return args
}

// cloneRemoteRepo clones a remote repository to a temporary directory.
func (s *cliRepomixService) cloneRemoteRepo(ctx context.Context, remote *RemoteRepo) (string, func() error, error) {
	// Create temporary directory
	tempDir, err := os.MkdirTemp("", "repomix-clone-*")
	if err != nil {
		return "", nil, fmt.Errorf("failed to create temp directory: %w", err)
	}

	cleanup := func() error {
		return os.RemoveAll(tempDir)
	}

	// Build git clone command
	args := []string{"clone"}

	// Add branch if specified
	if remote.Branch != "" {
		args = append(args, "--branch", remote.Branch)
	}

	// Add depth for faster cloning
	args = append(args, "--depth", "1")

	// Add URL and target directory
	args = append(args, remote.URL, tempDir)

	// Execute git clone
	cmd := exec.CommandContext(ctx, "git", args...)

	// Set authentication environment variables if provided
	if remote.Auth != nil {
		if remote.Auth.Username != "" && remote.Auth.Password != "" {
			// For HTTPS authentication, use credential helper
			cmd.Env = append(os.Environ(),
				fmt.Sprintf("GIT_ASKPASS=echo"),
				fmt.Sprintf("GIT_USERNAME=%s", remote.Auth.Username),
				fmt.Sprintf("GIT_PASSWORD=%s", remote.Auth.Password),
			)
		}
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("git clone failed: %w\nstderr: %s", err, stderr.String())
	}

	return tempDir, cleanup, nil
}

// RepomixMetadataFromJSON parses repomix metadata from JSON.
// This is useful if repomix outputs JSON metadata.
func RepomixMetadataFromJSON(data []byte) (*RepomixMetadata, error) {
	var metadata RepomixMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to parse repomix metadata: %w", err)
	}
	return &metadata, nil
}
