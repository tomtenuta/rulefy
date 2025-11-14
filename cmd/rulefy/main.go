package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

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

	// Add subcommands
	rootCmd.AddCommand(newGenerateCommand())
	rootCmd.AddCommand(newCategorizeCommand())
	rootCmd.AddCommand(newAggregateCommand())
	rootCmd.AddCommand(newCharterCommand())
	rootCmd.AddCommand(newInstallCommand())
	rootCmd.AddCommand(newPromptCommand())
	rootCmd.AddCommand(newSpecsCommand())
	rootCmd.AddCommand(newReviewCommand())

	return rootCmd
}

// Placeholder commands - these will be fully implemented as handlers are built
func newGenerateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "generate [repo-path]",
		Short: "Generate cursor rules from a repository (default command)",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Initialize container only when command actually runs
			container, err := initializeContainer()
			if err != nil {
				return err
			}
			defer container.Close()

			return fmt.Errorf("generate command not yet implemented in Go version")
		},
	}
}

func newCategorizeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "categorize <chunks-dir>",
		Short: "Generate categorized rule suite from chunk summaries",
		RunE: func(cmd *cobra.Command, args []string) error {
			container, err := initializeContainer()
			if err != nil {
				return err
			}
			defer container.Close()

			return fmt.Errorf("categorize command not yet implemented in Go version")
		},
	}
}

func newAggregateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "aggregate <chunks-dir>",
		Short: "Aggregate chunk summaries into master synthesis",
		RunE: func(cmd *cobra.Command, args []string) error {
			container, err := initializeContainer()
			if err != nil {
				return err
			}
			defer container.Close()

			return fmt.Errorf("aggregate command not yet implemented in Go version")
		},
	}
}

func newCharterCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "charter [runId]",
		Short: "Generate project-wide charter rule",
		RunE: func(cmd *cobra.Command, args []string) error {
			container, err := initializeContainer()
			if err != nil {
				return err
			}
			defer container.Close()

			return fmt.Errorf("charter command not yet implemented in Go version")
		},
	}
}

func newInstallCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "install [runId]",
		Short: "Install rule artifacts into .cursor/rules",
		RunE: func(cmd *cobra.Command, args []string) error {
			container, err := initializeContainer()
			if err != nil {
				return err
			}
			defer container.Close()

			return fmt.Errorf("install command not yet implemented in Go version")
		},
	}
}

func newPromptCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "prompt [request]",
		Short: "Generate targeted rules from prompt",
		RunE: func(cmd *cobra.Command, args []string) error {
			container, err := initializeContainer()
			if err != nil {
				return err
			}
			defer container.Close()

			return fmt.Errorf("prompt command not yet implemented in Go version")
		},
	}
}

func newSpecsCommand() *cobra.Command {
	specsCmd := &cobra.Command{
		Use:   "specs",
		Short: "Manage specification registry",
	}

	specsCmd.AddCommand(&cobra.Command{
		Use:   "register <specPath>",
		Short: "Register a specification document",
		RunE: func(cmd *cobra.Command, args []string) error {
			container, err := initializeContainer()
			if err != nil {
				return err
			}
			defer container.Close()

			return fmt.Errorf("specs register command not yet implemented in Go version")
		},
	})

	return specsCmd
}

func newReviewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "review [runId]",
		Short: "Review and approve runs",
		RunE: func(cmd *cobra.Command, args []string) error {
			container, err := initializeContainer()
			if err != nil {
				return err
			}
			defer container.Close()

			return fmt.Errorf("review command not yet implemented in Go version")
		},
	}
}
