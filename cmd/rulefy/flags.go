package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// parseStringSlice parses comma-separated or multi-flag strings
func parseStringSlice(cmd *cobra.Command, flagName string) ([]string, error) {
	values, err := cmd.Flags().GetStringSlice(flagName)
	if err != nil {
		return nil, err
	}

	var result []string
	for _, v := range values {
		// Split by comma for comma-separated values
		parts := strings.Split(v, ",")
		for _, p := range parts {
			trimmed := strings.TrimSpace(p)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
	}

	return result, nil
}

// parseKeyValuePairs parses key=value pairs
func parseKeyValuePairs(pairs []string) (map[string]string, error) {
	result := make(map[string]string)

	for _, pair := range pairs {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid key=value pair: %s", pair)
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if key == "" {
			return nil, fmt.Errorf("empty key in pair: %s", pair)
		}

		result[key] = value
	}

	return result, nil
}

// validateProvider validates LLM provider string
func validateProvider(provider string) error {
	validProviders := map[string]bool{
		"claude-opus-4-1-20250805":   true,
		"claude-sonnet-4-20250514":   true,
		"claude-3-7-sonnet-latest":   true,
		"claude-3-5-sonnet-20241022": true,
	}

	if !validProviders[provider] {
		return fmt.Errorf("invalid provider: %s (valid: claude-opus-4-1-20250805, claude-sonnet-4-20250514, claude-3-7-sonnet-latest)", provider)
	}

	return nil
}

// validatePath validates file or directory path
func validatePath(path string) error {
	if path == "" {
		return fmt.Errorf("path cannot be empty")
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("path does not exist: %s", absPath)
		}
		return fmt.Errorf("cannot access path: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("path must be a directory: %s", absPath)
	}

	return nil
}

// validateFilePath validates file path
func validateFilePath(path string) error {
	if path == "" {
		return fmt.Errorf("file path cannot be empty")
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("invalid file path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", absPath)
		}
		return fmt.Errorf("cannot access file: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", absPath)
	}

	return nil
}

// validateRunID validates run ID format
func validateRunID(runID string) error {
	if runID == "" || runID == "latest" {
		return nil
	}

	if !strings.HasPrefix(runID, "run-") {
		return fmt.Errorf("invalid run ID format: must start with 'run-' (got: %s)", runID)
	}

	// Run ID format: run-YYYY-MM-DDTHH-MM-SS-mmmZ
	if len(runID) < 20 {
		return fmt.Errorf("invalid run ID format: too short (got: %s)", runID)
	}

	return nil
}

// validateReviewStatus validates review status
func validateReviewStatus(status string) error {
	validStatuses := map[string]bool{
		"pending":  true,
		"approved": true,
	}

	if !validStatuses[status] {
		return fmt.Errorf("invalid review status: %s (valid: pending, approved)", status)
	}

	return nil
}

// validateThreshold validates float threshold (0.0-1.0)
func validateThreshold(threshold float64, name string) error {
	if threshold < 0.0 || threshold > 1.0 {
		return fmt.Errorf("%s must be between 0.0 and 1.0 (got: %.2f)", name, threshold)
	}
	return nil
}

// validatePositiveInt validates positive integer
func validatePositiveInt(value int, name string) error {
	if value <= 0 {
		return fmt.Errorf("%s must be positive (got: %d)", name, value)
	}
	return nil
}

// validateNonNegativeInt validates non-negative integer
func validateNonNegativeInt(value int, name string) error {
	if value < 0 {
		return fmt.Errorf("%s cannot be negative (got: %d)", name, value)
	}
	return nil
}

// getPathArgOrCwd gets path from args or uses current working directory
func getPathArgOrCwd(args []string) (string, error) {
	if len(args) > 0 {
		path := args[0]
		if err := validatePath(path); err != nil {
			return "", err
		}
		return filepath.Abs(path)
	}

	// Use current working directory
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("cannot get current directory: %w", err)
	}

	return cwd, nil
}

// resolveOutputDir resolves output directory with default
func resolveOutputDir(cmd *cobra.Command, defaultDir string) (string, error) {
	outputDir, _ := cmd.Flags().GetString("output")

	if outputDir == "" {
		outputDir = defaultDir
	}

	absPath, err := filepath.Abs(outputDir)
	if err != nil {
		return "", fmt.Errorf("invalid output directory: %w", err)
	}

	return absPath, nil
}

// confirmAction asks user for confirmation (unless auto-confirm)
func confirmAction(message string, autoConfirm bool) bool {
	if autoConfirm {
		return true
	}

	fmt.Printf("%s [y/N]: ", message)

	var response string
	fmt.Scanln(&response)

	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}
