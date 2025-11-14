package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/niklub/rulefy/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewContainer(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *config.Config
		wantErr bool
		errMsg  string
	}{
		{
			name:    "nil config",
			cfg:     nil,
			wantErr: true,
			errMsg:  "config is required",
		},
		{
			name: "invalid config",
			cfg: &config.Config{
				OutputDir: "",
			},
			wantErr: true,
			errMsg:  "invalid configuration",
		},
		{
			name: "valid config",
			cfg: &config.Config{
				LogLevel:    "info",
				Environment: "test",
				OutputDir:   filepath.Join(os.TempDir(), "rulefy-test"),
				Providers: config.ProviderConfig{
					DefaultProvider: "claude-opus-4-1-20250805",
					AnthropicAPIKey: "test-key",
					Timeout:         30 * time.Second,
				},
				Pipeline: config.PipelineConfig{
					DefaultChunkSize:   100000,
					MaxConcurrency:     4,
					ChunkDelay:         0,
					AggregationEnabled: true,
				},
				Analysis: config.AnalysisConfig{
					ChunkSize:        100000,
					ChunkOverlap:     0,
					MaxKeywords:      10,
					MinKeywordLength: 3,
					StopWordsEnabled: true,
				},
				Clustering: config.ClusteringConfig{
					SimilarityThreshold: 0.3,
					MaxClusterSize:      100,
				},
				Aggregation: config.AggregationConfig{
					ChunkThreshold:    10,
					MaxOutputTokens:   5000,
					PreserveExamples:  true,
					ConflictDetection: true,
					IncludeRawSources: false,
				},
				LLM: config.LLMConfig{
					DefaultModel:  "claude-opus-4-1-20250805",
					MaxTokens:     4096,
					Temperature:   0.7,
					ContextWindow: 200000,
					CostCeiling:   10.0,
					Cache: config.CacheConfig{
						Enabled:    true,
						MaxSize:    1000,
						DefaultTTL: 1 * time.Hour,
					},
					RateLimit: config.RateLimitConfig{
						Enabled:           false,
						RequestsPerMinute: 50,
						TokensPerMinute:   100000,
					},
					Retry: config.RetryConfig{
						MaxRetries:     3,
						InitialBackoff: 1 * time.Second,
						MaxBackoff:     10 * time.Second,
						Multiplier:     2.0,
					},
				},
				Telemetry: config.TelemetryConfig{
					Enabled:      false,
					OTLPEndpoint: "",
					ServiceName:  "rulefy",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			container, err := NewContainer(tt.cfg)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, container)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, container)

			// Validate all services are initialized
			err = container.ValidateServices()
			assert.NoError(t, err)

			// Clean up
			err = container.Close()
			assert.NoError(t, err)
		})
	}
}

func TestContainer_ValidateServices(t *testing.T) {
	// Create valid config
	cfg := createTestConfig()

	container, err := NewContainer(cfg)
	require.NoError(t, err)
	require.NotNil(t, container)
	defer container.Close()

	// Test that all services are validated
	err = container.ValidateServices()
	assert.NoError(t, err)

	// Test validation with nil services
	t.Run("nil config", func(t *testing.T) {
		c := &Container{}
		err := c.ValidateServices()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "config is nil")
	})

	t.Run("nil file repository", func(t *testing.T) {
		c := &Container{Config: cfg}
		err := c.ValidateServices()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "file repository is nil")
	})

	t.Run("nil chunk repository", func(t *testing.T) {
		c := &Container{
			Config:   cfg,
			FileRepo: container.FileRepo,
		}
		err := c.ValidateServices()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "chunk repository is nil")
	})
}

func TestContainer_Close(t *testing.T) {
	cfg := createTestConfig()

	container, err := NewContainer(cfg)
	require.NoError(t, err)
	require.NotNil(t, container)

	// Close should not error
	err = container.Close()
	assert.NoError(t, err)

	// Should be safe to call multiple times
	err = container.Close()
	assert.NoError(t, err)
}

func TestContainer_CreateExecutionContext(t *testing.T) {
	cfg := createTestConfig()

	container, err := NewContainer(cfg)
	require.NoError(t, err)
	require.NotNil(t, container)
	defer container.Close()

	t.Run("with timeout", func(t *testing.T) {
		ctx := context.Background()
		execCtx, cancel := container.CreateExecutionContext(ctx, 1*time.Second)
		defer cancel()

		assert.NotNil(t, execCtx)

		// Wait for timeout
		select {
		case <-execCtx.Done():
			assert.Equal(t, context.DeadlineExceeded, execCtx.Err())
		case <-time.After(2 * time.Second):
			t.Fatal("context should have timed out")
		}
	})

	t.Run("without timeout", func(t *testing.T) {
		ctx := context.Background()
		execCtx, cancel := container.CreateExecutionContext(ctx, 0)
		defer cancel()

		assert.NotNil(t, execCtx)

		// Cancel manually
		cancel()

		select {
		case <-execCtx.Done():
			assert.Equal(t, context.Canceled, execCtx.Err())
		case <-time.After(1 * time.Second):
			t.Fatal("context should have been canceled")
		}
	})
}

func TestContainer_CachingEnabled(t *testing.T) {
	t.Run("caching enabled", func(t *testing.T) {
		cfg := createTestConfig()
		cfg.LLM.Cache.Enabled = true

		container, err := NewContainer(cfg)
		require.NoError(t, err)
		require.NotNil(t, container)
		defer container.Close()

		// Validate services
		err = container.ValidateServices()
		assert.NoError(t, err)

		// Repositories should be wrapped with caching
		assert.NotNil(t, container.ChunkRepo)
		assert.NotNil(t, container.CategoryRepo)
		assert.NotNil(t, container.SpecRepo)
	})

	t.Run("caching disabled", func(t *testing.T) {
		cfg := createTestConfig()
		cfg.LLM.Cache.Enabled = false

		container, err := NewContainer(cfg)
		require.NoError(t, err)
		require.NotNil(t, container)
		defer container.Close()

		// Validate services
		err = container.ValidateServices()
		assert.NoError(t, err)

		// Repositories should still be initialized
		assert.NotNil(t, container.ChunkRepo)
		assert.NotNil(t, container.CategoryRepo)
		assert.NotNil(t, container.SpecRepo)
	})
}

func TestContainer_RateLimitingEnabled(t *testing.T) {
	t.Run("rate limiting enabled", func(t *testing.T) {
		cfg := createTestConfig()
		cfg.LLM.RateLimit.Enabled = true

		container, err := NewContainer(cfg)
		require.NoError(t, err)
		require.NotNil(t, container)
		defer container.Close()

		// Validate services
		err = container.ValidateServices()
		assert.NoError(t, err)

		// LLM orchestrator should be initialized with rate limiting
		assert.NotNil(t, container.LLMOrchestrator)
	})

	t.Run("rate limiting disabled", func(t *testing.T) {
		cfg := createTestConfig()
		cfg.LLM.RateLimit.Enabled = false

		container, err := NewContainer(cfg)
		require.NoError(t, err)
		require.NotNil(t, container)
		defer container.Close()

		// Validate services
		err = container.ValidateServices()
		assert.NoError(t, err)

		// LLM orchestrator should still be initialized
		assert.NotNil(t, container.LLMOrchestrator)
	})
}

// createTestConfig creates a valid test configuration.
func createTestConfig() *config.Config {
	return &config.Config{
		LogLevel:    "info",
		Environment: "test",
		OutputDir:   filepath.Join(os.TempDir(), "rulefy-test"),
		Providers: config.ProviderConfig{
			DefaultProvider: "claude-opus-4-1-20250805",
			AnthropicAPIKey: "test-key",
			Timeout:         30 * time.Second,
		},
		Pipeline: config.PipelineConfig{
			DefaultChunkSize:   100000,
			MaxConcurrency:     4,
			ChunkDelay:         0,
			AggregationEnabled: true,
		},
		Analysis: config.AnalysisConfig{
			ChunkSize:        100000,
			ChunkOverlap:     0,
			MaxKeywords:      10,
			MinKeywordLength: 3,
			StopWordsEnabled: true,
		},
		Clustering: config.ClusteringConfig{
			SimilarityThreshold: 0.3,
			MaxClusterSize:      100,
		},
		Aggregation: config.AggregationConfig{
			ChunkThreshold:    10,
			MaxOutputTokens:   5000,
			PreserveExamples:  true,
			ConflictDetection: true,
			IncludeRawSources: false,
		},
		LLM: config.LLMConfig{
			DefaultModel:  "claude-opus-4-1-20250805",
			MaxTokens:     4096,
			Temperature:   0.7,
			ContextWindow: 200000,
			CostCeiling:   10.0,
			Cache: config.CacheConfig{
				Enabled:    true,
				MaxSize:    1000,
				DefaultTTL: 1 * time.Hour,
			},
			RateLimit: config.RateLimitConfig{
				Enabled:           false,
				RequestsPerMinute: 50,
				TokensPerMinute:   100000,
			},
			Retry: config.RetryConfig{
				MaxRetries:     3,
				InitialBackoff: 1 * time.Second,
				MaxBackoff:     10 * time.Second,
				Multiplier:     2.0,
			},
		},
		Telemetry: config.TelemetryConfig{
			Enabled:      false,
			OTLPEndpoint: "",
			ServiceName:  "rulefy",
		},
	}
}
