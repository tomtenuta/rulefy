import fs from 'node:fs/promises';
import path from 'node:path';
import Anthropic from '@anthropic-ai/sdk';
import pc from 'picocolors';
import { CategorizeOptions, AggregatedCluster, AggregatedSummary, AggregationOptions, ChunkInsight, ConflictInsight, HighlightedPoint, PreservedExample, RunPaths, SourceExcerpt } from './types.js';
import { clusterChunks } from './clustering.js';
import { createAggregationPrompt } from './prompts/aggregationPrompt.js';

const DEFAULT_AGGREGATION_OPTIONS: AggregationOptions = {
  chunkThreshold: 10,
  maxOutputTokens: 5000,
  preserveExamples: true,
  conflictDetection: true,
  provider: 'claude-opus-4-1-20250805',
  clusterSimilarity: 0.3,
  includeRawSources: true,
};

export function mergeAggregationOptions(
  options?: Partial<AggregationOptions>,
  fallback?: Partial<AggregationOptions>
): AggregationOptions {
  return {
    ...DEFAULT_AGGREGATION_OPTIONS,
    ...(fallback ?? {}),
    ...(options ?? {}),
  };
}

export function shouldAggregate(
  insights: ChunkInsight[],
  aggregationOptions?: Partial<AggregationOptions>
): boolean {
  const options = mergeAggregationOptions(aggregationOptions);
  return insights.length >= options.chunkThreshold;
}

export async function aggregateInsights(
  insights: ChunkInsight[],
  categorizeOptions: CategorizeOptions,
  aggregationOptions?: Partial<AggregationOptions>
): Promise<AggregatedSummary> {
  if (!process.env.ANTHROPIC_API_KEY) {
    throw new Error('ANTHROPIC_API_KEY environment variable is not set. Unable to run aggregation.');
  }

  const options = mergeAggregationOptions(
    aggregationOptions,
    {
      provider: categorizeOptions.provider,
      chunkThreshold: categorizeOptions.aggregationThreshold ?? DEFAULT_AGGREGATION_OPTIONS.chunkThreshold,
      clusterSimilarity: categorizeOptions.clusterSimilarity ?? DEFAULT_AGGREGATION_OPTIONS.clusterSimilarity,
    }
  );

  const client = new Anthropic({
    apiKey: process.env.ANTHROPIC_API_KEY,
  });

  const clusters = clusterChunks(insights, { similarityThreshold: options.clusterSimilarity });
  const includeRawSources = options.includeRawSources !== false;
  const aggregationPrompt = createAggregationZoomPrompt(insights.length, clusters, options, includeRawSources);

  console.log(pc.cyan('\n📊 Aggregating chunk insights for high-level synthesis...\n'));

  const response = await client.messages.create({
    model: options.provider ?? DEFAULT_AGGREGATION_OPTIONS.provider,
    max_tokens: Math.min(options.maxOutputTokens, 8000),
    temperature: 0.5,
    system: [
      'You are a principal software architect.',
      'Synthesize the provided analyses into a cohesive, actionable overview.',
      'Follow the requested structure and highlight conflicts explicitly.',
    ].join(' '),
    messages: [
      {
        role: 'user',
        content: aggregationPrompt,
      },
    ],
  });

  const llmSynthesis = response.content.map(part => ('text' in part ? part.text : '')).join('').trim();
  const conflictsFromText = options.conflictDetection ? extractConflicts(llmSynthesis, clusters) : [];
  const conflictsFromTags = gatherConflictsFromTags(clusters);
  const conflicts = mergeConflicts(conflictsFromText, conflictsFromTags);
  const examples = options.preserveExamples ? collectRepresentativeExamples(clusters) : [];

  const summaryMarkdown = buildHybridMarkdown(llmSynthesis, clusters, conflicts, examples, includeRawSources);
  const stats = calculateAggregationStats(clusters, conflicts);

  console.log(pc.green('✓ Aggregation summary generated'));

  return {
    summaryMarkdown,
    conflicts,
    clusters,
    examples,
    stats,
  };
}

function createAggregationZoomPrompt(
  totalChunks: number,
  clusters: AggregatedCluster[],
  options: AggregationOptions,
  includeRawSources: boolean
): string {
  return createAggregationPrompt(
    totalChunks,
    clusters.map(cluster => ({
      ...cluster,
      representativePoints: buildClusterHighlights(cluster),
      sources: includeRawSources ? cluster.sources : [],
      criticalCount: includeRawSources ? cluster.criticalCount : 0,
      conflictCount: includeRawSources ? cluster.conflictCount : 0,
    })) as AggregatedCluster[],
    options
  );
}

export async function writeAggregationArtifacts(summary: AggregatedSummary, runPaths: RunPaths): Promise<void> {
  const summaryPath = path.join(runPaths.aggregationDir, 'summary.md');
  await fs.writeFile(summaryPath, ensureTrailingNewline(summary.summaryMarkdown), 'utf-8');

  const clustersPath = path.join(runPaths.aggregationDir, 'clusters.json');
  await fs.writeFile(
    clustersPath,
    JSON.stringify(
      {
        generatedAt: new Date().toISOString(),
        stats: summary.stats,
        clusters: summary.clusters,
      },
      null,
      2
    ),
    'utf-8'
  );

  const conflictsPath = path.join(runPaths.aggregationDir, 'conflicts.md');
  if (summary.conflicts.length > 0) {
    const conflictsMarkdown = summary.conflicts
      .map(conflict => `- ${conflict.description}${formatConflictSources(conflict.chunkIds, summary.clusters)}`)
      .join('\n');
    await fs.writeFile(conflictsPath, ensureTrailingNewline(conflictsMarkdown), 'utf-8');
  } else {
    await fs.writeFile(conflictsPath, 'No conflicts detected.\n', 'utf-8');
  }

  const examplesPath = path.join(runPaths.aggregationDir, 'examples.md');
  if (summary.examples.length > 0) {
    const examplesMarkdown = summary.examples
      .map(example => `### Chunk ${example.chunkId} (${example.context})\n\n${example.example}`)
      .join('\n\n');
    await fs.writeFile(examplesPath, ensureTrailingNewline(examplesMarkdown), 'utf-8');
  } else {
    await fs.writeFile(examplesPath, 'No preserved examples.\n', 'utf-8');
  }

  const statsPath = path.join(runPaths.aggregationDir, 'stats.json');
  await fs.writeFile(statsPath, JSON.stringify(summary.stats, null, 2), 'utf-8');

  console.log(pc.green(`✓ Aggregation artifacts saved to ${path.relative(process.cwd(), runPaths.aggregationDir)}`));
}

function extractConflicts(summaryMarkdown: string, clusters: AggregatedCluster[]): ConflictInsight[] {
  const conflicts: ConflictInsight[] = [];
  const lines = summaryMarkdown.split(/\r?\n/);

  lines.forEach(line => {
    if (line.includes('⚠️')) {
      conflicts.push({
        description: line.replace(/^\s*[-*]\s*/, '').trim(),
        chunkIds: inferChunkIdsFromLine(line, clusters),
      });
    }
  });

  return conflicts;
}

function collectRepresentativeExamples(
  clusters: AggregatedCluster[]
): PreservedExample[] {
  const examples: PreservedExample[] = [];

  clusters.forEach(cluster => {
    for (const source of cluster.sources) {
      const exampleLine = source.bulletPoints.find(point => point.includes('```') || point.toLowerCase().includes('example'));
      if (exampleLine) {
        examples.push({
          chunkId: source.chunkId,
          context: cluster.label,
          example: exampleLine,
        });
        break;
      }
    }
  });

  return examples;
}

function inferChunkIdsFromLine(line: string, clusters: AggregatedCluster[]): number[] {
  const matchedCluster = clusters.find(cluster =>
    cluster.keywords.some(keyword => line.toLowerCase().includes(keyword.toLowerCase()))
  );

  if (matchedCluster) {
    return matchedCluster.chunkIds;
  }

  // fallback: include all chunk ids (rare)
  return clusters.flatMap(cluster => cluster.chunkIds);
}

function ensureTrailingNewline(text: string): string {
  return text.endsWith('\n') ? text : `${text}\n`;
}

function buildClusterHighlights(cluster: AggregatedCluster): string[] {
  const highlights: string[] = [];
  cluster.highlightedPoints.forEach(point => {
    const flagMarks = point.flags
      .map(flag => flag === 'critical' ? '🔴' : flag === 'conflict' ? '⚠️' : flag === 'legacy' ? '⚙️' : '')
      .filter(Boolean)
      .join(' ');
    const prefix = flagMarks ? `${flagMarks} ` : '';
    highlights.push(`${prefix}${point.text}`);
  });
  return highlights.length ? highlights : cluster.representativePoints;
}

function buildHybridMarkdown(
  llmSynthesis: string,
  clusters: AggregatedCluster[],
  conflicts: ConflictInsight[],
  examples: PreservedExample[],
  includeRawSources: boolean
): string {
  const lines: string[] = [];
  lines.push('# Aggregated Repository Synthesis');
  lines.push('');
  lines.push(llmSynthesis.trim());
  lines.push('');
  lines.push('---');
  lines.push('');

  clusters.forEach(cluster => {
    lines.push(`## ${cluster.label} (Cluster ${cluster.id})`);
    lines.push('');
    lines.push(`**Keywords:** ${cluster.keywords.join(', ')}`);
    lines.push('');
    lines.push('### Synthesized Highlights');
    const highlights = buildClusterHighlights(cluster);
    highlights.forEach(point => lines.push(`- ${point}`));
    lines.push('');

    if (includeRawSources && cluster.sources.length > 0) {
      lines.push('<details>');
      lines.push(`<summary>Source Excerpts (${cluster.sources.length})</summary>`);
      lines.push('');
      cluster.sources.forEach(source => {
        const flags = source.tags
          .map(tag => tag === 'critical' ? '🔴' : tag === 'conflict' ? '⚠️' : tag === 'legacy' ? '⚙️' : '')
          .filter(Boolean)
          .join(' ');
        lines.push(`#### Chunk ${source.chunkId} (${source.sourceFile}) ${flags}`);
        if (source.modifiedAt) {
          lines.push(`- Last Modified: ${source.modifiedAt}`);
        }
        lines.push(`- Importance: ${source.importance.toFixed(1)}/5`);
        lines.push(`- Summary: ${escapeMarkdown(source.summary)}`);
        lines.push('- Bullet Points:');
        source.bulletPoints.forEach(point => lines.push(`  - ${escapeMarkdown(point)}`));
        if (source.keywords.length) {
          lines.push(`- Keywords: ${source.keywords.join(', ')}`);
        }
        lines.push('');
      });
      lines.push('</details>');
      lines.push('');
    }
  });

  if (conflicts.length > 0) {
    lines.push('---');
    lines.push('');
    lines.push('## ⚠️ Conflict Summary');
    lines.push('');
    conflicts.forEach(conflict => {
      lines.push(`- ${conflict.description}${formatConflictSources(conflict.chunkIds, clusters)}`);
    });
    lines.push('');
  }

  if (includeRawSources && examples.length > 0) {
    lines.push('---');
    lines.push('');
    lines.push('## Example Snippets');
    lines.push('');
    examples.forEach(example => {
      lines.push(`- **Chunk ${example.chunkId} (${example.context})**`);
      lines.push(`  - ${escapeMarkdown(example.example)}`);
    });
    lines.push('');
  }

  return lines.join('\n');
}

function formatConflictSources(chunkIds: number[], clusters: AggregatedCluster[]): string {
  if (!chunkIds.length) return '';
  const relatedClusters = clusters.filter(cluster => cluster.chunkIds.some(id => chunkIds.includes(id)));
  if (!relatedClusters.length) return '';
  const refs = relatedClusters.map(cluster => `${cluster.label} (chunks: ${cluster.chunkIds.join(', ')})`);
  return ` — Sources: ${refs.join(' | ')}`;
}

function escapeMarkdown(text: string): string {
  return text.replace(/\*/g, '\\*').replace(/_/g, '\\_');
}

function calculateAggregationStats(
  clusters: AggregatedCluster[],
  conflicts: ConflictInsight[]
) {
  const rawSourceCount = clusters.reduce((acc, cluster) => acc + cluster.sources.length, 0);
  const criticalCount = clusters.reduce((acc, cluster) => acc + (cluster.criticalCount ?? 0), 0);
  const conflictCount = conflicts.length;
  const chunkSet = new Set<number>();
  clusters.forEach(cluster => cluster.chunkIds.forEach(id => chunkSet.add(id)));

  return {
    totalChunks: chunkSet.size,
    totalClusters: clusters.length,
    rawSourceCount,
    criticalCount,
    conflictCount,
  };
}

function gatherConflictsFromTags(clusters: AggregatedCluster[]): ConflictInsight[] {
  const conflicts: ConflictInsight[] = [];
  clusters.forEach(cluster => {
    const conflictSources = cluster.sources.filter(source => source.tags.includes('conflict'));
    if (conflictSources.length > 0) {
      conflicts.push({
        description: `Cluster ${cluster.id} (${cluster.label}) contains conflicting guidance`,
        chunkIds: conflictSources.map(source => source.chunkId),
      });
    }
  });
  return conflicts;
}

function mergeConflicts(
  textConflicts: ConflictInsight[],
  tagConflicts: ConflictInsight[]
): ConflictInsight[] {
  const merged = [...textConflicts];
  tagConflicts.forEach(conflict => {
    const existing = merged.find(entry => entry.description === conflict.description);
    if (existing) {
      existing.chunkIds = Array.from(new Set([...existing.chunkIds, ...conflict.chunkIds]));
    } else {
      merged.push(conflict);
    }
  });
  return merged;
}

