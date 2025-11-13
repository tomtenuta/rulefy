import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { buildTargetedContext } from '../../context/targetedContext.js';
import { registerSpec } from '../../specs/specRegistry.js';
import type { PromptCommandOptions } from '../../types.js';

describe('spec-aware context builder', () => {
  let tempRoot: string;
  let runsDir: string;

  beforeEach(async () => {
    tempRoot = await fs.mkdtemp(path.join(os.tmpdir(), 'rulefy-spec-context-'));
    runsDir = path.join(tempRoot, 'rulefy_runs');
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
              text: '<p>Atuin runbooks unify documentation and automation.</p>',
            },
            {
              location: '#blocks/executable',
              title: 'Executable Blocks',
              text: '<p>Executable blocks run scripts and commands with captured output.</p>',
            },
          ],
        },
        null,
        2
      ),
      'utf-8'
    );

    await registerSpec({
      id: 'atuin-desktop',
      sourcePath: specSource,
      outputRoot: tempRoot,
      title: 'Atuin Desktop Spec',
      description: 'Guidance for executable runbook creation.',
      tags: ['atuin', 'runbooks', 'blocks'],
    });
  });

  afterEach(async () => {
    await fs.rm(tempRoot, { recursive: true, force: true });
  });

  it('injects spec segments when specId is provided', async () => {
    const options: PromptCommandOptions = {
      request: 'Write a rule for Atuin runbook development',
      runId: 'latest',
      outputDir: runsDir,
      provider: 'mock',
      autoConfirm: true,
      dryRun: false,
      forceNew: false,
      includeAggregated: false,
      includeCategorized: false,
      includeChunkSummaries: false,
      specId: 'atuin-desktop',
      specOutputDir: tempRoot,
    };

    const context = await buildTargetedContext(options);

    expect(context.specContext?.id).toBe('atuin-desktop');
    const specSegments = context.segments.filter(segment => segment.type === 'spec-segment');
    expect(specSegments.length).toBeGreaterThan(0);
    expect(specSegments.every(segment => segment.tokens > 0)).toBe(true);
    const specContextSegments = context.specContext?.segments?.length ?? 0;
    expect(specContextSegments).toBeGreaterThanOrEqual(specSegments.length);
  });
});

