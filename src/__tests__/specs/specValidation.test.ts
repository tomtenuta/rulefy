import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { registerSpec } from '../../specs/specRegistry.js';
import type { SpecManifest, SpecSegment } from '../../specs/specRegistry.js';
import { persistTargetedRuleArtifacts } from '../../promptPersistence.js';
import type { PromptCommandOptions, TargetedRuleGenerationResult } from '../../types.js';

describe('spec-aware validation', () => {
  let tempRoot: string;
  let runsDir: string;
  let specManifestPath: string;

  beforeEach(async () => {
    tempRoot = await fs.mkdtemp(path.join(os.tmpdir(), 'rulefy-spec-validate-'));
    runsDir = path.join(tempRoot, 'runs');
    await fs.mkdir(runsDir, { recursive: true });

    const specSource = path.join(tempRoot, 'spec.json');
    await fs.writeFile(
      specSource,
      JSON.stringify(
        {
          docs: [
            {
              location: '#core-principles',
              title: 'Core Principles',
              text: '<p>Spec-driven sections must be honored.</p>',
            },
          ],
        },
        null,
        2
      ),
      'utf-8'
    );

    const manifest = await registerSpec({
      id: 'atuin-desktop',
      sourcePath: specSource,
      outputRoot: tempRoot,
      title: 'Atuin Desktop Spec',
      description: 'Guidance for runbook creation.',
      metadata: {
        requiredSections: ['Spec Overview'],
        requiredKeywords: ['runbook'],
      },
    });
    specManifestPath = path.join(tempRoot, manifest.id, 'manifest.json');
  });

  afterEach(async () => {
    await fs.rm(tempRoot, { recursive: true, force: true });
  });

  async function createResult(ruleContent: string): Promise<{
    result: TargetedRuleGenerationResult;
    options: PromptCommandOptions;
    specTitle: string;
  }> {
    const manifestContent = JSON.parse(
      await fs.readFile(specManifestPath, 'utf-8')
    ) as SpecManifest;

    const specDir = path.join(tempRoot, manifestContent.id);
    const segments = JSON.parse(
      await fs.readFile(path.join(specDir, manifestContent.segmentsFile), 'utf-8')
    ) as SpecSegment[];

    const specContext = {
      id: manifestContent.id,
      title: manifestContent.title,
      manifest: manifestContent,
      segments,
      registryDir: specDir,
      segmentsDir: path.join(specDir, manifestContent.segmentsPath),
    };

    const result: TargetedRuleGenerationResult = {
      mode: 'create',
      request: 'Write an Atuin rule',
      provider: 'mock',
      context: {
        request: 'Write an Atuin rule',
        runId: undefined,
        runsDir,
        manifestEntry: undefined,
        segments: [],
        totalTokens: 0,
        truncated: false,
        maxContextTokens: undefined,
        missingArtifacts: [],
        existingRule: undefined,
        includeAggregated: false,
        includeCategorized: false,
        includeChunkSummaries: false,
        aggregationAvailable: true,
        matchedCategoryProfiles: [],
        embeddingSummary: undefined,
        seedGuidanceId: undefined,
        specContext,
      },
      ruleContent,
      dryRun: false,
      autoConfirmed: true,
      planRendered: true,
    };

    const options: PromptCommandOptions = {
      request: 'Write an Atuin rule',
      runId: 'latest',
      outputDir: runsDir,
      provider: 'mock',
      autoConfirm: true,
      dryRun: false,
      includeAggregated: false,
      includeCategorized: false,
      includeChunkSummaries: false,
      specId: 'atuin-desktop',
      specOutputDir: tempRoot,
    };

    return { result, options, specTitle: manifestContent.title ?? manifestContent.id };
  }

  it('records warnings when rule omits spec references and required sections', async () => {
    const ruleContent = `---
description: Example rule
globs:
  - "**/*.md"
alwaysApply: false
---
# Core Principles
- Align runbooks with operator needs.
`;

    const { result, options } = await createResult(ruleContent);

    const artifacts = await persistTargetedRuleArtifacts(result, options);
    const metadataPath = path.join(artifacts.promptDirectory, 'metadata.json');
    const metadata = JSON.parse(await fs.readFile(metadataPath, 'utf-8')) as {
      validation: { status: string; issues: string[] };
    };

    expect(metadata.validation.status).toBe('passed');
    expect(metadata.validation.issues.some(issue => issue.includes('Warning'))).toBe(true);
  });

  it('passes validation when rule references spec and required sections', async () => {
    const ruleContent = `---
description: Example rule referencing spec
globs:
  - "**/*.md"
alwaysApply: false
---
# Spec Overview
The ${'Atuin Desktop Spec'} outlines how every runbook should blend documentation and automation.

# Core Principles
- Ensure each runbook references the Atuin Desktop Spec and documents operator intent.
- Highlight runbook automation alongside manual steps for runbook consumers.
`;

    const { result, options, specTitle } = await createResult(ruleContent);

    const augmentedRule = ruleContent.replace('Atuin Desktop Spec', specTitle);
    result.ruleContent = augmentedRule;

    await expect(persistTargetedRuleArtifacts(result, options)).resolves.toBeDefined();
  });
});

