# Rulify CLI Specification

**Generated:** 2025-11-13
**Version:** 0.1.4
**Purpose:** Complete specification of all CLI commands, flags, and behavior

---

## CLI Overview

Rulify provides 8 primary commands for generating, managing, and installing Cursor AI rules:

1. `rulefy` (generate) - Main rule generation from repositories
2. `rulefy categorize` - Generate categorized rule suites
3. `rulefy aggregate` - Create master synthesis documents
4. `rulefy charter` - Generate project-wide charters
5. `rulefy install` - Install rules into `.cursor/rules`
6. `rulefy prompt` - Targeted rule generation from prompts
7. `rulefy specs` - Manage specification registry
8. `rulefy review` - Review and approve runs

---

## Command 1: `rulefy` (Generate)

### Synopsis

```bash
rulefy [repo-path] [options]
```

### Description

Transform a GitHub repository into Cursor AI rules by ingesting the repository with repomix, chunking the content, and processing through an LLM.

### Arguments

| Argument | Type | Required | Default | Description |
|----------|------|----------|---------|-------------|
| `repo-path` | string | No | `.` | Path to repository (local path, GitHub URL, or owner/repo format) |

### Options

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--provider <provider>` | string | `claude-opus-4-1-20250805` | LLM model to use for generation |
| `--description <text>` | string | - | Description of what should be rulefied |
| `--rule-type <type>` | string | - | Type of rule to generate (auto, manual, agent, always) |
| `--chunk-size <size>` | number | `100000` | Chunk size for processing in tokens |
| `--chunk-delay <seconds>` | number | `0` | Delay between processing chunks (use 60 for rate-limited accounts) |

### Pass-Through Flags (Repomix)

All unknown flags are passed directly to repomix. Common examples:

| Flag | Type | Description |
|------|------|-------------|
| `--include <patterns>` | string[] | File patterns to include (supports multiple, combined with brace expansion) |
| `--ignore <patterns>` | string[] | File patterns to ignore (supports multiple) |
| `--exclude <patterns>` | string[] | File patterns to exclude (supports multiple) |
| `--output <path>` | string | Output file path for repomix |
| `--style <style>` | string | Output style (xml, markdown, plain) |
| `--remote <url>` | string | Remote repository URL |

### Behavior

1. Parses command-line arguments
2. Extracts repository name from path/URL
3. Creates output directory `<repo-name>-output`
4. Runs repomix to package repository
5. Reads cursor rules guidelines
6. Chunks content based on token count
7. Processes each chunk through LLM:
   - First chunk: Creates initial rules with analysis
   - Subsequent chunks: Updates rules with new insights
8. Displays cost estimate and requests confirmation
9. Shows progress bars and timing information
10. Saves intermediate outputs per chunk
11. Extracts final rules from `<cursorrules>` tags
12. Writes final output to `<repo-name>.rules.mdc`

### Output

- **Directory**: `<repo-name>-output/`
- **Files**:
  - `<repo-name>.rules.mdc` - Final rules file
  - `cursorrules_chunk_N_of_M.md` - Intermediate chunk outputs
  - `repomix-output` - Raw repomix output

### Examples

```bash
# Generate rules for current directory
rulefy

# Generate rules for local repository
rulefy /path/to/my-project

# Generate rules from GitHub URL
rulefy https://github.com/user/repo

# Generate rules with owner/repo format
rulefy user/repo

# Generate with specific provider and description
rulefy . --provider claude-sonnet-4-20250514 --description "Focus on testing patterns"

# Generate with custom chunk size and delay
rulefy . --chunk-size 50000 --chunk-delay 60

# Generate with repomix include patterns
rulefy . --include "*.ts" --include "*.tsx"

# Generate with repomix ignore patterns
rulefy . --ignore "node_modules" --ignore "dist"
```

### Exit Codes

- `0`: Success
- `1`: Error occurred

---

## Command 2: `rulefy categorize`

### Synopsis

```bash
rulefy categorize <chunks-dir> [options]
```

### Description

Generate a suite of categorized Cursor rules from existing chunk summaries, with optional aggregation and charter generation.

### Arguments

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `chunks-dir` | string | Yes | Directory containing chunk summary files |

### Options

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--provider <provider>` | string | `claude-opus-4-1-20250805` | LLM model for categorization |
| `--synthesis-level <level>` | number | `8` | Depth of cross-chunk synthesis (1-10) |
| `--max-categories <num>` | number | - | Maximum number of categories to generate |
| `--min-category-size <num>` | number | `5` | Minimum number of insights per category |
| `--output <directory>` | string | `<chunks-dir>-categorized` | Directory to write categorized rules |
| `--aggregation-threshold <num>` | number | `10` | Minimum chunks to trigger aggregation |
| `--max-aggregation-tokens <num>` | number | `5000` | Maximum tokens for aggregated summary |
| `--cluster-similarity <num>` | number | `0.3` | Similarity threshold for clustering (0-1) |
| `--no-preserve-examples` | boolean | - | Do not preserve code examples when aggregating |
| `--no-detect-conflicts` | boolean | - | Do not detect conflicting guidance during aggregation |
| `--summary-only` | boolean | - | Categorize using aggregated summary only (skip raw excerpts) |
| `--no-industry-standards` | boolean | - | Do not enforce industry standard category alignment |
| `--run-id <value>` | string | `run-<timestamp>` | Custom identifier for this run |
| `--keep-runs <num>` | number | - | Keep only the N most recent runs |
| `--no-latest` | boolean | - | Do not update the latest run symlink |
| `--no-charter` | boolean | - | Skip generating charter after categorization |

### Behavior

1. Validates chunks directory exists
2. Creates output directory structure
3. Generates run ID (timestamp-based or custom)
4. Prepares run directories (aggregation, categorized, charter, manifests)
5. Extracts insights from chunk files
6. Determines if aggregation is needed (chunk count >= threshold)
7. If aggregating:
   - Clusters insights by Jaccard similarity
   - Generates master synthesis via LLM
   - Detects conflicts and preserves examples
   - Writes aggregation artifacts
8. Categorizes insights using LLM
9. Synthesizes individual rule files for each category
10. Optionally generates overarching charter
11. Writes run manifest with metadata
12. Cleans up old runs if `--keep-runs` specified
13. Updates `latest` symlink unless `--no-latest`

### Output Structure

```
<output-dir>/
  <run-id>/
    aggregation/
      summary.md              # Aggregated synthesis markdown
      clusters.json           # Cluster metadata
      stats.json              # Statistics (total chunks, clusters, etc.)
      sources.json            # Source excerpts with importance scores
    categorized/
      <category-id>.rules.mdc # Individual category rules
      manifest.json           # Category manifest with metadata
    charter/
      overarching.rules.mdc   # Project-wide charter (if generated)
  manifests/
    runs.json                 # All runs metadata
  latest -> <run-id>          # Symlink to latest run
```

### Examples

```bash
# Categorize with defaults
rulefy categorize ./chunks

# Categorize with custom synthesis level
rulefy categorize ./chunks --synthesis-level 10

# Categorize with specific aggregation settings
rulefy categorize ./chunks --aggregation-threshold 5 --cluster-similarity 0.4

# Categorize without charter
rulefy categorize ./chunks --no-charter

# Categorize with custom run ID
rulefy categorize ./chunks --run-id my-run-001

# Categorize and keep only 5 most recent runs
rulefy categorize ./chunks --keep-runs 5

# Categorize without examples or conflict detection
rulefy categorize ./chunks --no-preserve-examples --no-detect-conflicts
```

### Exit Codes

- `0`: Success
- `1`: Error occurred (directory not found, LLM error, etc.)

---

## Command 3: `rulefy aggregate`

### Synopsis

```bash
rulefy aggregate <chunks-dir> [options]
```

### Description

Aggregate chunk summaries into a master synthesis document without categorization. Useful for reviewing synthesis before categorizing.

### Arguments

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `chunks-dir` | string | Yes | Directory containing chunk summary files |

### Options

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--provider <provider>` | string | `claude-opus-4-1-20250805` | LLM model for aggregation |
| `--aggregation-threshold <num>` | number | `10` | Minimum chunks to trigger aggregation |
| `--max-aggregation-tokens <num>` | number | `5000` | Maximum tokens for aggregated summary |
| `--cluster-similarity <num>` | number | `0.3` | Similarity threshold for clustering (0-1) |
| `--run-id <value>` | string | `run-<timestamp>` | Custom identifier for this run |
| `--keep-runs <num>` | number | - | Keep only the N most recent runs |
| `--no-latest` | boolean | - | Do not update the latest run symlink |
| `--no-preserve-examples` | boolean | - | Do not preserve code examples in artifacts |
| `--no-detect-conflicts` | boolean | - | Do not flag conflicts in summary |
| `--summary-only` | boolean | - | Generate summary without raw excerpts |
| `--output <directory>` | string | `<chunks-dir>-aggregated` | Directory to write aggregation artifacts |

### Behavior

1. Validates chunks directory
2. Creates run directory structure
3. Extracts insights from chunks
4. Warns if chunk count is below threshold (but proceeds anyway)
5. Clusters insights by similarity
6. Generates aggregated synthesis via LLM
7. Writes aggregation artifacts
8. Updates run manifest
9. Updates `latest` symlink

### Output Structure

```
<output-dir>/
  <run-id>/
    aggregation/
      summary.md
      clusters.json
      stats.json
      sources.json
  manifests/
    runs.json
  latest -> <run-id>
```

### Examples

```bash
# Basic aggregation
rulefy aggregate ./chunks

# Aggregate with custom similarity threshold
rulefy aggregate ./chunks --cluster-similarity 0.5

# Aggregate with summary only (no raw excerpts)
rulefy aggregate ./chunks --summary-only

# Aggregate with custom output directory
rulefy aggregate ./chunks --output ./my-aggregation
```

### Exit Codes

- `0`: Success
- `1`: Error occurred

---

## Command 4: `rulefy charter`

### Synopsis

```bash
rulefy charter [runId] [options]
```

### Description

Generate an overarching project charter rule for a recorded run. Can be run standalone or as part of the categorize workflow.

### Arguments

| Argument | Type | Required | Default | Description |
|----------|------|----------|---------|-------------|
| `runId` | string | No | `latest` | Run identifier or "latest" |

### Options

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--output <directory>` | string | `.` (cwd) | Base output directory containing run data |
| `--provider <provider>` | string | `claude-opus-4-1-20250805` | LLM model for charter generation |
| `--max-summary-chars <num>` | number | `4000` | Maximum characters from aggregation summary to include |
| `--max-cluster-highlights <num>` | number | `5` | Maximum highlights per cluster |
| `--no-aggregated` | boolean | - | Exclude aggregated synthesis markdown from prompt |
| `--no-clusters` | boolean | - | Exclude cluster digest from prompt |
| `--no-directory` | boolean | - | Exclude category directory listing |

### Behavior

1. Resolves run by ID or selects latest
2. Validates run directory exists
3. Loads aggregation artifacts (summary, clusters, stats)
4. Loads category summaries from manifest
5. Builds charter prompt context with requested components
6. Generates charter via LLM
7. Writes `overarching.rules.mdc` to charter directory
8. Updates run manifest with charter metadata

### Output

- **File**: `<run-id>/charter/overarching.rules.mdc`
- **Manifest Update**: `charterGenerated`, `charterPath`, `charterProvider`, `charterUpdatedAt`

### Examples

```bash
# Generate charter for latest run
rulefy charter

# Generate charter for specific run
rulefy charter run-20251113-143000

# Generate charter with custom output directory
rulefy charter --output ./my-runs

# Generate charter without aggregated summary
rulefy charter --no-aggregated

# Generate charter with only categories (no clusters or summary)
rulefy charter --no-aggregated --no-clusters
```

### Exit Codes

- `0`: Success
- `1`: Error occurred (run not found, missing artifacts, etc.)

---

## Command 5: `rulefy install`

### Synopsis

```bash
rulefy install [runId] [options]
```

### Description

Install approved rule artifacts into `.cursor/rules` directory.

### Arguments

| Argument | Type | Required | Default | Description |
|----------|------|----------|---------|-------------|
| `runId` | string | No | `latest` | Run identifier or "latest" |

### Options

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--cursor-dir <path>` | string | `.cursor/rules` | Target .cursor/rules directory |
| `--runs-dir <path>` | string | `rulefy_rules` | Directory containing run outputs |
| `--include <ids...>` | string[] | - | Rule IDs to include (comma separated or repeated) |
| `--groups <groups...>` | string[] | - | Rule groups to include (comma separated or repeated) |
| `--charter-only` | boolean | - | Install charter file only |
| `--categories-only` | boolean | - | Install category rules only |
| `--dry-run` | boolean | - | Preview install plan without writing files |
| `--backup` | boolean | - | Back up existing files before modifying |
| `--prune-stale` | boolean | - | Remove rules missing from the selected run |
| `--force` | boolean | - | Allow installing runs that are not approved |
| `--note <message>` | string | - | Attach a custom note to the run manifest |

### Behavior

1. Validates options (cannot use `--charter-only` with `--categories-only`)
2. Resolves cursor rules directory and runs directory
3. Resolves run selection (by ID or latest)
4. Checks approval status (unless `--force`)
5. Collects rule artifacts based on filters
6. Creates install plan:
   - Computes file hashes
   - Determines actions: add, update, remove, noop
7. Displays plan summary
8. If `--dry-run`, stops here
9. If `--backup`, creates timestamped backup
10. Applies install plan:
    - Copies new/updated files
    - Deletes stale files (if `--prune-stale`)
11. Appends note to run manifest
12. Updates `lastInstalledAt` timestamp

### Install Actions

| Action | Description | Reason |
|--------|-------------|--------|
| `add` | New file to be added | File doesn't exist in target |
| `update` | Existing file to be updated | Hash differs from source |
| `remove` | File to be deleted | Not in source (only with `--prune-stale`) |
| `noop` | No action needed | Hash matches source |

### Output Structure

```
.cursor/rules/
  <project-name>/
    overarching.rules.mdc        # Charter (if included)
    category-<id>.rules.mdc      # Category rules (if included)
```

### Examples

```bash
# Install latest approved run
rulefy install

# Install specific run
rulefy install run-20251113-143000

# Dry run to preview changes
rulefy install --dry-run

# Install with backup
rulefy install --backup

# Install only charter
rulefy install --charter-only

# Install only categories
rulefy install --categories-only

# Install specific categories by ID
rulefy install --include category-architecture,category-testing

# Install by group
rulefy install --groups core,advanced

# Install and prune stale rules
rulefy install --prune-stale

# Force install unapproved run
rulefy install --force

# Install with custom note
rulefy install --note "Deployed to production"

# Install to custom cursor directory
rulefy install --cursor-dir /custom/path/.cursor/rules
```

### Exit Codes

- `0`: Success
- `1`: Error occurred (run not approved, artifacts not found, etc.)

---

## Command 6: `rulefy prompt`

### Synopsis

```bash
rulefy prompt [request] [options]
```

### Description

Generate or update targeted Cursor rules from an interactive prompt using intelligent context selection.

### Arguments

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `request` | string | No* | Prompt text describing the rule needed (*required via argument or --request) |

### Options

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--request <text>` | string | - | Prompt text (alternative to positional argument) |
| `--run <id>` | string | `latest` | Target run identifier |
| `--output <directory>` | string | `rulefy_rules` | Directory containing run outputs |
| `--provider <provider>` | string | `claude-opus-4-1-20250805` | LLM provider to use |
| `--max-context-tokens <num>` | number | - | Maximum tokens for prompt context |
| `--max-output-tokens <num>` | number | - | Maximum tokens for model response |
| `--dry-run` | boolean | - | Preview context without invoking LLM |
| `--auto-confirm` | boolean | - | Skip confirmation prompts |
| `--force-new` | boolean | - | Always create new rule (don't update existing) |
| `--force-create` | boolean | - | Alias for --force-new |
| `--force-update` | boolean | - | Force update highest-confidence rule |
| `--include <globs...>` | string[] | - | Additional glob patterns for repo scan |
| `--exclude <globs...>` | string[] | - | Glob patterns to exclude during repo scan |
| `--no-embeddings` | boolean | - | Disable embedding-based relevance scoring |
| `--embedding-provider <provider>` | string | - | Override embedding provider identifier |
| `--plan-only` | boolean | - | Alias for --dry-run |
| `--with-plan` | boolean | - | Render plan before generation and require confirmation |
| `--enable-critique` | boolean | - | Run critique pass after generation |
| `--no-aggregated` | boolean | - | Omit aggregated summaries from context |
| `--no-categorized` | boolean | - | Omit categorized rules from context |
| `--no-chunk-summaries` | boolean | - | Omit raw chunk summaries from context |
| `--repo <path>` | string | - | Repository path override for scanning fresh context |
| `--include-existing-rule` | boolean | - | Include most relevant existing rule content in prompts |
| `--max-segments-per-type <num>` | number | - | Limit number of context segments per type |
| `--spec <id>` | string | - | Registered spec identifier to seed context |
| `--spec-dir <dir>` | string | - | Directory containing spec registry data |
| `--spec-max-segments <num>` | number | - | Maximum spec segments to include |

### Behavior

1. Validates request is provided (positional or via `--request`)
2. Validates conflicting flags (`--force-create` vs `--force-update`)
3. Resolves run by ID or latest
4. Builds category profiles from categorized rules
5. Matches request against profiles using keyword overlap
6. Selects context segments:
   - Aggregated summaries
   - Clusters
   - Chunk insights
   - Categorized rules
   - Spec segments (if `--spec`)
   - Fresh repository scan (if `--repo`)
7. Scores segments by relevance (keyword or embedding-based)
8. Applies token budgets and limits
9. Finds existing rules with similarity scoring
10. Determines mode: create or update
11. If `--with-plan` or `--dry-run`, renders plan
12. Generates prompt with selected context
13. Invokes LLM to generate rule
14. If `--enable-critique`, runs critique pass
15. Validates rule format
16. Persists artifacts and updates manifest

### Output Structure

```
<run-id>/
  prompted/
    <timestamp>-<slug>/
      request.txt              # User request
      plan.json                # Context selection plan
      generated.rules.mdc      # Generated rule (if create mode)
      updated.rules.mdc        # Updated rule (if update mode)
      critique.json            # Critique results (if enabled)
      metadata.json            # Generation metadata
```

### Context Selection Priority

1. Primary matched category (highest score)
2. Aggregated summary from matched category
3. Related clusters
4. Spec segments (if provided)
5. Existing rule content (if similar match found)
6. Additional categorized rules
7. Chunk insights
8. Fresh repository scan

### Examples

```bash
# Basic targeted rule generation
rulefy prompt "Create rules for React component testing"

# Generate with request flag
rulefy prompt --request "Database migration best practices"

# Dry run to preview context selection
rulefy prompt "API error handling" --dry-run

# Generate with plan rendering
rulefy prompt "Logging standards" --with-plan

# Force create new rule (don't update existing)
rulefy prompt "Security guidelines" --force-new

# Generate with spec-driven context
rulefy prompt "Follow our TypeScript style guide" --spec typescript-guide

# Generate with critique enabled
rulefy prompt "Testing patterns" --enable-critique

# Generate with custom token limits
rulefy prompt "Architecture decisions" --max-context-tokens 8000 --max-output-tokens 2000

# Generate excluding certain context types
rulefy prompt "Code review process" --no-chunk-summaries

# Generate with fresh repo scan
rulefy prompt "Update deployment rules" --repo /path/to/repo --include "*.yaml"

# Generate with auto-confirm
rulefy prompt "CI/CD pipeline" --auto-confirm

# Generate limiting segments per type
rulefy prompt "Performance optimization" --max-segments-per-type 3
```

### Exit Codes

- `0`: Success
- `1`: Error occurred (invalid request, run not found, LLM error, etc.)

---

## Command 7: `rulefy specs`

### Synopsis

```bash
rulefy specs <subcommand> [options]
```

### Subcommands

#### `rulefy specs register`

Register a specification document for targeted rule generation.

**Synopsis:**
```bash
rulefy specs register <specPath> [options]
```

**Arguments:**
| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `specPath` | string | Yes | Path to specification document (JSON or Markdown) |

**Options:**
| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--id <id>` | string | filename | Identifier for the spec |
| `--title <title>` | string | - | Human-readable title |
| `--description <text>` | string | - | Short description |
| `--tags <tags...>` | string[] | - | Tags (space or comma separated) |
| `--output <dir>` | string | `rulefy_specs` | Directory to store spec registry |
| `--doc-type <type>` | string | (inferred) | Document type (docsearch-json\|markdown) |
| `--metadata <pairs...>` | string[] | - | Additional metadata (key=value) |
| `--force` | boolean | - | Overwrite existing registration |

**Behavior:**
1. Validates spec path exists
2. Infers document type from extension (or uses `--doc-type`)
3. Parses spec document:
   - JSON: docsearch format with hierarchy
   - Markdown: plain markdown with headings
4. Chunks document into segments
5. Extracts metadata and structure
6. Generates guidance seeds for categories
7. Writes spec registry files
8. Returns manifest with spec metadata

**Output Structure:**
```
<output-dir>/
  <spec-id>/
    manifest.json               # Spec metadata
    segments/
      segment-0.json            # Document chunks
      segment-1.json
      ...
    guidance.json               # Category guidance mappings
```

**Examples:**
```bash
# Register Markdown spec
rulefy specs register ./docs/style-guide.md

# Register JSON spec with custom ID
rulefy specs register ./api-docs.json --id api-spec

# Register with title and description
rulefy specs register ./guide.md --title "Coding Guidelines" --description "Team coding standards"

# Register with tags
rulefy specs register ./best-practices.md --tags "typescript,testing,architecture"

# Register with custom output directory
rulefy specs register ./spec.md --output ./my-specs

# Register with metadata
rulefy specs register ./spec.md --metadata "version=1.0" --metadata "author=Team"

# Force overwrite existing spec
rulefy specs register ./spec.md --id my-spec --force
```

**Exit Codes:**
- `0`: Success
- `1`: Error occurred (file not found, parsing error, duplicate spec without --force)

---

## Command 8: `rulefy review`

### Synopsis

```bash
rulefy review [runId] [options]
```

### Description

Inspect aggregation results for a given run, list available runs, and update review status.

### Arguments

| Argument | Type | Required | Default | Description |
|----------|------|----------|---------|-------------|
| `runId` | string | No | `latest` | Run identifier or "latest" |

### Options

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--output <directory>` | string | `.` (cwd) | Base output directory containing run data |
| `--list` | boolean | - | List all available runs |
| `--show` | boolean | - | Print aggregated summary to stdout |
| `--note <text>` | string | - | Attach a review note to the run |
| `--status <status>` | string | - | Set review status (pending\|approved) |

### Behavior

1. Reads runs manifest
2. If `--list`:
   - Displays all runs with metadata
   - If no runId, exits here
3. Selects run by ID or latest
4. Displays run information (paths, stats)
5. If `--show`:
   - Reads aggregation summary
   - Prints to stdout
6. If `--note`:
   - Appends note with timestamp to manifest
7. If `--status`:
   - Updates review status
8. Writes updated manifest if changes made

### Output

Console output showing run details. No file artifacts created (only manifest updates).

### Display Format

**List View:**
```
Available runs:
- run-20251113-143000 | created 2025-11-13T14:30:00.000Z | chunks=15 | raw=120 | critical=5 | conflicts=2 | status=pending
- run-20251113-120000 | created 2025-11-13T12:00:00.000Z | chunks=8 | raw=64 | critical=3 | conflicts=0 | status=approved
```

**Review View:**
```
Reviewing run run-20251113-143000
Summary: rulefy_rules/run-20251113-143000/aggregation/summary.md
Clusters: rulefy_rules/run-20251113-143000/aggregation/clusters.json
```

### Examples

```bash
# List all runs
rulefy review --list

# Review latest run
rulefy review

# Review specific run
rulefy review run-20251113-143000

# Show aggregation summary
rulefy review --show

# Approve a run
rulefy review run-20251113-143000 --status approved

# Add review note
rulefy review run-20251113-143000 --note "Looks good, ready for install"

# Review and approve with note
rulefy review --status approved --note "Verified all categories"

# Review with custom output directory
rulefy review --output ./my-runs --list
```

### Exit Codes

- `0`: Success
- `1`: Error occurred (run not found, invalid status, etc.)

---

## Global Behavior

### Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `ANTHROPIC_API_KEY` | Yes | Anthropic API key for Claude |
| `CHUNK_SIZE` | No | Override default chunk size |

### Error Handling

All commands follow consistent error handling:

1. Validation errors: Clear message about what's wrong
2. File system errors: Path information included
3. LLM errors: API error details provided
4. User errors: Helpful suggestions for correction

### Exit Codes

- `0`: Success
- `1`: Error occurred

### Output Styling

- Success: Green text with checkmarks (✓, ✅)
- Warnings: Yellow text
- Errors: Red text
- Info: Cyan/blue text
- Progress: Progress bars with percentages
- Costs: Color-coded based on amount (green < $1, yellow < $5, red >= $5)

### Timestamps

All timestamps in ISO 8601 format with timezone:
```
2025-11-13T14:30:22.000Z
```

### Run ID Format

Pattern: `run-YYYYMMDD-HHMMSS`

Example: `run-20251113-143022`

### File Hashing

SHA-256 hash in hexadecimal format for file change detection.

---

## Migration Checklist

For Go migration, ensure:

- [ ] All flags supported with identical names
- [ ] All default values match
- [ ] Flag types correct (string, number, boolean, string[])
- [ ] Help text preserved
- [ ] Examples work identically
- [ ] Error messages similar
- [ ] Output formatting similar
- [ ] Exit codes consistent
- [ ] Environment variable support
- [ ] Pass-through flag handling (for repomix)
- [ ] Comma-separated and repeated flag values supported
- [ ] Boolean flag negation (`--no-*`) supported
- [ ] Positional argument parsing
- [ ] Subcommand routing

---

## Summary

This specification provides complete documentation of:

- 8 primary commands
- 100+ CLI flags
- Default values for all options
- Behavior descriptions
- Output specifications
- Usage examples
- Error handling patterns

This serves as the authoritative reference for implementing the Go CLI with full TypeScript compatibility.
