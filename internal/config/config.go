// Package config provides configuration management for Rulify.
// It supports loading from files, environment variables, and provides
// sensible defaults matching the TypeScript version.
package config

import (
	"fmt"
	"time"
)

// Config holds the complete application configuration.
type Config struct {
	// General settings
	LogLevel    string `mapstructure:"log_level"`
	Environment string `mapstructure:"environment"`
	OutputDir   string `mapstructure:"output_dir"`

	// LLM Provider settings
	Providers ProviderConfig `mapstructure:"providers"`

	// Pipeline settings
	Pipeline PipelineConfig `mapstructure:"pipeline"`

	// Analysis settings
	Analysis AnalysisConfig `mapstructure:"analysis"`

	// Clustering settings
	Clustering ClusteringConfig `mapstructure:"clustering"`

	// Aggregation settings
	Aggregation AggregationConfig `mapstructure:"aggregation"`

	// LLM settings
	LLM LLMConfig `mapstructure:"llm"`

	// Telemetry settings
	Telemetry TelemetryConfig `mapstructure:"telemetry"`
}

// ProviderConfig holds LLM provider-specific configuration.
type ProviderConfig struct {
	DefaultProvider string        `mapstructure:"default_provider"`
	AnthropicAPIKey string        `mapstructure:"anthropic_api_key"`
	OpenAIAPIKey    string        `mapstructure:"openai_api_key"`
	Timeout         time.Duration `mapstructure:"timeout"`
}

// PipelineConfig holds pipeline execution configuration.
type PipelineConfig struct {
	DefaultChunkSize   int  `mapstructure:"default_chunk_size"`
	MaxConcurrency     int  `mapstructure:"max_concurrency"`
	ChunkDelay         int  `mapstructure:"chunk_delay"`
	AggregationEnabled bool `mapstructure:"aggregation_enabled"`
}

// AnalysisConfig holds analysis service configuration.
type AnalysisConfig struct {
	ChunkSize        int  `mapstructure:"chunk_size"`
	ChunkOverlap     int  `mapstructure:"chunk_overlap"`
	MaxKeywords      int  `mapstructure:"max_keywords"`
	MinKeywordLength int  `mapstructure:"min_keyword_length"`
	StopWordsEnabled bool `mapstructure:"stop_words_enabled"`
}

// ClusteringConfig holds clustering service configuration.
type ClusteringConfig struct {
	SimilarityThreshold float64 `mapstructure:"similarity_threshold"`
	MaxClusterSize      int     `mapstructure:"max_cluster_size"`
}

// AggregationConfig holds aggregation service configuration.
type AggregationConfig struct {
	ChunkThreshold    int  `mapstructure:"chunk_threshold"`
	MaxOutputTokens   int  `mapstructure:"max_output_tokens"`
	PreserveExamples  bool `mapstructure:"preserve_examples"`
	ConflictDetection bool `mapstructure:"conflict_detection"`
	IncludeRawSources bool `mapstructure:"include_raw_sources"`
}

// LLMConfig holds LLM client and orchestration configuration.
type LLMConfig struct {
	DefaultModel   string          `mapstructure:"default_model"`
	MaxTokens      int             `mapstructure:"max_tokens"`
	Temperature    float64         `mapstructure:"temperature"`
	ContextWindow  int             `mapstructure:"context_window"`
	CostCeiling    float64         `mapstructure:"cost_ceiling"`
	Cache          CacheConfig     `mapstructure:"cache"`
	RateLimit      RateLimitConfig `mapstructure:"rate_limit"`
	Retry          RetryConfig     `mapstructure:"retry"`
}

// CacheConfig holds prompt cache configuration.
type CacheConfig struct {
	Enabled    bool          `mapstructure:"enabled"`
	MaxSize    int           `mapstructure:"max_size"`
	DefaultTTL time.Duration `mapstructure:"default_ttl"`
}

// RateLimitConfig holds rate limiting configuration.
type RateLimitConfig struct {
	Enabled           bool `mapstructure:"enabled"`
	RequestsPerMinute int  `mapstructure:"requests_per_minute"`
	TokensPerMinute   int  `mapstructure:"tokens_per_minute"`
}

// RetryConfig holds retry and backoff configuration.
type RetryConfig struct {
	MaxRetries     int           `mapstructure:"max_retries"`
	InitialBackoff time.Duration `mapstructure:"initial_backoff"`
	MaxBackoff     time.Duration `mapstructure:"max_backoff"`
	Multiplier     float64       `mapstructure:"multiplier"`
}

// TelemetryConfig holds OpenTelemetry configuration.
type TelemetryConfig struct {
	Enabled      bool   `mapstructure:"enabled"`
	OTLPEndpoint string `mapstructure:"otlp_endpoint"`
	ServiceName  string `mapstructure:"service_name"`
}

// Validate checks the configuration for validity.
// Returns an error if any configuration value is invalid.
func (c *Config) Validate() error {
	// Validate output directory
	if c.OutputDir == "" {
		return fmt.Errorf("output_dir is required")
	}

	// Validate pipeline settings
	if c.Pipeline.DefaultChunkSize < 1000 {
		return fmt.Errorf("default_chunk_size must be at least 1000, got %d", c.Pipeline.DefaultChunkSize)
	}

	if c.Pipeline.MaxConcurrency < 1 {
		return fmt.Errorf("max_concurrency must be at least 1, got %d", c.Pipeline.MaxConcurrency)
	}

	if c.Pipeline.ChunkDelay < 0 {
		return fmt.Errorf("chunk_delay cannot be negative, got %d", c.Pipeline.ChunkDelay)
	}

	// Validate provider settings
	if c.Providers.Timeout < 0 {
		return fmt.Errorf("provider timeout cannot be negative, got %v", c.Providers.Timeout)
	}

	// Validate log level
	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}

	if !validLogLevels[c.LogLevel] {
		return fmt.Errorf("invalid log_level %q, must be one of: debug, info, warn, error", c.LogLevel)
	}

	// Validate telemetry config
	if c.Telemetry.Enabled && c.Telemetry.OTLPEndpoint == "" {
		return fmt.Errorf("otlp_endpoint is required when telemetry is enabled")
	}

	return nil
}

// GetProviderAPIKey returns the API key for the specified provider.
// Returns an empty string if the provider is not configured.
func (c *Config) GetProviderAPIKey(provider string) string {
	switch provider {
	case "anthropic", "claude":
		return c.Providers.AnthropicAPIKey
	case "openai", "gpt":
		return c.Providers.OpenAIAPIKey
	default:
		return ""
	}
}

// IsProduction returns true if the environment is set to production.
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

// IsDevelopment returns true if the environment is set to development.
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}
