# Request
I need an expert markdown-governance rule: enforce single H1 per document, blank lines before headings, consistent heading numbering, fenced code blocks labeled with language, forbid duplicate titles, flag TODO stubs, and highlight standard glossary cross-links. Generate actionable guidance plus valid/invalid examples tailored to this repo.

# Mode
create

# Selected Context
## Category quality/documentation-standards

Category: Documentation Standards & Markdown
Description: Defines documentation requirements emphasizing Markdown preference and comprehensive example sections. Ensures clear communication of valid and invalid patterns in rule documentation.
Key Concepts: documentation, markdown, examples, valid, invalid, patterns, standards
Related: cursor-rules-format, contributing-guidelines, code-quality
Recommended Globs: **/*.md, **/docs/**/*, **/examples/**/*

## Category quality/code-quality

Category: Code Quality & Linting Standards
Description: Enforces code quality standards including ESLint configuration, TypeScript practices, and style requirements. Maintains consistent code formatting with specific indentation and semicolon rules.
Key Concepts: eslint, linting, quality, standards, indentation, semicolon, typescript
Related: testing-infrastructure, contributing-guidelines, documentation-standards
Recommended Globs: **/.eslintrc*, **/tsconfig.json, **/lint/**/*.ts

## Category infrastructure/repomix-integration

Category: Repomix Tool Integration
Description: Integrates with Repomix for repository content packaging including dynamic command building, glob pattern management, and output directory handling. Bridges external tool capabilities with internal processing.
Key Concepts: repomix, command, building, glob, patterns, integration, dynamic
Related: repository-processing, output-management
Recommended Globs: **/repomix/**/*.ts, **/external/**/*.ts, **/integrations/**/*.ts

## Category core/cli-architecture

Category: CLI Architecture & Command Structure
Description: Defines the command-line interface architecture including command patterns, subcommands, and argument handling. Establishes the foundation for user interaction with the Rulefy tool through various command workflows.
Key Concepts: cli, commands, rulefy, aggregate, categorize, charter, review, workflow
Related: repository-processing, output-management
Recommended Globs: **/cli/**/*.ts, **/commands/**/*.ts, **/bin/**/*

## Category quality/contributing-guidelines

Category: Contributing Guidelines & Git Workflow
Description: Establishes contribution standards including Git commit message formats, PR workflows, and development setup procedures. Ensures consistent collaboration practices across contributors.
Key Concepts: contributing, git, commit, pr, workflow, fork, branch, guidelines
Related: code-quality, documentation-standards, license-compliance
Recommended Globs: CONTRIBUTING.md, .github/**/*, **/docs/contributing/**/*

## Category domain/repository-processing

Category: Repository Processing & Analysis
Description: Manages repository analysis workflows including local and remote repository handling, GitHub integration, and content extraction. Forms the input pipeline for rule generation from codebases.
Key Concepts: repository, github, remote, local, extraction, analysis, processing
Related: cli-architecture, repomix-integration, output-management
Recommended Globs: **/repository/**/*.ts, **/github/**/*.ts, **/analyzer/**/*.ts

## Category domain/cursor-rules-format

Category: Cursor Rules Format & MDC Specification
Description: Defines the MDC file format specification for Cursor rules including FrontMatter YAML structure, rule types, and file reference syntax. Establishes the output format standards for generated rules.
Key Concepts: cursor, rules, mdc, frontmatter, yaml, format, specification, types
Related: output-management, documentation-standards
Recommended Globs: **/cursor/**/*.ts, **/rules/**/*.ts, **/mdc/**/*.ts, **/*.mdc

## Category cross_cutting/license-compliance

Category: License & Legal Requirements
Description: Manages MIT License compliance and copyright attribution requirements for contributions. Ensures proper legal framework for open-source collaboration and code usage.
Key Concepts: license, mit, copyright, legal, attribution, compliance, requirements
Related: contributing-guidelines
Recommended Globs: LICENSE*, **/legal/**/*, NOTICE*

## Category cross_cutting/progress-visualization

Category: Progress Visualization & User Feedback
Description: Implements visual progress indicators including progress bars, countdown timers, and token count displays. Enhances user experience with real-time processing feedback and ETA calculations.
Key Concepts: progress, visualization, bars, countdown, feedback, eta, display
Related: rate-limiting, token-management, cli-architecture
Recommended Globs: **/progress/**/*.ts, **/ui/**/*.ts, **/display/**/*.ts

## Category infrastructure/llm-integration

Category: LLM Integration & Claude API
Description: Manages integration with Anthropic's Claude API including SDK usage, model selection, and API interaction patterns. Handles the core AI functionality that powers rule generation from repository insights.
Key Concepts: anthropic, claude, api, sdk, llm, models, integration
Related: rate-limiting, token-management, cost-optimization
Recommended Globs: **/llm/**/*.ts, **/api/**/*.ts, **/claude/**/*.ts

## Category infrastructure/memory-optimization

Category: Memory Optimization & Iterator Patterns
Description: Implements memory-efficient processing through iterator patterns and chunk-by-chunk processing. Optimizes resource usage for handling large repositories and extensive rule generation.
Key Concepts: memory, optimization, iterators, chunk, processing, efficient, resources
Related: rate-limiting, token-management, repository-processing
Recommended Globs: **/iterators/**/*.ts, **/stream/**/*.ts, **/memory/**/*.ts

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

## Category infrastructure/output-management

Category: Output Management & File Organization
Description: Handles output directory structure, file generation patterns, and temporary file management. Includes gitignore patterns and private cursor rules organization for clean project structure.
Key Concepts: output, directory, files, gitignore, temporary, management, organization
Related: cursor-rules-format, repository-processing, testing-infrastructure
Recommended Globs: **/output/**/*.ts, **/io/**/*.ts, **/file-manager/**/*.ts

## Category infrastructure/rate-limiting

Category: Rate Limiting & API Throttling
Description: Implements sophisticated rate limiting strategies for API interactions including configurable delays, chunk processing, and visual feedback. Ensures compliance with API limits while maintaining optimal processing speed.
Key Concepts: rate, limit, throttling, delay, chunk, api, seconds
Related: llm-integration, progress-visualization, token-management
Recommended Globs: **/rate-limit/**/*.ts, **/throttle/**/*.ts, **/api/middleware/**/*.ts

## Existing Rule: Code Quality & Linting Standards

---
description: >
  Mock targeted rule for request: I need an expert markdown-governance rule: enforce single H1 per document, blank lines before headings, consistent heading numbering, fenced code blocks labeled with language, forbid duplicate titles, flag TODO stubs, and highlight standard glossary cross-links. Generate actionable guidance plus valid/invalid examples tailored to this repo.
globs:
  - docs/**/*.md
alwaysApply: false
---
# Code Quality & Linting Standards (Updated)

## Purpose
Provide project-specific guidance generated in test mode.

## Key Practices
- Follow markdown structure requirements.
- Apply spacing and formatting consistent with project standards.

## Anti-Patterns
- Skipping heading spacing.
- Introducing duplicate headings.

## Examples
```markdown
# Heading 1

Content with proper spacing.
```

# Missing Artifacts
- aggregation/summary.md
- aggregation/clusters.json
