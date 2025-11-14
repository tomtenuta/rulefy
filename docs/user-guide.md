# Rulefy User Guide

## Table of Contents

1. [Introduction](#introduction)
2. [Installation](#installation)
3. [Quick Start](#quick-start)
4. [Core Concepts](#core-concepts)
5. [Commands Reference](#commands-reference)
6. [Workflows](#workflows)
7. [Configuration](#configuration)
8. [Best Practices](#best-practices)
9. [Troubleshooting](#troubleshooting)

---

## Introduction

### What is Rulefy?

Rulefy is an AI-powered tool that analyzes your codebase and generates intelligent Cursor AI rules. These rules teach Cursor AI about your project's patterns, conventions, and architecture, resulting in more accurate code suggestions and contextually aware assistance.

### Key Features

- **Deep Repository Analysis**: Intelligently chunks and analyzes your codebase
- **Semantic Clustering**: Groups similar insights to reduce redundancy
- **AI-Powered Categorization**: Automatically organizes rules into meaningful categories
- **Project Charter**: Generates high-level guidance for your entire project
- **Targeted Rule Generation**: Create specific rules from natural language requests
- **Specification-Driven Workflows**: Generate rules based on product specifications
- **Rule Effectiveness Review**: Assess and improve generated rules
- **Flexible Installation**: Multiple strategies for deploying rules to Cursor

### Architecture Overview

Rulefy follows a clean architecture with clear separation of concerns:

```
Repository Analysis (generate)
    ↓
Semantic Clustering (aggregate)
    ↓
AI Categorization (categorize)
    ↓
Charter Generation (charter)
    ↓
Rule Installation (install)
```

Each step can be run independently or as part of the full pipeline.

---

## Installation

### Prerequisites

- Go 1.21 or higher
- Anthropic API key (for Claude AI)
- Git (optional, for analyzing remote repositories)

### Install from Source

```bash
# Clone the repository
git clone https://github.com/niklub/rulefy
cd rulefy

# Build and install
go install ./cmd/rulefy
```

### Install Pre-built Binary

```bash
# Using go install (recommended)
go install github.com/niklub/rulefy/cmd/rulefy@latest

# Or download from releases
# Visit https://github.com/niklub/rulefy/releases
```

### Configuration

Set your Anthropic API key:

```bash
export ANTHROPIC_API_KEY="your-api-key-here"
```

For persistent configuration, add to your shell profile (`.bashrc`, `.zshrc`, etc.):

```bash
echo 'export ANTHROPIC_API_KEY="your-api-key-here"' >> ~/.zshrc
```

### Verify Installation

```bash
# Check version
rulefy version

# View available commands
rulefy --help
```

---

## Quick Start

### Basic Workflow

Generate rules for your project in three simple steps:

```bash
# 1. Navigate to your project
cd /path/to/your/project

# 2. Generate rules
rulefy generate

# 3. Install to Cursor
rulefy install --cursor-dir .cursor/rules
```

### Your First Rule Generation

Let's walk through a complete example:

```bash
# Step 1: Analyze repository
rulefy generate . --description "REST API service with PostgreSQL"

# Output:
# ✓ Repository packaged successfully
# ✓ Analyzing chunks (10 chunks, ~800K tokens)
# ✓ Clustering insights (127 insights → 8 clusters)
# ✓ Categorizing rules (8 categories)
# ✓ Generating charter
#
# Results saved to: rulefy_rules/run-2025-11-14T15-30-00-123Z

# Step 2: Review results
rulefy review

# Output:
# Run: run-2025-11-14T15-30-00-123Z
# Status: pending
# Categories: 8
# Charter: ✓
#
# Categories:
# 1. core-architecture
# 2. api-design
# 3. data-access
# 4. error-handling
# ...

# Step 3: Install rules
rulefy install --backup

# Output:
# ✓ Created backup: .cursor/rules.backup-2025-11-14T15-35-00
# ✓ Installed charter: overarching.rules.mdc
# ✓ Installed 8 category rules
#
# Rules are now active in Cursor!
```

### Common Patterns

**Small Project (< 50K lines)**

```bash
# Single command full pipeline
rulefy generate . --chunk-size 100000
```

**Medium Project (50K - 200K lines)**

```bash
# Generate with aggregation
rulefy generate . --chunk-size 50000 --aggregation-threshold 10
```

**Large Project (> 200K lines)**

```bash
# Generate with compression and custom chunking
rulefy generate . \
  --chunk-size 30000 \
  --cluster-similarity 0.35 \
  --max-aggregation-tokens 8000
```

---

## Core Concepts

### Runs

Every generation creates a **run** - a versioned directory containing all artifacts:

```
rulefy_rules/
  ├── run-2025-11-14T15-30-00-123Z/    # Timestamped run
  │   ├── aggregation/                  # Clustering results
  │   ├── charter/                      # Project charter
  │   ├── categorized/                  # Category rules
  │   └── manifest.json                 # Run metadata
  ├── latest → run-2025-11-14T15-30-00-123Z  # Symlink to latest
  └── manifests/
      └── runs.json                     # All runs index
```

**Key Points:**
- Runs are immutable once created
- `latest` symlink always points to most recent run
- Use `--run-id` to reference specific runs
- Use `--keep-runs` to manage retention

### Aggregation

**Aggregation** clusters similar insights to reduce redundancy:

- **Input**: Raw chunk insights (1-100+ chunks)
- **Process**: Semantic clustering using embeddings
- **Output**: Synthesized summary with cluster highlights
- **Artifacts**: `summary.md`, `clusters.json`, `conflicts.md`, `examples.md`

**When to Use:**
- Projects with 10+ chunks
- High redundancy in insights
- Before categorization for better results

**Configuration:**
```bash
--aggregation-threshold 10    # Min chunks to trigger
--cluster-similarity 0.3       # Clustering threshold (0.0-1.0)
--max-aggregation-tokens 5000  # Summary token limit
```

### Categorization

**Categorization** organizes insights into meaningful rule groups:

- **Input**: Aggregated summary or raw insights
- **Process**: AI-powered category discovery
- **Output**: One rule file per category
- **Categories**: Follow industry standards (e.g., architecture, testing, security)

**Synthesis Levels:**
- **1-3**: Basic categorization (3-5 categories)
- **4-6**: Balanced approach (6-8 categories)
- **7-10**: Deep categorization (8-12 categories)

**Configuration:**
```bash
--synthesis-level 8        # Depth of analysis
--max-categories 12        # Category limit
--min-category-size 5      # Min insights per category
```

### Charter

The **Charter** is a high-level project guidance rule:

- **Purpose**: Overarching principles and conventions
- **Content**: Project overview, tooling, practices, security
- **Usage**: Load alongside category-specific rules
- **File**: `charter/overarching.rules.mdc`

### Specifications

**Specifications** provide external guidance for rule generation:

- **Purpose**: Incorporate product docs, API specs, runbooks
- **Format**: Markdown or JSON (docsearch format)
- **Usage**: Target rules to specific requirements
- **Management**: `rulefy specs` subcommands

---

## Commands Reference

### `generate`

Analyze repository and generate complete rule suite.

**Synopsis:**
```bash
rulefy generate [path] [flags]
```

**Description:**

Full pipeline: repository packaging → analysis → aggregation → categorization → synthesis → charter generation.

**Flags:**

**LLM Provider:**
- `--provider <model>` - LLM model (default: `claude-opus-4-1-20250805`)

**Chunking:**
- `--chunk-size <tokens>` - Max chunk size (default: 100000)
- `--chunk-delay <ms>` - Delay between chunks for rate limiting
- `--no-chunks` - Skip chunking (use full file)

**Aggregation:**
- `--aggregation-threshold <num>` - Min similarity (default: 0.3)
- `--max-aggregation-tokens <tokens>` - Max tokens for summary (default: 5000)
- `--cluster-similarity <num>` - Clustering threshold (default: 0.3)
- `--no-preserve-examples` - Don't keep code examples
- `--no-detect-conflicts` - Skip conflict detection

**Categorization:**
- `--synthesis-level <num>` - Synthesis depth 1-10 (default: 8)
- `--max-categories <num>` - Category limit (default: 12)
- `--min-category-size <num>` - Min insights per category (default: 5)

**Repository:**
- `--description <text>` - Project description for context
- `--rule-type <type>` - Generated rule type (default: "eslint-like")
- `--remote <url>` - Analyze remote repository
- `--include <pattern>` - Include file patterns (glob)
- `--exclude <pattern>` - Exclude file patterns (glob)

**Output:**
- `--output <dir>` - Output directory (default: "rulefy_rules")
- `--summary-only` - Generate summary only, skip categorization
- `--no-charter` - Skip charter generation
- `--dry-run` - Preview operations without executing

**Run Management:**
- `--keep-runs` - Keep temporary run directories
- `--no-latest` - Don't create 'latest' symlink

**Examples:**

```bash
# Basic generation
rulefy generate

# Generate for specific directory with description
rulefy generate ./backend --description "Go REST API with PostgreSQL"

# Generate from remote repository
rulefy generate --remote https://github.com/user/repo

# Generate with custom chunking
rulefy generate --chunk-size 50000 --chunk-delay 1000

# Include only specific files
rulefy generate --include "**/*.go" --include "**/*.sql"

# Exclude test files
rulefy generate --exclude "**/*_test.go" --exclude "**/testdata/**"

# High-quality analysis for large project
rulefy generate . \
  --chunk-size 30000 \
  --cluster-similarity 0.35 \
  --synthesis-level 10 \
  --max-categories 15

# Quick summary without full categorization
rulefy generate --summary-only
```

**Troubleshooting:**

| Issue | Solution |
|-------|----------|
| Rate limiting | Use `--chunk-delay 1000` or higher |
| Out of memory | Reduce `--chunk-size` to 50000 or less |
| Too many categories | Lower `--synthesis-level` or `--max-categories` |
| Missing insights | Increase `--aggregation-threshold` |

---

### `aggregate`

Perform clustering and aggregation without AI categorization.

**Synopsis:**
```bash
rulefy aggregate [path] [flags]
```

**Description:**

Clusters similar insights semantically and generates aggregation summary. No LLM calls for categorization.

**When to Use:**
- Review aggregation before committing to categorization
- Cost-conscious workflows (aggregation is cheap)
- Iterating on clustering parameters

**Flags:**

- `--run-id <id>` - Run ID to aggregate (default: latest)
- `--aggregation-threshold <num>` - Clustering threshold (default: 0.3)
- `--max-aggregation-tokens <tokens>` - Max summary tokens (default: 5000)
- `--cluster-similarity <num>` - Clustering threshold (default: 0.3)
- `--summary-only` - Generate summary only
- `--no-preserve-examples` - Don't preserve code examples
- `--no-detect-conflicts` - Skip conflict detection
- `--keep-runs` - Keep temporary directories
- `--no-latest` - Don't update 'latest' symlink

**Examples:**

```bash
# Aggregate latest run
rulefy aggregate

# Aggregate specific run
rulefy aggregate --run-id run-2025-11-14T15-30-00-123Z

# Aggressive clustering
rulefy aggregate --cluster-similarity 0.5

# Detailed summary
rulefy aggregate --max-aggregation-tokens 10000

# Review aggregation artifacts
rulefy aggregate
cat rulefy_rules/latest/aggregation/summary.md
```

**Output Artifacts:**

- `summary.md` - Synthesized overview with cluster sections
- `clusters.json` - Programmatic cluster data
- `conflicts.md` - Conflicting guidance highlights
- `examples.md` - Preserved code examples

---

### `categorize`

Categorize insights and synthesize rules using AI.

**Synopsis:**
```bash
rulefy categorize [path] [flags]
```

**Description:**

Multi-stage workflow: aggregation (if needed) → categorization → synthesis → charter generation.

Takes existing insights and uses AI to categorize them into meaningful groups, then synthesizes Cursor rules for each category.

**When to Use:**
- After reviewing aggregation results
- To regenerate categories with different parameters
- To update rules after code changes

**Flags:**

**LLM Provider:**
- `--provider <model>` - LLM model (default: `claude-opus-4-1-20250805`)

**Run Selection:**
- `--run-id <id>` - Run ID to categorize (default: latest)

**Categorization:**
- `--synthesis-level <num>` - Depth of analysis 1-10 (default: 8)
- `--max-categories <num>` - Maximum categories (default: 12)
- `--min-category-size <num>` - Min insights per category (default: 5)
- `--no-industry-standards` - Disable industry standards guidance

**Aggregation (if needed):**
- `--aggregation-threshold <num>` - Trigger threshold (default: 0.3)
- `--cluster-similarity <num>` - Clustering threshold (default: 0.3)
- `--max-aggregation-tokens <tokens>` - Max tokens (default: 5000)
- `--no-preserve-examples` - Don't preserve code examples
- `--no-detect-conflicts` - Skip conflict detection

**Output:**
- `--summary-only` - Only generate aggregation summary
- `--no-charter` - Skip charter generation

**Run Management:**
- `--keep-runs` - Keep temporary directories
- `--no-latest` - Don't update 'latest' symlink

**Examples:**

```bash
# Categorize latest run
rulefy categorize

# Categorize specific run
rulefy categorize --run-id run-2025-11-14T15-30-00-123Z

# Deep categorization
rulefy categorize --synthesis-level 10 --max-categories 15

# Focused categories
rulefy categorize --synthesis-level 5 --max-categories 6

# Custom aggregation + categorization
rulefy categorize \
  --aggregation-threshold 0.4 \
  --cluster-similarity 0.35 \
  --synthesis-level 8
```

**Understanding Categories:**

Categories follow industry best practices:

- **Core Architecture**: Design patterns, project structure
- **API Design**: REST/GraphQL conventions, versioning
- **Data Access**: Database patterns, ORM usage
- **Error Handling**: Exception patterns, logging
- **Testing**: Test structure, mocking, coverage
- **Security**: Authentication, authorization, validation
- **Performance**: Optimization, caching, profiling
- **Documentation**: Code comments, API docs

---

### `charter`

Generate or regenerate project charter rule.

**Synopsis:**
```bash
rulefy charter [flags]
```

**Description:**

Generates a high-level project charter rule from aggregation artifacts and category manifests. The charter provides overarching guidance without duplicating category-specific details.

**When to Use:**
- Regenerate charter with different parameters
- Update charter after significant codebase changes
- Generate charter after manual category edits

**Flags:**

- `--provider <model>` - LLM model (default: `claude-opus-4-1-20250805`)
- `--run-id <id>` - Run ID (default: latest)
- `--max-summary-chars <num>` - Max characters from summary (default: 4000)
- `--max-cluster-highlights <num>` - Max highlights per cluster (default: 5)
- `--no-aggregated` - Don't include aggregation summary
- `--no-clusters` - Don't include cluster details
- `--no-directory` - Don't include directory structure

**Examples:**

```bash
# Regenerate charter for latest run
rulefy charter

# Charter for specific run
rulefy charter --run-id run-2025-11-14T15-30-00-123Z

# Concise charter
rulefy charter --max-summary-chars 2000 --max-cluster-highlights 3

# Charter from categories only (skip aggregation)
rulefy charter --no-aggregated --no-clusters
```

**Charter Content:**

A typical charter includes:

1. **Project Overview**: High-level description and goals
2. **Architecture Philosophy**: Key architectural decisions
3. **Technology Stack**: Core technologies and why
4. **Development Practices**: Workflows, conventions
5. **Quality Standards**: Testing, code review, CI/CD
6. **Security Posture**: Security principles and requirements

---

### `install`

Install generated rules to Cursor.

**Synopsis:**
```bash
rulefy install [flags]
```

**Description:**

Deploys rule artifacts from a run to the Cursor rules directory. Supports filtering, backup, and multiple installation strategies.

**When to Use:**
- After generating and reviewing rules
- To update installed rules after regeneration
- To install subset of categories

**Flags:**

**Directories:**
- `--cursor-dir <path>` - Cursor rules directory (default: ".cursor/rules")
- `--runs-dir <path>` - Rulefy runs directory (default: "rulefy_rules")

**Run Selection:**
- `--run-id <id>` - Run ID to install (default: latest)

**Filtering:**
- `--include <pattern>` - Include categories matching patterns
- `--groups <group>` - Include specific category groups
- `--charter-only` - Install only charter rule
- `--categories-only` - Install only category rules

**Safety:**
- `--dry-run` - Preview without making changes
- `--backup` - Create backup before installing
- `--prune-stale` - Remove stale rules not in current run
- `--force` - Force install even if run not approved

**Metadata:**
- `--note <text>` - Attach note to installation

**Examples:**

```bash
# Basic installation
rulefy install

# Install with backup
rulefy install --backup

# Install to custom directory
rulefy install --cursor-dir ~/projects/myapp/.cursor/rules

# Install specific categories
rulefy install --include "core-*" --include "api-*"

# Install only charter
rulefy install --charter-only

# Preview installation
rulefy install --dry-run

# Clean install (remove stale rules)
rulefy install --backup --prune-stale

# Install with note
rulefy install --note "Production-ready rules v2.1"
```

**Installation Strategies:**

1. **Merge (Default)**: Add new rules, preserve existing
2. **Replace with Backup**: Backup old, install new
3. **Selective**: Install only specific categories
4. **Clean**: Remove stale, install fresh

**Verifying Installation:**

After installing, verify in Cursor:

1. Open Cursor Settings
2. Navigate to AI > Rules
3. Check that rules are loaded
4. Restart Cursor if needed

---

### `prompt`

Generate targeted rule from natural language request.

**Synopsis:**
```bash
rulefy prompt <request> [flags]
```

**Description:**

Generates a specific Cursor rule based on natural language request, using relevant context from aggregations, categories, and specifications.

**When to Use:**
- Create new rule for specific requirement
- Update existing rule with improvements
- Generate rule from product spec
- Iterate on rule with feedback

**Flags:**

**LLM Provider:**
- `--provider <model>` - LLM model (default: `claude-opus-4-1-20250805`)

**Run and Output:**
- `--run <id>` - Run ID for context (default: latest)
- `--output <dir>` - Output directory (default: run prompted dir)

**Token Budgets:**
- `--max-context-tokens <num>` - Max context tokens (default: 50000)
- `--max-output-tokens <num>` - Max output tokens (default: 4096)

**Behavior:**
- `--dry-run` - Preview without generating
- `--auto-confirm` - Auto-confirm generation (default: true)
- `--force-new` - Force creating new rule
- `--force-create` - Force create mode
- `--force-update` - Force update mode

**Filtering:**
- `--include <pattern>` - Include categories matching patterns
- `--exclude <pattern>` - Exclude categories matching patterns

**Planning:**
- `--plan-only` - Show plan without generating
- `--with-plan` - Show plan before generating

**Critique:**
- `--enable-critique` - Run critique after generation

**Context Sources:**
- `--no-aggregated` - Don't use aggregated context
- `--no-categorized` - Don't use categorized context
- `--no-chunk-summaries` - Don't use chunk summaries

**Repository Context:**
- `--repo <path>` - Repository path for context
- `--include-existing-rule` - Include existing rule for updates

**Segments:**
- `--max-segments-per-type <num>` - Max segments per context type (default: 3)

**Spec Integration:**
- `--spec <id>` - Spec IDs to include
- `--spec-dir <path>` - Specs directory (default: "rulefy_specs")
- `--spec-max-segments <num>` - Max spec segments (default: 2)

**Examples:**

```bash
# Basic targeted rule
rulefy prompt "Add error handling for database operations"

# Rule with spec guidance
rulefy prompt "Implement REST API endpoints" --spec api-spec

# Update existing rule
rulefy prompt "Improve authentication rule" --include-existing-rule

# Rule with critique
rulefy prompt "Add logging to service layer" --enable-critique

# Preview plan
rulefy prompt "Add input validation" --plan-only

# Focused context
rulefy prompt "Add retry logic" \
  --include "error-*" \
  --include "resilience-*"

# From specific run
rulefy prompt "Optimize database queries" \
  --run run-2025-11-14T15-30-00-123Z

# With multiple specs
rulefy prompt "Create user management API" \
  --spec api-design \
  --spec security \
  --spec-max-segments 3
```

**Context Assembly:**

The prompt command builds context from:

1. **Aggregation Summary**: High-level patterns
2. **Category Rules**: Relevant category guidance
3. **Specifications**: External requirements
4. **Existing Rules**: For updates

Context is assembled intelligently based on relevance to your request.

---

### `specs`

Manage specification manifests.

**Synopsis:**
```bash
rulefy specs <subcommand> [flags]
```

**Description:**

Create, manage, and validate specification manifests that provide guidance for rule generation.

**Subcommands:**
- `init` - Initialize specification manifest
- `add` - Add specification segment
- `list` - List all segments
- `show` - Show specific segment
- `validate` - Validate manifest

---

#### `specs init`

Initialize new specification manifest.

**Synopsis:**
```bash
rulefy specs init [flags]
```

**Flags:**
- `--force` - Overwrite existing manifest

**Examples:**

```bash
# Initialize manifest
rulefy specs init

# Force overwrite
rulefy specs init --force
```

---

#### `specs add`

Add specification segment.

**Synopsis:**
```bash
rulefy specs add [flags]
```

**Flags:**
- `--id <string>` - Segment ID (required)
- `--title <string>` - Segment title (required)
- `--description <text>` - Segment content
- `--file <path>` - Read content from file
- `--tags <tag,...>` - Tags for categorization
- `--force` - Overwrite existing segment

**Examples:**

```bash
# Add from inline content
rulefy specs add \
  --id coding-style \
  --title "Coding Style" \
  --description "Use camelCase for variables"

# Add from file
rulefy specs add \
  --id api-design \
  --title "API Design Guidelines" \
  --file docs/api-spec.md \
  --tags api,rest,http

# Add with multiple tags
rulefy specs add \
  --id security \
  --title "Security Requirements" \
  --file docs/security.md \
  --tags security,auth,validation
```

---

#### `specs list`

List all specification segments.

**Synopsis:**
```bash
rulefy specs list [flags]
```

**Flags:**
- `--tags <tag,...>` - Filter by tags

**Examples:**

```bash
# List all segments
rulefy specs list

# Filter by tag
rulefy specs list --tags api

# Filter by multiple tags
rulefy specs list --tags api,security
```

---

#### `specs show`

Show specific segment details.

**Synopsis:**
```bash
rulefy specs show [flags]
```

**Flags:**
- `--id <string>` - Segment ID (required)

**Examples:**

```bash
# Show segment
rulefy specs show --id coding-style

# Show and pipe to pager
rulefy specs show --id api-design | less
```

---

#### `specs validate`

Validate specification manifest.

**Synopsis:**
```bash
rulefy specs validate [flags]
```

**Examples:**

```bash
# Validate manifest
rulefy specs validate
```

---

### `review`

Review rule effectiveness.

**Synopsis:**
```bash
rulefy review [flags]
```

**Description:**

Evaluates generated rules using AI critique to assess clarity, specificity, actionability, and overall quality.

**When to Use:**
- Before installing rules to production
- After manual edits to rules
- Periodic quality checks
- Gathering improvement suggestions

**Flags:**

**Actions:**
- `--list` - List all runs
- `--show <run-id>` - Show run details
- `--note <text>` - Review note filter
- `--status <status>` - Review status filter

**Run Selection:**
- `--run-id <id>` - Run ID to review (default: latest)

**Output:**
- `--output <file>` - Save report (.json or .md)

**Examples:**

```bash
# Review latest run
rulefy review

# Review specific run
rulefy review --run-id run-2025-11-14T15-30-00-123Z

# List all runs
rulefy review --list

# Show run details
rulefy review --show run-2025-11-14T15-30-00-123Z

# Save report
rulefy review --output review-report.json

# Filter by status
rulefy review --list --status approved

# Add review note
rulefy review --note "Production-ready, approved by team"
```

**Review Metrics:**

The review assesses:

1. **Clarity**: Are rules easy to understand?
2. **Specificity**: Are rules concrete and actionable?
3. **Actionability**: Can developers act on the guidance?
4. **Completeness**: Do rules cover essential aspects?
5. **Consistency**: Do rules align with each other?
6. **Quality Score**: Overall 0-100 rating

**Understanding Scores:**

- **90-100**: Excellent - Production ready
- **75-89**: Good - Minor improvements recommended
- **60-74**: Fair - Moderate improvements needed
- **< 60**: Poor - Significant rework required

---

## Workflows

### End-to-End: Repository → Installed Rules

Complete workflow from codebase analysis to installed rules:

```bash
# 1. Generate analysis
cd /path/to/your/project
rulefy generate . --description "E-commerce REST API"

# Output:
# ✓ Analysis complete (12 chunks, 8 clusters)
# ✓ 8 categories generated
# ✓ Charter created
# Results: rulefy_rules/latest

# 2. Review aggregation
cat rulefy_rules/latest/aggregation/summary.md

# Look for:
# - Key patterns identified
# - Critical issues flagged
# - Conflicting guidance
# - Example preservation

# 3. Review categories
ls rulefy_rules/latest/categorized/

# Expected output:
# core-architecture/
# api-design/
# data-access/
# error-handling/
# testing/
# security/
# performance/
# documentation/

# 4. Review quality
rulefy review

# Output:
# Category: core-architecture
#   Clarity: 92/100
#   Specificity: 88/100
#   Actionability: 90/100
#   Overall: 90/100
# ...
# Overall Score: 87/100 - Good

# 5. Install to Cursor
rulefy install --backup --cursor-dir .cursor/rules

# Output:
# ✓ Backup created
# ✓ Charter installed
# ✓ 8 categories installed
#
# Rules are active in Cursor!

# 6. Verify in Cursor
# Open Cursor > Settings > AI > Rules
# Confirm rules are loaded
# Restart Cursor if needed

# 7. Test with AI
# Try Cursor AI with your new rules
# Observe improved suggestions
```

---

### Custom Rule Generation

Generate specific rules using specifications:

```bash
# 1. Create specification
mkdir -p docs/specs
cat > docs/specs/api-design.md <<EOF
# API Design Guidelines

## REST Endpoints

### Naming Conventions
- Use plural nouns: /users, /orders
- Use kebab-case: /user-profiles
- Version in path: /v1/users

### HTTP Methods
- GET: Retrieve resource(s)
- POST: Create resource
- PUT: Update entire resource
- PATCH: Partial update
- DELETE: Remove resource

### Response Format
- Always return JSON
- Use consistent error structure
- Include metadata in envelope
EOF

# 2. Register specification
rulefy specs add \
  --id api-design \
  --title "API Design Guidelines" \
  --file docs/specs/api-design.md \
  --tags api,rest,design

# 3. Generate targeted rule
rulefy prompt "Create comprehensive REST API design rules" \
  --spec api-design \
  --spec-max-segments 5

# Output:
# ✓ Context assembled (3 segments from api-design)
# ✓ Plan generated
# ✓ Rule created: rulefy_rules/latest/prompted/rest-api-design.rules.mdc

# 4. Review generated rule
cat rulefy_rules/latest/prompted/rest-api-design.rules.mdc

# 5. Install targeted rule
cp rulefy_rules/latest/prompted/rest-api-design.rules.mdc \
   .cursor/rules/rest-api-design.rules.mdc
```

---

### Quality Improvement

Iterative improvement workflow:

```bash
# 1. Initial generation
rulefy generate .

# 2. Review effectiveness
rulefy review --output initial-review.json

# Output:
# Overall Score: 72/100 - Fair
#
# Issues:
# - Low specificity in error-handling (65/100)
# - Vague guidance in security (68/100)
# - Missing examples in testing (70/100)

# 3. Analyze issues
cat initial-review.json | jq '.categories[] | select(.overall_score < 75)'

# 4. Regenerate with improved parameters
rulefy categorize \
  --synthesis-level 9 \
  --max-categories 10 \
  --aggregation-threshold 0.4

# 5. Review improvement
rulefy review --output improved-review.json

# Output:
# Overall Score: 86/100 - Good
#
# Improvements:
# - Error-handling: 65 → 85
# - Security: 68 → 88
# - Testing: 70 → 83

# 6. Target remaining issues
rulefy prompt "Improve error handling with concrete examples" \
  --include "error-*" \
  --enable-critique

# 7. Update and install
rulefy install --backup
```

---

### Incremental Updates

Update rules as codebase evolves:

```bash
# Initial setup (month 1)
rulefy generate . --description "New project"
rulefy install --backup

# After major feature (month 2)
rulefy generate . \
  --description "Added authentication and API versioning"
rulefy review --list  # Compare with previous
rulefy install --backup --note "Added auth patterns"

# After refactoring (month 3)
rulefy generate . \
  --description "Refactored to microservices"
rulefy review
rulefy install --prune-stale --backup

# Periodic review (quarterly)
rulefy review --list
rulefy review --run-id <latest>
# Assess if rules still match codebase
# Regenerate if significant drift
```

---

## Configuration

### Configuration File

Rulefy uses a configuration file at `~/.rulefy/config.yaml`:

```yaml
# Default LLM provider
provider: claude-opus-4-1-20250805

# Output directory
output_dir: rulefy_rules

# Chunking settings
chunk_size: 100000
chunk_delay: 0

# Aggregation settings
aggregation_threshold: 0.3
cluster_similarity: 0.3
max_aggregation_tokens: 5000

# Categorization settings
synthesis_level: 8
max_categories: 12
min_category_size: 5

# Installation settings
cursor_dir: .cursor/rules
backup_on_install: true

# Run management
keep_runs: true
max_runs: 10
```

### Environment Variables

Override configuration with environment variables:

```bash
# API Keys
export ANTHROPIC_API_KEY="your-api-key"

# Output
export RULEFY_OUTPUT_DIR="custom-output"

# LLM Provider
export RULEFY_PROVIDER="claude-opus-4-1-20250805"

# Chunking
export RULEFY_CHUNK_SIZE="50000"
export RULEFY_CHUNK_DELAY="1000"

# Logging
export RULEFY_LOG_LEVEL="debug"
```

### Precedence

Configuration precedence (highest to lowest):

1. Command-line flags
2. Environment variables
3. Configuration file
4. Built-in defaults

### Creating Custom Profiles

Create profiles for different project types:

```bash
# Small projects
cat > ~/.rulefy/profiles/small.yaml <<EOF
chunk_size: 150000
synthesis_level: 6
max_categories: 8
EOF

# Large projects
cat > ~/.rulefy/profiles/large.yaml <<EOF
chunk_size: 30000
aggregation_threshold: 0.35
synthesis_level: 10
max_categories: 15
max_aggregation_tokens: 10000
EOF

# Use profile
rulefy generate --config ~/.rulefy/profiles/large.yaml
```

---

## Best Practices

### When to Aggregate

**Always aggregate when:**
- Project has 10+ chunks
- High redundancy in insights (similar patterns)
- Want to reduce LLM costs
- Need conflict detection

**Skip aggregation when:**
- Project has < 10 chunks
- Insights are highly diverse
- Want maximum detail in categories
- Time-sensitive (aggregation adds processing time)

### Category Organization

**Good category structure:**
```
core-architecture/      # Foundational patterns
├── project-structure/
├── dependency-injection/
└── error-handling/

domain-specific/        # Business logic
├── user-management/
├── order-processing/
└── payment-handling/

quality/               # Cross-cutting concerns
├── testing/
├── logging/
└── monitoring/
```

**Poor category structure:**
```
misc/                  # Too vague
everything/            # Not specific
utils/                # Grab bag
```

**Tips:**
- Use hierarchical naming: `core-`, `domain-`, `quality-`
- Keep categories focused (one concern each)
- Aim for 6-12 categories for most projects
- Too few = overly broad, too many = fragmented

### Installation Strategies

**Development:**
```bash
# Frequent updates, no backup needed
rulefy install
```

**Staging:**
```bash
# Backup for safety
rulefy install --backup
```

**Production:**
```bash
# Full safety: backup + review + note
rulefy review
rulefy install --backup --note "Production release v2.1" --force
```

### Spec Management

**Organizing specs:**

```
rulefy_specs/
├── api-design/          # API specifications
│   ├── manifest.json
│   └── segments/
├── security/            # Security requirements
├── ui-patterns/         # UI/UX guidelines
└── data-models/         # Data structure specs
```

**Spec best practices:**
- One spec per major concern (API, security, etc.)
- Use semantic tags: `api`, `security`, `performance`
- Keep specs updated as requirements evolve
- Version specs for historical reference

### Review Cadence

**Recommended schedule:**

- **After generation**: Always review before installing
- **Monthly**: Quick review of installed rules
- **Quarterly**: Full review and regeneration if needed
- **After major changes**: Review and update immediately

**Review checklist:**
- [ ] Overall quality score > 80
- [ ] No critical issues flagged
- [ ] Categories align with current codebase
- [ ] Examples are current and relevant
- [ ] No conflicting guidance
- [ ] Charter is up to date

---

## Troubleshooting

### Common Issues

#### "API rate limit exceeded"

**Cause**: Too many API calls in short time.

**Solution:**
```bash
# Add delay between chunks
rulefy generate --chunk-delay 2000

# Or reduce chunk processing
rulefy generate --chunk-size 50000 --chunk-delay 1000
```

#### "Out of memory"

**Cause**: Chunk size too large for available memory.

**Solution:**
```bash
# Reduce chunk size
rulefy generate --chunk-size 30000

# Or enable compression
rulefy generate --chunk-size 50000 --no-preserve-examples
```

#### "No categories generated"

**Cause**: Insufficient insights or too restrictive parameters.

**Solution:**
```bash
# Lower thresholds
rulefy categorize --min-category-size 3 --synthesis-level 6

# Check aggregation
cat rulefy_rules/latest/aggregation/summary.md
```

#### "Categories too broad"

**Cause**: Synthesis level too low or max categories too small.

**Solution:**
```bash
# Increase depth and categories
rulefy categorize --synthesis-level 10 --max-categories 15
```

#### "Rules don't appear in Cursor"

**Cause**: Installation path incorrect or Cursor needs restart.

**Solution:**
```bash
# Verify installation path
rulefy install --dry-run

# Install to correct path
rulefy install --cursor-dir .cursor/rules

# Restart Cursor after installation
```

### Debug Mode

Enable verbose logging:

```bash
# Set log level
export RULEFY_LOG_LEVEL=debug

# Or use flag
rulefy generate --log-level debug -v
```

### Getting Help

**Check version and build:**
```bash
rulefy version
```

**View command help:**
```bash
rulefy --help
rulefy generate --help
```

**Review logs:**
```bash
# Logs are written to stderr
rulefy generate 2> generation.log
```

**Report issues:**
```bash
# Include in bug reports:
# 1. Rulefy version
# 2. Command executed
# 3. Error messages
# 4. Relevant logs
```

---

## Next Steps

Now that you understand Rulefy, explore:

1. **[API Reference](api-reference.md)** - Service layer and programmatic usage
2. **[Architecture](architecture.md)** - System design and components
3. **[Development Guide](development.md)** - Contributing to Rulefy
4. **[Migration Guide](migration-from-typescript.md)** - Migrating from TypeScript version

Happy rule generation!
