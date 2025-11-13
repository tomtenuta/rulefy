import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { buildTargetedContext } from '../../context/targetedContext.js';
import { promptCommand } from '../../prompt.js';
import { persistTargetedRuleArtifacts } from '../../promptPersistence.js';
import { runTargetedRuleWorkflow } from '../../targetedRuleGenerator.js';
import type { PromptCommandOptions } from '../../types.js';

const REQUEST_TEXT = 'Ensure documentation markdown has spacing around headings and unique titles';

describe('targeted prompt workflow', () => {
  let tempDir: string;
  let runsDir: string;
  let runId: string;

  beforeEach(async () => {
    tempDir = await fs.mkdtemp(path.join(os.tmpdir(), 'rulefy-prompt-'));
    runsDir = path.join(tempDir, 'rulefy_runs');
    runId = 'run-2025-01-01T00-00-00-000Z';
    await fs.mkdir(runsDir, { recursive: true });
    await setupRunFixture(runsDir, runId);
    process.env.ANTHROPIC_API_KEY = 'dummy-key';
  });

  afterEach(async () => {
    await fs.rm(tempDir, { recursive: true, force: true });
  });

  it('collects relevant context segments for the request', async () => {
    const options: PromptCommandOptions = {
      request: REQUEST_TEXT,
      runId,
      outputDir: runsDir,
      provider: 'mock',
      dryRun: false,
      autoConfirm: true,
      forceNew: false,
      includeAggregated: true,
      includeCategorized: true,
      includeChunkSummaries: true,
      useEmbeddings: false,
      includeExistingRuleContent: true,
    };

    const context = await buildTargetedContext(options);

    expect(context.runId).toBe(runId);
    expect(context.segments.length).toBeGreaterThan(0);
    const summarySegment = context.segments.find(segment => segment.type === 'aggregated-summary');
    expect(summarySegment).toBeDefined();
    expect(summarySegment?.content).toContain('Project writing standards');

    const categorySegment = context.segments.find(segment => segment.type === 'categorized-rule');
    expect(categorySegment?.metadata?.title).toBe('Documentation Standards & Markdown');
    expect(context.existingRule?.path).toContain('documentation-standards.rules.mdc');
    expect(context.primaryCategory?.id).toBe('documentation-standards');
    expect(context.aggregationAvailable).toBe(true);
    expect(context.existingRule?.categoryId).toBe('documentation-standards');
    expect(context.matchedCategoryProfiles?.[0]?.id).toBe('documentation-standards');
    expect(context.matchedCategoryProfiles?.[0]?.matchedTokens).toEqual(
      expect.arrayContaining(['markdown'])
    );
    expect(context.seedGuidanceId).toBe('quality/documentation-standards');
  });

  it('runs the targeted workflow in mock mode and persists artifacts', async () => {
    const options: PromptCommandOptions = {
      request: REQUEST_TEXT,
      runId,
      outputDir: runsDir,
      provider: 'mock',
      dryRun: false,
      autoConfirm: true,
      forceNew: false,
      includeAggregated: true,
      includeCategorized: true,
      includeChunkSummaries: true,
      useEmbeddings: false,
      includeExistingRuleContent: true,
    };

    const result = await runTargetedRuleWorkflow(options);

    expect(result.dryRun).toBe(false);
    expect(result.ruleContent).toBeDefined();
    expect(result.mode).toBe('update');
    expect(result.context.segments.length).toBeGreaterThan(0);
    expect(result.seedGuidance?.id).toBe('quality/documentation-standards');
    expect(result.planRendered).toBe(false);

    const artifacts = await persistTargetedRuleArtifacts(result, options);
    const metadataPath = path.join(artifacts.promptDirectory, 'metadata.json');
    const metadata = JSON.parse(await fs.readFile(metadataPath, 'utf-8')) as {
      mode: string;
      generatedRulePath: string;
      validation: { status: string };
      previousRuleCopyPath?: string;
      seedGuidance?: { id: string };
      planRendered?: boolean;
    };

    expect(metadata.mode).toBe('update');
    expect(metadata.generatedRulePath).toContain('rule.rules.mdc');
    expect(metadata.validation.status).toBe('passed');
    expect(metadata.previousRuleCopyPath).toBeDefined();
    expect(metadata.seedGuidance?.id).toBe('quality/documentation-standards');
    expect(metadata.planRendered).toBe(false);
    expect(artifacts.updatedExistingRulePath).toContain('documentation-standards.rules.mdc');

    const manifestPath = path.join(runsDir, 'manifests', 'runs.json');
    const manifest = JSON.parse(await fs.readFile(manifestPath, 'utf-8')) as {
      runs: Array<{
        promptedRules?: Array<{
          request: string;
          validationStatus: string;
          targetRulePath: string;
          seedGuidanceId?: string;
        }>;
      }>;
    };

    const latestEntry = manifest.runs.find(entry => entry.promptedRules && entry.promptedRules.length > 0);
    const latestSummary = latestEntry?.promptedRules?.[0];
    expect(latestSummary?.request).toBe(REQUEST_TEXT);
    expect(latestSummary?.validationStatus).toBe('passed');
    expect(latestSummary?.targetRulePath).toContain('documentation-standards.rules.mdc');
    expect(latestSummary?.seedGuidanceId).toBe('quality/documentation-standards');
  });

  it('aborts persistence when generated rule fails validation', async () => {
    const options: PromptCommandOptions = {
      request: REQUEST_TEXT,
      runId,
      outputDir: runsDir,
      provider: 'mock',
      dryRun: false,
      autoConfirm: true,
      forceNew: false,
      includeAggregated: true,
      includeCategorized: true,
      includeChunkSummaries: true,
      useEmbeddings: false,
      includeExistingRuleContent: true,
    };

    const rulePath = path.join(runsDir, runId, 'categorized', 'quality', 'documentation-standards.rules.mdc');
    const originalContent = await fs.readFile(rulePath, 'utf-8');

    const result = await runTargetedRuleWorkflow(options);
    result.ruleContent = '# Invalid Rule\nMissing frontmatter.';

    const promptDir = path.join(runsDir, runId, 'prompted');
    await fs.rm(promptDir, { recursive: true, force: true });
    await fs.mkdir(promptDir, { recursive: true });

    await expect(persistTargetedRuleArtifacts(result, options)).rejects.toThrow(
      'Generated rule failed validation'
    );

    const promptEntries = await fs.readdir(promptDir);
    expect(promptEntries.length).toBe(1);
    const latestPromptDir = path.join(promptDir, promptEntries[0]);
    const metadata = JSON.parse(
      await fs.readFile(path.join(latestPromptDir, 'metadata.json'), 'utf-8')
    ) as { validation: { status: string } };
    expect(metadata.validation.status).toBe('failed');

    const manifest = JSON.parse(await fs.readFile(path.join(runsDir, 'manifests', 'runs.json'), 'utf-8')) as {
      runs: Array<{ promptedRules?: unknown[] }>;
    };
    const latestEntry = manifest.runs.find(entry => entry.promptedRules && entry.promptedRules.length > 0);
    expect(latestEntry).toBeUndefined();

    const currentContent = await fs.readFile(rulePath, 'utf-8');
    expect(currentContent).toBe(originalContent);
  });

  it('supports end-to-end prompt command dry run', async () => {
    const options: PromptCommandOptions = {
      request: REQUEST_TEXT,
      runId,
      outputDir: runsDir,
      provider: 'mock',
      dryRun: true,
      autoConfirm: true,
      forceNew: false,
      includeAggregated: true,
      includeCategorized: true,
      includeChunkSummaries: true,
      useEmbeddings: false,
      planOnly: true,
      includeExistingRuleContent: true,
    };

    const result = await promptCommand(options);
    expect(result.dryRun).toBe(true);
    expect(result.ruleContent).toBeUndefined();
  });

  it('renders plan and produces critique when enabled', async () => {
    const options: PromptCommandOptions = {
      request: REQUEST_TEXT,
      runId,
      outputDir: runsDir,
      provider: 'mock',
      dryRun: false,
      autoConfirm: true,
      forceNew: false,
      includeAggregated: true,
      includeCategorized: true,
      includeChunkSummaries: true,
      useEmbeddings: false,
      includeExistingRuleContent: true,
      withPlan: true,
      enableCritique: true,
    };

    const result = await runTargetedRuleWorkflow(options);
    expect(result.planRendered).toBe(true);
    expect(result.seedGuidance?.id).toBe('quality/documentation-standards');
    expect(result.critique).toBeDefined();
    expect(result.critique?.notes.length).toBeGreaterThan(0);
  });

  it('creates a new rule when aggregation data is missing and confidence is low', async () => {
    const aggregationDir = path.join(runsDir, runId, 'aggregation');
    await fs.rm(path.join(aggregationDir, 'summary.md'), { force: true });
    await fs.rm(path.join(aggregationDir, 'clusters.json'), { force: true });

    const options: PromptCommandOptions = {
      request: 'Define release orchestration requirements for infrastructure changes',
      runId,
      outputDir: runsDir,
      provider: 'mock',
      dryRun: false,
      autoConfirm: true,
      forceNew: false,
      includeAggregated: true,
      includeCategorized: true,
      includeChunkSummaries: true,
      useEmbeddings: false,
      includeExistingRuleContent: true,
    };

    const context = await buildTargetedContext(options);
    expect(context.aggregationAvailable).toBe(false);

    const result = await runTargetedRuleWorkflow(options);
    expect(result.mode).toBe('create');
  });
});

async function setupRunFixture(runsDir: string, runId: string): Promise<void> {
  const runDir = path.join(runsDir, runId);
  const aggregationDir = path.join(runDir, 'aggregation');
  const categorizedDir = path.join(runDir, 'categorized', 'quality');
  const manifestsDir = path.join(runsDir, 'manifests');
  await fs.mkdir(aggregationDir, { recursive: true });
  await fs.mkdir(categorizedDir, { recursive: true });
  await fs.mkdir(manifestsDir, { recursive: true });
  await fs.mkdir(path.join(runDir, 'prompted'), { recursive: true });

  await fs.writeFile(
    path.join(aggregationDir, 'summary.md'),
    [
      '# Aggregated Repository Synthesis',
      '',
      '## Project writing standards',
      '- Documentation requires spacing around headings.',
      '- Avoid duplicate headings in markdown files.',
    ].join('\n'),
    'utf-8'
  );

  await fs.writeFile(
    path.join(aggregationDir, 'clusters.json'),
    JSON.stringify(
      {
        generatedAt: new Date().toISOString(),
        clusters: [
          {
            id: '1',
            label: 'Markdown Formatting',
            keywords: ['documentation', 'markdown', 'headings'],
            synopsis: 'Guidance for writing markdown documentation.',
            representativePoints: ['Enforce heading spacing'],
            highlightedPoints: ['Ensure single H1 per document'],
            chunkIds: [1],
            sources: [
              {
                chunkId: 1,
                sourceFile: 'docs/STYLE.md',
                summary: 'Markdown style guide requires heading spacing and unique titles.',
                bulletPoints: ['Add blank lines before headings', 'Avoid repeated headings'],
                keywords: ['markdown', 'spacing', 'heading'],
                importance: 4,
                tags: [],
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

  const rulePath = path.join(runsDir, runId, 'categorized', 'quality', 'documentation-standards.rules.mdc');
  await fs.mkdir(path.dirname(rulePath), { recursive: true });
  await fs.writeFile(
    rulePath,
    [
      '---',
      'description: >',
      '  Documentation standards for markdown content.',
      'globs:',
      '  - docs/**/*.md',
      'alwaysApply: false',
      '---',
      '# Documentation Standards & Markdown',
      '',
      '## Structure',
      '- Use clear hierarchy with unique headings.',
      '',
      '## Spacing',
      '- Provide blank lines before headings.',
    ].join('\n'),
    'utf-8'
  );

  await fs.writeFile(
    path.join(runsDir, 'manifests', 'runs.json'),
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

  await fs.writeFile(
    path.join(runsDir, runId, 'categorized', 'manifest.json'),
    JSON.stringify(
      {
        categories: [
          {
            id: 'documentation-standards',
            title: 'Documentation Standards & Markdown',
            description: 'Defines markdown usage practices.',
            group: 'quality',
            keyConcepts: ['markdown', 'headings', 'spacing'],
            relatedCategories: [],
            recommendedGlobs: ['docs/**/*.md'],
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


