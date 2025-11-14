package handler

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestConsoleReporter(t *testing.T) {
	buf := &bytes.Buffer{}
	reporter := NewConsoleReporter(true)
	reporter.writer = buf

	// Test Start
	reporter.Start("Test Stage")
	assert.Contains(t, buf.String(), "Test Stage")

	buf.Reset()

	// Test Update
	reporter.Update("Progress update")
	assert.Contains(t, buf.String(), "Progress update")

	buf.Reset()

	// Test Complete
	reporter.Complete("Task done")
	assert.Contains(t, buf.String(), "Task done")
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{"milliseconds", 500 * time.Millisecond, "500ms"},
		{"seconds", 2 * time.Second, "2.0s"},
		{"minutes", 90 * time.Second, "1.5m"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatDuration(tt.duration)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatTokens(t *testing.T) {
	tests := []struct {
		name     string
		tokens   int
		expected string
	}{
		{"small", 500, "500 tokens"},
		{"thousands", 5000, "5.0K tokens"},
		{"millions", 1500000, "1.5M tokens"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatTokens(tt.tokens)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatCost(t *testing.T) {
	tests := []struct {
		name     string
		cost     float64
		expected string
	}{
		{"small", 0.0012, "$0.0012"},
		{"medium", 0.15, "$0.15"},
		{"large", 1.50, "$1.50"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatCost(tt.cost)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatFileSize(t *testing.T) {
	tests := []struct {
		name     string
		bytes    int64
		expected string
	}{
		{"bytes", 512, "512 bytes"},
		{"kilobytes", 5120, "5.0 KB"},
		{"megabytes", 5242880, "5.0 MB"},
		{"gigabytes", 5368709120, "5.0 GB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatFileSize(tt.bytes)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatPercentage(t *testing.T) {
	tests := []struct {
		name     string
		value    int
		total    int
		expected string
	}{
		{"zero", 0, 100, "0.0%"},
		{"half", 50, 100, "50.0%"},
		{"full", 100, 100, "100.0%"},
		{"zero total", 50, 0, "0%"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatPercentage(tt.value, tt.total)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidateGenerateOptions(t *testing.T) {
	tests := []struct {
		name      string
		opts      *GenerateOptions
		expectErr bool
	}{
		{
			name: "valid options",
			opts: &GenerateOptions{
				Path:                 ".",
				Provider:             "claude-opus-4-1-20250805",
				ChunkSize:            100000,
				AggregationThreshold: 0.3,
				ClusterSimilarity:    0.3,
				MaxAggregationTokens: 5000,
			},
		},
		{
			name: "invalid chunk size",
			opts: &GenerateOptions{
				Path:      ".",
				Provider:  "claude-opus-4-1-20250805",
				ChunkSize: -1,
			},
			expectErr: true,
		},
		{
			name: "invalid threshold",
			opts: &GenerateOptions{
				Path:                 ".",
				Provider:             "claude-opus-4-1-20250805",
				ChunkSize:            100000,
				AggregationThreshold: 1.5,
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateGenerateOptions(tt.opts)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
