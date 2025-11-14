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
		Short: "AI-powered Cursor rules generator for your codebase",
		Long: `Rulefy analyzes your code repository and generates intelligent Cursor AI rules
that teach the AI about your project's patterns, conventions, and architecture.

The tool performs deep codebase analysis, extracts insights about coding patterns,
and synthesizes targeted rules using Claude AI to enhance your development workflow.

Features:
  • Repository analysis with intelligent chunking
  • Semantic clustering and aggregation
  • AI-powered categorization and rule synthesis
  • Project charter generation
  • Flexible installation strategies
  • Targeted rule generation from natural language
  • Specification-driven workflows
  • Rule effectiveness review`,
		Version: fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, buildTime),
		Example: `  # Generate rules for current directory
  rulefy generate

  # Generate and categorize for a specific repository
  rulefy generate ./my-project --description "REST API service"

  # Review and install rules
  rulefy review
  rulefy install --cursor-dir .cursor/rules

  # Generate targeted rule from natural language
  rulefy prompt "Add error handling for database operations"

  # View all available commands
  rulefy --help`,
		SilenceUsage:  true,
		SilenceErrors: true,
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

	// Add all commands
	rootCmd.AddCommand(newGenerateCommand(containerPlaceholder))
	rootCmd.AddCommand(newCategorizeCommand(containerPlaceholder))
	rootCmd.AddCommand(newAggregateCommand(containerPlaceholder))
	rootCmd.AddCommand(newCharterCommand(containerPlaceholder))
	rootCmd.AddCommand(newInstallCommand(containerPlaceholder))
	rootCmd.AddCommand(newPromptCommand(containerPlaceholder))
	rootCmd.AddCommand(newSpecsCommand(containerPlaceholder))
	rootCmd.AddCommand(newReviewCommand(containerPlaceholder))
	rootCmd.AddCommand(newVersionCommand())
	rootCmd.AddCommand(newCompletionCommand())

	// Suppress color to avoid unused import warning
	_ = color.New(color.FgBlue)

	return rootCmd
}

// newVersionCommand creates a detailed version command
func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Long:  "Display detailed version, build, and runtime information for Rulefy",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Rulefy %s\n", version)
			fmt.Printf("Commit: %s\n", commit)
			fmt.Printf("Built:  %s\n", buildTime)
			fmt.Printf("Go:     %s\n", "1.21+")
		},
	}
}

// newCompletionCommand creates shell completion command
func newCompletionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate shell completion scripts",
		Long: `Generate shell completion scripts for Rulefy commands.

The completion script allows tab-completion of commands, flags, and arguments.

To load completions:

Bash:
  $ source <(rulefy completion bash)
  # To load completions for each session, execute once:
  # Linux:
  $ rulefy completion bash > /etc/bash_completion.d/rulefy
  # macOS:
  $ rulefy completion bash > /usr/local/etc/bash_completion.d/rulefy

Zsh:
  $ source <(rulefy completion zsh)
  # To load completions for each session, execute once:
  $ rulefy completion zsh > "${fpath[1]}/_rulefy"

Fish:
  $ rulefy completion fish | source
  # To load completions for each session, execute once:
  $ rulefy completion fish > ~/.config/fish/completions/rulefy.fish

PowerShell:
  PS> rulefy completion powershell | Out-String | Invoke-Expression
  # To load completions for every session, add to your PowerShell profile:
  PS> rulefy completion powershell >> $PROFILE`,
		DisableFlagsInUseLine: true,
		ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
		Args:                  cobra.ExactValidArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			switch args[0] {
			case "bash":
				cmd.Root().GenBashCompletion(os.Stdout)
			case "zsh":
				cmd.Root().GenZshCompletion(os.Stdout)
			case "fish":
				cmd.Root().GenFishCompletion(os.Stdout, true)
			case "powershell":
				cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout)
			}
		},
	}
}
