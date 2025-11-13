import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { writeAggregationArtifacts } from '../aggregator.js';
import { AggregatedCluster, AggregatedSummary, ConflictInsight, PreservedExample, RunPaths } from '../types.js';

describe('writeAggregationArtifacts', () => {
  let tempDir: string;
  let runPaths: RunPaths;

  beforeAll(async () => {
    tempDir = await fs.mkdtemp(path.join(os.tmpdir(), 'rulefy-agg-test-'));
    runPaths = {
      runId: 'run-test',
      baseRunDir: tempDir,
      aggregationDir: path.join(tempDir, 'aggregation'),
      categorizedDir: path.join(tempDir, 'categorized'),
      manifestsDir: path.join(tempDir, 'manifests'),
      charterDir: path.join(tempDir, 'charter'),
      promptedDir: path.join(tempDir, 'prompted'),
    };
    await fs.mkdir(runPaths.aggregationDir, { recursive: true });
    await fs.mkdir(runPaths.charterDir, { recursive: true });
    await fs.mkdir(runPaths.promptedDir, { recursive: true });
  });

  afterAll(async () => {
    await fs.rm(tempDir, { recursive: true, force: true });
  });

  it('writes enriched aggregation artifacts with raw context', async () => {
    const clusters: AggregatedCluster[] = [
      {
        id: 'cluster-1',
        label: 'Command / Management',
        keywords: ['command', 'management'],
        chunkIds: [1, 2],
        synopsis: 'Command related patterns',
        representativePoints: ['- CLI command patterns', '- Shared context'],
        highlightedPoints: [
          { text: 'CLI command patterns', importance: 4, flags: ['critical'] },
          { text: 'Shared context passing', importance: 3, flags: [] },
        ],
        sources: [
          {
            chunkId: 1,
            sourceFile: 'chunk-1.md',
            sourcePath: '/fake/chunk-1.md',
            summary: 'CLI command patterns',
            bulletPoints: ['Use Click groups', 'Support fallback callbacks'],
            keywords: ['cli', 'command'],
            importance: 4,
            tags: ['critical'],
            modifiedAt: new Date().toISOString(),
          },
        ],
        crossReferences: [],
        criticalCount: 1,
        conflictCount: 0,
      },
    ];

    const conflicts: ConflictInsight[] = [];
    const examples: PreservedExample[] = [];

    const summaryMarkdown = '# Aggregated\n\n- Sample content\n\n<details>\n<summary>Source Excerpts (1)</summary>\n\nExample excerpt\n</details>';
    const summary: AggregatedSummary = {
      summaryMarkdown,
      clusters,
      conflicts,
      examples,
      stats: {
        totalChunks: 2,
        totalClusters: 1,
        rawSourceCount: 1,
        criticalCount: 1,
        conflictCount: 0,
      },
    };

    await writeAggregationArtifacts(summary, runPaths);

    const summaryFile = await fs.readFile(path.join(runPaths.aggregationDir, 'summary.md'), 'utf-8');
    expect(summaryFile).toContain('Sample content');
    expect(summaryFile).toContain('Source Excerpts');

    const clustersFile = await fs.readFile(path.join(runPaths.aggregationDir, 'clusters.json'), 'utf-8');
    const parsed = JSON.parse(clustersFile);
    expect(parsed.stats.rawSourceCount).toBe(1);
    expect(parsed.clusters[0].sources[0].summary).toContain('CLI command patterns');
  });
});

