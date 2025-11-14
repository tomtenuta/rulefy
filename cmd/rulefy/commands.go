package main

import (
	"fmt"

	"github.com/niklub/rulefy/internal/handler"
	"github.com/spf13/cobra"
)

// newGenerateCommand creates the generate command with all flags
func newGenerateCommand(container *Container) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate [path]",
		Short: "Generate Cursor rules from repository",
		Long: `Full pipeline: repomix → analysis → aggregation → categorization → synthesis

Analyzes your repository and generates intelligent Cursor rules using AI.
Optionally aggregates insights and categorizes them into meaningful groups.`,
		Args: cobra.MaximumNArgs(1),
		Example: `  # Generate rules for current directory
  rulefy generate

  # Generate with custom chunk size
  rulefy generate --chunk-size 50000

  # Generate from remote repository
  rulefy generate --remote https://github.com/user/repo

  # Include only specific files
  rulefy generate --include "**/*.ts" --include "**/*.tsx"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Parse options from flags
			opts, err := parseGenerateOptions(cmd, args)
			if err != nil {
				return err
			}

			// Create handler
			h := handler.NewGenerateHandler(
				container.RepomixService,
				container.TokenCounter,
				container.ChunkerService,
				container.KeywordExtractor,
				container.InsightExtractor,
				container.ClusteringService,
				container.AggregatorService,
				container.RunRepo,
				container.ChunkRepo,
				container.CategoryRepo,
			)

			// Create context
			verbose, _ := cmd.Flags().GetBool("verbose")
			hctx := handler.NewHandlerContext(cmd.Context(), container.Config, verbose)

			// Execute
			return h.Execute(hctx, opts)
		},
	}

	// LLM Provider flags
	cmd.Flags().String("provider", "claude-opus-4-1-20250805", "LLM provider and model")

	// Chunking flags
	cmd.Flags().Int("chunk-size", 100000, "Maximum chunk size in tokens")
	cmd.Flags().Int("chunk-delay", 0, "Delay between chunks in milliseconds")

	// Aggregation flags
	cmd.Flags().Float64("aggregation-threshold", 0.3, "Minimum similarity threshold for clustering (0.0-1.0)")
	cmd.Flags().Int("max-aggregation-tokens", 5000, "Maximum tokens for aggregation summary")
	cmd.Flags().Float64("cluster-similarity", 0.3, "Cluster similarity threshold (0.0-1.0)")

	// Repository metadata
	cmd.Flags().String("description", "", "Repository description for context")
	cmd.Flags().String("rule-type", "eslint-like", "Generated rule type")

	// Run management
	cmd.Flags().Bool("keep-runs", false, "Keep temporary run directories")
	cmd.Flags().Bool("no-latest", false, "Don't create 'latest' symlink")

	// Output control
	cmd.Flags().Bool("dry-run", false, "Preview operations without executing")
	cmd.Flags().Bool("summary-only", false, "Generate summary only, skip categorization")
	cmd.Flags().Bool("no-charter", false, "Skip charter generation")

	// Aggregation control
	cmd.Flags().Bool("no-preserve-examples", false, "Don't preserve code examples in aggregation")
	cmd.Flags().Bool("no-detect-conflicts", false, "Skip conflict detection in aggregation")

	// Repomix passthrough flags
	cmd.Flags().StringSlice("include", nil, "Glob patterns to include (can be specified multiple times)")
	cmd.Flags().StringSlice("exclude", nil, "Glob patterns to exclude (can be specified multiple times)")
	cmd.Flags().String("remote", "", "Remote repository URL to analyze")
	cmd.Flags().Bool("no-chunks", false, "Skip chunking step")

	// Output
	cmd.Flags().String("output", "", "Output directory (default: rulefy_rules)")

	return cmd
}

// newCategorizeCommand creates the categorize command
func newCategorizeCommand(container *Container) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "categorize [path]",
		Short: "Categorize insights and synthesize rules",
		Long: `Multi-stage workflow: aggregation → categorization → synthesis → charter

Takes existing insights and uses AI to categorize them into meaningful groups,
then synthesizes Cursor rules for each category.`,
		Args: cobra.MaximumNArgs(1),
		Example: `  # Categorize latest run
  rulefy categorize

  # Categorize specific run
  rulefy categorize --run-id run-2025-11-14T10-30-00-123Z

  # Custom synthesis with more categories
  rulefy categorize --synthesis-level 12 --max-categories 15`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseCategorizeOptions(cmd, args)
			if err != nil {
				return err
			}

			h := handler.NewCategorizeHandler(
				container.AggregatorService,
				container.LLMOrchestrator,
				container.RunRepo,
				container.ChunkRepo,
				container.CategoryRepo,
			)

			verbose, _ := cmd.Flags().GetBool("verbose")
			hctx := handler.NewHandlerContext(cmd.Context(), container.Config, verbose)

			return h.Execute(hctx, opts)
		},
	}

	// LLM Provider
	cmd.Flags().String("provider", "claude-opus-4-1-20250805", "LLM provider and model")

	// Run selection
	cmd.Flags().String("run-id", "", "Run ID to categorize (default: latest)")

	// Categorization parameters
	cmd.Flags().Int("synthesis-level", 8, "Number of categories to generate")
	cmd.Flags().Int("max-categories", 8, "Maximum number of categories")
	cmd.Flags().Int("min-category-size", 5, "Minimum insights per category")

	// Aggregation (if needed)
	cmd.Flags().Float64("aggregation-threshold", 0.3, "Cluster similarity threshold")
	cmd.Flags().Float64("cluster-similarity", 0.3, "Cluster similarity threshold (alias)")
	cmd.Flags().Int("max-aggregation-tokens", 5000, "Max tokens for aggregation")

	// Run management
	cmd.Flags().Bool("keep-runs", false, "Keep temporary run directories")
	cmd.Flags().Bool("no-latest", false, "Don't create 'latest' symlink")

	// Output control
	cmd.Flags().Bool("summary-only", false, "Only generate aggregation summary")
	cmd.Flags().Bool("no-charter", false, "Skip charter generation")
	cmd.Flags().Bool("no-preserve-examples", false, "Don't preserve code examples")
	cmd.Flags().Bool("no-detect-conflicts", false, "Skip conflict detection")
	cmd.Flags().Bool("no-industry-standards", false, "Disable industry standards guidance")

	return cmd
}

// newAggregateCommand creates the aggregate command
func newAggregateCommand(container *Container) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "aggregate [path]",
		Short: "Aggregate insights without AI categorization",
		Long: `Clustering and aggregation only - no LLM calls

Performs semantic clustering of insights and generates an aggregation summary
without AI-based categorization or rule synthesis.`,
		Args: cobra.MaximumNArgs(1),
		Example: `  # Aggregate latest run
  rulefy aggregate

  # Aggregate with custom threshold
  rulefy aggregate --aggregation-threshold 0.4`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseAggregateOptions(cmd, args)
			if err != nil {
				return err
			}

			h := handler.NewAggregateHandler(
				container.AggregatorService,
				container.RunRepo,
				container.ChunkRepo,
			)

			verbose, _ := cmd.Flags().GetBool("verbose")
			hctx := handler.NewHandlerContext(cmd.Context(), container.Config, verbose)

			return h.Execute(hctx, opts)
		},
	}

	// LLM Provider (for potential future use)
	cmd.Flags().String("provider", "claude-opus-4-1-20250805", "LLM provider (not used in aggregate)")

	// Run selection
	cmd.Flags().String("run-id", "", "Run ID to aggregate (default: latest)")

	// Aggregation parameters
	cmd.Flags().Float64("aggregation-threshold", 0.3, "Minimum similarity for clustering")
	cmd.Flags().Int("max-aggregation-tokens", 5000, "Max tokens for summary")
	cmd.Flags().Float64("cluster-similarity", 0.3, "Cluster similarity threshold")

	// Run management
	cmd.Flags().Bool("keep-runs", false, "Keep temporary run directories")
	cmd.Flags().Bool("no-latest", false, "Don't create 'latest' symlink")

	// Output control
	cmd.Flags().Bool("summary-only", false, "Generate summary only")
	cmd.Flags().Bool("no-preserve-examples", false, "Don't preserve code examples")
	cmd.Flags().Bool("no-detect-conflicts", false, "Skip conflict detection")

	return cmd
}

// newCharterCommand creates the charter command
func newCharterCommand(container *Container) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "charter",
		Short: "Generate project charter from run",
		Long: `Generate a high-level project charter rule

Synthesizes a comprehensive project charter from aggregation artifacts
and category manifests. The charter provides overarching guidance.`,
		Example: `  # Generate charter for latest run
  rulefy charter

  # Generate for specific run
  rulefy charter --run-id run-2025-11-14T10-30-00-123Z

  # Customize charter generation
  rulefy charter --max-summary-chars 5000 --max-cluster-highlights 10`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := parseCharterOptions(cmd)
			if err != nil {
				return err
			}

			h := handler.NewCharterHandler(
				container.LLMOrchestrator,
				container.RunRepo,
				container.AggregationRepo,
				container.CategoryRepo,
			)

			verbose, _ := cmd.Flags().GetBool("verbose")
			hctx := handler.NewHandlerContext(cmd.Context(), container.Config, verbose)

			return h.Execute(hctx, opts)
		},
	}

	// LLM Provider
	cmd.Flags().String("provider", "claude-opus-4-1-20250805", "LLM provider and model")

	// Run selection
	cmd.Flags().String("run-id", "", "Run ID (default: latest)")

	// Charter parameters
	cmd.Flags().Int("max-summary-chars", 4000, "Maximum characters in summary")
	cmd.Flags().Int("max-cluster-highlights", 5, "Maximum highlighted points per cluster")

	// Source control
	cmd.Flags().Bool("no-aggregated", false, "Don't include aggregation summary")
	cmd.Flags().Bool("no-clusters", false, "Don't include cluster details")
	cmd.Flags().Bool("no-directory", false, "Don't include directory structure")

	return cmd
}

// newInstallCommand creates the install command
func newInstallCommand(container *Container) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install generated rules to Cursor",
		Long: `Deploy rule artifacts to .cursor/rules directory

Collects charter and category rules from a run and installs them
to the Cursor rules directory with optional backup and filtering.`,
		Example: `  # Install latest run
  rulefy install

  # Install specific categories
  rulefy install --include "core-*" --include "domain-*"

  # Install with backup
  rulefy install --backup --cursor-dir .cursor/rules

  # Dry-run to preview
  rulefy install --dry-run

  # Install only charter
  rulefy install --charter-only`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Parse options from flags
			opts, err := parseInstallOptions(cmd)
			if err != nil {
				return err
			}

			// Create handler
			h := handler.NewInstallHandler(
				container.CategoryRepo,
				container.SpecRepo,
				container.FileRepo,
				container.RunRepo,
			)

			// Create context
			verbose, _ := cmd.Flags().GetBool("verbose")
			hctx := handler.NewHandlerContext(cmd.Context(), container.Config, verbose)

			// Execute
			return h.Execute(hctx, opts)
		},
	}

	// Directories
	cmd.Flags().String("cursor-dir", ".cursor/rules", "Cursor rules directory")
	cmd.Flags().String("runs-dir", "rulefy_rules", "Rulefy runs directory")

	// Run selection
	cmd.Flags().String("run-id", "", "Run ID to install (default: latest)")

	// Filtering
	cmd.Flags().StringSlice("include", nil, "Include categories matching patterns")
	cmd.Flags().StringSlice("groups", nil, "Include specific category groups")
	cmd.Flags().Bool("charter-only", false, "Install only charter rule")
	cmd.Flags().Bool("categories-only", false, "Install only category rules")

	// Safety
	cmd.Flags().Bool("dry-run", false, "Preview without making changes")
	cmd.Flags().Bool("backup", false, "Create backup before installing")
	cmd.Flags().Bool("prune-stale", false, "Remove stale rules not in current run")
	cmd.Flags().Bool("force", false, "Force install even if run not approved")

	// Metadata
	cmd.Flags().String("note", "", "Attach note to installation")

	return cmd
}

// newPromptCommand creates the prompt command
func newPromptCommand(container *Container) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "prompt <request>",
		Short: "Generate targeted rule from natural language",
		Long: `Targeted rule generation with context assembly

Generates a specific Cursor rule based on your natural language request,
using relevant context from aggregations, categories, and specifications.`,
		Args: cobra.ExactArgs(1),
		Example: `  # Generate new rule
  rulefy prompt "Add error handling for all database queries"

  # Update existing rule
  rulefy prompt "Improve the authentication rule" --include-existing-rule

  # With spec guidance
  rulefy prompt "Implement REST API endpoints" --spec api-spec

  # With critique
  rulefy prompt "Add logging to service layer" --enable-critique

  # Plan only (no generation)
  rulefy prompt "Add input validation" --plan-only`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Parse options from flags
			opts, err := parsePromptOptions(cmd, args)
			if err != nil {
				return err
			}

			// Create handler
			h := handler.NewPromptHandler(
				container.ContextBuilder,
				container.ProfileMatcher,
				container.CritiqueService,
				container.LLMOrchestrator,
				container.RunRepo,
				container.AggregationRepo,
				container.CategoryRepo,
				container.SpecRepo,
				container.FileRepo,
				container.Config.OutputDir,
			)

			// Create context
			verbose, _ := cmd.Flags().GetBool("verbose")
			hctx := handler.NewHandlerContext(cmd.Context(), container.Config, verbose)

			// Execute
			return h.Execute(hctx, opts)
		},
	}

	// LLM Provider
	cmd.Flags().String("provider", "claude-opus-4-1-20250805", "LLM provider and model")

	// Run and output
	cmd.Flags().String("run", "", "Run ID for context (default: latest)")
	cmd.Flags().String("output", "", "Output directory (default: run prompted dir)")

	// Token budgets
	cmd.Flags().Int("max-context-tokens", 50000, "Maximum tokens for context")
	cmd.Flags().Int("max-output-tokens", 4096, "Maximum tokens for output")

	// Behavior
	cmd.Flags().Bool("dry-run", false, "Preview without generating")
	cmd.Flags().Bool("auto-confirm", true, "Auto-confirm generation")
	cmd.Flags().Bool("force-new", false, "Force creating new rule (don't update existing)")
	cmd.Flags().Bool("force-create", false, "Force create mode")
	cmd.Flags().Bool("force-update", false, "Force update mode")

	// Filtering
	cmd.Flags().StringSlice("include", nil, "Include categories matching patterns")
	cmd.Flags().StringSlice("exclude", nil, "Exclude categories matching patterns")

	// Embeddings (future)
	cmd.Flags().Bool("no-embeddings", true, "Disable embeddings-based relevance")
	cmd.Flags().String("embedding-provider", "openai", "Embedding provider")

	// Planning
	cmd.Flags().Bool("plan-only", false, "Show plan without generating")
	cmd.Flags().Bool("with-plan", false, "Show plan before generating")

	// Critique
	cmd.Flags().Bool("enable-critique", false, "Run critique after generation")

	// Context sources
	cmd.Flags().Bool("no-aggregated", false, "Don't use aggregated context")
	cmd.Flags().Bool("no-categorized", false, "Don't use categorized context")
	cmd.Flags().Bool("no-chunk-summaries", false, "Don't use chunk summaries")

	// Repository context
	cmd.Flags().String("repo", "", "Repository path for context")
	cmd.Flags().Bool("include-existing-rule", false, "Include existing rule for updates")

	// Segments
	cmd.Flags().Int("max-segments-per-type", 3, "Max segments per context type")

	// Spec integration
	cmd.Flags().StringSlice("spec", nil, "Spec IDs to include")
	cmd.Flags().String("spec-dir", "rulefy_specs", "Specs directory")
	cmd.Flags().Int("spec-max-segments", 2, "Max spec segments")

	return cmd
}

// newSpecsCommand creates the specs command with register subcommand
func newSpecsCommand(container *Container) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "specs",
		Short: "Manage specification registry",
		Long: `Specification registry management

Register, list, and manage specification documents that provide
guidance for targeted rule generation.`,
	}

	// Register subcommand
	registerCmd := &cobra.Command{
		Use:   "register <doc-path>",
		Short: "Register a specification document",
		Args:  cobra.ExactArgs(1),
		Example: `  # Register API specification
  rulefy specs register docs/api-spec.md --id api-spec --title "API Specification"

  # Register with metadata
  rulefy specs register spec.json --id db-spec --tags "database,schema"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("specs register command not yet implemented")
		},
	}

	// Register flags
	registerCmd.Flags().String("id", "", "Specification ID (required)")
	registerCmd.Flags().String("title", "", "Specification title (required)")
	registerCmd.Flags().String("description", "", "Specification description")
	registerCmd.Flags().StringSlice("tags", nil, "Tags for categorization")
	registerCmd.Flags().String("doc-type", "markdown", "Document type (markdown, json)")
	registerCmd.Flags().StringSlice("metadata", nil, "Additional metadata (key=value)")
	registerCmd.Flags().Bool("force", false, "Overwrite existing spec")

	registerCmd.MarkFlagRequired("id")
	registerCmd.MarkFlagRequired("title")

	cmd.AddCommand(registerCmd)

	return cmd
}

// newReviewCommand creates the review command
func newReviewCommand(container *Container) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "review",
		Short: "Review and approve runs",
		Long: `Run inspection and approval workflow

List runs, view aggregation summaries, attach notes, and update
approval status before installation.`,
		Example: `  # List all runs
  rulefy review --list

  # Show run details
  rulefy review --show run-2025-11-14T10-30-00-123Z

  # Attach note
  rulefy review --note "Approved for production" --run-id latest

  # Approve run
  rulefy review --status approved --run-id latest`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("review command not yet implemented")
		},
	}

	// Actions
	cmd.Flags().Bool("list", false, "List all runs")
	cmd.Flags().String("show", "", "Show run details (run-id)")
	cmd.Flags().String("note", "", "Attach note to run")
	cmd.Flags().String("status", "", "Update review status (pending, approved)")

	// Run selection (for note/status)
	cmd.Flags().String("run-id", "", "Run ID (default: latest)")

	return cmd
}

// Helper functions for parsing command options

func parseGenerateOptions(cmd *cobra.Command, args []string) (handler.GenerateOptions, error) {
	path, err := getPathArgOrCwd(args)
	if err != nil {
		return handler.GenerateOptions{}, err
	}

	provider, _ := cmd.Flags().GetString("provider")
	chunkSize, _ := cmd.Flags().GetInt("chunk-size")
	chunkDelay, _ := cmd.Flags().GetInt("chunk-delay")
	aggregationThreshold, _ := cmd.Flags().GetFloat64("aggregation-threshold")
	maxAggregationTokens, _ := cmd.Flags().GetInt("max-aggregation-tokens")
	clusterSimilarity, _ := cmd.Flags().GetFloat64("cluster-similarity")
	description, _ := cmd.Flags().GetString("description")
	ruleType, _ := cmd.Flags().GetString("rule-type")
	keepRuns, _ := cmd.Flags().GetBool("keep-runs")
	noLatest, _ := cmd.Flags().GetBool("no-latest")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	summaryOnly, _ := cmd.Flags().GetBool("summary-only")
	noCharter, _ := cmd.Flags().GetBool("no-charter")
	noPreserveExamples, _ := cmd.Flags().GetBool("no-preserve-examples")
	noDetectConflicts, _ := cmd.Flags().GetBool("no-detect-conflicts")
	include, _ := cmd.Flags().GetStringSlice("include")
	exclude, _ := cmd.Flags().GetStringSlice("exclude")
	remote, _ := cmd.Flags().GetString("remote")
	noChunks, _ := cmd.Flags().GetBool("no-chunks")
	output, _ := cmd.Flags().GetString("output")

	return handler.GenerateOptions{
		Path:                 path,
		Provider:             provider,
		ChunkSize:            chunkSize,
		ChunkDelay:           chunkDelay,
		AggregationThreshold: aggregationThreshold,
		MaxAggregationTokens: maxAggregationTokens,
		ClusterSimilarity:    clusterSimilarity,
		Description:          description,
		RuleType:             ruleType,
		KeepRuns:             keepRuns,
		NoLatest:             noLatest,
		DryRun:               dryRun,
		SummaryOnly:          summaryOnly,
		NoCharter:            noCharter,
		NoPreserveExamples:   noPreserveExamples,
		NoDetectConflicts:    noDetectConflicts,
		Include:              include,
		Exclude:              exclude,
		Remote:               remote,
		NoChunks:             noChunks,
		Output:               output,
	}, nil
}

func parseCategorizeOptions(cmd *cobra.Command, args []string) (handler.CategorizeOptions, error) {
	path, err := getPathArgOrCwd(args)
	if err != nil {
		return handler.CategorizeOptions{}, err
	}

	runID, _ := cmd.Flags().GetString("run-id")
	provider, _ := cmd.Flags().GetString("provider")
	synthesisLevel, _ := cmd.Flags().GetInt("synthesis-level")
	maxCategories, _ := cmd.Flags().GetInt("max-categories")
	minCategorySize, _ := cmd.Flags().GetInt("min-category-size")
	aggregationThreshold, _ := cmd.Flags().GetFloat64("aggregation-threshold")
	clusterSimilarity, _ := cmd.Flags().GetFloat64("cluster-similarity")
	maxAggregationTokens, _ := cmd.Flags().GetInt("max-aggregation-tokens")
	keepRuns, _ := cmd.Flags().GetBool("keep-runs")
	noLatest, _ := cmd.Flags().GetBool("no-latest")
	summaryOnly, _ := cmd.Flags().GetBool("summary-only")
	noCharter, _ := cmd.Flags().GetBool("no-charter")
	noPreserveExamples, _ := cmd.Flags().GetBool("no-preserve-examples")
	noDetectConflicts, _ := cmd.Flags().GetBool("no-detect-conflicts")
	noIndustryStandards, _ := cmd.Flags().GetBool("no-industry-standards")
	output, _ := cmd.Flags().GetString("output")

	return handler.CategorizeOptions{
		Path:                 path,
		RunID:                runID,
		Provider:             provider,
		SynthesisLevel:       synthesisLevel,
		MaxCategories:        maxCategories,
		MinCategorySize:      minCategorySize,
		AggregationThreshold: aggregationThreshold,
		ClusterSimilarity:    clusterSimilarity,
		MaxAggregationTokens: maxAggregationTokens,
		KeepRuns:             keepRuns,
		NoLatest:             noLatest,
		SummaryOnly:          summaryOnly,
		NoCharter:            noCharter,
		NoPreserveExamples:   noPreserveExamples,
		NoDetectConflicts:    noDetectConflicts,
		NoIndustryStandards:  noIndustryStandards,
		Output:               output,
	}, nil
}

func parseAggregateOptions(cmd *cobra.Command, args []string) (handler.AggregateOptions, error) {
	path, err := getPathArgOrCwd(args)
	if err != nil {
		return handler.AggregateOptions{}, err
	}

	runID, _ := cmd.Flags().GetString("run-id")
	aggregationThreshold, _ := cmd.Flags().GetFloat64("aggregation-threshold")
	maxAggregationTokens, _ := cmd.Flags().GetInt("max-aggregation-tokens")
	clusterSimilarity, _ := cmd.Flags().GetFloat64("cluster-similarity")
	keepRuns, _ := cmd.Flags().GetBool("keep-runs")
	noLatest, _ := cmd.Flags().GetBool("no-latest")
	summaryOnly, _ := cmd.Flags().GetBool("summary-only")
	noPreserveExamples, _ := cmd.Flags().GetBool("no-preserve-examples")
	noDetectConflicts, _ := cmd.Flags().GetBool("no-detect-conflicts")
	output, _ := cmd.Flags().GetString("output")

	return handler.AggregateOptions{
		Path:                 path,
		RunID:                runID,
		AggregationThreshold: aggregationThreshold,
		MaxAggregationTokens: maxAggregationTokens,
		ClusterSimilarity:    clusterSimilarity,
		KeepRuns:             keepRuns,
		NoLatest:             noLatest,
		SummaryOnly:          summaryOnly,
		NoPreserveExamples:   noPreserveExamples,
		NoDetectConflicts:    noDetectConflicts,
		Output:               output,
	}, nil
}

func parseCharterOptions(cmd *cobra.Command) (handler.CharterOptions, error) {
	runID, _ := cmd.Flags().GetString("run-id")
	provider, _ := cmd.Flags().GetString("provider")
	maxSummaryChars, _ := cmd.Flags().GetInt("max-summary-chars")
	maxClusterHighlights, _ := cmd.Flags().GetInt("max-cluster-highlights")
	noAggregated, _ := cmd.Flags().GetBool("no-aggregated")
	noClusters, _ := cmd.Flags().GetBool("no-clusters")
	noDirectory, _ := cmd.Flags().GetBool("no-directory")
	output, _ := cmd.Flags().GetString("output")

	return handler.CharterOptions{
		RunID:                runID,
		Provider:             provider,
		MaxSummaryChars:      maxSummaryChars,
		MaxClusterHighlights: maxClusterHighlights,
		NoAggregated:         noAggregated,
		NoClusters:           noClusters,
		NoDirectory:          noDirectory,
		Output:               output,
	}, nil
}

func parseInstallOptions(cmd *cobra.Command) (handler.InstallOptions, error) {
	cursorDir, _ := cmd.Flags().GetString("cursor-dir")
	runsDir, _ := cmd.Flags().GetString("runs-dir")
	runID, _ := cmd.Flags().GetString("run-id")
	include, _ := cmd.Flags().GetStringSlice("include")
	groups, _ := cmd.Flags().GetStringSlice("groups")
	charterOnly, _ := cmd.Flags().GetBool("charter-only")
	categoriesOnly, _ := cmd.Flags().GetBool("categories-only")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	backup, _ := cmd.Flags().GetBool("backup")
	pruneStale, _ := cmd.Flags().GetBool("prune-stale")
	force, _ := cmd.Flags().GetBool("force")
	note, _ := cmd.Flags().GetString("note")

	return handler.InstallOptions{
		CursorDir:      cursorDir,
		RunsDir:        runsDir,
		RunID:          runID,
		Include:        include,
		Groups:         groups,
		CharterOnly:    charterOnly,
		CategoriesOnly: categoriesOnly,
		DryRun:         dryRun,
		Backup:         backup,
		PruneStale:     pruneStale,
		Force:          force,
		Note:           note,
	}, nil
}

func parsePromptOptions(cmd *cobra.Command, args []string) (handler.PromptOptions, error) {
	// Request is the first positional argument
	request := args[0]

	// Parse all flags
	run, _ := cmd.Flags().GetString("run")
	output, _ := cmd.Flags().GetString("output")
	provider, _ := cmd.Flags().GetString("provider")
	maxContextTokens, _ := cmd.Flags().GetInt("max-context-tokens")
	maxOutputTokens, _ := cmd.Flags().GetInt("max-output-tokens")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	autoConfirm, _ := cmd.Flags().GetBool("auto-confirm")
	forceNew, _ := cmd.Flags().GetBool("force-new")
	forceCreate, _ := cmd.Flags().GetBool("force-create")
	forceUpdate, _ := cmd.Flags().GetBool("force-update")
	include, _ := cmd.Flags().GetStringSlice("include")
	exclude, _ := cmd.Flags().GetStringSlice("exclude")
	noEmbeddings, _ := cmd.Flags().GetBool("no-embeddings")
	embeddingProvider, _ := cmd.Flags().GetString("embedding-provider")
	planOnly, _ := cmd.Flags().GetBool("plan-only")
	withPlan, _ := cmd.Flags().GetBool("with-plan")
	enableCritique, _ := cmd.Flags().GetBool("enable-critique")
	noAggregated, _ := cmd.Flags().GetBool("no-aggregated")
	noCategorized, _ := cmd.Flags().GetBool("no-categorized")
	noChunkSummaries, _ := cmd.Flags().GetBool("no-chunk-summaries")
	repo, _ := cmd.Flags().GetString("repo")
	includeExistingRule, _ := cmd.Flags().GetBool("include-existing-rule")
	maxSegmentsPerType, _ := cmd.Flags().GetInt("max-segments-per-type")
	spec, _ := cmd.Flags().GetStringSlice("spec")
	specDir, _ := cmd.Flags().GetString("spec-dir")
	specMaxSegments, _ := cmd.Flags().GetInt("spec-max-segments")

	return handler.PromptOptions{
		Request:             request,
		Run:                 run,
		Output:              output,
		Provider:            provider,
		MaxContextTokens:    maxContextTokens,
		MaxOutputTokens:     maxOutputTokens,
		DryRun:              dryRun,
		AutoConfirm:         autoConfirm,
		ForceNew:            forceNew,
		ForceCreate:         forceCreate,
		ForceUpdate:         forceUpdate,
		Include:             include,
		Exclude:             exclude,
		NoEmbeddings:        noEmbeddings,
		EmbeddingProvider:   embeddingProvider,
		PlanOnly:            planOnly,
		WithPlan:            withPlan,
		EnableCritique:      enableCritique,
		NoAggregated:        noAggregated,
		NoCategorized:       noCategorized,
		NoChunkSummaries:    noChunkSummaries,
		Repo:                repo,
		IncludeExistingRule: includeExistingRule,
		MaxSegmentsPerType:  maxSegmentsPerType,
		Spec:                spec,
		SpecDir:             specDir,
		SpecMaxSegments:     specMaxSegments,
	}, nil
}
