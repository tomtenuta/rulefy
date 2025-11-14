package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/fatih/color"
	"github.com/niklub/rulefy/internal/config"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var (
	version   = "dev"
	commit    = "unknown"
	buildTime = "unknown"
)

func main() {
	// Setup structured logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle OS signals for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Info().Msg("Received interrupt signal, shutting down...")
		cancel()
	}()

	// Execute root command
	if err := newRootCommand().ExecuteContext(ctx); err != nil {
		log.Error().Err(err).Msg("Command failed")
		os.Exit(1)
	}
}

// loadConfig loads the application configuration from environment and config files
func loadConfig() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}
	return cfg, nil
}

// initializeContainer loads config and creates the service container
// This is called lazily by commands that need services
func initializeContainer() (*Container, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}

	container, err := NewContainer(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize services: %w", err)
	}

	return container, nil
}

func newRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "rulefy",
		Short: "Transform repositories into Cursor AI rules",
		Long: `Rulify generates comprehensive Cursor AI rules from code repositories.
It analyzes your codebase, extracts patterns, and synthesizes targeted rules
using AI to enhance your development workflow.`,
		Version: fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, buildTime),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Default action: show help
			return cmd.Help()
		},
	}

	// Global flags
	rootCmd.PersistentFlags().StringP("log-level", "l", "info", "Log level (debug, info, warn, error)")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose output")

	// Add subcommands - lazy-initialized with container factory
	// The commands are defined in commands.go with all flags
	// Handlers will inject container when actually executed
	var container *Container

	// Ensure cleanup when root command completes
	rootCmd.PersistentPostRunE = func(cmd *cobra.Command, args []string) error {
		if container != nil {
			container.Close()
		}
		return nil
	}

	// Create a container wrapper that will be passed to commands
	// This will be fully initialized on first use by handlers
	containerPlaceholder := &Container{}

	rootCmd.AddCommand(newGenerateCommand(containerPlaceholder))
	rootCmd.AddCommand(newCategorizeCommand(containerPlaceholder))
	rootCmd.AddCommand(newAggregateCommand(containerPlaceholder))
	rootCmd.AddCommand(newCharterCommand(containerPlaceholder))
	rootCmd.AddCommand(newInstallCommand(containerPlaceholder))
	rootCmd.AddCommand(newPromptCommand(containerPlaceholder))
	rootCmd.AddCommand(newSpecsCommand(containerPlaceholder))
	rootCmd.AddCommand(newReviewCommand(containerPlaceholder))

	// Suppress color to avoid unused import warning
	_ = color.New(color.FgBlue)

	return rootCmd
}
