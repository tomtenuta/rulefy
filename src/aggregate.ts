import fs from 'node:fs/promises';
import path from 'node:path';
import pc from 'picocolors';
import { aggregateInsights, mergeAggregationOptions, writeAggregationArtifacts } from './aggregator.js';
import { extractInsights } from './insightExtractor.js';
import { generateRunId, prepareRunDirectories, writeRunManifest } from './runId.js';
import { AggregationOptions, CategorizeOptions } from './types.js';

interface AggregateCommandOptions {
  provider?: string;
  aggregationThreshold?: string;
  maxAggregationTokens?: string;
  clusterSimilarity?: string;
  runId?: string;
  keepRuns?: string;
  noLatest?: boolean;
  preserveExamples?: boolean;
  detectConflicts?: boolean;
  output?: string;
  summaryOnly?: boolean;
}

export async function aggregateCommand(chunksDir: string, commandOptions: AggregateCommandOptions): Promise<void> {
  const resolvedChunksDir = path.resolve(process.cwd(), chunksDir);
  await ensureDirectoryExists(resolvedChunksDir);

  const baseOutputDir = commandOptions.output
    ? path.resolve(process.cwd(), commandOptions.output)
    : path.resolve(process.cwd(), `${path.basename(resolvedChunksDir)}-aggregated`);

  await fs.mkdir(baseOutputDir, { recursive: true });

  const aggregationThreshold = parseInt(commandOptions.aggregationThreshold ?? '10', 10);
  const clusterSimilarity = parseFloat(commandOptions.clusterSimilarity ?? '0.3');
  const maxAggregationTokens = parseInt(commandOptions.maxAggregationTokens ?? '5000', 10);
  const provider = commandOptions.provider;

  const runId = generateRunId(commandOptions.runId);
  const runPaths = await prepareRunDirectories(baseOutputDir, runId, { categorized: false });

  const aggregationOptions: AggregationOptions = mergeAggregationOptions({
    chunkThreshold: aggregationThreshold,
    maxOutputTokens: Math.max(maxAggregationTokens, 1000),
    provider,
    clusterSimilarity,
    preserveExamples: commandOptions.preserveExamples ?? true,
    conflictDetection: commandOptions.detectConflicts ?? true,
    includeRawSources: commandOptions.summaryOnly ? false : true,
  });

  console.log(pc.bold(`\n🧠 Aggregating chunk summaries in ${resolvedChunksDir}\n`));

  const insights = await extractInsights(resolvedChunksDir);
  if (insights.length < aggregationOptions.chunkThreshold) {
    console.log(pc.yellow(`Chunk count ${insights.length} is below aggregation threshold ${aggregationOptions.chunkThreshold}.`));
    console.log(pc.yellow('Aggregation will run anyway; consider lowering the threshold if this is intentional.'));
  }

  const categorizeShellOptions: CategorizeOptions = {
    provider: provider ?? 'claude-opus-4-1-20250805',
    synthesisLevel: 8,
    industryStandards: true,
    minCategorySize: 1,
    outputDir: baseOutputDir,
    aggregationThreshold,
    clusterSimilarity,
    aggregationOptions,
    runId,
    runPaths,
    includeRawSources: aggregationOptions.includeRawSources !== false,
    manifestEntry: {
      runId,
      createdAt: new Date().toISOString(),
      outputDir: path.relative(process.cwd(), runPaths.baseRunDir),
      aggregationEnabled: true,
      chunkCount: insights.length,
      categoriesCount: 0,
      reviewStatus: 'pending',
      charterGenerated: false,
      options: {
        provider: provider ?? 'claude-opus-4-1-20250805',
        aggregationThreshold,
        clusterSimilarity,
        maxAggregationTokens,
        preserveExamples: aggregationOptions.preserveExamples,
        detectConflicts: aggregationOptions.conflictDetection,
        includeRawSources: aggregationOptions.includeRawSources !== false,
      },
    },
  };

  const aggregatedSummary = await aggregateInsights(insights, categorizeShellOptions, aggregationOptions);
  await writeAggregationArtifacts(aggregatedSummary, runPaths);

  categorizeShellOptions.manifestEntry.rawSourceCount = aggregatedSummary.stats.rawSourceCount;
  categorizeShellOptions.manifestEntry.criticalCount = aggregatedSummary.stats.criticalCount;
  categorizeShellOptions.manifestEntry.conflictCount = aggregatedSummary.stats.conflictCount;

  await writeRunManifest(runPaths, categorizeShellOptions.manifestEntry, {
    keepRuns: commandOptions.keepRuns ? Math.max(parseInt(commandOptions.keepRuns, 10) || 0, 0) : undefined,
    updateLatest: commandOptions.noLatest !== true,
  });

  console.log(pc.green('\n✅ Aggregation completed. Review artifacts before categorization.'));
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

