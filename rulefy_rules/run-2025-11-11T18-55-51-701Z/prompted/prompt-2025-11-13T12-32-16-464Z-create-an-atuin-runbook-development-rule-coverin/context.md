# Request
Create an Atuin runbook development rule covering core practices, block usage, templating, collaboration, and security

# Mode
create

# Specification
ID: atuin-desktop
Title: Atuin Desktop Spec
Tags: atuin, runbooks, automation
Selected segments: 6

# Selected Context
## Spec: Template Usage

All input fields are first rendered by the templating system, allowing you to use variables in your queries and connection parameters.

 SELECT * FROM users WHERE created_at > '{{var.start_date}}' 
AND department = '{{var.department}}';
 Use template variables to create flexible queries that adapt based on runbook inputs or previous block outputs.

## Spec: What is Atuin Desktop?

Atuin Desktop bridges the gap between documentation and automation. Create executable runbooks that combine rich documentation with live database queries, API calls, scripts, and terminal sessions - all in a collaborative, block-based editor.

 Early Beta

 We're still in early beta and things are changing fast! Your feedback helps shape the future of operational documentation.

## Spec: Why Atuin Desktop?

From Terminal to Team Workflow Stop copy-pasting commands from docs. Build runbooks that execute database queries, run scripts, make API calls, and manage infrastructure - then share them with your team.

 Intuitive Block-Based Editor Drag, drop, and rearrange content with a flexible editor designed specifically for operational workflows and automation.

 Real-time Collaboration Work together on incident response, deployment procedures, and maintenance tasks with live editing and execution.

## Spec: Security

Consider using secrets for sensitive connection parameters like passwords to avoid storing credentials in plain text.

 Security Best Practices

  - Never hardcode database passwords in runbooks
 - Use read-only users for analytics queries
 - Consider IP whitelisting for production ClickHouse instances
 - Be mindful of query resource usage on shared clusters

## Spec: Template Usage

All input fields are first rendered by the templating system, allowing you to use variables in your queries and connection parameters.

 SELECT * FROM users WHERE status = '{{var.user_status}}' 
AND created_date > '{{var.start_date}}';
 Use template variables to make your queries flexible and reusable across different environments or conditions.

## Spec: Template Usage

All input fields are first rendered by the templating system, allowing for flexible configuration. When combined with the script block, we can access local credentials to interact with APIs securely.

 HTTP responses can be captured as variables and used in subsequent blocks for processing or display.

 Authentication

 For APIs requiring authentication, consider using environment variables or the secrets system to manage API keys and tokens securely.

## Aggregated Summary

# Aggregated Repository Synthesis

This synthesis captures cross-cutting themes and architectural patterns from the Rulefy codebase analysis.

## Documentation & Communication Standards

The project employs a documentation-first philosophy where Markdown serves as the primary medium for knowledge transfer. Key documentation artifacts include `.rules.mdc` files (Cursor AI instructions), comprehensive README files, and inline JSDoc comments for exported APIs.

Documentation follows strict formatting conventions: blank lines before headings, unique heading titles per document, language-labeled code fences, and explicit valid/invalid examples for ambiguous scenarios. This dual-example pattern reduces misinterpretation and accelerates contributor onboarding.

## CLI Architecture & Command Patterns

Rulefy operates through distinct command workflows (aggregate, categorize, charter, review, install, prompt) that compose into reproducible pipelines. Each command produces versioned artifacts under timestamped run directories with immutable manifests tracking execution metadata.

The hierarchical command structure separates concerns: repository processing extracts content via Repomix integration, categorization groups insights using LLM analysis, and charter generation synthesizes project-wide guidance. This composability enables iterative refinement without re-processing entire repositories.

## LLM Integration & Cost Management

All rule generation flows through Anthropic's Claude API with configurable model selection and token-aware chunking. The system implements comprehensive cost estimation with user confirmation gates for operations exceeding threshold values.

Rate limiting strategies include configurable delays between API calls, visual countdown timers, and automatic retry with exponential backoff. Progress visualization provides real-time feedback through ETA calculations and token count displays.

## Testing Infrastructure

Testing relies on mock API responses for deterministic behavior without external dependencies. The framework preserves file system state during test runs and supports test mode flags that bypass API calls entirely.

Comprehensive unit and integration tests cover utility functions, command workflows, and API interactions. Visual regression tests validate progress indicators and cost calculations.

## Code Quality & Linting

TypeScript strict mode is enforced throughout with ESLint validation requiring 2-space indentation and no semicolons (despite the mock rule showing mandatory semicolons—this appears to be test data). Pre-commit hooks ensure all code passes linting before integration.

---

## Markdown Formatting Cluster (Cluster 1)

**Keywords:** markdown, documentation, formatting, headings, code-blocks, examples

### Synthesized Highlights
- Enforce blank lines before all headings (H1-H6) for visual separation
- Ensure single H1 per document; subsequent headings use H2-H6 hierarchy
- Label all fenced code blocks with explicit language identifiers
- Avoid duplicate heading text within the same document
- Use valid/invalid example pairs for clarity

<details>
<summary>Source Excerpts (2)</summary>

#### Chunk 1 (rulefy-output/cursorrules_chunk_1_of_4.md)
- Importance: 4/5
- Summary: Documentation practices emphasize Markdown-first approach with structured examples
- Bullet Points:
  - Use YAML frontmatter with description, globs, alwaysApply
  - Include both valid and invalid examples in `<example>` tags
  - Reference related files using `mdc:` link syntax
- Keywords: markdown, documentation, examples, frontmatter

#### Chunk 2 (rulefy-output/cursorrules_chunk_2_of_4.md)
- Importance: 3.5/5
- Summary: Formatting conventions for markdown content
- Bullet Points:
  - Maintain heading hierarchy without skipping levels
  - Add blank lines before headings for readability
  - Use language labels in code fences (e.g., ```typescript, ```bash)
- Keywords: formatting, headings, code-blocks, spacing

</details>

## CLI Command Structure Cluster (Cluster 2)

**Keywords:** cli, commands, arguments, workflow, orchestration

### Synthesized Highlights
- Hierarchical command pattern with root `rulefy` and specialized subcommands
- Immutable run directories with timestamp identifiers for reproducibility
- Manifest tracking for execution metadata and inter-run dependencies

---

## ⚠️ Conflict Summary

No conflicts detected.

---

## Example Snippets

- **Chunk 1 (Documentation & Communication Standards)**
  - Example: Use `<example>` and `<example type="invalid">` tags to demonstrate valid and invalid patterns in rule documentation.

## Cluster cluster-doc-formatting: Documentation & Markdown Formatting

Cluster cluster-doc-formatting: Documentation & Markdown Formatting
Synopsis: Comprehensive markdown formatting rules including heading hierarchy, code fence labeling, and example patterns.
Keywords: markdown, documentation, headings, code-blocks, spacing, examples
Highlights:
- [object Object]
- [object Object]
- [object Object]
- [object Object]

## Category quality/documentation-standards

Category: Documentation Standards & Markdown
Description: Defines documentation requirements emphasizing Markdown preference and comprehensive example sections. Ensures clear communication of valid and invalid patterns in rule documentation.
Key Concepts: documentation, markdown, examples, valid, invalid, patterns, standards
Related: cursor-rules-format, contributing-guidelines, code-quality
Recommended Globs: **/*.md, **/docs/**/*, **/examples/**/*

## Category infrastructure/output-management

Category: Output Management & File Organization
Description: Handles output directory structure, file generation patterns, and temporary file management. Includes gitignore patterns and private cursor rules organization for clean project structure.
Key Concepts: output, directory, files, gitignore, temporary, management, organization
Related: cursor-rules-format, repository-processing, testing-infrastructure
Recommended Globs: **/output/**/*.ts, **/io/**/*.ts, **/file-manager/**/*.ts

## Chunk 2: cursorrules_chunk_2_of_4.md

Chunk 2 (cursorrules_chunk_2_of_4.md)
Summary: Formatting conventions for markdown content and code blocks
Details:
- Add blank lines before headings for readability
- Use language labels in code fences (typescript, bash, json, etc.)
- Ensure consistent heading numbering within sections
- Avoid TODO stubs in production documentation
Keywords: formatting, headings, code-blocks, spacing

## Chunk 1: cursorrules_chunk_1_of_4.md

Chunk 1 (cursorrules_chunk_1_of_4.md)
Summary: Documentation practices emphasize Markdown-first approach with structured examples and YAML frontmatter
Details:
- Use YAML frontmatter with description, globs, alwaysApply keys
- Include both valid and invalid examples wrapped in <example> tags
- Reference related files using mdc: link syntax for context
- Maintain heading hierarchy without skipping levels
Keywords: markdown, documentation, examples, frontmatter, yaml

## Chunk 4: cursorrules_chunk_4_of_4.md

Chunk 4 (cursorrules_chunk_4_of_4.md)
Summary: LLM integration patterns with cost controls and rate limiting
Details:
- Calculate token counts using js-tiktoken before API calls
- Display cost estimates and request confirmation for operations >$0.50
- Implement configurable delays between chunks with visual countdown
- Support test mode with dummy API key for development
Keywords: anthropic, claude, tokens, cost, rate-limiting, api

## Category quality/code-quality

Category: Code Quality & Linting Standards
Description: Enforces code quality standards including ESLint configuration, TypeScript practices, and style requirements. Maintains consistent code formatting with specific indentation and semicolon rules.
Key Concepts: eslint, linting, quality, standards, indentation, semicolon, typescript
Related: testing-infrastructure, contributing-guidelines, documentation-standards
Recommended Globs: **/.eslintrc*, **/tsconfig.json, **/lint/**/*.ts

## Category cross_cutting/license-compliance

Category: License & Legal Requirements
Description: Manages MIT License compliance and copyright attribution requirements for contributions. Ensures proper legal framework for open-source collaboration and code usage.
Key Concepts: license, mit, copyright, legal, attribution, compliance, requirements
Related: contributing-guidelines
Recommended Globs: LICENSE*, **/legal/**/*, NOTICE*

## Category quality/contributing-guidelines

Category: Contributing Guidelines & Git Workflow
Description: Establishes contribution standards including Git commit message formats, PR workflows, and development setup procedures. Ensures consistent collaboration practices across contributors.
Key Concepts: contributing, git, commit, pr, workflow, fork, branch, guidelines
Related: code-quality, documentation-standards, license-compliance
Recommended Globs: CONTRIBUTING.md, .github/**/*, **/docs/contributing/**/*

## Category domain/token-management

Category: Token Management & Cost Calculation
Description: Handles token counting, chunk sizing, and cost estimation for LLM operations. Provides user-facing cost calculations and confirmation dialogs to manage API usage expenses.
Key Concepts: tokens, chunk, size, cost, calculation, estimation, confirmation
Related: llm-integration, rate-limiting, progress-visualization
Recommended Globs: **/token/**/*.ts, **/cost/**/*.ts, **/billing/**/*.ts

## Category infrastructure/llm-integration

Category: LLM Integration & Claude API
Description: Manages integration with Anthropic's Claude API including SDK usage, model selection, and API interaction patterns. Handles the core AI functionality that powers rule generation from repository insights.
Key Concepts: anthropic, claude, api, sdk, llm, models, integration
Related: rate-limiting, token-management, cost-optimization
Recommended Globs: **/llm/**/*.ts, **/api/**/*.ts, **/claude/**/*.ts

## Category domain/cursor-rules-format

Category: Cursor Rules Format & MDC Specification
Description: Defines the MDC file format specification for Cursor rules including FrontMatter YAML structure, rule types, and file reference syntax. Establishes the output format standards for generated rules.
Key Concepts: cursor, rules, mdc, frontmatter, yaml, format, specification, types
Related: output-management, documentation-standards
Recommended Globs: **/cursor/**/*.ts, **/rules/**/*.ts, **/mdc/**/*.ts, **/*.mdc

## Category cross_cutting/progress-visualization

Category: Progress Visualization & User Feedback
Description: Implements visual progress indicators including progress bars, countdown timers, and token count displays. Enhances user experience with real-time processing feedback and ETA calculations.
Key Concepts: progress, visualization, bars, countdown, feedback, eta, display
Related: rate-limiting, token-management, cli-architecture
Recommended Globs: **/progress/**/*.ts, **/ui/**/*.ts, **/display/**/*.ts

## Chunk 3: cursorrules_chunk_3_of_4.md

Chunk 3 (cursorrules_chunk_3_of_4.md)
Summary: CLI command structure and workflow composition patterns
Details:
- Commands operate independently through well-defined artifact formats
- Run manifest tracks provenance and inter-run relationships
- Commands support composition through artifact chaining
Keywords: cli, commands, runs, workflow, manifests

## Category infrastructure/memory-optimization

Category: Memory Optimization & Iterator Patterns
Description: Implements memory-efficient processing through iterator patterns and chunk-by-chunk processing. Optimizes resource usage for handling large repositories and extensive rule generation.
Key Concepts: memory, optimization, iterators, chunk, processing, efficient, resources
Related: rate-limiting, token-management, repository-processing
Recommended Globs: **/iterators/**/*.ts, **/stream/**/*.ts, **/memory/**/*.ts

## Category infrastructure/repomix-integration

Category: Repomix Tool Integration
Description: Integrates with Repomix for repository content packaging including dynamic command building, glob pattern management, and output directory handling. Bridges external tool capabilities with internal processing.
Key Concepts: repomix, command, building, glob, patterns, integration, dynamic
Related: repository-processing, output-management
Recommended Globs: **/repomix/**/*.ts, **/external/**/*.ts, **/integrations/**/*.ts

## Category quality/testing-infrastructure

Category: Testing Infrastructure & Mock Systems
Description: Provides comprehensive testing infrastructure including mock API responses, test mode operations, and file system preservation during tests. Ensures reliable testing without external dependencies.
Key Concepts: testing, mock, test, mode, responses, infrastructure, preservation
Related: code-quality, output-management, llm-integration
Recommended Globs: **/*.test.ts, **/*.spec.ts, **/test/**/*.ts, **/mocks/**/*.ts

## Category domain/repository-processing

Category: Repository Processing & Analysis
Description: Manages repository analysis workflows including local and remote repository handling, GitHub integration, and content extraction. Forms the input pipeline for rule generation from codebases.
Key Concepts: repository, github, remote, local, extraction, analysis, processing
Related: cli-architecture, repomix-integration, output-management
Recommended Globs: **/repository/**/*.ts, **/github/**/*.ts, **/analyzer/**/*.ts

## Cluster cluster-cli-workflow: CLI Architecture & Workflow

Cluster cluster-cli-workflow: CLI Architecture & Workflow
Synopsis: Command-driven architecture with versioned runs and manifest tracking.
Keywords: cli, commands, workflow, runs, manifests
Highlights:
- [object Object]

## Cluster cluster-llm-integration: LLM Integration & Token Management

Cluster cluster-llm-integration: LLM Integration & Token Management
Synopsis: Anthropic Claude API integration with cost estimation and rate limiting.
Keywords: anthropic, claude, tokens, cost, rate-limiting
Highlights:
- [object Object]
- [object Object]

## Category infrastructure/rate-limiting

Category: Rate Limiting & API Throttling
Description: Implements sophisticated rate limiting strategies for API interactions including configurable delays, chunk processing, and visual feedback. Ensures compliance with API limits while maintaining optimal processing speed.
Key Concepts: rate, limit, throttling, delay, chunk, api, seconds
Related: llm-integration, progress-visualization, token-management
Recommended Globs: **/rate-limit/**/*.ts, **/throttle/**/*.ts, **/api/middleware/**/*.ts

## Category core/cli-architecture

Category: CLI Architecture & Command Structure
Description: Defines the command-line interface architecture including command patterns, subcommands, and argument handling. Establishes the foundation for user interaction with the Rulefy tool through various command workflows.
Key Concepts: cli, commands, rulefy, aggregate, categorize, charter, review, workflow
Related: repository-processing, output-management
Recommended Globs: **/cli/**/*.ts, **/commands/**/*.ts, **/bin/**/*
