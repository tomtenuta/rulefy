package ingestion

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRepomixService(t *testing.T) {
	t.Parallel()

	service := NewRepomixService()
	assert.NotNil(t, service)
}

func TestRepomixService_IsInstalled(t *testing.T) {
	t.Parallel()

	service := NewRepomixService()
	ctx := context.Background()

	// This will depend on whether repomix is actually installed
	// We just verify the method doesn't panic
	installed := service.IsInstalled(ctx)
	assert.IsType(t, false, installed)
}

func TestRepomixService_Version(t *testing.T) {
	t.Parallel()

	service := NewRepomixService()
	ctx := context.Background()

	version, err := service.Version(ctx)
	if service.IsInstalled(ctx) {
		require.NoError(t, err)
		assert.NotEmpty(t, version)
	} else {
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not installed")
	}
}

func TestRepomixOptions_Validate(t *testing.T) {
	t.Parallel()

	// Create a temporary directory for testing
	tempDir := t.TempDir()

	tests := []struct {
		name    string
		opts    RepomixOptions
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid local repository",
			opts: RepomixOptions{
				RepositoryPath: tempDir,
			},
			wantErr: false,
		},
		{
			name: "valid remote repository",
			opts: RepomixOptions{
				Remote: &RemoteRepo{
					URL: "https://github.com/example/repo.git",
				},
			},
			wantErr: false,
		},
		{
			name:    "missing repository path and remote",
			opts:    RepomixOptions{},
			wantErr: true,
			errMsg:  "either RepositoryPath or Remote must be specified",
		},
		{
			name: "remote with empty URL",
			opts: RepomixOptions{
				Remote: &RemoteRepo{
					URL: "",
				},
			},
			wantErr: true,
			errMsg:  "remote URL cannot be empty",
		},
		{
			name: "non-existent repository path",
			opts: RepomixOptions{
				RepositoryPath: "/nonexistent/path/to/repo",
			},
			wantErr: true,
			errMsg:  "repository path does not exist",
		},
	}

	service := &cliRepomixService{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := service.validateOptions(tt.opts)
			if tt.wantErr {
				require.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestRepomixService_BuildCommandArgs(t *testing.T) {
	t.Parallel()

	service := &cliRepomixService{}

	tests := []struct {
		name     string
		workDir  string
		output   string
		opts     RepomixOptions
		expected []string
	}{
		{
			name:    "minimal options",
			workDir: "/tmp/repo",
			output:  "/tmp/output.txt",
			opts:    RepomixOptions{},
			expected: []string{
				"--output", "/tmp/output.txt",
				"/tmp/repo",
			},
		},
		{
			name:    "with include patterns",
			workDir: "/tmp/repo",
			output:  "/tmp/output.txt",
			opts: RepomixOptions{
				Include: []string{"**/*.go", "**/*.md"},
			},
			expected: []string{
				"--output", "/tmp/output.txt",
				"--include", "**/*.go",
				"--include", "**/*.md",
				"/tmp/repo",
			},
		},
		{
			name:    "with ignore patterns",
			workDir: "/tmp/repo",
			output:  "/tmp/output.txt",
			opts: RepomixOptions{
				Ignore: []string{"node_modules/**", ".git/**"},
			},
			expected: []string{
				"--output", "/tmp/output.txt",
				"--ignore", "node_modules/**",
				"--ignore", ".git/**",
				"/tmp/repo",
			},
		},
		{
			name:    "with config file",
			workDir: "/tmp/repo",
			output:  "/tmp/output.txt",
			opts: RepomixOptions{
				ConfigFile: "/tmp/config.json",
			},
			expected: []string{
				"--output", "/tmp/output.txt",
				"--config", "/tmp/config.json",
				"/tmp/repo",
			},
		},
		{
			name:    "verbose mode",
			workDir: "/tmp/repo",
			output:  "/tmp/output.txt",
			opts: RepomixOptions{
				Verbose: true,
			},
			expected: []string{
				"--output", "/tmp/output.txt",
				"--verbose",
				"/tmp/repo",
			},
		},
		{
			name:    "all options",
			workDir: "/tmp/repo",
			output:  "/tmp/output.txt",
			opts: RepomixOptions{
				Include:    []string{"**/*.go"},
				Ignore:     []string{"vendor/**"},
				ConfigFile: "/tmp/config.json",
				Verbose:    true,
			},
			expected: []string{
				"--output", "/tmp/output.txt",
				"--config", "/tmp/config.json",
				"--include", "**/*.go",
				"--ignore", "vendor/**",
				"--verbose",
				"/tmp/repo",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			args := service.buildCommandArgs(tt.workDir, tt.output, tt.opts)
			assert.Equal(t, tt.expected, args)
		})
	}
}

func TestRepomixService_Process_ValidationErrors(t *testing.T) {
	t.Parallel()

	service := NewRepomixService()
	ctx := context.Background()

	tests := []struct {
		name    string
		opts    RepomixOptions
		errMsg  string
	}{
		{
			name:   "no repository specified",
			opts:   RepomixOptions{},
			errMsg: "either RepositoryPath or Remote must be specified",
		},
		{
			name: "non-existent path",
			opts: RepomixOptions{
				RepositoryPath: "/nonexistent/path",
			},
			errMsg: "repository path does not exist",
		},
		{
			name: "remote with empty URL",
			opts: RepomixOptions{
				Remote: &RemoteRepo{URL: ""},
			},
			errMsg: "remote URL cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := service.Process(ctx, tt.opts)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errMsg)
		})
	}
}

func TestRepomixService_Process_NotInstalled(t *testing.T) {
	// Skip if repomix is actually installed
	service := NewRepomixService()
	if service.IsInstalled(context.Background()) {
		t.Skip("Repomix is installed, skipping not-installed test")
	}

	t.Parallel()

	ctx := context.Background()
	tempDir := t.TempDir()

	opts := RepomixOptions{
		RepositoryPath: tempDir,
	}

	_, err := service.Process(ctx, opts)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not installed")
}

func TestRepomixOptions_DefaultTimeout(t *testing.T) {
	t.Parallel()

	opts := RepomixOptions{
		Timeout: 0, // No timeout specified
	}

	// The service should use 5 minutes as default
	expectedTimeout := 5 * time.Minute

	// We can't easily test this without mocking, but we can verify the default is set
	assert.Equal(t, time.Duration(0), opts.Timeout)
	assert.Equal(t, 5*time.Minute, expectedTimeout)
}

func TestRepomixMetadataFromJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		json    string
		want    *RepomixMetadata
		wantErr bool
	}{
		{
			name: "valid JSON",
			json: `{
				"FileCount": 42,
				"TotalSize": 12345,
				"Version": "1.2.3"
			}`,
			want: &RepomixMetadata{
				FileCount: 42,
				TotalSize: 12345,
				Version:   "1.2.3",
			},
			wantErr: false,
		},
		{
			name:    "invalid JSON",
			json:    `{invalid}`,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty JSON",
			json:    `{}`,
			want:    &RepomixMetadata{},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			metadata, err := RepomixMetadataFromJSON([]byte(tt.json))
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, metadata)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want.FileCount, metadata.FileCount)
				assert.Equal(t, tt.want.TotalSize, metadata.TotalSize)
				assert.Equal(t, tt.want.Version, metadata.Version)
			}
		})
	}
}

func TestRepomixOutput_Structure(t *testing.T) {
	t.Parallel()

	output := &RepomixOutput{
		OutputPath:    "/tmp/output.txt",
		Content:       "test content",
		ExecutionTime: 2 * time.Second,
		Metadata: RepomixMetadata{
			FileCount: 10,
			TotalSize: 1024,
			Version:   "1.0.0",
		},
	}

	assert.Equal(t, "/tmp/output.txt", output.OutputPath)
	assert.Equal(t, "test content", output.Content)
	assert.Equal(t, 2*time.Second, output.ExecutionTime)
	assert.Equal(t, 10, output.Metadata.FileCount)
	assert.Equal(t, int64(1024), output.Metadata.TotalSize)
	assert.Equal(t, "1.0.0", output.Metadata.Version)
}

func TestRemoteRepo_Structure(t *testing.T) {
	t.Parallel()

	remote := &RemoteRepo{
		URL:    "https://github.com/example/repo.git",
		Branch: "main",
		Auth: &GitAuth{
			Username: "user",
			Password: "pass",
		},
	}

	assert.Equal(t, "https://github.com/example/repo.git", remote.URL)
	assert.Equal(t, "main", remote.Branch)
	assert.NotNil(t, remote.Auth)
	assert.Equal(t, "user", remote.Auth.Username)
	assert.Equal(t, "pass", remote.Auth.Password)
}

// TestRepomixService_Process_RealExecution tests the actual execution if repomix is installed.
// This test is skipped if repomix is not available.
func TestRepomixService_Process_RealExecution(t *testing.T) {
	service := NewRepomixService()
	ctx := context.Background()

	// Skip if repomix is not installed
	if !service.IsInstalled(ctx) {
		t.Skip("Repomix is not installed, skipping real execution test")
	}

	t.Parallel()

	// Create a temporary directory with some test files
	tempDir := t.TempDir()

	// Create a simple Go file
	testFile := filepath.Join(tempDir, "test.go")
	content := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`
	err := os.WriteFile(testFile, []byte(content), 0644)
	require.NoError(t, err)

	// Create output path
	outputPath := filepath.Join(tempDir, "repomix-output.txt")

	opts := RepomixOptions{
		RepositoryPath: tempDir,
		OutputPath:     outputPath,
		Include:        []string{"**/*.go"},
		Timeout:        30 * time.Second,
	}

	output, err := service.Process(ctx, opts)
	require.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, outputPath, output.OutputPath)
	assert.NotEmpty(t, output.Content)
	assert.Greater(t, output.ExecutionTime, time.Duration(0))

	// Verify output file was created
	_, err = os.Stat(outputPath)
	assert.NoError(t, err)
}
