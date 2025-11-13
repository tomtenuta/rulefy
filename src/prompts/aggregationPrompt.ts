import { AggregatedCluster, AggregationOptions } from '../types.js';

export function createAggregationPrompt(
  totalChunks: number,
  clusters: AggregatedCluster[],
  options: AggregationOptions
): string {
  const clusterDigest = clusters
    .map(cluster => {
      const synopsis = cluster.synopsis || cluster.representativePoints.slice(0, 2).join(' | ');
      const highlightLines = cluster.representativePoints.slice(0, 5).map(point => `- ${point}`).join('\n');
      const sourceSnippets = cluster.sources
        ?.slice(0, 2)
        .map(source => `  • [chunk ${source.chunkId}] ${source.summary}`)
        .join('\n');
      return [
        `### Cluster: ${cluster.label}`,
        `Chunks: ${cluster.chunkIds.join(', ')}`,
        cluster.keywords.length ? `Keywords: ${cluster.keywords.join(', ')}` : '',
        `Source Count: ${cluster.sources?.length ?? 0}`,
        cluster.criticalCount ? `Critical Sources: ${cluster.criticalCount}` : '',
        cluster.conflictCount ? `Conflicting Sources: ${cluster.conflictCount}` : '',
        synopsis ? `Synopsis: ${synopsis}` : '',
        highlightLines ? `Highlights:\n${highlightLines}` : '',
        sourceSnippets ? `Raw Summary Samples:\n${sourceSnippets}` : '',
      ].filter(Boolean).join('\n');
    })
    .join('\n\n');

  return `
You are a senior architect reviewing ${totalChunks} technical analysis summaries.

TASK: Synthesize these into a master outline that:
1. Combines related concepts without repetition
2. Preserves unique insights and edge cases
3. Highlights conflicts or version-specific differences
4. Maintains concrete examples where valuable

Structure your synthesis as:

## Architecture & Design Patterns
- Core principles
- Key architectural decisions
- Pattern usage

## Domain Logic & Business Rules
- Command structures
- Validation logic
- Workflow patterns

## Infrastructure & Integration
- Configuration management
- External services
- Deployment concerns

## Quality & Testing
- Testing strategies
- Coverage requirements
- Performance considerations

## Security & Compliance
- Authentication/authorization
- Encryption patterns
- Audit requirements

## Cross-Cutting Concerns
- Error handling
- Logging/monitoring
- Async patterns

## Notable Exceptions
- Legacy constraints
- Migration paths
- Technical debt

For each section:
- Use bullet points for principles
- Include ONE representative example if critical
- Mark conflicts with ⚠️
- Flag critical patterns with 🔴

Keep total output under ${options.maxOutputTokens} tokens.

${options.provider ? `(Model hint: ${options.provider})\n` : ''}Reference material:

${clusterDigest}
`;
}

