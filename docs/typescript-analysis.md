# Rulify TypeScript Codebase Analysis

**Generated:** 2025-11-13
**Version:** 0.1.4
**Purpose:** Complete analysis of the TypeScript implementation for Go migration planning

---

## Executive Summary

Rulify is a sophisticated CLI tool that transforms GitHub repositories into Cursor AI rule files (.rules.mdc). The TypeScript codebase consists of approximately 20 source files organized around 8 primary commands, processing repository content through a multi-stage pipeline involving:

1. **Repository ingestion** via repomix
2. **Content chunking** with token-based splitting
3. **LLM-driven analysis** using Anthropic's Claude
4. **Insight extraction** and clustering
5. **AI categorization** and rule synthesis
6. **Artifact persistence** and installation management

The architecture demonstrates a command-oriented design with shared services for LLM orchestration, file persistence, and run management. The codebase is production-ready with comprehensive error handling, cost tracking, and user interaction patterns.

---

## Architecture Overview

### Core Architectural Patterns

**1. Command-Based Structure**
- Each command (generate, categorize, aggregate, etc.) is a standalone entry point
- Commands orchestrate services and coordinate workflows
- Shared utilities extracted into reusable modules

**2. Service Layer Organization**
```
Commands (handlers)
    ↓
Services (business logic)
    ↓
Repositories (file I/O, LLM calls)
    ↓
External Systems (Anthropic API, file system, repomix)
```

**3. Data Flow Architecture**
- Sequential pipeline for main generate command
- Parallel processing for chunk analysis (with throttling)
- Artifact-based communication between stages
- Manifest-driven run tracking

### Technology Stack

**Core Dependencies:**
- `@anthropic-ai/sdk` (^0.20.0): Claude API integration
- `commander` (^13.1.0): CLI framework
- `js-tiktoken` (^1.0.19): Token counting
- `picocolors` (^1.1.0): Terminal styling
- `repomix` (^0.3.1): Repository packaging

**Development:**
- TypeScript (^5.3.3)
- Vitest (^3.1.1) for testing
- ESLint for code quality

---

## Command Inventory

### 1. `rulefy` (Generate Command) - Main Entry Point

**File:** `src/index.ts`, `src/rulesGenerate.ts`

**Purpose:** Generate cursor rules from a repository by ingesting content with repomix, chunking it, and processing through LLM.

**Flags:**
```bash
rulefy [repo-path]
  --provider <provider>           # LLM model (default: "claude-opus-4-1-20250805")
  --description <text>            # What should be rulefied
  --rule-type <type>              # Type: auto, manual, agent, always
  --chunk-size <size>             # Chunk size in tokens (default: 100000)
  --chunk-delay <seconds>         # Delay between chunks (default: 0, use 60 for rate limits)

  # Pass-through repomix flags:
  --include <patterns>            # Files to include (supports multiple, combined with brace expansion)
  --ignore <patterns>             # Files to ignore (supports multiple)
  --exclude <patterns>            # Files to exclude (supports multiple)
  [any other repomix flags]       # All unknown flags passed to repomix
```

**Data Flow:**
1. Parse arguments and extract repo path
2. Run repomix to get repository text representation
3. Read cursor rules guidelines from `src/prompts/cursor_mdc.md`
4. Chunk content based on token count (using tiktoken)
5. For each chunk:
   - First chunk: Create initial rules with analysis
   - Subsequent chunks: Update rules with new insights
6. Extract final rules from `<cursorrules>` tags
7. Write to `<repo-name>-output/<repo-name>.rules.mdc`

**Output:**
- Directory: `<repo-name>-output/`
- Main file: `<repo-name>.rules.mdc`
- Intermediate files: `cursorrules_chunk_N_of_M.md`

**Key Implementation Details:**
- Progressive summarization: Each chunk enhances previous summary
- Cost estimation and user confirmation before processing
- Visual progress bars and timing information
- Graceful fallback to mock content if repomix fails
- Support for local paths, remote URLs, and `owner/repo` format

---

### 2. `rulefy categorize` - AI Categorization

**File:** `src/categorize.ts`

**Purpose:** Generate categorized Cursor rules from existing chunk summaries, optionally with aggregation.

**Flags:**
```bash
rulefy categorize <chunks-dir>
  --provider <provider>                   # LLM model (default: "claude-opus-4-1-20250805")
  --synthesis-level <level>               # Depth of cross-chunk synthesis (1-10, default: 8)
  --max-categories <num>                  # Maximum categories to generate
  --min-category-size <num>               # Minimum insights per category (default: 5)
  --output <directory>                    # Output directory
  --aggregation-threshold <num>           # Min chunks for aggregation (default: 10)
  --max-aggregation-tokens <num>          # Max tokens for aggregated summary (default: 5000)
  --cluster-similarity <num>              # Similarity threshold (0-1, default: 0.3)
  --no-preserve-examples                  # Don't preserve code examples
  --no-detect-conflicts                   # Don't detect conflicting guidance
  --summary-only                          # Use aggregated summary only (skip raw excerpts)
  --no-industry-standards                 # Don't enforce industry category alignment
  --run-id <value>                        # Custom run identifier (default: timestamp)
  --keep-runs <num>                       # Keep N most recent runs
  --no-latest                             # Don't update latest run symlink
  --no-charter                            # Skip charter generation
```

**Data Flow:**
1. Extract insights from chunks directory (markdown files)
2. Determine if aggregation is needed based on chunk count
3. If aggregation threshold met:
   - Cluster insights by similarity (Jaccard)
   - Aggregate via LLM into master synthesis
   - Write aggregation artifacts
4. Categorize insights using AI
5. Synthesize individual rule files for each category
6. Optionally generate overarching charter
7. Write run manifest with metadata

**Output Structure:**
```
<output-dir>/
  <run-id>/
    aggregation/
      summary.md              # Aggregated synthesis
      clusters.json           # Cluster metadata
      stats.json              # Statistics
      sources.json            # Source excerpts
    categorized/
      <category-id>.rules.mdc # Individual category rules
      manifest.json           # Category manifest
    charter/
      overarching.rules.mdc   # Project-wide charter
  manifests/
    runs.json                 # All runs metadata
  latest -> <run-id>          # Symlink to latest run
```

**Key Implementation Details:**
- Dynamic aggregation options based on chunk count
- Categories mapped to industry standards
- Rule synthesis via LLM with category context
- Automatic charter generation if enabled
- Run lifecycle management (cleanup, symlinks)

---

### 3. `rulefy aggregate` - Clustering and Synthesis

**File:** `src/aggregate.ts`

**Purpose:** Aggregate chunk summaries into a master synthesis document without categorization.

**Flags:**
```bash
rulefy aggregate <chunks-dir>
  --provider <provider>                   # LLM model
  --aggregation-threshold <num>           # Min chunks (default: 10)
  --max-aggregation-tokens <num>          # Max tokens (default: 5000)
  --cluster-similarity <num>              # Similarity threshold (default: 0.3)
  --run-id <value>                        # Custom run ID
  --keep-runs <num>                       # Keep N runs
  --no-latest                             # Don't update latest symlink
  --no-preserve-examples                  # Don't preserve examples
  --no-detect-conflicts                   # Don't detect conflicts
  --output <directory>                    # Output directory
  --summary-only                          # Omit raw excerpts
```

**Data Flow:**
1. Extract insights from chunks
2. Cluster by Jaccard similarity
3. Aggregate clusters into synthesis via LLM
4. Write aggregation artifacts only (no categorization)
5. Update run manifest

**Output:** Same aggregation artifacts as categorize, but no categorized rules.

**Key Implementation Details:**
- Standalone aggregation without categorization
- Useful for reviewing synthesis before categorizing
- Shares aggregation logic with categorize command

---

### 4. `rulefy charter` - Project-wide Charter

**File:** `src/charter.ts`

**Purpose:** Generate an overarching project charter rule for a recorded run.

**Flags:**
```bash
rulefy charter [runId]
  --output <directory>                    # Base output directory (default: cwd)
  --provider <provider>                   # LLM model (default: "claude-opus-4-1-20250805")
  --max-summary-chars <num>               # Max chars from summary (default: 4000)
  --max-cluster-highlights <num>          # Max highlights per cluster (default: 5)
  --no-aggregated                         # Exclude aggregated synthesis
  --no-clusters                           # Exclude cluster digest
  --no-directory                          # Exclude category directory
```

**Data Flow:**
1. Resolve run by ID or "latest"
2. Load aggregation artifacts (summary, clusters, stats)
3. Load category summaries from manifest
4. Build charter prompt context
5. Generate charter via LLM
6. Write to `<run-id>/charter/overarching.rules.mdc`
7. Update run manifest

**Output:** Single overarching charter file providing project-wide guidance.

**Key Implementation Details:**
- Can be run independently or as part of categorize
- Synthesizes aggregation + category information
- Configurable inclusion of different context sources

---

### 5. `rulefy install` - Artifact Installation

**File:** `src/install.ts`

**Purpose:** Install approved rule artifacts into `.cursor/rules`.

**Flags:**
```bash
rulefy install [runId]
  --cursor-dir <path>             # Target .cursor/rules directory (default: .cursor/rules)
  --runs-dir <path>               # Source run outputs directory (default: rulefy_rules)
  --include <ids...>              # Rule IDs to include (comma separated or repeated)
  --groups <groups...>            # Rule groups to include (comma separated or repeated)
  --charter-only                  # Install charter file only
  --categories-only               # Install category rules only
  --dry-run                       # Preview without writing
  --backup                        # Backup existing files
  --prune-stale                   # Remove rules missing from selected run
  --force                         # Install unapproved runs
  --note <message>                # Attach note to run manifest
```

**Data Flow:**
1. Resolve run selection (ID or "latest")
2. Collect rule artifacts based on filters
3. Generate install plan (add/update/remove/noop)
4. Optionally backup existing files
5. Apply install plan (copy/delete files)
6. Update run manifest with installation note

**Output:** Files copied to `.cursor/rules/<project-name>/`

**Key Implementation Details:**
- Sophisticated filtering (by ID, group, charter/categories)
- Install plan preview with dry-run
- Backup management with timestamped directories
- Hash-based change detection
- Approval status checking (unless --force)
- Atomic operations with rollback capability

---

### 6. `rulefy prompt` - Targeted Rule Generation

**File:** `src/prompt.ts`, `src/targetedRuleGenerator.ts`

**Purpose:** Generate or update targeted Cursor rules from an interactive prompt.

**Flags:**
```bash
rulefy prompt [request]
  --request <text>                        # Prompt text (or use positional arg)
  --run <id>                              # Target run ID (default: "latest")
  --output <directory>                    # Run outputs directory (default: rulefy_rules)
  --provider <provider>                   # LLM provider (default: "claude-opus-4-1-20250805")
  --max-context-tokens <num>              # Max prompt context tokens
  --max-output-tokens <num>               # Max model response tokens
  --dry-run                               # Preview without invoking LLM
  --auto-confirm                          # Skip confirmations
  --force-new                             # Always create new rule
  --force-create                          # Alias for --force-new
  --force-update                          # Force update highest-confidence rule
  --include <globs...>                    # Additional include patterns for repo scan
  --exclude <globs...>                    # Exclude patterns for repo scan
  --no-embeddings                         # Disable embedding-based relevance
  --embedding-provider <provider>         # Override embedding provider
  --plan-only                             # Alias for --dry-run
  --with-plan                             # Render plan before generation
  --enable-critique                       # Run critique pass after generation
  --no-aggregated                         # Omit aggregated summaries
  --no-categorized                        # Omit categorized rules
  --no-chunk-summaries                    # Omit raw chunk summaries
  --repo <path>                           # Repository path override
  --include-existing-rule                 # Include most relevant existing rule
  --max-segments-per-type <num>           # Limit segments per type
  --spec <id>                             # Registered spec identifier
  --spec-dir <dir>                        # Spec registry directory
  --spec-max-segments <num>               # Max spec segments to include
```

**Data Flow:**
1. Build targeted context from request:
   - Match against category profiles
   - Select relevant aggregated summaries
   - Select relevant clusters
   - Select relevant chunk summaries
   - Optionally: scan repository for fresh context
   - Optionally: include spec segments
2. Find existing rules with similarity scoring
3. Determine mode: create new vs update existing
4. Generate prompt with selected context
5. Invoke LLM to generate rule content
6. Optionally: run critique pass
7. Persist artifacts and update manifest

**Output Structure:**
```
<run-id>/
  prompted/
    <timestamp>-<slug>/
      request.txt              # User request
      plan.json                # Context selection plan
      generated.rules.mdc      # Generated rule (if create)
      updated.rules.mdc        # Updated rule (if update)
      critique.json            # Critique results (if enabled)
      metadata.json            # Generation metadata
```

**Key Implementation Details:**
- Sophisticated context selection with token budgeting
- Category profile matching using keyword overlap
- Optional embedding-based relevance scoring
- Support for spec-driven generation
- Critique workflow for quality assurance
- Plan rendering for transparency
- Validation against existing rules to prevent duplication

---

### 7. `rulefy specs` - Specification Registry

**File:** `src/specs/registerCommand.ts`, `src/specs/specRegistry.ts`

**Purpose:** Register specification documents for targeted rule generation.

**Subcommands:**
```bash
rulefy specs register <specPath>
  --id <id>                      # Spec identifier (default: filename)
  --title <title>                # Human-readable title
  --description <text>           # Short description
  --tags <tags...>               # Tags (space or comma separated)
  --output <dir>                 # Registry directory (default: rulefy_specs)
  --doc-type <type>              # Document type (docsearch-json|markdown)
  --metadata <pairs...>          # Additional metadata (key=value)
  --force                        # Overwrite existing registration
```

**Data Flow:**
1. Parse spec document (JSON or Markdown)
2. Chunk document into segments
3. Extract metadata and structure
4. Write to spec registry:
   - `<spec-id>/manifest.json`
   - `<spec-id>/segments/*.json`
5. Generate guidance seeds for categories

**Output Structure:**
```
rulefy_specs/
  <spec-id>/
    manifest.json               # Spec metadata
    segments/
      segment-0.json            # Document chunks
      segment-1.json
      ...
    guidance.json               # Category guidance mappings
```

**Key Implementation Details:**
- Supports JSON (docsearch format) and Markdown
- Automatic chunking for large documents
- Guidance extraction for category alignment
- Tag-based organization
- Metadata preservation for provenance

---

### 8. `rulefy review` - Review Workflow

**File:** `src/review.ts`

**Purpose:** Inspect aggregation results for a given run.

**Flags:**
```bash
rulefy review [runId]
  --output <directory>           # Base output directory (default: cwd)
  --list                         # List available runs
  --show                         # Print aggregated summary to stdout
  --note <text>                  # Attach review note
  --status <status>              # Set review status (pending|approved)
```

**Data Flow:**
1. Read runs manifest
2. Optionally list all runs
3. Select run by ID or "latest"
4. Display run information
5. Optionally show aggregation summary
6. Update manifest with note/status
7. Write updated manifest

**Output:** No artifacts, only manifest updates.

**Key Implementation Details:**
- Simple review interface
- Status tracking (pending/approved)
- Note attachment for audit trail
- Used by install command to check approval

---

## Data Models and Types

### Core Domain Types

**ChunkInsight:**
```typescript
interface ChunkInsight {
  chunkId: number;
  sourceFile: string;
  sourcePath?: string;
  summary: string;
  bulletPoints: string[];
  keywords: string[];
  rawContent: string;
  modifiedAt?: string;
  importanceScore?: number;
}
```

**CategoryDefinition:**
```typescript
interface CategoryDefinition {
  id: string;
  title: string;
  description: string;
  group: string;
  keyConcepts: string[];
  insightIds: number[];
  relatedCategories: string[];
  recommendedGlobs: string[];
}
```

**AggregatedSummary:**
```typescript
interface AggregatedSummary {
  summaryMarkdown: string;
  clusters: AggregatedCluster[];
  conflicts: ConflictInsight[];
  examples: PreservedExample[];
  stats: {
    totalChunks: number;
    totalClusters: number;
    rawSourceCount: number;
    criticalCount: number;
    conflictCount: number;
  };
}
```

**RunManifestEntry:**
```typescript
interface RunManifestEntry {
  runId: string;
  createdAt: string;
  chunkCount: number;
  categoriesCount: number;
  rawSourceCount?: number;
  criticalCount?: number;
  conflictCount?: number;
  reviewStatus?: 'pending' | 'approved';
  notes?: string[];
  outputDir: string;
  aggregationEnabled: boolean;
  options: Record<string, unknown>;
  charterGenerated?: boolean;
  charterPath?: string;
  charterProvider?: string;
  charterUpdatedAt?: string;
  lastInstalledAt?: string;
  promptedRules?: PromptedRuleSummary[];
}
```

---

## Service Layer Analysis

### LLM Orchestration (`llmGenerator.ts`)

**Key Functions:**
- `generateWithLLM()`: Main entry point for LLM-based generation
- `chunkIterator()`: Token-based chunking with progress tracking
- Progressive summarization across chunks

**Features:**
- Token counting with `js-tiktoken`
- Cost estimation and user confirmation
- Visual progress bars
- Chunk delay support for rate limiting
- Intermediate file persistence
- Mock mode for testing

**Integration:**
- Anthropic API client (`@anthropic-ai/sdk`)
- Streaming not yet implemented (uses synchronous calls)
- Error handling with detailed messages

### Insight Extraction (`insightExtractor.ts`)

**Purpose:** Parse markdown chunk files into ChunkInsight objects.

**Algorithm:**
1. Read markdown files from directory
2. Extract frontmatter (chunkId, sourceFile)
3. Parse bullet points, keywords from content
4. Calculate importance score (keyword count, bullet count)
5. Return structured insights array

**Key Features:**
- Markdown parsing with regex
- Keyword extraction (simple comma-split)
- Importance scoring heuristic
- Error handling for malformed files

### Clustering (`clustering.ts`)

**Algorithm:** Jaccard similarity-based clustering

**Steps:**
1. Compute Jaccard similarity for all insight pairs
2. Group insights above similarity threshold
3. Merge overlapping clusters
4. Generate cluster labels from common keywords
5. Return clusters with metadata

**Key Features:**
- Configurable similarity threshold (0-1)
- Keyword-based similarity (case-insensitive)
- Cluster merging for hierarchical grouping
- Representative point selection

### Aggregation (`aggregator.ts`)

**Purpose:** Generate master synthesis from clustered insights.

**Workflow:**
1. Cluster insights by similarity
2. Select representative excerpts
3. Build aggregation prompt with clusters
4. Invoke LLM for synthesis
5. Detect conflicts from LLM output
6. Preserve code examples
7. Generate hybrid markdown (summary + sources)

**Key Features:**
- Dynamic aggregation based on chunk count
- Conflict detection via LLM tagging
- Example preservation with context
- Source excerpt tracking
- Statistics collection

### AI Categorization (`aiCategorizer.ts`)

**Purpose:** Generate category definitions using LLM.

**Workflow:**
1. Build categorization prompt with insights
2. Optionally include aggregated summary
3. Invoke LLM for category generation
4. Parse category definitions from response
5. Validate and map to industry standards
6. Return CategoryDefinition array

**Key Features:**
- Synthesis-level parameter (1-10) controls depth
- Industry standard enforcement
- Min/max category constraints
- Related category linking
- Recommended glob patterns

### Rule Synthesis (`ruleSynthesizer.ts`)

**Purpose:** Generate individual rule files for each category.

**Workflow:**
1. For each category:
   - Collect insights belonging to category
   - Build synthesis prompt with category context
   - Invoke LLM to generate rule content
   - Write to `.rules.mdc` file with frontmatter
2. Generate category manifest

**Output Format:**
```markdown
---
id: <category-id>
title: <category-title>
group: <category-group>
---

# <Category Title>

<LLM-generated rule content>
```

### Charter Generation (`charterGenerator.ts`)

**Purpose:** Generate overarching project charter.

**Workflow:**
1. Build charter prompt context:
   - Aggregated summary markdown
   - Cluster highlights
   - Category directory listing
2. Invoke LLM for charter generation
3. Write to `overarching.rules.mdc`

**Key Features:**
- Configurable context inclusion
- Character limits for large summaries
- Cluster highlight selection

### Targeted Rule Generation (`targetedRuleGenerator.ts`)

**Purpose:** Generate or update rules based on user request.

**Complex Workflow:**
1. **Context Building:**
   - Match request against category profiles
   - Score and rank context segments:
     - Aggregated summaries
     - Clusters
     - Chunk insights
     - Categorized rules
     - Spec segments
     - Fresh repository scans
   - Apply token budgets and limits

2. **Existing Rule Analysis:**
   - Find similar existing rules
   - Score by keyword overlap and embedding similarity
   - Determine if update is appropriate

3. **Mode Selection:**
   - Create: Generate new rule
   - Update: Enhance existing rule

4. **Generation:**
   - Build prompt with selected context
   - Invoke LLM with appropriate instructions
   - Validate output format

5. **Critique (Optional):**
   - Run critique pass on generated content
   - Flag issues (info/warning/error)
   - Return critique summary

6. **Persistence:**
   - Write generated rule
   - Create metadata files
   - Update run manifest

**Key Features:**
- Token-aware context selection
- Category profile matching (keyword overlap)
- Embedding-based relevance (optional)
- Spec-driven generation
- Critique workflow
- Plan rendering for transparency
- Validation against existing rules

### Prompt Persistence (`promptPersistence.ts`)

**Purpose:** Persist prompted rule artifacts and update manifests.

**Functions:**
- `persistTargetedRuleArtifacts()`: Write all generation artifacts
- `updateRunManifestWithPromptedRule()`: Add to run manifest
- `validatePromptedRule()`: Validate rule content

**Artifacts:**
```
prompted/<timestamp>-<slug>/
  request.txt
  plan.json
  generated.rules.mdc or updated.rules.mdc
  critique.json (if enabled)
  metadata.json
```

### Run Management (`runId.ts`)

**Purpose:** Manage run lifecycle and manifests.

**Key Functions:**
- `generateRunId()`: Create timestamp-based run ID
- `prepareRunDirectories()`: Create run directory structure
- `writeRunManifest()`: Update runs.json
- `updateRunManifestEntry()`: Modify specific entry
- Run cleanup (keep N most recent)
- Latest symlink management

**Directory Structure:**
```
<output-dir>/
  <run-id>/
    aggregation/
    categorized/
    charter/
    prompted/
  manifests/
    runs.json
  latest -> <run-id>
```

### Installation System (`installer/*`)

**Components:**

**`runResolver.ts`:**
- Resolve run by ID or "latest"
- Validate approval status
- Load run manifest

**`artifactCollector.ts`:**
- Collect rule artifacts from run
- Apply filters (include, groups, charter/categories-only)
- Generate artifact metadata (ID, type, paths, hash)

**`installPlanner.ts`:**
- Compare source artifacts with target directory
- Determine actions (add/update/remove/noop)
- Generate install plan with reasons

**`backupManager.ts`:**
- Create timestamped backups
- Copy existing files before modification

**`fileApplier.ts`:**
- Execute install plan
- Copy files to target locations
- Delete stale files (if prune enabled)

### Spec Registry (`specs/specRegistry.ts`)

**Purpose:** Manage specification documents for targeted generation.

**Key Functions:**
- `registerSpec()`: Register new specification
- `parseSpecDocument()`: Parse JSON or Markdown
- `chunkDocument()`: Split into segments
- `extractGuidance()`: Generate category guidance
- `loadSpecContext()`: Load for prompt generation

**Spec Types:**
- `docsearch-json`: Structured JSON with hierarchy
- `markdown`: Raw markdown documents

**Guidance Extraction:**
- Maps spec content to category IDs
- Provides seed guidance (tone, style, sections)
- Supports cross-references and admonitions

---

## External Dependencies

### Anthropic API

**Usage:** Claude LLM for all generation tasks

**Models Supported:**
- `claude-opus-4-1-20250805` (default)
- `claude-sonnet-4-20250514`
- Any valid Anthropic model ID

**API Calls:**
- Generate command: 1 call per chunk
- Categorize: 1 call for categories + N calls for synthesis
- Aggregate: 1 call for synthesis
- Charter: 1 call
- Prompt: 1-2 calls (generation + optional critique)

**Cost Tracking:**
- Input tokens counted
- Cost estimation before processing
- Per-command cost reporting

**Error Handling:**
- Network errors caught and reported
- Rate limiting handled via delays
- Retries not implemented (user must re-run)

### Repomix

**Usage:** Repository packaging for generate command

**Integration:**
- CLI invocation via `execSync`
- Flag pass-through for user configuration
- Output file reading

**Supported Flags:**
- `--include`: Include patterns (brace expansion)
- `--ignore`: Ignore patterns
- `--exclude`: Exclude patterns
- All other repomix flags passed through

**Error Handling:**
- Graceful fallback to mock content if repomix fails
- Error messages displayed to user

### Tiktoken

**Usage:** Token counting for chunking

**Encoding:** `cl100k_base` (GPT-4 compatible)

**Features:**
- Accurate token counting
- Chunk size enforcement
- Cost estimation

### File System

**Operations:**
- Read: Markdown files, JSON manifests, spec documents
- Write: Rule files, manifests, artifacts
- Directory management: Create, clean up, symlinks

**Patterns:**
- Async/await throughout
- Error handling with try/catch
- UTF-8 encoding for all text files
- JSON pretty-printing with 2-space indent

---

## Configuration and Defaults

### Default Values

**LLM:**
- Provider: `claude-opus-4-1-20250805`
- Chunk size: `100000` tokens
- Chunk delay: `0` seconds
- Max aggregation tokens: `5000`

**Categorization:**
- Synthesis level: `8` (1-10)
- Min category size: `5` insights
- Cluster similarity: `0.3` (Jaccard)
- Aggregation threshold: `10` chunks
- Industry standards: `true`

**Output:**
- Cursor directory: `.cursor/rules`
- Runs directory: `rulefy_rules`
- Specs directory: `rulefy_specs`

**Run Management:**
- Keep runs: unlimited (unless specified)
- Update latest: `true`

### Environment Variables

**Required:**
- `ANTHROPIC_API_KEY`: Anthropic API key

**Optional:**
- `CHUNK_SIZE`: Override default chunk size

---

## File Formats

### .rules.mdc Files

**Structure:**
```markdown
---
id: <rule-id>
title: <rule-title>
group: <rule-group>
[additional frontmatter]
---

# Rule Title

<Markdown content with rules and guidance>
```

**Frontmatter Schema:**
- YAML format
- Required: `id`, `title`
- Optional: `group`, `description`, `keyConcepts`, `relatedCategories`, `recommendedGlobs`

### Manifest Files

**runs.json:**
```json
{
  "runs": [
    {
      "runId": "run-20251113-143022",
      "createdAt": "2025-11-13T14:30:22.000Z",
      "chunkCount": 15,
      "categoriesCount": 8,
      "reviewStatus": "pending",
      "outputDir": "run-20251113-143022",
      "aggregationEnabled": true,
      "options": { ... }
    }
  ]
}
```

**Category manifest.json:**
```json
{
  "generatedAt": "2025-11-13T14:35:00.000Z",
  "categories": [
    {
      "id": "category-id",
      "title": "Category Title",
      "description": "Category description",
      "group": "group-name",
      "keyConcepts": ["concept1", "concept2"],
      "relatedCategories": ["related-id"],
      "recommendedGlobs": ["*.ts"],
      "rulePath": "categorized/category-id.rules.mdc"
    }
  ]
}
```

---

## Error Handling Patterns

### Command-Level Errors

**Pattern:**
```typescript
try {
  await commandImplementation(args, options);
} catch (error) {
  if (error instanceof Error) {
    console.error('Error:', error.message);
  } else {
    console.error('Unknown error occurred');
  }
  process.exit(1);
}
```

### Service-Level Errors

**Pattern:**
```typescript
if (invalidCondition) {
  throw new Error('Descriptive error message');
}
```

**Error Types:**
- File not found
- Invalid input
- LLM API errors
- Validation failures

### User Feedback

**Success:** Green checkmarks and colored output
**Warnings:** Yellow text for non-fatal issues
**Errors:** Red text with detailed messages
**Progress:** Visual progress bars and timing info

---

## Compatibility Considerations for Go Migration

### Critical Compatibility Points

**1. Output Format:**
- `.rules.mdc` files must match exactly
- Frontmatter YAML structure preserved
- Markdown formatting identical

**2. Manifest Schema:**
- `runs.json` structure unchanged
- `manifest.json` for categories unchanged
- Timestamp format: ISO 8601
- JSON formatting: 2-space indent, sorted keys

**3. Directory Layout:**
```
<output-dir>/
  <run-id>/
    aggregation/
    categorized/
    charter/
    prompted/
  manifests/
  latest -> <run-id>
```

**4. CLI Flags:**
- All flag names preserved (kebab-case)
- All default values preserved
- Flag semantics identical

**5. Run ID Format:**
- Pattern: `run-YYYYMMDD-HHMMSS`
- Timezone: Local time
- Zero-padded

**6. Artifact Hashing:**
- SHA-256 for file hashing
- Hex encoding

### Breaking Change Risks

**High Risk:**
- LLM output variations (prompts must be identical)
- JSON field ordering (affects diffs)
- Timestamp precision (TypeScript uses milliseconds)
- Float formatting in JSON

**Medium Risk:**
- Error message wording
- Progress output formatting
- Log message formatting

**Low Risk:**
- Performance differences (faster is fine)
- Internal implementation details

---

## Testing Strategy for Migration

### Golden Test Approach

**Capture Baseline Outputs:**
1. Run all commands on sample repositories
2. Capture all output files:
   - `.rules.mdc` files
   - `manifest.json` files
   - `runs.json`
   - Aggregation artifacts

**Comparison Strategy:**
1. Exact match for JSON (after normalization)
2. Semantic match for Markdown (structure + content)
3. Approximate match for LLM outputs (allow minor variations)

### Test Repositories

**Small:** ~10 files, 1 chunk
**Medium:** ~100 files, 5-10 chunks
**Large:** ~500 files, 20+ chunks

### Test Scenarios

**Generate:**
- Local repository
- Remote repository (GitHub URL)
- With description flag
- With rule-type flag
- With repomix flags

**Categorize:**
- Small chunk set (no aggregation)
- Large chunk set (with aggregation)
- With charter
- Without charter

**Aggregate:**
- Various chunk counts
- Different similarity thresholds

**Charter:**
- Standalone generation
- With different context options

**Install:**
- Dry run
- Actual installation
- With filters
- With pruning

**Prompt:**
- Create new rule
- Update existing rule
- With spec
- With critique

**Review:**
- List runs
- Show summary
- Update status

---

## Performance Characteristics

### Current Performance

**Generate Command:**
- Time: ~30 seconds per chunk (LLM latency)
- Memory: Moderate (full repo content in memory)
- Disk: Minimal (writes output files)

**Categorize Command:**
- Time: ~5 minutes for 20 chunks
- Memory: High (all insights in memory)
- Disk: Moderate (writes many files)

**Prompt Command:**
- Time: ~10-30 seconds
- Memory: Moderate (context selection)
- Disk: Minimal

### Bottlenecks

**Primary:**
- LLM API latency (synchronous calls)
- Network I/O for API calls

**Secondary:**
- File I/O (many small files)
- JSON parsing/serialization
- Clustering algorithm (O(n²))

### Optimization Opportunities for Go

**Concurrency:**
- Parallel chunk processing (with rate limiting)
- Concurrent file I/O
- Streaming LLM responses

**Memory:**
- Streaming file processing
- Efficient string handling
- Pooled buffers

**Performance Targets:**
- 2-3x faster than TypeScript
- 50% lower memory usage
- Sub-second startup time

---

## Conclusion

The Rulify TypeScript codebase is well-structured and production-ready, with clear separation between commands, services, and data models. The architecture demonstrates:

- **Strengths:**
  - Clear command structure
  - Comprehensive error handling
  - Rich feature set with sophisticated workflows
  - Good user experience (progress, cost estimation, confirmations)
  - Flexible configuration

- **Migration Challenges:**
  - Complex targeted rule generation workflow
  - LLM output consistency
  - Manifest compatibility
  - Clustering algorithm porting

- **Opportunities in Go:**
  - Concurrent chunk processing
  - Streaming I/O
  - Better memory efficiency
  - Faster startup and execution
  - Static typing benefits

This analysis provides the foundation for implementing Phase 0 of the Go migration plan.
