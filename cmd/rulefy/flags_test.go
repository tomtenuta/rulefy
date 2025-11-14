package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseStringSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "single value",
			input:    []string{"value1"},
			expected: []string{"value1"},
		},
		{
			name:     "comma separated",
			input:    []string{"value1,value2,value3"},
			expected: []string{"value1", "value2", "value3"},
		},
		{
			name:     "multiple flags",
			input:    []string{"value1", "value2"},
			expected: []string{"value1", "value2"},
		},
		{
			name:     "mixed",
			input:    []string{"value1,value2", "value3"},
			expected: []string{"value1", "value2", "value3"},
		},
		{
			name:     "with whitespace",
			input:    []string{" value1 , value2 "},
			expected: []string{"value1", "value2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{}
			cmd.Flags().StringSlice("test", tt.input, "")

			result, err := parseStringSlice(cmd, "test")
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParseKeyValuePairs(t *testing.T) {
	tests := []struct {
		name      string
		input     []string
		expected  map[string]string
		expectErr bool
	}{
		{
			name:  "valid pairs",
			input: []string{"key1=value1", "key2=value2"},
			expected: map[string]string{
				"key1": "value1",
				"key2": "value2",
			},
		},
		{
			name:  "with whitespace",
			input: []string{" key1 = value1 "},
			expected: map[string]string{
				"key1": "value1",
			},
		},
		{
			name:      "missing value",
			input:     []string{"key1"},
			expectErr: true,
		},
		{
			name:      "empty key",
			input:     []string{"=value1"},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseKeyValuePairs(tt.input)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestValidateProvider(t *testing.T) {
	tests := []struct {
		name      string
		provider  string
		expectErr bool
	}{
		{
			name:     "valid opus",
			provider: "claude-opus-4-1-20250805",
		},
		{
			name:     "valid sonnet",
			provider: "claude-sonnet-4-20250514",
		},
		{
			name:      "invalid provider",
			provider:  "gpt-4",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateProvider(tt.provider)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidatePath(t *testing.T) {
	// Create temp directory
	tmpDir := t.TempDir()

	tests := []struct {
		name      string
		path      string
		expectErr bool
	}{
		{
			name: "valid directory",
			path: tmpDir,
		},
		{
			name:      "non-existent path",
			path:      "/nonexistent/path",
			expectErr: true,
		},
		{
			name:      "empty path",
			path:      "",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePath(tt.path)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateRunID(t *testing.T) {
	tests := []struct {
		name      string
		runID     string
		expectErr bool
	}{
		{
			name:  "empty (latest)",
			runID: "",
		},
		{
			name:  "latest keyword",
			runID: "latest",
		},
		{
			name:  "valid run ID",
			runID: "run-2025-11-14T10-30-00-123Z",
		},
		{
			name:      "missing prefix",
			runID:     "2025-11-14T10-30-00-123Z",
			expectErr: true,
		},
		{
			name:      "too short",
			runID:     "run-123",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRunID(tt.runID)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateThreshold(t *testing.T) {
	tests := []struct {
		name      string
		threshold float64
		expectErr bool
	}{
		{name: "valid 0.0", threshold: 0.0},
		{name: "valid 0.5", threshold: 0.5},
		{name: "valid 1.0", threshold: 1.0},
		{name: "negative", threshold: -0.1, expectErr: true},
		{name: "too high", threshold: 1.1, expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateThreshold(tt.threshold, "test")

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGetPathArgOrCwd(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name      string
		args      []string
		expectCwd bool
		expectErr bool
	}{
		{
			name: "with valid path",
			args: []string{tmpDir},
		},
		{
			name:      "without args (use cwd)",
			args:      []string{},
			expectCwd: true,
		},
		{
			name:      "with invalid path",
			args:      []string{"/nonexistent"},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := getPathArgOrCwd(tt.args)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)

				if tt.expectCwd {
					cwd, _ := os.Getwd()
					assert.Equal(t, cwd, result)
				} else {
					absPath, _ := filepath.Abs(tt.args[0])
					assert.Equal(t, absPath, result)
				}
			}
		})
	}
}
