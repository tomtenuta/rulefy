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

