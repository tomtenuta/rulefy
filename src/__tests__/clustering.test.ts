import { describe, expect, it } from 'vitest';
import { clusterChunks } from '../clustering.js';
import { shouldAggregate } from '../aggregator.js';
import { ChunkInsight } from '../types.js';

const makeInsight = (id: number, keywords: string[], summary: string, bullets: string[]): ChunkInsight => ({
  chunkId: id,
  sourceFile: `chunk-${id}.md`,
  sourcePath: `/fake/path/chunk-${id}.md`,
  summary,
  bulletPoints: bullets,
  keywords,
  rawContent: `${summary}\n${bullets.join('\n')}`,
  modifiedAt: new Date().toISOString(),
  importanceScore: 3,
});

describe('clusterChunks', () => {
  it('groups related insights based on keyword similarity', () => {
    const insights: ChunkInsight[] = [
      makeInsight(1, ['cli', 'command', 'click'], 'CLI command patterns', ['Use Click command groups']),
      makeInsight(2, ['cli', 'command', 'options'], 'CLI command options', ['Support short and long flags']),
      makeInsight(3, ['testing', 'pytest', 'fixture'], 'Testing strategy', ['Use pytest fixtures for setup']),
    ];

    const clusters = clusterChunks(insights, { similarityThreshold: 0.2 });

    expect(clusters.length).toBe(2);

    const cliCluster = clusters.find(cluster => cluster.keywords.includes('cli'));
    expect(cliCluster).toBeDefined();
    expect(cliCluster?.chunkIds).toEqual(expect.arrayContaining([1, 2]));
    expect(cliCluster?.sources.length).toBe(2);
    expect(cliCluster?.highlightedPoints.length).toBeGreaterThan(0);

    const testingCluster = clusters.find(cluster => cluster.keywords.includes('testing'));
    expect(testingCluster).toBeDefined();
    expect(testingCluster?.chunkIds).toEqual([3]);
    expect(testingCluster?.sources[0].summary).toContain('Testing strategy');
  });
});

describe('shouldAggregate', () => {
  it('returns false when chunk count below threshold', () => {
    const insights: ChunkInsight[] = [
      makeInsight(1, ['a'], 'summary', ['detail']),
      makeInsight(2, ['b'], 'summary', ['detail']),
    ];

    expect(shouldAggregate(insights, { chunkThreshold: 3 })).toBe(false);
  });

  it('returns true when chunk count meets threshold', () => {
    const insights: ChunkInsight[] = [
      makeInsight(1, ['a'], 'summary', ['detail']),
      makeInsight(2, ['b'], 'summary', ['detail']),
      makeInsight(3, ['c'], 'summary', ['detail']),
    ];

    expect(shouldAggregate(insights, { chunkThreshold: 3 })).toBe(true);
  });
});

