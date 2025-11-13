import { AggregatedCluster, ChunkInsight, ClusterOptions, SourceExcerpt } from './types.js';

interface InternalCluster {
  id: string;
  chunkIds: number[];
  keywordCounts: Map<string, number>;
  keywordSet: Set<string>;
  summaries: string[];
  bulletPoints: string[];
  sources: SourceExcerpt[];
}

const DEFAULT_CLUSTER_OPTIONS: ClusterOptions = {
  similarityThreshold: 0.3,
  maxClusterSize: undefined,
};

export function clusterChunks(
  insights: ChunkInsight[],
  options?: Partial<ClusterOptions>
): AggregatedCluster[] {
  if (insights.length === 0) {
    return [];
  }

  const config: ClusterOptions = {
    ...DEFAULT_CLUSTER_OPTIONS,
    ...(options ?? {}),
  };

  const clusters: InternalCluster[] = [];

  const records = insights.map(insight => ({
    insight,
    keywords: new Set(insight.keywords.map(keyword => keyword.toLowerCase())),
  }));

  let clusterCounter = 1;

  for (const record of records) {
    const { insight, keywords } = record;

    if (keywords.size === 0) {
      insight.keywords = deriveKeywordsFromInsight(insight);
      insight.keywords.forEach(keyword => keywords.add(keyword.toLowerCase()));
    }

    let bestCluster: InternalCluster | null = null;
    let bestScore = 0;

    for (const cluster of clusters) {
      if (config.maxClusterSize && cluster.chunkIds.length >= config.maxClusterSize) {
        continue;
      }

      const score = jaccardSimilarity(keywords, cluster.keywordSet);

      if (score > bestScore) {
        bestScore = score;
        bestCluster = cluster;
      }
    }

    if (bestCluster && bestScore >= config.similarityThreshold) {
      addToCluster(bestCluster, insight, keywords);
    } else {
      const keywordMap = buildKeywordMap(keywords);
      const newCluster: InternalCluster = {
        id: `cluster-${clusterCounter++}`,
        chunkIds: [insight.chunkId],
        keywordCounts: keywordMap,
        keywordSet: new Set(keywordMap.keys()),
        summaries: [insight.summary],
        bulletPoints: insight.bulletPoints.slice(0, 8),
        sources: [buildSourceExcerpt(insight)],
      };

      clusters.push(newCluster);
    }
  }

  return clusters.map(toAggregatedCluster);
}

function addToCluster(
  cluster: InternalCluster,
  insight: ChunkInsight,
  keywords: Set<string>
) {
  cluster.chunkIds.push(insight.chunkId);
  cluster.summaries.push(insight.summary);

  insight.bulletPoints.slice(0, 8).forEach(point => {
    if (!cluster.bulletPoints.includes(point)) {
      cluster.bulletPoints.push(point);
    }
  });

  keywords.forEach(keyword => {
    cluster.keywordCounts.set(keyword, (cluster.keywordCounts.get(keyword) ?? 0) + 1);
    cluster.keywordSet.add(keyword);
  });

  cluster.sources.push(buildSourceExcerpt(insight));
}

function buildKeywordMap(keywords: Set<string>): Map<string, number> {
  const map = new Map<string, number>();
  keywords.forEach(keyword => map.set(keyword, 1));
  return map;
}

function deriveKeywordsFromInsight(insight: ChunkInsight): string[] {
  const text = `${insight.summary} ${insight.bulletPoints.join(' ')}`.toLowerCase();
  const matches = text.match(/[a-z][\w-]{3,}/g) ?? [];
  const frequency = new Map<string, number>();

  matches.forEach(token => {
    frequency.set(token, (frequency.get(token) ?? 0) + 1);
  });

  return Array.from(frequency.entries())
    .sort((a, b) => b[1] - a[1])
    .slice(0, 8)
    .map(([token]) => token);
}

function jaccardSimilarity(setA: Set<string>, setB: Set<string>): number {
  if (setA.size === 0 || setB.size === 0) {
    return 0;
  }

  let intersection = 0;

  for (const value of setA) {
    if (setB.has(value)) {
      intersection += 1;
    }
  }

  const union = new Set([...setA, ...setB]);
  return intersection / union.size;
}

function toAggregatedCluster(cluster: InternalCluster): AggregatedCluster {
  const keywords = Array.from(cluster.keywordCounts.entries())
    .sort((a, b) => b[1] - a[1])
    .slice(0, 5)
    .map(([keyword]) => keyword);

  const label = keywords.length > 0
    ? keywords
        .slice(0, 3)
        .map(capitalizeKeyword)
        .join(' / ')
    : `Cluster ${cluster.id}`;

  const synopsis = cluster.summaries[0] ?? '';

  return {
    id: cluster.id,
    label,
    keywords,
    chunkIds: cluster.chunkIds,
    synopsis,
    representativePoints: cluster.bulletPoints.slice(0, 10),
    highlightedPoints: cluster.sources
      .flatMap(source =>
        source.bulletPoints.slice(0, 3).map(text => ({
          text,
          importance: source.importance,
          flags: source.tags,
        }))
      )
      .slice(0, 20),
    sources: cluster.sources,
    crossReferences: [],
    criticalCount: cluster.sources.filter(source => source.tags.includes('critical')).length,
    conflictCount: cluster.sources.filter(source => source.tags.includes('conflict')).length,
  };
}

function capitalizeKeyword(keyword: string): string {
  if (!keyword.length) return keyword;
  return keyword[0].toUpperCase() + keyword.slice(1);
}

function buildSourceExcerpt(insight: ChunkInsight): SourceExcerpt {
  const tags: string[] = [];
  const normalizedSummary = insight.summary.toLowerCase();
  if (normalizedSummary.includes('security') || normalizedSummary.includes('encryption') || normalizedSummary.includes('secret')) {
    tags.push('critical');
  }
  if (normalizedSummary.includes('legacy') || normalizedSummary.includes('deprecated')) {
    tags.push('legacy');
  }
  if (normalizedSummary.includes('conflict') || normalizedSummary.includes('warning')) {
    tags.push('conflict');
  }

  return {
    chunkId: insight.chunkId,
    sourceFile: insight.sourceFile,
    sourcePath: insight.sourcePath,
    summary: insight.summary,
    bulletPoints: insight.bulletPoints,
    keywords: insight.keywords,
    importance: insight.importanceScore ?? 3,
    tags,
    modifiedAt: insight.modifiedAt,
  };
}

