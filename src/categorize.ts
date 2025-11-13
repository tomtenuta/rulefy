import fs from 'node:fs/promises';
import path from 'node:path';
import pc from 'picocolors';
import { aggregateInsights, mergeAggregationOptions, shouldAggregate, writeAggregationArtifacts } from './aggregator.js';
import { DEFAULT_CHARTER_OPTIONS, generateCharterRule } from './charterGenerator.js';
import { categorizeInsights } from './aiCategorizer.js';
import { extractInsights } from './insightExtractor.js';
import { synthesizeRules } from './ruleSynthesizer.js';
import { generateRunId, prepareRunDirectories, writeRunManifest } from './runId.js';
import {
  AggregatedSummary,
  AggregationOptions,
  CategorizeOptions,
  CharterCategorySummary,
  CharterPromptContext,
  CategorizedRule,
} from './types.js';

const DEFAULT_PROVIDER = 'claude-opus-4-1-20250805';

export interface CategorizeCommandOptions {
  provider?: string;
  synthesisLevel?: string;
  industryStandards?: boolean;
  maxCategories?: string;
  minCategorySize?: string;
  output?: string;
  aggregationThreshold?: string;
  maxAggregationTokens?: string;
  preserveExamples?: boolean;
  detectConflicts?: boolean;
  clusterSimilarity?: string;
  runId?: string;
  keepRuns?: string;
  noLatest?: boolean;
  summaryOnly?: boolean;
  noCharter?: boolean;
}

export async function categorizeCommand(chunksDir: string, commandOptions: CategorizeCommandOptions): Promise<void> {
  const resolvedChunksDir = path.resolve(process.cwd(), chunksDir);
  await ensureDirectoryExists(resolvedChunksDir);

  const baseOutputDir = commandOptions.output
    ? path.resolve(process.cwd(), commandOptions.output)
    : path.resolve(process.cwd(), `${path.basename(resolvedChunksDir)}-categorized`);

  await fs.mkdir(baseOutputDir, { recursive: true });

  const runId = generateRunId(commandOptions.runId);
  const runPaths = await prepareRunDirectories(baseOutputDir, runId);

  const aggregationThreshold = parseInt(commandOptions.aggregationThreshold ?? '10', 10);
  const clusterSimilarity = parseFloat(commandOptions.clusterSimilarity ?? '0.3');
  const maxAggregationTokens = parseInt(commandOptions.maxAggregationTokens ?? '5000', 10);
  const includeRawSources = commandOptions.summaryOnly ? false : true;

  const keepRuns = commandOptions.keepRuns ? Math.max(parseInt(commandOptions.keepRuns, 10) || 0, 0) : undefined;
  const updateLatest = commandOptions.noLatest !== true;

  const initialAggregationOptions: AggregationOptions = {
    chunkThreshold: aggregationThreshold,
    maxOutputTokens: Math.max(maxAggregationTokens, 1000),
    preserveExamples: commandOptions.preserveExamples ?? true,
    conflictDetection: commandOptions.detectConflicts ?? true,
    provider: commandOptions.provider ?? DEFAULT_PROVIDER,
    clusterSimilarity,
    includeRawSources,
  };

  const options: CategorizeOptions = {
    provider: commandOptions.provider ?? DEFAULT_PROVIDER,
    synthesisLevel: clampNumber(parseInt(commandOptions.synthesisLevel ?? '8', 10), 1, 10),
    industryStandards: commandOptions.industryStandards ?? true,
    maxCategories: parseOptionalInteger(commandOptions.maxCategories),
    minCategorySize: Math.max(parseInt(commandOptions.minCategorySize ?? '5', 10), 1),
    outputDir: baseOutputDir,
    aggregationThreshold,
    clusterSimilarity,
    aggregationOptions: initialAggregationOptions,
    runId,
    runPaths,
    includeRawSources,
    manifestEntry: {
      runId,
      createdAt: new Date().toISOString(),
      outputDir: path.relative(process.cwd(), runPaths.baseRunDir),
      aggregationEnabled: false,
      chunkCount: 0,
      categoriesCount: 0,
      rawSourceCount: 0,
      criticalCount: 0,
      conflictCount: 0,
      reviewStatus: 'pending',
      charterGenerated: false,
      options: {
        provider: commandOptions.provider ?? DEFAULT_PROVIDER,
        synthesisLevel: clampNumber(parseInt(commandOptions.synthesisLevel ?? '8', 10), 1, 10),
        minCategorySize: Math.max(parseInt(commandOptions.minCategorySize ?? '5', 10), 1),
        maxCategories: parseOptionalInteger(commandOptions.maxCategories),
        aggregationThreshold,
        clusterSimilarity,
        maxAggregationTokens,
        preserveExamples: initialAggregationOptions.preserveExamples,
        detectConflicts: initialAggregationOptions.conflictDetection,
        includeRawSources,
      },
    },
    generateCharter: commandOptions.noCharter === true ? false : true,
  };

  console.log(pc.bold(`\n🧠 Categorizing rules from chunks in ${resolvedChunksDir}\n`));

  const insights = await extractInsights(resolvedChunksDir);
  options.manifestEntry.chunkCount = insights.length;

  const dynamicAggregation = getDynamicAggregationOptions(insights.length);
  options.aggregationOptions = mergeAggregationOptions(options.aggregationOptions, dynamicAggregation);
  options.clusterSimilarity = options.aggregationOptions.clusterSimilarity;

  let aggregatedSummary: AggregatedSummary | undefined;

  if (shouldAggregate(insights, options.aggregationOptions)) {
    aggregatedSummary = await aggregateInsights(insights, options, options.aggregationOptions);
    options.manifestEntry.aggregationEnabled = true;
    options.manifestEntry.rawSourceCount = aggregatedSummary.stats.rawSourceCount;
    options.manifestEntry.criticalCount = aggregatedSummary.stats.criticalCount;
    options.manifestEntry.conflictCount = aggregatedSummary.stats.conflictCount;
    await writeAggregationArtifacts(aggregatedSummary, runPaths);
  }

  const categories = await categorizeInsights(insights, options, aggregatedSummary);
  options.manifestEntry.categoriesCount = categories.length;
  const generatedRules = await synthesizeRules(categories, insights, options, runPaths.categorizedDir);

  await maybeGenerateCharter(aggregatedSummary, generatedRules, options);

  await writeRunManifest(runPaths, options.manifestEntry, {
    keepRuns,
    updateLatest,
  });

  console.log(pc.green('\n✅ Successfully generated categorized rule suite!'));
  console.log(pc.green(`   Run directory: ${runPaths.baseRunDir}`));
}

async function ensureDirectoryExists(dirPath: string): Promise<void> {
  try {
    const stats = await fs.stat(dirPath);
    if (!stats.isDirectory()) {
      throw new Error(`${dirPath} exists but is not a directory.`);
    }
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      throw new Error(`Directory not found: ${dirPath}`);
    }
    throw error;
  }
}

function clampNumber(value: number, min: number, max: number): number {
  if (Number.isNaN(value)) return min;
  return Math.min(Math.max(value, min), max);
}

function parseOptionalInteger(value?: string): number | undefined {
  if (value === undefined) return undefined;
  const parsed = parseInt(value, 10);
  return Number.isNaN(parsed) ? undefined : parsed;
}

async function maybeGenerateCharter(
  aggregatedSummary: AggregatedSummary | undefined,
  generatedRules: CategorizedRule[],
  options: CategorizeOptions
): Promise<void> {
  if (options.generateCharter === false) {
    console.log(pc.yellow('\nℹ️  Charter generation skipped (--no-charter supplied).'));
    return;
  }

  const categories = mapCategoriesForCharter(generatedRules);
  const hasAggregation = Boolean(aggregatedSummary?.summaryMarkdown);

  if (!hasAggregation && categories.length === 0) {
    console.log(pc.yellow('\nℹ️  No aggregation or categories available; skipping charter generation.'));
    return;
  }

  const context: CharterPromptContext = {
    runId: options.runId,
    createdAt: options.manifestEntry.createdAt,
    reviewStatus: options.manifestEntry.reviewStatus,
    notes: options.manifestEntry.notes,
    stats: aggregatedSummary?.stats ?? {
      totalChunks: options.manifestEntry.chunkCount,
      totalClusters: categories.length,
      rawSourceCount: options.manifestEntry.rawSourceCount ?? 0,
      criticalCount: options.manifestEntry.criticalCount ?? 0,
      conflictCount: options.manifestEntry.conflictCount ?? 0,
    },
    aggregatedSummaryMarkdown: aggregatedSummary?.summaryMarkdown,
    clusters: aggregatedSummary?.clusters ?? [],
    categories,
    options: options.manifestEntry.options ?? {},
  };

  const charterOptions = {
    ...DEFAULT_CHARTER_OPTIONS,
    provider: options.provider,
    includeAggregatedSummary: hasAggregation,
    includeClusters: hasAggregation && (aggregatedSummary?.clusters?.length ?? 0) > 0,
    includeCategoryDirectory: categories.length > 0,
  };

  try {
    const charterContent = await generateCharterRule(context, charterOptions);
    const charterPath = path.join(options.runPaths.charterDir, 'overarching.rules.mdc');
    await fs.writeFile(charterPath, charterContent, 'utf-8');

    options.manifestEntry.charterGenerated = true;
    options.manifestEntry.charterPath = path.relative(process.cwd(), charterPath);
    options.manifestEntry.charterProvider = charterOptions.provider;
    options.manifestEntry.charterUpdatedAt = new Date().toISOString();

    console.log(pc.green(`\n📜 Charter created at ${charterPath}`));
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    console.warn(pc.yellow(`\n⚠️  Charter generation skipped due to error: ${message}`));
  }
}

function mapCategoriesForCharter(categories: CategorizedRule[]): CharterCategorySummary[] {
  return categories.map(category => ({
    id: category.id,
    title: category.title,
    description: category.description,
    group: category.group,
    keyConcepts: category.keyConcepts ?? [],
    rulePath: category.rulePath,
  }));
}

function getDynamicAggregationOptions(chunkCount: number): Partial<AggregationOptions> {
  if (chunkCount < 10) {
    return { chunkThreshold: Number.MAX_SAFE_INTEGER };
  }

  if (chunkCount < 25) {
    return {
      maxOutputTokens: 3000,
      preserveExamples: true,
      conflictDetection: true,
      clusterSimilarity: 0.25,
    };
  }

  if (chunkCount < 50) {
    return {
      maxOutputTokens: 5000,
      preserveExamples: false,
      conflictDetection: true,
      clusterSimilarity: 0.3,
    };
  }

  return {
    maxOutputTokens: 8000,
    preserveExamples: false,
    conflictDetection: true,
    clusterSimilarity: 0.35,
  };
}

