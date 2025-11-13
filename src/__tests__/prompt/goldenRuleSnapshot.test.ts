import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { promptCommand } from '../../prompt.js';
import type { PromptCommandOptions } from '../../types.js';
import { validateMarkdownGovernance } from '../../validators/markdownRuleValidator.js';

const MARKDOWN_GOVERNANCE_REQUEST =
  'Create a comprehensive markdown governance rule that enforces: (1) single H1 per document with blank lines before all headings; (2) fenced code blocks labeled with explicit language identifiers; (3) no duplicate heading titles; (4) TODO/FIXME stubs flagged for production docs; (5) glossary cross-references using mdc: links. Include valid and invalid examples for each requirement with explanations of why patterns matter.';

describe('golden rule snapshot tests', () => {
  let tempDir: string;
  let runsDir: string;
  let runId: string;

  beforeEach(async () => {
    tempDir = await fs.mkdtemp(path.join(os.tmpdir(), 'rulefy-golden-'));
    runsDir = path.join(tempDir, 'rulefy_runs');
    runId = 'run-golden-test';
    await fs.mkdir(runsDir, { recursive: true });
    await setupGoldenRunFixture(runsDir, runId);
    process.env.ANTHROPIC_API_KEY = 'dummy-key';
  });

  afterEach(async () => {
    await fs.rm(tempDir, { recursive: true, force: true });
  });

  it('generates markdown governance rule with all required sections', async () => {
    const options: PromptCommandOptions = {
      request: MARKDOWN_GOVERNANCE_REQUEST,
      runId,
      outputDir: runsDir,
      provider: 'mock',
      dryRun: false,
      autoConfirm: true,
      includeAggregated: true,
      includeCategorized: true,
      includeChunkSummaries: true,
      useEmbeddings: false,
      includeExistingRuleContent: true,
    };

    const result = await promptCommand(options);

    expect(result.mode).toBe('update');
    expect(result.ruleContent).toBeDefined();

    const ruleContent = result.ruleContent!;

    // Verify frontmatter
    expect(ruleContent).toMatch(/^---/);
    expect(ruleContent).toContain('description:');
    expect(ruleContent).toContain('globs:');
    expect(ruleContent).toContain('alwaysApply:');

    // Verify required sections
    expect(ruleContent).toContain('# Documentation Standards');
    expect(ruleContent).toContain('## Core Principles');
    expect(ruleContent).toContain('## Required Practices');
    expect(ruleContent).toContain('## Examples');
    expect(ruleContent).toMatch(/## Anti-Patterns?/i);

    // Verify examples exist
    expect(ruleContent).toContain('<example>');
    expect(ruleContent).toContain('<example type="invalid">');

    // Verify cross-references
    expect(ruleContent).toContain('mdc:');
  });

  it('validates generated rule passes markdown governance checks', async () => {
    const options: PromptCommandOptions = {
      request: MARKDOWN_GOVERNANCE_REQUEST,
      runId,
      outputDir: runsDir,
      provider: 'mock',
      dryRun: false,
      autoConfirm: true,
      includeAggregated: true,
      includeCategorized: true,
      includeChunkSummaries: false,
      useEmbeddings: false,
      includeExistingRuleContent: true,
    };

    const result = await promptCommand(options);
    expect(result.ruleContent).toBeDefined();

    // Extract body content (after frontmatter)
    const bodyMatch = result.ruleContent!.match(/^---\s*\n[\s\S]*?\n---\s*\n([\s\S]*)$/);
    expect(bodyMatch).toBeDefined();

    const body = bodyMatch![1];
    const validation = validateMarkdownGovernance(body);

    // Should pass validation (examples are stripped before validation)
    expect(validation.valid).toBe(true);
    expect(validation.stats.h1Count).toBe(1);
    expect(validation.stats.unlabeledCodeFences).toBe(0);
  });

  it('ensures idempotent reruns produce stable category targeting', async () => {
    const options: PromptCommandOptions = {
      request: MARKDOWN_GOVERNANCE_REQUEST,
      runId,
      outputDir: runsDir,
      provider: 'mock',
      dryRun: false,
      autoConfirm: true,
      includeAggregated: true,
      includeCategorized: true,
      includeChunkSummaries: true,
      useEmbeddings: false,
      includeExistingRuleContent: true,
    };

    const firstRun = await promptCommand(options);
    const secondRun = await promptCommand(options);

    // Both should target the same category
    expect(firstRun.context.primaryCategory?.id).toBe('documentation-standards');
    expect(secondRun.context.primaryCategory?.id).toBe('documentation-standards');

    // Both should use update mode
    expect(firstRun.mode).toBe('update');
    expect(secondRun.mode).toBe('update');
  });
});

async function setupGoldenRunFixture(runsDir: string, runId: string): Promise<void> {
  const runDir = path.join(runsDir, runId);
  const aggregationDir = path.join(runDir, 'aggregation');
  const categorizedDir = path.join(runDir, 'categorized', 'quality');
  const manifestsDir = path.join(runsDir, 'manifests');

  await fs.mkdir(aggregationDir, { recursive: true });
  await fs.mkdir(categorizedDir, { recursive: true });
  await fs.mkdir(manifestsDir, { recursive: true });
  await fs.mkdir(path.join(runDir, 'prompted'), { recursive: true });

  // Aggregation summary with documentation focus
  await fs.writeFile(
    path.join(aggregationDir, 'summary.md'),
    [
      '# Aggregated Repository Synthesis',
      '',
      '## Documentation & Markdown Standards',
      '',
      '- Enforce blank lines before headings for readability',
      '- Label all code fences with language identifiers',
      '- Maintain single H1 per document',
      '- Use valid/invalid example pairs in documentation',
    ].join('\n'),
    'utf-8'
  );

  // Clusters with rich documentation context
  await fs.writeFile(
    path.join(aggregationDir, 'clusters.json'),
    JSON.stringify(
      {
        generatedAt: new Date().toISOString(),
        clusters: [
          {
            id: 'doc-formatting',
            label: 'Documentation & Markdown Formatting',
            keywords: ['markdown', 'documentation', 'headings', 'code-blocks'],
            synopsis: 'Comprehensive markdown formatting requirements.',
            representativePoints: ['Enforce heading spacing', 'Label code fences'],
            highlightedPoints: [
              { text: 'Single H1 per document', importance: 5, flags: ['critical'] },
              { text: 'Blank lines before headings', importance: 4, flags: [] },
            ],
            chunkIds: [1, 2],
            sources: [
              {
                chunkId: 1,
                sourceFile: 'docs/STYLE.md',
                summary: 'Markdown style guide requirements.',
                bulletPoints: [
                  'Add blank lines before headings',
                  'Use language labels in code fences',
                  'Avoid duplicate headings',
                ],
                keywords: ['markdown', 'headings', 'spacing'],
                importance: 5,
                tags: ['critical'],
              },
            ],
          },
        ],
      },
      null,
      2
    ),
    'utf-8'
  );

  // Documentation standards rule
  const rulePath = path.join(categorizedDir, 'documentation-standards.rules.mdc');
  await fs.writeFile(
    rulePath,
    [
      '---',
      'description: |',
      '  Enforces documentation standards with markdown best practices.',
      'globs:',
      '  - "**/*.md"',
      '  - "docs/**/*.md"',
      'alwaysApply: false',
      '---',
      '',
      '# Documentation Standards & Markdown',
      '',
      '## Structure',
      '',
      '- Use a single H1 per document with sequential heading levels.',
      '- Maintain unique headings to preserve anchor integrity.',
      '',
      '## Spacing',
      '',
      '- Provide blank lines before headings and between sections.',
      '- Keep paragraphs concise to improve readability.',
      '',
      '## Code Blocks',
      '',
      '- Label fenced code blocks with explicit language identifiers.',
      '- Prefer ```typescript or ```bash labels over unlabeled fences.',
      '',
      '## Quality Gates',
      '',
      '- Remove TODO/FIXME stubs before publishing documentation.',
      '- Cross-reference shared concepts with glossary links (mdc: references).',
      '',
      '## Examples',
      '',
      '- Include paired valid/invalid examples to teach best practices.',
    ].join('\n'),
    'utf-8'
  );

  // Run manifest
  await fs.writeFile(
    path.join(manifestsDir, 'runs.json'),
    JSON.stringify(
      {
        runs: [
          {
            runId,
            createdAt: new Date().toISOString(),
            chunkCount: 5,
            categoriesCount: 3,
            outputDir: path.relative(process.cwd(), runDir),
            aggregationEnabled: true,
            options: {},
          },
        ],
      },
      null,
      2
    ),
    'utf-8'
  );

  // Category manifest
  await fs.writeFile(
    path.join(runDir, 'categorized', 'manifest.json'),
    JSON.stringify(
      {
        categories: [
          {
            id: 'documentation-standards',
            title: 'Documentation Standards & Markdown',
            description: 'Defines markdown usage practices and formatting requirements.',
            group: 'quality',
            keyConcepts: ['markdown', 'documentation', 'headings', 'spacing', 'code-blocks'],
            relatedCategories: ['cursor-rules-format'],
            recommendedGlobs: ['**/*.md', 'docs/**/*.md'],
            rulePath: path.relative(process.cwd(), rulePath),
          },
        ],
      },
      null,
      2
    ),
    'utf-8'
  );
}

