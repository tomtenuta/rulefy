package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		config  Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config with all fields",
			config: Config{
				LogLevel:    "info",
				Environment: "development",
				OutputDir:   "/tmp/rulefy_rules",
				Providers: ProviderConfig{
					DefaultProvider: "claude-opus-4",
					AnthropicAPIKey: "sk-ant-test",
					Timeout:         300 * time.Second,
				},
				Pipeline: PipelineConfig{
					DefaultChunkSize:   100000,
					MaxConcurrency:     5,
					ChunkDelay:         0,
					AggregationEnabled: true,
				},
				Telemetry: TelemetryConfig{
					Enabled:      false,
					OTLPEndpoint: "localhost:4317",
					ServiceName:  "rulefy",
				},
			},
			wantErr: false,
		},
		{
			name: "valid config with minimal fields",
			config: Config{
				LogLevel:    "warn",
				Environment: "production",
				OutputDir:   "/var/lib/rulefy",
				Pipeline: PipelineConfig{
					DefaultChunkSize: 100000,
					MaxConcurrency:   1,
				},
			},
			wantErr: false,
		},
		{
			name: "missing output dir",
			config: Config{
				LogLevel:    "info",
				Environment: "development",
				Pipeline: PipelineConfig{
					DefaultChunkSize: 100000,
					MaxConcurrency:   5,
				},
			},
			wantErr: true,
			errMsg:  "output_dir is required",
		},
		{
			name: "chunk size too small",
			config: Config{
				LogLevel:    "info",
				Environment: "development",
				OutputDir:   "/tmp/rules",
				Pipeline: PipelineConfig{
					DefaultChunkSize: 500,
					MaxConcurrency:   5,
				},
			},
			wantErr: true,
			errMsg:  "default_chunk_size must be at least 1000",
		},
		{
			name: "invalid max concurrency",
			config: Config{
				LogLevel:    "info",
				Environment: "development",
				OutputDir:   "/tmp/rules",
				Pipeline: PipelineConfig{
					DefaultChunkSize: 100000,
					MaxConcurrency:   0,
				},
			},
			wantErr: true,
			errMsg:  "max_concurrency must be at least 1",
		},
		{
			name: "negative chunk delay",
			config: Config{
				LogLevel:    "info",
				Environment: "development",
				OutputDir:   "/tmp/rules",
				Pipeline: PipelineConfig{
					DefaultChunkSize: 100000,
					MaxConcurrency:   5,
					ChunkDelay:       -100,
				},
			},
			wantErr: true,
			errMsg:  "chunk_delay cannot be negative",
		},
		{
			name: "negative provider timeout",
			config: Config{
				LogLevel:    "info",
				Environment: "development",
				OutputDir:   "/tmp/rules",
				Providers: ProviderConfig{
					Timeout: -10 * time.Second,
				},
				Pipeline: PipelineConfig{
					DefaultChunkSize: 100000,
					MaxConcurrency:   5,
				},
			},
			wantErr: true,
			errMsg:  "provider timeout cannot be negative",
		},
		{
			name: "invalid log level",
			config: Config{
				LogLevel:    "verbose",
				Environment: "development",
				OutputDir:   "/tmp/rules",
				Pipeline: PipelineConfig{
					DefaultChunkSize: 100000,
					MaxConcurrency:   5,
				},
			},
			wantErr: true,
			errMsg:  "invalid log_level",
		},
		{
			name: "telemetry enabled without endpoint",
			config: Config{
				LogLevel:    "info",
				Environment: "development",
				OutputDir:   "/tmp/rules",
				Pipeline: PipelineConfig{
					DefaultChunkSize: 100000,
					MaxConcurrency:   5,
				},
				Telemetry: TelemetryConfig{
					Enabled:      true,
					OTLPEndpoint: "",
				},
			},
			wantErr: true,
			errMsg:  "otlp_endpoint is required when telemetry is enabled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.config.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestConfig_GetProviderAPIKey(t *testing.T) {
	t.Parallel()

	cfg := Config{
		Providers: ProviderConfig{
			AnthropicAPIKey: "sk-ant-test-key",
			OpenAIAPIKey:    "sk-openai-test-key",
		},
	}

	tests := []struct {
		name     string
		provider string
		want     string
	}{
		{"anthropic", "anthropic", "sk-ant-test-key"},
		{"claude alias", "claude", "sk-ant-test-key"},
		{"openai", "openai", "sk-openai-test-key"},
		{"gpt alias", "gpt", "sk-openai-test-key"},
		{"unknown provider", "unknown", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := cfg.GetProviderAPIKey(tt.provider)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestConfig_IsProduction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		environment string
		want        bool
	}{
		{"production", "production", true},
		{"development", "development", false},
		{"staging", "staging", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := Config{Environment: tt.environment}
			assert.Equal(t, tt.want, cfg.IsProduction())
		})
	}
}

func TestConfig_IsDevelopment(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		environment string
		want        bool
	}{
		{"development", "development", true},
		{"production", "production", false},
		{"staging", "staging", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := Config{Environment: tt.environment}
			assert.Equal(t, tt.want, cfg.IsDevelopment())
		})
	}
}

func TestLoad(t *testing.T) {
	// Test loading with defaults (no config file)
	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Verify defaults are set
	assert.Equal(t, "info", cfg.LogLevel)
	assert.Equal(t, "development", cfg.Environment)
	assert.Equal(t, "./rulefy_rules", cfg.OutputDir)
	assert.Equal(t, 100000, cfg.Pipeline.DefaultChunkSize)
	assert.Equal(t, 5, cfg.Pipeline.MaxConcurrency)
	assert.Equal(t, 0, cfg.Pipeline.ChunkDelay)
	assert.True(t, cfg.Pipeline.AggregationEnabled)
	assert.Equal(t, "claude-opus-4-20250514", cfg.Providers.DefaultProvider)
	assert.Equal(t, 300*time.Second, cfg.Providers.Timeout)
	assert.False(t, cfg.Telemetry.Enabled)
	assert.Equal(t, "localhost:4317", cfg.Telemetry.OTLPEndpoint)
	assert.Equal(t, "rulefy", cfg.Telemetry.ServiceName)
}

func TestLoad_EnvironmentOverride(t *testing.T) {
	// Set environment variable
	require.NoError(t, os.Setenv("RULEFY_LOG_LEVEL", "debug"))
	require.NoError(t, os.Setenv("RULEFY_OUTPUT_DIR", "/custom/output"))
	defer func() {
		_ = os.Unsetenv("RULEFY_LOG_LEVEL")
		_ = os.Unsetenv("RULEFY_OUTPUT_DIR")
	}()

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "debug", cfg.LogLevel)
	assert.Equal(t, "/custom/output", cfg.OutputDir)
}

func TestLoadFromFile(t *testing.T) {
	// Create a temporary config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	configContent := `log_level: debug
environment: production
output_dir: /tmp/test-rules

providers:
  default_provider: gpt-4
  timeout: 600s

pipeline:
  default_chunk_size: 150000
  max_concurrency: 10
  chunk_delay: 100
  aggregation_enabled: false

telemetry:
  enabled: true
  otlp_endpoint: localhost:4318
  service_name: rulefy-test
`

	err := os.WriteFile(configPath, []byte(configContent), 0600)
	require.NoError(t, err)

	// Load from the file
	cfg, err := LoadFromFile(configPath)
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Verify values from file
	assert.Equal(t, "debug", cfg.LogLevel)
	assert.Equal(t, "production", cfg.Environment)
	assert.Equal(t, "/tmp/test-rules", cfg.OutputDir)
	assert.Equal(t, "gpt-4", cfg.Providers.DefaultProvider)
	assert.Equal(t, 600*time.Second, cfg.Providers.Timeout)
	assert.Equal(t, 150000, cfg.Pipeline.DefaultChunkSize)
	assert.Equal(t, 10, cfg.Pipeline.MaxConcurrency)
	assert.Equal(t, 100, cfg.Pipeline.ChunkDelay)
	assert.False(t, cfg.Pipeline.AggregationEnabled)
	assert.True(t, cfg.Telemetry.Enabled)
	assert.Equal(t, "localhost:4318", cfg.Telemetry.OTLPEndpoint)
	assert.Equal(t, "rulefy-test", cfg.Telemetry.ServiceName)
}

func TestLoadFromFile_InvalidFile(t *testing.T) {
	_, err := LoadFromFile("/nonexistent/config.yaml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reading config file")
}

func TestLoadFromFile_ValidationFailure(t *testing.T) {
	// Create a temporary config file with invalid values
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "invalid-config.yaml")

	configContent := `log_level: info
environment: development
output_dir: ""

pipeline:
  default_chunk_size: 500
  max_concurrency: 5
`

	err := os.WriteFile(configPath, []byte(configContent), 0600)
	require.NoError(t, err)

	// Load should fail validation
	_, err = LoadFromFile(configPath)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "config validation failed")
}
