package handler

import (
	"context"

	"github.com/niklub/rulefy/internal/config"
)

// HandlerContext holds execution context for handlers
type HandlerContext struct {
	Ctx      context.Context
	Config   *config.Config
	Reporter ProgressReporter
	Verbose  bool
}

// NewHandlerContext creates a new handler context
func NewHandlerContext(ctx context.Context, cfg *config.Config, verbose bool) *HandlerContext {
	return &HandlerContext{
		Ctx:      ctx,
		Config:   cfg,
		Reporter: NewConsoleReporter(verbose),
		Verbose:  verbose,
	}
}

// GenerateOptions holds generate command options
type GenerateOptions struct {
	// Path
	Path string

	// LLM
	Provider string

	// Chunking
	ChunkSize  int
	ChunkDelay int

	// Aggregation
	AggregationThreshold float64
	MaxAggregationTokens int
	ClusterSimilarity    float64

	// Metadata
	Description string
	RuleType    string

	// Run management
	KeepRuns bool
	NoLatest bool

	// Output control
	DryRun      bool
	SummaryOnly bool
	NoCharter   bool

	// Aggregation features
	NoPreserveExamples bool
	NoDetectConflicts  bool

	// Repomix
	Include  []string
	Exclude  []string
	Remote   string
	NoChunks bool

	// Output
	Output string
}

// CategorizeOptions holds categorize command options
type CategorizeOptions struct {
	// Path and run
	Path  string
	RunID string

	// LLM
	Provider string

	// Categorization
	SynthesisLevel  int
	MaxCategories   int
	MinCategorySize int

	// Aggregation
	AggregationThreshold float64
	ClusterSimilarity    float64
	MaxAggregationTokens int

	// Run management
	KeepRuns bool
	NoLatest bool

	// Output control
	SummaryOnly         bool
	NoCharter           bool
	NoPreserveExamples  bool
	NoDetectConflicts   bool
	NoIndustryStandards bool

	// Output
	Output string
}

// AggregateOptions holds aggregate command options
type AggregateOptions struct {
	// Path and run
	Path  string
	RunID string

	// Aggregation
	AggregationThreshold float64
	MaxAggregationTokens int
	ClusterSimilarity    float64

	// Run management
	KeepRuns bool
	NoLatest bool

	// Output control
	SummaryOnly        bool
	NoPreserveExamples bool
	NoDetectConflicts  bool

	// Output
	Output string
}

// CharterOptions holds charter command options
type CharterOptions struct {
	// Run
	RunID string

	// LLM
	Provider string

	// Charter parameters
	MaxSummaryChars      int
	MaxClusterHighlights int

	// Source control
	NoAggregated bool
	NoClusters   bool
	NoDirectory  bool

	// Output
	Output string
}

// InstallOptions holds install command options
type InstallOptions struct {
	// Directories
	CursorDir string
	RunsDir   string

	// Run selection
	RunID string

	// Filtering
	Include        []string
	Groups         []string
	CharterOnly    bool
	CategoriesOnly bool

	// Safety
	DryRun     bool
	Backup     bool
	PruneStale bool
	Force      bool

	// Metadata
	Note string
}

// PromptOptions holds prompt command options
type PromptOptions struct {
	// Request
	Request string

	// Run and output
	Run    string
	Output string

	// LLM
	Provider string

	// Token budgets
	MaxContextTokens int
	MaxOutputTokens  int

	// Behavior
	DryRun      bool
	AutoConfirm bool
	ForceNew    bool
	ForceCreate bool
	ForceUpdate bool

	// Filtering
	Include []string
	Exclude []string

	// Embeddings
	NoEmbeddings      bool
	EmbeddingProvider string

	// Planning
	PlanOnly bool
	WithPlan bool

	// Critique
	EnableCritique bool

	// Context sources
	NoAggregated     bool
	NoCategorized    bool
	NoChunkSummaries bool

	// Repository context
	Repo                string
	IncludeExistingRule bool

	// Segments
	MaxSegmentsPerType int

	// Spec
	Spec            []string
	SpecDir         string
	SpecMaxSegments int
}

// SpecsOptions holds specs command options
type SpecsOptions struct {
	// Subcommand
	Subcommand string

	// Register
	DocPath     string
	ID          string
	Title       string
	Description string
	Tags        []string
	DocType     string
	Metadata    map[string]string
	Force       bool

	// Output
	Output string
}

// ReviewOptions holds review command options
type ReviewOptions struct {
	// Actions
	List   bool
	Show   string
	Note   string
	Status string

	// Run selection
	RunID string

	// Output
	Output string
}
