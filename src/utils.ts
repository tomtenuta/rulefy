import { CategoryDefinition, ChunkInsight } from './types.js';

export function gatherCategoryInsights(
  category: CategoryDefinition,
  insightMap: Map<number, ChunkInsight>
): ChunkInsight[] {
  const mapped = category.insightIds
    .map(id => insightMap.get(id))
    .filter((insight): insight is ChunkInsight => Boolean(insight));

  if (mapped.length > 0) {
    return mapped;
  }

  return Array.from(insightMap.values());
}

