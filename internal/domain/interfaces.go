package domain

import "context"

// Repository interfaces define contracts for data persistence operations.
// These interfaces follow Clean Architecture principles:
// - Defined in the domain layer (no external dependencies)
// - Implemented in the infrastructure layer
// - Dependencies point inward (repositories depend on domain models)

// ChunkRepository handles persistence of chunk insights.
// Implementations must ensure thread-safe operations and proper error handling.
type ChunkRepository interface {
	// Save persists a chunk insight to storage.
	// Returns an error if the chunk fails validation or cannot be saved.
	Save(ctx context.Context, chunk *ChunkInsight) error

	// Load retrieves a specific chunk by ID from the given source directory.
	// Returns ErrNotFound if the chunk does not exist.
	Load(ctx context.Context, chunkID int, sourceDir string) (*ChunkInsight, error)

	// LoadAll retrieves all chunks from the source directory.
	// Returns an empty slice if no chunks exist.
	LoadAll(ctx context.Context, sourceDir string) ([]*ChunkInsight, error)

	// List returns all chunk IDs in the source directory, sorted ascending.
	// Returns an empty slice if no chunks exist.
	List(ctx context.Context, sourceDir string) ([]int, error)

	// Delete removes a chunk from storage.
	// Returns an error if the chunk does not exist.
	Delete(ctx context.Context, chunkID int, sourceDir string) error
}

// CategoryRepository handles persistence of category definitions and rules.
// Implementations must maintain referential integrity between manifests and rules.
type CategoryRepository interface {
	// SaveManifest writes a category manifest to the specified path.
	// The manifest is validated before writing.
	SaveManifest(ctx context.Context, manifest *CategoryManifest, outputPath string) error

	// LoadManifest reads a category manifest from the given path.
	// Returns ErrNotFound if the manifest does not exist.
	LoadManifest(ctx context.Context, manifestPath string) (*CategoryManifest, error)

	// SaveRule writes a categorized rule file to the output directory.
	// The rule content includes YAML frontmatter and markdown body.
	SaveRule(ctx context.Context, rule *CategorizedRule, outputDir string) error

	// LoadRule reads a categorized rule from the specified path.
	// Returns ErrNotFound if the rule does not exist.
	LoadRule(ctx context.Context, rulePath string) (*CategorizedRule, error)

	// ListRules returns all rule file paths in the categorized directory.
	ListRules(ctx context.Context, categorizedDir string) ([]string, error)
}

// RunRepository manages run manifests and metadata.
// Implementations must handle concurrent access to the manifest file.
type RunRepository interface {
	// SaveManifest writes the complete run manifest to the specified path.
	// This operation should be atomic to prevent partial writes.
	SaveManifest(ctx context.Context, manifest *RunManifest, manifestPath string) error

	// LoadManifest reads the run manifest from the given path.
	// Returns ErrNotFound if the manifest does not exist.
	LoadManifest(ctx context.Context, manifestPath string) (*RunManifest, error)

	// GetRun retrieves a specific run entry by ID from the manifest.
	// Returns ErrNotFound if the run does not exist.
	GetRun(ctx context.Context, runID string, manifestPath string) (*RunManifestEntry, error)

	// AddRun adds a new run entry to the manifest.
	// Returns an error if a run with the same ID already exists.
	AddRun(ctx context.Context, entry *RunManifestEntry, manifestPath string) error

	// UpdateRun updates an existing run entry in the manifest.
	// Returns ErrNotFound if the run does not exist.
	UpdateRun(ctx context.Context, entry *RunManifestEntry, manifestPath string) error

	// DeleteRun removes a run entry from the manifest.
	// Returns ErrNotFound if the run does not exist.
	DeleteRun(ctx context.Context, runID string, manifestPath string) error

	// CreateRunPaths generates directory paths for a new run.
	// Returns an error if the base directory is invalid.
	CreateRunPaths(ctx context.Context, baseDir string, runID string) (*RunPaths, error)

	// UpdateLatestSymlink updates the 'latest' symlink to point to the specified run.
	// Creates the symlink if it doesn't exist, updates it if it does.
	UpdateLatestSymlink(ctx context.Context, baseDir string, runID string) error
}

// SpecRepository manages specification registry operations.
// Implementations store specs with their segments and provide lookup capabilities.
type SpecRepository interface {
	// Register stores a spec manifest and its segments in the registry.
	// Returns an error if a spec with the same ID already exists.
	Register(ctx context.Context, manifest *SpecManifest, segments []SpecSegment, registryDir string) error

	// Load retrieves a spec manifest and all its segments by ID.
	// Returns ErrNotFound if the spec does not exist.
	Load(ctx context.Context, specID string, registryDir string) (*SpecManifest, []SpecSegment, error)

	// List returns all spec IDs in the registry, sorted alphabetically.
	// Returns an empty slice if no specs exist.
	List(ctx context.Context, registryDir string) ([]string, error)

	// Delete removes a spec and all its segments from the registry.
	// Returns ErrNotFound if the spec does not exist.
	Delete(ctx context.Context, specID string, registryDir string) error

	// Update replaces an existing spec with new manifest and segments.
	// Returns ErrNotFound if the spec does not exist.
	Update(ctx context.Context, specID string, manifest *SpecManifest, segments []SpecSegment, registryDir string) error
}

// AggregationRepository handles storage of aggregation artifacts.
// Implementations organize clusters, summaries, and related metadata.
type AggregationRepository interface {
	// SaveSummary persists an aggregated summary to the output directory.
	// The summary includes statistics, clusters, conflicts, and examples.
	SaveSummary(ctx context.Context, summary *AggregatedSummary, outputDir string) error

	// LoadSummary retrieves an aggregated summary from the given path.
	// Returns ErrNotFound if the summary does not exist.
	LoadSummary(ctx context.Context, summaryPath string) (*AggregatedSummary, error)

	// SaveClusters writes cluster metadata to the aggregation directory.
	// Clusters are typically stored as a separate JSON file.
	SaveClusters(ctx context.Context, clusters []AggregatedCluster, outputDir string) error

	// LoadClusters reads cluster metadata from the aggregation directory.
	// Returns an empty slice if no clusters exist.
	LoadClusters(ctx context.Context, clustersPath string) ([]AggregatedCluster, error)

	// SaveStats persists aggregation statistics.
	// Stats include counts for chunks, clusters, conflicts, etc.
	SaveStats(ctx context.Context, stats map[string]interface{}, outputDir string) error
}

// PromptRepository manages prompt artifacts and their results.
// Implementations store request/response pairs and track prompt history.
type PromptRepository interface {
	// SaveRequest persists a prompt request to storage.
	// Returns the path where the request was saved.
	SaveRequest(ctx context.Context, request *PromptRequest, outputDir string) (string, error)

	// SaveResponse persists a prompt response alongside its request.
	// Links the response to the original request via identifier.
	SaveResponse(ctx context.Context, response *PromptResponse, requestPath string, outputDir string) error

	// LoadRequest retrieves a prompt request from storage.
	// Returns ErrNotFound if the request does not exist.
	LoadRequest(ctx context.Context, requestPath string) (*PromptRequest, error)

	// LoadResponse retrieves a prompt response from storage.
	// Returns ErrNotFound if the response does not exist.
	LoadResponse(ctx context.Context, responsePath string) (*PromptResponse, error)

	// ListPrompts returns all prompt artifact directories, sorted by timestamp.
	// Each directory contains a request and optionally a response.
	ListPrompts(ctx context.Context, outputDir string) ([]string, error)
}

// FileRepository provides low-level file operations.
// This interface abstracts the filesystem to enable testing and alternative storage.
type FileRepository interface {
	// ReadFile reads the entire contents of a file.
	// Returns ErrNotFound if the file does not exist.
	ReadFile(ctx context.Context, path string) ([]byte, error)

	// WriteFile writes data to a file, creating it if it doesn't exist.
	// Creates parent directories if necessary.
	WriteFile(ctx context.Context, path string, data []byte) error

	// Exists checks if a file or directory exists at the given path.
	Exists(ctx context.Context, path string) (bool, error)

	// Delete removes a file or directory (recursively if directory).
	// Returns ErrNotFound if the path does not exist.
	Delete(ctx context.Context, path string) error

	// CreateDir creates a directory and all parent directories.
	// Does nothing if the directory already exists.
	CreateDir(ctx context.Context, path string) error

	// ListDir returns all entries in a directory.
	// Returns an empty slice if the directory is empty.
	ListDir(ctx context.Context, path string) ([]string, error)

	// CreateSymlink creates a symbolic link from source to target.
	// Replaces existing symlink if force is true.
	CreateSymlink(ctx context.Context, target string, source string, force bool) error
}
