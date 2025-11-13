import Anthropic from '@anthropic-ai/sdk';
import pc from 'picocolors';
import {
  AggregatedCluster,
  CharterGenerationOptions,
  CharterPromptContext,
} from './types.js';

const DEFAULT_PROVIDER = 'claude-opus-4-1-20250805';

export const DEFAULT_CHARTER_OPTIONS: CharterGenerationOptions = {
  provider: DEFAULT_PROVIDER,
  includeAggregatedSummary: true,
  includeClusters: true,
  includeCategoryDirectory: true,
  maxSummaryCharacters: 4000,
  maxClusterHighlights: 5,
};

export async function generateCharterRule(
  context: CharterPromptContext,
  overrides?: Partial<CharterGenerationOptions>
): Promise<string> {
  if (!process.env.ANTHROPIC_API_KEY) {
    throw new Error('ANTHROPIC_API_KEY environment variable is not set. Unable to generate charter.');
  }

  const options = {
    ...DEFAULT_CHARTER_OPTIONS,
    ...(overrides ?? {}),
  };

  const prompt = buildCharterPrompt(context, options);

  const client = new Anthropic({
    apiKey: process.env.ANTHROPIC_API_KEY,
  });

  console.log(pc.cyan('\n🧭 Generating overarching charter rule...\n'));

  const response = await client.messages.create({
    model: options.provider ?? DEFAULT_PROVIDER,
    max_tokens: 6000,
    temperature: 0.4,
    system: [
      'You are a principled staff engineer writing a single Cursor .rules.mdc file.',
      'Deliver a concise overarching charter that captures project-wide guidance.',
      'Output ONLY valid .rules.mdc content. Do not wrap in additional commentary.',
      'Avoid duplicating fine-grained category details; instead reference category rule files.',
    ].join(' '),
    messages: [
      {
        role: 'user',
        content: prompt,
      },
    ],
  });

  const charter = response.content.map(part => ('text' in part ? part.text : '')).join('').trim();

  console.log(pc.green('✓ Charter rule generated'));

  return ensureTrailingNewline(charter);
}

function buildCharterPrompt(
  context: CharterPromptContext,
  options: CharterGenerationOptions
): string {
  const lines: string[] = [];

  lines.push(`Run ID: ${context.runId}`);
  lines.push(`Created At: ${context.createdAt}`);
  if (context.reviewStatus) {
    lines.push(`Review Status: ${context.reviewStatus}`);
  }
  if (context.notes?.length) {
    lines.push('Review Notes:');
    context.notes.forEach(note => lines.push(`- ${note}`));
  }
  if (context.options && Object.keys(context.options).length > 0) {
    lines.push('');
    lines.push('Generation Options:');
    for (const [key, value] of Object.entries(context.options)) {
      lines.push(`- ${key}: ${JSON.stringify(value)}`);
    }
  }

  if (context.stats) {
    lines.push('');
    lines.push('Run Statistics:');
    lines.push(`- Total Chunks: ${context.stats.totalChunks}`);
    lines.push(`- Total Clusters: ${context.stats.totalClusters}`);
    lines.push(`- Raw Source Excerpts: ${context.stats.rawSourceCount}`);
    lines.push(`- Critical Flags: ${context.stats.criticalCount}`);
    lines.push(`- Conflict Flags: ${context.stats.conflictCount}`);
  }

  if (options.includeAggregatedSummary && context.aggregatedSummaryMarkdown) {
    lines.push('');
    lines.push('=== Aggregated Synthesis (trimmed) ===');
    lines.push('');
    lines.push(trimSummary(context.aggregatedSummaryMarkdown, options.maxSummaryCharacters ?? 4000));
  }

  if (options.includeClusters && context.clusters?.length) {
    lines.push('');
    lines.push('=== Cluster Digest ===');
    lines.push('');
    const digest = formatClusterDigest(context.clusters, options.maxClusterHighlights ?? 5);
    lines.push(digest);
  }

  if (options.includeCategoryDirectory && context.categories.length) {
    lines.push('');
    lines.push('=== Category Directory ===');
    lines.push('');
    context.categories.forEach(category => {
      lines.push(`- [${category.group}] ${category.title} (${category.id})`);
      lines.push(`  - Description: ${category.description}`);
      if (category.keyConcepts.length) {
        lines.push(`  - Key Concepts: ${category.keyConcepts.join(', ')}`);
      }
      lines.push(`  - Rule File: ${category.rulePath}`);
    });
  }

  lines.push('');
  lines.push('TASK: Draft a single overarching Cursor rule (.rules.mdc) that:');
  lines.push('- Summarizes the project purpose, architecture and guiding principles.');
  lines.push('- Captures shared tooling, workflows, release strategy, testing, and security expectations.');
  lines.push('- References category rule files instead of repeating their detailed guidance.');
  lines.push('- Provides instructions for how to combine this charter with domain rules inside Cursor.');
  lines.push('- Stays within a pragmatic length (<3k words) while remaining comprehensive.');
  lines.push('- Uses YAML frontmatter with description/globs/alwaysApply and well-structured sections.');

  return lines.join('\n');
}

function trimSummary(summary: string, maxChars: number): string {
  if (!summary) return '';
  const withoutDetails = summary.replace(/<details>[\s\S]*?<\/details>/g, '[Source excerpts omitted for brevity]');
  if (withoutDetails.length <= maxChars) {
    return withoutDetails.trim();
  }
  return `${withoutDetails.slice(0, maxChars).trim()}\n\n[... trimmed ...]`;
}

function formatClusterDigest(clusters: AggregatedCluster[], maxHighlights: number): string {
  const lines: string[] = [];
  clusters.forEach(cluster => {
    lines.push(`Cluster ${cluster.id} — ${cluster.label}`);
    if (cluster.keywords.length) {
      lines.push(`  Keywords: ${cluster.keywords.slice(0, 12).join(', ')}`);
    }
    const highlights = (cluster.highlightedPoints ?? []).map(point => point.text).filter(Boolean);
    const representative = cluster.representativePoints ?? [];
    const merged = [...highlights, ...representative].filter(Boolean);
    if (merged.length) {
      lines.push(`  Highlights: ${merged.slice(0, maxHighlights).join(' | ')}`);
    }
    lines.push('');
  });
  return lines.join('\n').trim();
}

function ensureTrailingNewline(text: string): string {
  return text.endsWith('\n') ? text : `${text}\n`;
}

