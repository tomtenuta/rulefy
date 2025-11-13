import Anthropic from '@anthropic-ai/sdk';
import pc from 'picocolors';
import { AggregatedSummary, CategorizeOptions, CategoryDefinition, ChunkInsight } from './types.js';

interface CategorizationResponse {
  categories: Array<{
    id: string;
    title: string;
    description: string;
    group: string;
    keyConcepts: string[];
    insightIds: number[];
    relatedCategories?: string[];
    recommendedGlobs?: string[];
  }>;
}

const DEFAULT_PROVIDER = 'claude-opus-4-1-20250805';

export async function categorizeInsights(
  insights: ChunkInsight[],
  options: CategorizeOptions,
  aggregatedSummary?: AggregatedSummary
): Promise<CategoryDefinition[]> {
  if (!process.env.ANTHROPIC_API_KEY) {
    throw new Error('ANTHROPIC_API_KEY environment variable is not set. Unable to run categorization.');
  }

  const provider = options.provider || DEFAULT_PROVIDER;
  const client = new Anthropic({ apiKey: process.env.ANTHROPIC_API_KEY });

  const digest = buildInsightDigest(insights, options.includeRawSources);
  const prompt = buildCategorizationPrompt(digest, options, aggregatedSummary);

  console.log(pc.cyan('\n🤖 Discovering intelligent rule categories...\n'));

  const response = await client.messages.create({
    model: provider,
    max_tokens: 4000,
    temperature: 0.7,
    system: [
      'You are an elite software architect and rule author.',
      'Analyze the provided insights holistically.',
      'Return ONLY valid JSON that conforms to the specified schema.',
      'The JSON must be parsable by JSON.parse with no trailing text.'
    ].join(' '),
    messages: [
      {
        role: 'user',
        content: prompt
      }
    ]
  });

  const textContent = response.content.map(part => ('text' in part ? part.text : '')).join('').trim();
  const jsonText = extractJsonBlock(textContent);

  let parsed: CategorizationResponse;
  try {
    parsed = JSON.parse(jsonText) as CategorizationResponse;
  } catch (error) {
    throw new Error(`Failed to parse categorization JSON response: ${(error as Error).message}\nResponse:\n${textContent}`);
  }

  if (!parsed.categories || parsed.categories.length === 0) {
    throw new Error('Categorization response did not include any categories.');
  }

  console.log(pc.green(`✓ Identified ${parsed.categories.length} high-level categories`));

  return parsed.categories.map(category => ({
    id: sanitizeId(category.id),
    title: category.title,
    description: category.description,
    group: category.group || 'uncategorized',
    keyConcepts: category.keyConcepts ?? [],
    insightIds: Array.from(new Set(category.insightIds ?? [])).filter(id => Number.isInteger(id)),
    relatedCategories: category.relatedCategories ?? [],
    recommendedGlobs: category.recommendedGlobs ?? []
  }));
}

function buildInsightDigest(insights: ChunkInsight[], includeRaw: boolean): string {
  return insights
    .map(insight => {
      const bullets = includeRaw
        ? insight.bulletPoints.slice(0, 6).map(point => `- ${point}`).join('\n')
        : '';
      return [
        `CHUNK ${insight.chunkId} (${insight.sourceFile})`,
        `SUMMARY: ${insight.summary}`,
        insight.importanceScore ? `IMPORTANCE: ${insight.importanceScore.toFixed(1)}/5` : '',
        insight.modifiedAt ? `LAST MODIFIED: ${insight.modifiedAt}` : '',
        bullets ? `HIGHLIGHTS:\n${bullets}` : '',
        insight.keywords.length ? `KEYWORDS: ${insight.keywords.join(', ')}` : ''
      ].filter(Boolean).join('\n');
    })
    .join('\n\n');
}

function buildCategorizationPrompt(
  digest: string,
  options: CategorizeOptions,
  aggregatedSummary?: AggregatedSummary
): string {
  const aggregatedSection = aggregatedSummary
    ? buildAggregatedPromptSection(aggregatedSummary, options.includeRawSources)
    : '';

  const maxCategories = options.maxCategories ?? 40;
  const minSize = options.minCategorySize;
  const synthesisLevel = options.synthesisLevel;
  const standardsFlag = options.industryStandards ? 'Yes' : 'Optional';

  return `
${aggregatedSection ? `${aggregatedSection}\n\n` : ''}
Analyze the following repository insights and design an optimal suite of Cursor AI rule categories.

Insights:
${digest}

Requirements:
- Holistically review ALL insights before deciding on categories.
- Discover natural groupings; do NOT rely on predetermined categories.
- Prefer 10-25 categories (maximum ${maxCategories}) unless justified otherwise.
- Each category must contain at least ${minSize} insights unless a critical niche is identified.
- Maintain big-picture coherence with cross-cutting concepts and layered architecture.
- Synthesis level target: ${synthesisLevel}/10 (where 10 = deep cross-chunk synthesis and thematic insight).
- Industry standard alignment: ${standardsFlag}. Consider Domain-Driven Design, Clean Architecture, SOLID, and modern Python best practices.

Return JSON exactly matching this TypeScript type:
{
  "categories": Array<{
    "id": string;                // kebab-case identifier, e.g., "testing-strategy"
    "title": string;             // human-readable title
    "description": string;       // 2-3 sentence overview
    "group": string;             // high level cluster (core, domain, infrastructure, quality, cross_cutting, etc.)
    "keyConcepts": string[];     // major keywords
    "insightIds": number[];      // chunk identifiers contributing to this category
    "relatedCategories"?: string[]; // ids of related categories
    "recommendedGlobs"?: string[];  // suggested file globs for the rule
  }>
}

Ensure:
- Insight IDs map to the CHUNK numbers provided.
- Categories cover the entire insight space with minimal overlap.
- Related categories highlight cross-cutting dependencies.
- JSON is valid and contains no trailing commentary.
`;
}

function buildAggregatedPromptSection(summary: AggregatedSummary, includeRawSources: boolean): string {
  const [synthesisSection] = summary.summaryMarkdown.split('---');
  const clusterLines = summary.clusters
    .map(cluster => {
      const highlights = cluster.highlightedPoints.length
        ? cluster.highlightedPoints.slice(0, 5).map(point => `${point.flags.join(' ')} ${point.text}`.trim()).join('\n  ')
        : cluster.representativePoints.slice(0, 5).join('\n  ');
      const rawSection = includeRawSources
        ? cluster.sources
            .slice(0, 2)
            .map(source => `    • CHUNK ${source.chunkId}: ${source.summary}`)
            .join('\n')
        : '';
      return [
        `- ${cluster.label} (chunks: ${cluster.chunkIds.join(', ')})`,
        `  Highlights:\n  ${highlights}`,
        rawSection ? `  Raw excerpts:\n${rawSection}` : '',
      ]
        .filter(Boolean)
        .join('\n');
    })
    .join('\n');

  const conflictLines = summary.conflicts.map(conflict => `- ${conflict.description}`).join('\n');

  return [
    '### Aggregated Master Summary',
    synthesisSection.trim(),
    summary.stats ? `Stats: ${summary.stats.totalClusters} clusters, ${summary.stats.totalChunks} chunks, ${summary.stats.rawSourceCount} raw sources` : '',
    '',
    '### Cluster Overview',
    clusterLines,
    summary.conflicts.length ? `\n### Highlighted Conflicts\n${conflictLines}` : '',
  ]
    .filter(block => block !== '')
    .join('\n');
}

function extractJsonBlock(text: string): string {
  const start = text.indexOf('{');
  const end = text.lastIndexOf('}');
  if (start === -1 || end === -1 || end <= start) {
    throw new Error('Could not locate JSON object in AI response.');
  }
  return text.slice(start, end + 1);
}

function sanitizeId(id: string): string {
  return id
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
}

