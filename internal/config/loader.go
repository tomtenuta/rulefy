package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

// Load reads configuration from files and environment variables.
// It searches for config files in the following locations:
//   - Current directory
//   - ./configs
//   - $HOME/.rulefy
//
// Environment variables override file values and should be prefixed with RULEFY_
// (e.g., RULEFY_LOG_LEVEL, RULEFY_OUTPUT_DIR).
//
// Returns an error if the config file is found but cannot be parsed, or if
// validation fails.
func Load() (*Config, error) {
	v := viper.New()

	// Set defaults matching TypeScript version
	setDefaults(v)

	// Configure config file search
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./configs")

	// Add user home directory config path
	if homeDir, err := os.UserHomeDir(); err == nil {
		v.AddConfigPath(filepath.Join(homeDir, ".rulefy"))
	}

	// Read config file (optional - defaults will be used if not found)
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("reading config file: %w", err)
		}
		// Config file not found is OK, we'll use defaults
	}

	// Environment variables override file values
	v.SetEnvPrefix("RULEFY")
	v.AutomaticEnv()

	// Unmarshal into struct
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshaling config: %w", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// LoadFromFile loads configuration from a specific file path.
// This is useful for testing or when you want to override the default search paths.
func LoadFromFile(path string) (*Config, error) {
	v := viper.New()

	// Set defaults
	setDefaults(v)

	// Set specific config file
	v.SetConfigFile(path)

	// Read the config file
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("reading config file %s: %w", path, err)
	}

	// Environment variables still override
	v.SetEnvPrefix("RULEFY")
	v.AutomaticEnv()

	// Unmarshal into struct
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshaling config: %w", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// setDefaults configures default values matching the TypeScript version.
// These defaults ensure the application works out of the box with sensible settings.
func setDefaults(v *viper.Viper) {
	// General defaults
	v.SetDefault("log_level", "info")
	v.SetDefault("environment", "development")
	v.SetDefault("output_dir", "./rulefy_rules")

	// Provider defaults (matching TypeScript defaults)
	v.SetDefault("providers.default_provider", "claude-opus-4-20250514")
	v.SetDefault("providers.timeout", 300*time.Second)

	// Pipeline defaults (matching TypeScript defaults)
	v.SetDefault("pipeline.default_chunk_size", 100000)
	v.SetDefault("pipeline.max_concurrency", 5)
	v.SetDefault("pipeline.chunk_delay", 0)
	v.SetDefault("pipeline.aggregation_enabled", true)

	// Analysis defaults
	v.SetDefault("analysis.chunk_size", 100000)
	v.SetDefault("analysis.chunk_overlap", 0)
	v.SetDefault("analysis.max_keywords", 15)
	v.SetDefault("analysis.min_keyword_length", 4)
	v.SetDefault("analysis.stop_words_enabled", true)

	// Clustering defaults
	v.SetDefault("clustering.similarity_threshold", 0.3)
	v.SetDefault("clustering.max_cluster_size", 0)

	// Aggregation defaults
	v.SetDefault("aggregation.chunk_threshold", 10)
	v.SetDefault("aggregation.max_output_tokens", 5000)
	v.SetDefault("aggregation.preserve_examples", true)
	v.SetDefault("aggregation.conflict_detection", true)
	v.SetDefault("aggregation.include_raw_sources", true)

	// LLM defaults
	v.SetDefault("llm.default_model", "claude-opus-4-20250514")
	v.SetDefault("llm.max_tokens", 8000)
	v.SetDefault("llm.temperature", 0.6)
	v.SetDefault("llm.context_window", 200000)
	v.SetDefault("llm.cost_ceiling", 10.0)
	v.SetDefault("llm.cache.enabled", true)
	v.SetDefault("llm.cache.max_size", 100)
	v.SetDefault("llm.cache.default_ttl", 1*time.Hour)
	v.SetDefault("llm.rate_limit.enabled", true)
	v.SetDefault("llm.rate_limit.requests_per_minute", 50)
	v.SetDefault("llm.rate_limit.tokens_per_minute", 40000)
	v.SetDefault("llm.retry.max_retries", 3)
	v.SetDefault("llm.retry.initial_backoff", 1*time.Second)
	v.SetDefault("llm.retry.max_backoff", 60*time.Second)
	v.SetDefault("llm.retry.multiplier", 2.0)

	// Telemetry defaults
	v.SetDefault("telemetry.enabled", false)
	v.SetDefault("telemetry.otlp_endpoint", "localhost:4317")
	v.SetDefault("telemetry.service_name", "rulefy")
}
