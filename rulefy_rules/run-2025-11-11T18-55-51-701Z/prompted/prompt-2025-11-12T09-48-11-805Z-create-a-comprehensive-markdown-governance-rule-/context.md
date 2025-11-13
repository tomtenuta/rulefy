# Request
Create a comprehensive markdown governance rule that enforces: (1) single H1 per document with blank lines before all headings; (2) fenced code blocks labeled with explicit language identifiers; (3) no duplicate heading titles; (4) TODO/FIXME stubs flagged for production docs; (5) glossary cross-references using mdc: links. Include valid and invalid examples for each requirement with explanations of why patterns matter.

# Mode
update

# Selected Context
## Category quality/documentation-standards

Category: Documentation Standards & Markdown
Description: Defines documentation requirements emphasizing Markdown preference and comprehensive example sections. Ensures clear communication of valid and invalid patterns in rule documentation.
Key Concepts: documentation, markdown, examples, valid, invalid, patterns, standards
Related: cursor-rules-format, contributing-guidelines, code-quality
Recommended Globs: **/*.md, **/docs/**/*, **/examples/**/*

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

## Category domain/cursor-rules-format

Category: Cursor Rules Format & MDC Specification
Description: Defines the MDC file format specification for Cursor rules including FrontMatter YAML structure, rule types, and file reference syntax. Establishes the output format standards for generated rules.
Key Concepts: cursor, rules, mdc, frontmatter, yaml, format, specification, types
Related: output-management, documentation-standards
Recommended Globs: **/cursor/**/*.ts, **/rules/**/*.ts, **/mdc/**/*.ts, **/*.mdc

## Chunk 3: cursorrules_chunk_3_of_4.md

Chunk 3 (cursorrules_chunk_3_of_4.md)
Summary: CLI command structure and workflow composition patterns
Details:
- Commands operate independently through well-defined artifact formats
- Run manifest tracks provenance and inter-run relationships
- Commands support composition through artifact chaining
Keywords: cli, commands, runs, workflow, manifests

## Category quality/code-quality

Category: Code Quality & Linting Standards
Description: Enforces code quality standards including ESLint configuration, TypeScript practices, and style requirements. Maintains consistent code formatting with specific indentation and semicolon rules.
Key Concepts: eslint, linting, quality, standards, indentation, semicolon, typescript
Related: testing-infrastructure, contributing-guidelines, documentation-standards
Recommended Globs: **/.eslintrc*, **/tsconfig.json, **/lint/**/*.ts

## Category core/cli-architecture

Category: CLI Architecture & Command Structure
Description: Defines the command-line interface architecture including command patterns, subcommands, and argument handling. Establishes the foundation for user interaction with the Rulefy tool through various command workflows.
Key Concepts: cli, commands, rulefy, aggregate, categorize, charter, review, workflow
Related: repository-processing, output-management
Recommended Globs: **/cli/**/*.ts, **/commands/**/*.ts, **/bin/**/*

## Category cross_cutting/license-compliance

Category: License & Legal Requirements
Description: Manages MIT License compliance and copyright attribution requirements for contributions. Ensures proper legal framework for open-source collaboration and code usage.
Key Concepts: license, mit, copyright, legal, attribution, compliance, requirements
Related: contributing-guidelines
Recommended Globs: LICENSE*, **/legal/**/*, NOTICE*

## Category infrastructure/repomix-integration

Category: Repomix Tool Integration
Description: Integrates with Repomix for repository content packaging including dynamic command building, glob pattern management, and output directory handling. Bridges external tool capabilities with internal processing.
Key Concepts: repomix, command, building, glob, patterns, integration, dynamic
Related: repository-processing, output-management
Recommended Globs: **/repomix/**/*.ts, **/external/**/*.ts, **/integrations/**/*.ts

## Category quality/contributing-guidelines

Category: Contributing Guidelines & Git Workflow
Description: Establishes contribution standards including Git commit message formats, PR workflows, and development setup procedures. Ensures consistent collaboration practices across contributors.
Key Concepts: contributing, git, commit, pr, workflow, fork, branch, guidelines
Related: code-quality, documentation-standards, license-compliance
Recommended Globs: CONTRIBUTING.md, .github/**/*, **/docs/contributing/**/*

## Category infrastructure/memory-optimization

Category: Memory Optimization & Iterator Patterns
Description: Implements memory-efficient processing through iterator patterns and chunk-by-chunk processing. Optimizes resource usage for handling large repositories and extensive rule generation.
Key Concepts: memory, optimization, iterators, chunk, processing, efficient, resources
Related: rate-limiting, token-management, repository-processing
Recommended Globs: **/iterators/**/*.ts, **/stream/**/*.ts, **/memory/**/*.ts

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

## Category infrastructure/output-management

Category: Output Management & File Organization
Description: Handles output directory structure, file generation patterns, and temporary file management. Includes gitignore patterns and private cursor rules organization for clean project structure.
Key Concepts: output, directory, files, gitignore, temporary, management, organization
Related: cursor-rules-format, repository-processing, testing-infrastructure
Recommended Globs: **/output/**/*.ts, **/io/**/*.ts, **/file-manager/**/*.ts

## Category infrastructure/llm-integration

Category: LLM Integration & Claude API
Description: Manages integration with Anthropic's Claude API including SDK usage, model selection, and API interaction patterns. Handles the core AI functionality that powers rule generation from repository insights.
Key Concepts: anthropic, claude, api, sdk, llm, models, integration
Related: rate-limiting, token-management, cost-optimization
Recommended Globs: **/llm/**/*.ts, **/api/**/*.ts, **/claude/**/*.ts

## Category cross_cutting/progress-visualization

Category: Progress Visualization & User Feedback
Description: Implements visual progress indicators including progress bars, countdown timers, and token count displays. Enhances user experience with real-time processing feedback and ETA calculations.
Key Concepts: progress, visualization, bars, countdown, feedback, eta, display
Related: rate-limiting, token-management, cli-architecture
Recommended Globs: **/progress/**/*.ts, **/ui/**/*.ts, **/display/**/*.ts

## Category domain/repository-processing

Category: Repository Processing & Analysis
Description: Manages repository analysis workflows including local and remote repository handling, GitHub integration, and content extraction. Forms the input pipeline for rule generation from codebases.
Key Concepts: repository, github, remote, local, extraction, analysis, processing
Related: cli-architecture, repomix-integration, output-management
Recommended Globs: **/repository/**/*.ts, **/github/**/*.ts, **/analyzer/**/*.ts

## Category quality/testing-infrastructure

Category: Testing Infrastructure & Mock Systems
Description: Provides comprehensive testing infrastructure including mock API responses, test mode operations, and file system preservation during tests. Ensures reliable testing without external dependencies.
Key Concepts: testing, mock, test, mode, responses, infrastructure, preservation
Related: code-quality, output-management, llm-integration
Recommended Globs: **/*.test.ts, **/*.spec.ts, **/test/**/*.ts, **/mocks/**/*.ts

## Category domain/token-management

Category: Token Management & Cost Calculation
Description: Handles token counting, chunk sizing, and cost estimation for LLM operations. Provides user-facing cost calculations and confirmation dialogs to manage API usage expenses.
Key Concepts: tokens, chunk, size, cost, calculation, estimation, confirmation
Related: llm-integration, rate-limiting, progress-visualization
Recommended Globs: **/token/**/*.ts, **/cost/**/*.ts, **/billing/**/*.ts

## Category infrastructure/rate-limiting

Category: Rate Limiting & API Throttling
Description: Implements sophisticated rate limiting strategies for API interactions including configurable delays, chunk processing, and visual feedback. Ensures compliance with API limits while maintaining optimal processing speed.
Key Concepts: rate, limit, throttling, delay, chunk, api, seconds
Related: llm-integration, progress-visualization, token-management
Recommended Globs: **/rate-limit/**/*.ts, **/throttle/**/*.ts, **/api/middleware/**/*.ts

## Existing Rule: Documentation Standards & Markdown

---
description: |
  Comprehensive markdown governance enforcing heading hierarchy, code fence
  labeling, spacing conventions, and duplicate prevention. Ensures production-ready
  documentation meets accessibility and maintainability standards.

  Applies to all markdown files including README, CONTRIBUTING, and documentation
  directories. Validates single H1 per document, blank line spacing, labeled code
  blocks, and TODO/FIXME stub detection.
globs:
  - "**/*.md"
  - "**/docs/**/*.md"
  - "README*"
  - "CONTRIBUTING*"
alwaysApply: false
---

# Documentation Standards & Markdown

## Core Principles

Markdown documentation serves as the primary communication layer between code and humans. Consistent formatting reduces cognitive load, improves accessibility, and enables automated tooling to validate structure.

This rule enforces heading hierarchy (single H1, proper H2-H6 nesting), visual spacing (blank lines before headings), code block clarity (labeled fences), and content completeness (no unresolved TODO stubs in production).

## Required Practices

### Heading Hierarchy

- Use exactly one H1 (`#`) per document as the top-level title
- Structure content with H2-H6 headings without skipping levels
- Ensure blank line before every heading for visual separation
- Avoid duplicate heading titles within the same document

### Code Block Standards

- Label all fenced code blocks with explicit language identifiers
- Use triple-backtick fences (```) with language: ```typescript, ```bash, ```json
- Indent code examples consistently within blocks

### Production Readiness

- Remove or complete TODO/FIXME stubs before finalizing documentation
- Cross-reference related topics using `mdc:` links for context
- Maintain glossary consistency across documents

## Examples

### Valid Markdown Structure

<example>

Properly formatted markdown with heading hierarchy and labeled code blocks:

```markdown
# Project Documentation

Introduction paragraph here.

## Getting Started

Instructions for setup and configuration.

## Code Example

Below is a TypeScript snippet:

```
```typescript
import { setup } from "./config";
setup();
```
```

## API Reference

See [Authentication Guide](mdc:auth-guide) for details.
```

</example>

### Invalid Markdown Structure

<example type="invalid">

Anti-patterns that violate markdown governance:

```markdown
# Main Title
# Another Top-Level Title
No spacing before this heading.
## Subsection
Code block without language label:
```
console.log("missing label");
```

TODO: Complete this section before release
```

</example>

## Anti-Patterns

- Multiple H1 headings confuse document hierarchy
- Missing blank lines before headings reduce scannability
- Unlabeled code fences prevent syntax highlighting and accessibility
- Duplicate headings break anchor link uniqueness
- Unresolved TODO markers signal incomplete documentation

## Integration

This rule complements [Cursor Rules Format](mdc:cursor-rules-format) by governing the markdown content within `.mdc` files. Works alongside [Code Quality](mdc:code-quality) standards for JSDoc inline documentation.
