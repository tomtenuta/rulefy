# Rulefy

[![npm version](https://img.shields.io/npm/v/rulefy.svg)](https://www.npmjs.com/package/rulefy)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
[![Node.js Version](https://img.shields.io/node/v/rulefy.svg)](https://nodejs.org/)

**Supercharge your Cursor AI with codebase-specific intelligence.** Rulefy transforms your GitHub repositories into custom rules that teach Cursor AI how your project works, resulting in more accurate code suggestions, better refactoring, and contextually aware assistance.

## Why Rulefy?

- ✅ **Instant Expertise**: Your AI assistant immediately understands your project conventions and architecture
- ✅ **Better Suggestions**: Get code completions that match your project's style and patterns
- ✅ **Fewer Hallucinations**: Rules constrain the AI to work within your codebase's patterns and dependencies
- ✅ **Zero Learning Curve**: One command to analyze your repo and generate optimized rules


## Features

- 🚀 Analyze GitHub repositories or local codebases with a single command
- 🧩 Intelligently extract project structure, conventions, and patterns
- 📚 Handles large codebases that exceed the token limit for LLMs
- 🤖 Generate tailored Cursor rules using Claude AI
- 📝 Create production-ready .rules.mdc files for immediate use
- 🧭 Produce a project-wide charter plus focused categorical rules in one run
- 🔧 Customize analysis with flexible configuration options
- ⚡ **Lightning fast**: Go-powered performance (32x faster, 7.6x more memory efficient)

## Performance

Rulefy v0.2.0 introduces native Go binaries for **32x faster execution**:

| Metric | TypeScript | Go | Improvement |
|--------|-----------|-----|-------------|
| Startup time | 674ms | 13ms | **52x faster** |
| Memory usage | 83 MB | 11 MB | **7.6x less** |
| Consistency | ±259ms | ±0.5ms | **74x more stable** |

**The Go binary is automatically downloaded and used transparently. No configuration required!**

Supported platforms: macOS (arm64/amd64), Linux (arm64/amd64), Windows (amd64)

See [PERFORMANCE_BENCHMARKS.md](PERFORMANCE_BENCHMARKS.md) for detailed benchmark results and analysis.

## Installation

```bash
# Install globally
npm install -g rulefy

# Or use with npx (no installation required)
npx rulefy
```

The Go binary will be automatically downloaded for your platform during installation.

### Manual Binary Installation

If auto-download fails, manually install the binary:

1. Download binary for your platform from [GitHub Releases](https://github.com/niklub/rulefy/releases)
2. Place in `~/.rulefy/bin/` or project `./bin/`
3. Make executable: `chmod +x ~/.rulefy/bin/rulefy-{platform}-{arch}`

Supported platforms: macOS (arm64/amd64), Linux (arm64/amd64), Windows (amd64)

See [docs/binary-installation.md](docs/binary-installation.md) for detailed installation instructions.

## Prerequisites

- Node.js 18 or higher
- ANTHROPIC_API_KEY environment variable set with your Anthropic API key

```bash
export ANTHROPIC_API_KEY='your-anthropic-api-key'
```

For spec-driven runs you can temporarily use the mock provider instead of setting a key:

```bash
node ./bin/rulefy.cjs prompt ... --provider mock
```

## Usage

The basic command structure is:

```bash
rulefy <repo-path>
```

Examples:

```bash
# Inside a repository
rulefy

# Using local repository path
rulefy ./my-local-project/subdir

# Using GitHub URL
rulefy --remote https://github.com/fastapi/fastapi

# Rulefy with specific description as an option
rulefy --description "guidelines for extending the component using the base interface"

# Specify Cursor AI rule type
rulefy --rule-type "agent" --description "coding standards for React components"
```

This will:
1. Fetch the repository content
2. Based on the content, generate rules for Cursor AI
3. Save the output to a `<repo-name>.rules.mdc` file

### Options

```
Options:
  --provider <provider>    LLM model to use (default: "claude-opus-4-1-20250805") (currently only claude models are supported)
  -o, --output <file>      Output file name (defaults to <repo-name>.rules.mdc)
  --guidelines <file>      Path to cursor rules guidelines file (default: "./cursorrules-guidelines.md")
  --description <text>     Description of what should be rulefied
  --rule-type <type>       Type of rule to generate (auto, manual, agent, always)
  --chunk-size <size>      Chunk size for processing (default: 100000 tokens)
  --chunk-delay <seconds>  Delay between chunks in seconds (default: 0, use 60 for rate-limited accounts)
  -h, --help               display help for command
```

`rulefy` supports [all options supported by `repomix`](https://github.com/yamadashy/repomix/tree/main?tab=readme-ov-file#-usage). For example, select specific files:

```bash
rulefy --include "src/**/*.ts" --compress
```

### Generate Categorized Rules from Existing Chunks

If you've already generated chunk summaries (for example, inside `my-project-output/`), you can produce a full suite of categorized rules using the new `categorize` command:

```bash
# Analyze existing chunks and produce multiple focused rule files
rulefy categorize my-project-output \
  --provider claude-opus-4-1-20250805 \
  --synthesis-level 8 \
  --min-category-size 4 \
  --max-categories 12 \
  --output categorized-rules
```

This command will:

1. Parse every `cursorrules_chunk_*.md` file in the target directory
2. Ask the LLM to discover natural categories that follow industry best practices
3. Synthesize a dedicated `.rules.mdc` file for each category
4. Automatically aggregate large chunk sets into a master summary before categorizing
5. Save the results, manifests, and aggregation artifacts under `categorized-rules/`
6. Generate a project-wide `charter/overarching.rules.mdc` that captures the high-level doctrine

#### Categorize Command Options

```
Options:
  --provider <provider>        LLM model to use for categorization (default: "claude-opus-4-1-20250805")
  --synthesis-level <level>    Depth of cross-chunk synthesis (1-10) (default: "8")
  --max-categories <num>       Maximum number of categories to generate
  --min-category-size <num>    Minimum number of insights per category (default: "5")
  --output <directory>         Directory to write categorized rules into
  --aggregation-threshold <num> Minimum chunks to trigger aggregation (default: "10")
  --max-aggregation-tokens <num> Maximum tokens for aggregated summary (default: "5000")
  --cluster-similarity <num>   Similarity threshold for clustering (0-1) (default: "0.3")
  --no-preserve-examples       Do not keep code examples during aggregation
  --no-detect-conflicts        Do not highlight conflicting guidance
  --summary-only               Categorize using aggregated summary only (skip raw excerpts)
  --run-id <value>             Custom identifier for this run (default: timestamp)
  --keep-runs <num>            Keep only the N most recent runs (older runs are pruned)
  --no-latest                  Do not update the symlink at <output>/latest
  --no-industry-standards      Disable industry standard category alignment hints
  --no-charter                Skip generating the overarching charter (generate later with rulefy charter)
```

### Generate or Refresh the Overarching Charter

Every categorization run now writes a top-level charter rule to `run-*/charter/overarching.rules.mdc`. This file captures cross-cutting guidance (project overview, tooling, release practices, security posture) without duplicating the category-specific rules. You can regenerate or tweak the charter at any time without rerunning categorization:

```bash
# Regenerate charter for the latest run
rulefy charter latest \
  --output autom8_rules_categorized

# Target a specific run and trim the aggregation context
rulefy charter run-2025-11-11T15-51-15-454Z \
  --output autom8_rules_categorized \
  --no-clusters \
  --max-summary-chars 2500
```

Charter command options:

```
Options:
  --output <directory>          Base directory containing the versioned runs (default: current working directory)
  --provider <provider>         LLM model for charter synthesis (default: "claude-opus-4-1-20250805")
  --max-summary-chars <num>     Maximum characters of aggregation markdown to include (default: 4000)
  --max-cluster-highlights <num> Maximum highlight lines per cluster (default: 5)
  --no-aggregated               Exclude the aggregated synthesis markdown from the prompt
  --no-clusters                 Exclude the cluster digest from the prompt
  --no-directory                Exclude the category directory listing from the prompt
```

### Aggregate-Only Workflow

If you want to review the synthesized summary before generating rules, run the aggregation step by itself:

```bash
rulefy aggregate autom8_env-output \
  --output autom8_rules_categorized \
  --aggregation-threshold 10 \
  --max-aggregation-tokens 6000 \
  --cluster-similarity 0.3 \
  --summary-only   # optional flag to skip raw excerpts
```

This produces a new run directory (with `summary.md`, `clusters.json`, etc.) so you can inspect or edit the aggregation artifacts. Later, invoke `rulefy categorize` with the same `--output` directory to generate the actual rules—each command creates its own run folder.

`summary.md` contains a synthesized overview followed by per-cluster sections with collapsible “Source Excerpts” that link back to the original chunk summaries. `clusters.json` mirrors that structure programmatically (including importance scores, flags for critical/conflicting items, and raw bullet points) so downstream tooling—or a reviewer—can drill into the raw context before committing to rule generation.

### Specification-Aware Targeted Prompts

Author rules directly from your product or documentation specs:

1. **Register a spec** (Markdown or docsearch JSON):
   ```bash
   rulefy specs register docs/atuin_docs.json \
     --id atuin-desktop \
     --title "Atuin Desktop Spec" \
     --description "Executable runbook guidance"
   ```
   The registry lives under `rulefy_specs/<spec-id>/` with a manifest and per-section segments.

2. **Generate a rule with spec context**:
   ```bash
   rulefy prompt \
     --request "Create Atuin runbook development rule" \
     --spec atuin-desktop \
     --spec-max-segments 6 \
     --auto-confirm
   ```
   Spec segments are fused into the prompt plan, merged with category seed guidance, and displayed in the plan preview.

3. **Automatic validation & critique** – Generated rules must mention the source spec, include required sections/keywords from spec metadata, and cite required cross references. The optional critique pass audits the rule for spec alignment before you apply it.

See [`docs/spec-prompts.md`](docs/spec-prompts.md) for metadata options and advanced usage.

### Complete Rule Generation Workflow

The categorization command automatically includes an aggregation pass once the number of chunks exceeds the configured threshold. The aggregation pass:

- Clusters related chunks to remove redundancy
- Synthesizes a master outline that captures cross-cutting themes
- Highlights conflicting guidance and critical patterns
- Persists artifacts under `<output>/aggregation/` (`summary.md`, `clusters.json`, `conflicts.md`, `examples.md`)

Recommended end-to-end flows:

```bash
# Small projects (<10 chunks): direct categorization
rulefy <repo> --chunk-size 30000
rulefy categorize <repo-output> --output rules/

# Medium projects (10-30 chunks): aggregation adds clarity
rulefy <repo> --chunk-size 20000
rulefy categorize <repo-output> --output rules/ \
  --aggregation-threshold 10

# Large projects (30+ chunks): full pipeline with clustering
rulefy <repo> --chunk-size 15000 --compress
rulefy categorize <repo-output> --output rules/ \
  --aggregation-threshold 10 \
  --cluster-similarity 0.35 \
  --max-aggregation-tokens 8000
```

Review the aggregation artifacts before shipping rules to ensure the synthesized summary matches project intent.

Each categorize run finishes by writing:

- `charter/overarching.rules.mdc` — the project-wide charter rule to pair with any task-specific rules
- `categorized/**` — the category-specific `.rules.mdc` files

Load the charter alongside the relevant category file in Cursor to give the AI both the global doctrine and the focused implementation guidance.

Every categorization run is stored under a versioned directory:

```
<output>/
  ├── run-2025-11-11T18-40-03Z/
  │   ├── aggregation/
  │   │   ├── summary.md
  │   │   ├── clusters.json
  │   │   ├── conflicts.md
  │   │   └── examples.md
  │   ├── charter/
  │   │   └── overarching.rules.mdc
  │   └── categorized/
  │       ├── core/...
  │       └── manifest.json
  ├── manifests/runs.json
  └── latest -> run-2025-11-11T18-40-03Z
```

Use `--keep-runs` to control retention and `--run-id` to stamp runs with meaningful names when needed.

### Reviewing Aggregation Runs

Before categorizing, you can review the synthesized output (and attach review notes) with:

```bash
# List available runs
rulefy review latest --output autom8_rules_categorized --list

# Print the latest aggregation summary to the console
rulefy review latest --output autom8_rules_categorized --show

# Attach a note and mark a run as approved
rulefy review run-2025-11-11T18-40-03Z --output autom8_rules_categorized \
  --note "Reviewed by Tom; ready for categorize" \
  --status approved
```

Each run's manifest entry records raw source counts, critical/conflict totals, review status, and notes so you can track sign-off history.

## Configuration

### Environment Variables

Control Rulefy's behavior with these environment variables:

- `RULEFY_USE_GO=true|false` - Force Go binary or TypeScript fallback (default: auto-detect)
- `RULEFY_USE_TYPESCRIPT=true` - Force TypeScript implementation (overrides USE_GO)
- `RULEFY_DEBUG=true` - Enable debug logging for troubleshooting
- `RULEFY_BINARY_PATH=/path` - Use custom binary location
- `RULEFY_SKIP_BINARY_DOWNLOAD=true` - Skip auto-download during installation
- `ANTHROPIC_API_KEY=your-key` - Anthropic API key (required)

Example:
```bash
# Force TypeScript implementation
export RULEFY_USE_TYPESCRIPT=true
rulefy generate ./my-project

# Use custom binary location
export RULEFY_BINARY_PATH=/usr/local/bin/rulefy
rulefy --version

# Enable debug mode
export RULEFY_DEBUG=true
rulefy generate ./my-project
```

### Troubleshooting

#### Binary Not Found

If you see "Go binary not found" errors:

1. Check binary installation: `ls ~/.rulefy/bin/`
2. Verify platform compatibility: `uname -m` (should be x86_64 or arm64)
3. Try manual installation (see Manual Binary Installation above)
4. Fall back to TypeScript: `export RULEFY_USE_TYPESCRIPT=true`

#### Performance Issues

If execution seems slow:

1. Verify Go binary is being used: `RULEFY_DEBUG=true rulefy --version`
2. Check for TypeScript fallback messages in debug output
3. Ensure binary has execute permissions: `chmod +x ~/.rulefy/bin/rulefy-*`

#### Compatibility Issues

If you encounter errors with the Go binary:

1. Temporarily use TypeScript: `export RULEFY_USE_TYPESCRIPT=true`
2. Report the issue at [GitHub Issues](https://github.com/niklub/rulefy/issues)
3. Include debug output: `RULEFY_DEBUG=true rulefy [command] 2>&1 | tee debug.log`

## Installing Rules in Cursor

After generating your rules file, you'll need to install it in Cursor:

1. Open Cursor editor
2. Go to Settings > AI > Rules
3. Click "Add Rules File" and select your generated `<filename>.rules.mdc` file
4. Restart Cursor to apply the new rules

For more detailed instructions, see the [official Cursor documentation](https://docs.cursor.com/context/rules-for-ai).

## Example Output

The generated `.rules.mdc` file will contain structured guidelines for Cursor AI when working with your codebase:

```markdown
# .cursorrules for my-project

## Project Overview
This project is a TypeScript application that...

## Coding Standards
- Follow TypeScript best practices with strict typing
- Use async/await for asynchronous operations
...

## File Structure Guidelines
- Place core logic in the `src/` directory
...
```

## Best Practices

### Minimize context length, cost and rate limits

If you encounter rate limits or high costs, try to minimize the context length using the following ways:

- Use `rulefy --compress` to compress the context length
- Use `rulefy --include` to include only the files you need with globs
- Use `rulefy --exclude` to exclude the files you don't need with globs
- Control the size of the chunk being processed by one go by using the `--chunk-size` option. (default is `--chunk-size 100000`)
- **For rate-limited accounts**: Use `--chunk-delay 60` to add a 60-second delay between chunks, preventing rate limit errors

#### Example for Rate-Limited Accounts

```bash
rulefy ./my-project \
  --provider claude-3-haiku-20240307 \
  --chunk-size 5000 \
  --chunk-delay 60 \
  --compress
```

This configuration will process your repository in smaller chunks with a 60-second delay between each chunk, ensuring you stay within rate limits.


## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.


## Acknowledgements

This project is inspired by and builds upon the work of:

- [repomix](https://github.com/yamadashy/repomix) - A tool for converting repositories into textual representations
- [awesome-cursorrules](https://github.com/PatrickJS/awesome-cursorrules) - A curated list of cursor rules for different projects and languages
- [cursor-custom-agents-rules-generator](https://github.com/bmadcode/cursor-custom-agents-rules-generator) - best practices for Cursor custom agents and rules generator

We're grateful to these projects for their contributions to the developer tooling ecosystem.

