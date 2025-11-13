import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { extractInsights } from '../insightExtractor.js';

const SAMPLE_CHUNK = `
<new_insights>
1. **Command Registry Enhancements**:
   - Lazy registration via \`CommandRegistry.register_lazy\`
   - Dependency checks before activation
2. **Testing Patterns**:
   - Use \`pytest.mark.parametrize\` for edge cases
</new_insights>

<cursorrules>
---
description: Example
globs:
alwaysApply: false
---
</cursorrules>
`;

describe('extractInsights', () => {
  let tempDir: string;

  beforeAll(async () => {
    tempDir = await fs.mkdtemp(path.join(os.tmpdir(), 'rulefy-test-'));
    const chunkPath = path.join(tempDir, 'cursorrules_chunk_1_of_2.md');
    await fs.writeFile(chunkPath, SAMPLE_CHUNK, 'utf-8');
  });

  afterAll(async () => {
    if (tempDir) {
      await fs.rm(tempDir, { recursive: true, force: true });
    }
  });

  it('extracts summaries, bullet points, and keywords', async () => {
    const insights = await extractInsights(tempDir);
    expect(insights).toHaveLength(1);

    const [insight] = insights;
    expect(insight.chunkId).toBe(1);
    expect(insight.summary).toContain('Command Registry Enhancements');
    expect(insight.bulletPoints.length).toBeGreaterThan(0);
    expect(insight.keywords.length).toBeGreaterThan(0);
  });
});

