import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { loadSpecManifest, loadSpecSegments, registerSpec } from '../../specs/specRegistry.js';

describe('spec registry', () => {
  let tempRoot: string;

  beforeEach(async () => {
    tempRoot = await fs.mkdtemp(path.join(os.tmpdir(), 'rulefy-spec-'));
  });

  afterEach(async () => {
    await fs.rm(tempRoot, { recursive: true, force: true });
  });

  it('registers a docsearch JSON spec and writes manifest + segment files', async () => {
    const specSource = path.join(tempRoot, 'atuin_docs.json');
    const specContent = JSON.stringify(
      {
        docs: [
          {
            location: '#overview',
            title: 'Overview',
            text: '<p>Runbooks orchestrate executable automation with documentation.</p>',
          },
          {
            location: '#blocks/terminal',
            title: 'Terminal Block',
            text: '<p>Terminal blocks execute interactive shell sessions.</p>',
          },
        ],
      },
      null,
      2
    );
    await fs.writeFile(specSource, specContent, 'utf-8');

    const manifest = await registerSpec({
      id: 'atuin-desktop',
      sourcePath: specSource,
      outputRoot: tempRoot,
      title: 'Atuin Desktop Specification',
      description: 'Executable runbook authoring guidance.',
    });

    expect(manifest.id).toBe('atuin-desktop');
    expect(manifest.stats.segmentCount).toBe(2);
    const manifestOnDisk = await loadSpecManifest('atuin-desktop', { outputRoot: tempRoot });
    expect(manifestOnDisk?.title).toBe('Atuin Desktop Specification');

    const segments = await loadSpecSegments('atuin-desktop', { outputRoot: tempRoot });
    expect(segments).toHaveLength(2);
    for (const segment of segments) {
      const segmentPath = path.join(tempRoot, manifest.id, 'segments', `${segment.id}.md`);
      const segmentContents = await fs.readFile(segmentPath, 'utf-8');
      expect(segmentContents).toContain(`# ${segment.title}`);
    }
  });
});


