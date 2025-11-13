import fs from 'node:fs/promises';
import path from 'node:path';
import pc from 'picocolors';
import { DEFAULT_CHARTER_OPTIONS, generateCharterRule } from './charterGenerator.js';
import { readManifest, updateRunManifestEntry } from './runId.js';
import {
  AggregatedCluster,
  CharterCategorySummary,
  CharterPromptContext,
  RunManifestEntry,
  RunPaths,
} from './types.js';

const DEFAULT_PROVIDER = 'claude-opus-4-1-20250805';

export interface CharterCommandOptions {
  provider?: string;
  output?: string;
  maxSummaryChars?: string;
  maxClusterHighlights?: string;
  noAggregated?: boolean;
  noClusters?: boolean;
  noDirectory?: boolean;
}

export async function charterCommand(
  runIdArg: string | undefined,
  commandOptions: CharterCommandOptions
): Promise<void> {
  const baseOutputDir = commandOptions.output
    ? path.resolve(process.cwd(), commandOptions.output)
    : process.cwd();

  const manifestPath = path.join(baseOutputDir, 'manifests', 'runs.json');
  const manifest = await readManifest(manifestPath);
  if (!manifest.runs.length) {
    throw new Error(`No runs found in ${manifestPath}.`);
  }

  const targetRunEntry = selectRunEntry(manifest.runs, runIdArg);
  const runId = targetRunEntry.runId;
  const runPaths = getRunPaths(baseOutputDir, runId);

  await ensureDirectoryExists(runPaths.baseRunDir);
  await ensureDirectoryExists(runPaths.aggregationDir);
  await fs.mkdir(runPaths.charterDir, { recursive: true });

  const aggregatedSummaryMarkdown = await readIfExists(path.join(runPaths.aggregationDir, 'summary.md'));
  if (!aggregatedSummaryMarkdown) {
    throw new Error(`Aggregation summary not found for run ${runId}. Expected at ${path.join(runPaths.aggregationDir, 'summary.md')}`);
  }

  const clusters = await readClusters(path.join(runPaths.aggregationDir, 'clusters.json'));
  const stats = await readStats(path.join(runPaths.aggregationDir, 'stats.json'));
  const categories = await readCategorySummaries(path.join(runPaths.categorizedDir, 'manifest.json'));

  const promptContext: CharterPromptContext = {
    runId,
    createdAt: targetRunEntry.createdAt,
    reviewStatus: targetRunEntry.reviewStatus,
    notes: targetRunEntry.notes,
    stats: stats ?? undefined,
    aggregatedSummaryMarkdown,
    clusters,
    categories,
    options: targetRunEntry.options ?? {},
  };

  const charterOptions = {
    ...DEFAULT_CHARTER_OPTIONS,
    provider: commandOptions.provider ?? DEFAULT_PROVIDER,
    includeAggregatedSummary: commandOptions.noAggregated !== true,
    includeClusters: commandOptions.noClusters !== true,
    includeCategoryDirectory: commandOptions.noDirectory !== true,
    maxSummaryCharacters: parseOptionalInteger(commandOptions.maxSummaryChars) ?? DEFAULT_CHARTER_OPTIONS.maxSummaryCharacters,
    maxClusterHighlights: parseOptionalInteger(commandOptions.maxClusterHighlights) ?? DEFAULT_CHARTER_OPTIONS.maxClusterHighlights,
  };

  const charterContent = await generateCharterRule(promptContext, charterOptions);

  const outputPath = path.join(runPaths.charterDir, 'overarching.rules.mdc');
  await fs.writeFile(outputPath, charterContent, 'utf-8');

  await updateRunManifestEntry(runPaths.manifestsDir, runId, entry => ({
    ...entry,
    charterGenerated: true,
    charterPath: path.relative(process.cwd(), outputPath),
    charterProvider: charterOptions.provider,
    charterUpdatedAt: new Date().toISOString(),
  }));

  console.log(pc.green(`\n✅ Charter written to ${outputPath}`));
}

function selectRunEntry(runs: RunManifestEntry[], runIdArg?: string): RunManifestEntry {
  if (!runIdArg || runIdArg === 'latest') {
    return runs[runs.length - 1];
  }
  const sanitized = runIdArg.trim();
  const match = runs.find(entry => entry.runId === sanitized);
  if (!match) {
    throw new Error(`Run ${sanitized} not found in manifest.`);
  }
  return match;
}

function getRunPaths(baseOutputDir: string, runId: string): RunPaths {
  const baseRunDir = path.join(baseOutputDir, runId);
  return {
    runId,
    baseRunDir,
    aggregationDir: path.join(baseRunDir, 'aggregation'),
    categorizedDir: path.join(baseRunDir, 'categorized'),
    charterDir: path.join(baseRunDir, 'charter'),
    manifestsDir: path.join(baseOutputDir, 'manifests'),
    promptedDir: path.join(baseRunDir, 'prompted'),
  };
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

async function readIfExists(filePath: string): Promise<string | undefined> {
  try {
    const contents = await fs.readFile(filePath, 'utf-8');
    return contents;
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      return undefined;
    }
    throw error;
  }
}

async function readClusters(clustersPath: string): Promise<AggregatedCluster[]> {
  try {
    const contents = await fs.readFile(clustersPath, 'utf-8');
    const parsed = JSON.parse(contents) as { clusters?: AggregatedCluster[] };
    return Array.isArray(parsed.clusters) ? parsed.clusters : [];
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      return [];
    }
    throw error;
  }
}

async function readStats(statsPath: string): Promise<CharterPromptContext['stats'] | undefined> {
  try {
    const contents = await fs.readFile(statsPath, 'utf-8');
    const parsed = JSON.parse(contents) as CharterPromptContext['stats'];
    if (parsed && typeof parsed === 'object') {
      return parsed;
    }
    return undefined;
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      return undefined;
    }
    throw error;
  }
}

async function readCategorySummaries(manifestPath: string): Promise<CharterCategorySummary[]> {
  try {
    const contents = await fs.readFile(manifestPath, 'utf-8');
    const parsed = JSON.parse(contents) as { categories?: Array<CharterCategorySummary> };
    if (!Array.isArray(parsed.categories)) {
      return [];
    }
    return parsed.categories.map(category => ({
      id: category.id,
      title: category.title,
      description: category.description,
      group: category.group,
      keyConcepts: Array.isArray(category.keyConcepts) ? category.keyConcepts : [],
      rulePath: category.rulePath ?? '(not available)',
    }));
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      return [];
    }
    throw error;
  }
}

function parseOptionalInteger(value?: string): number | undefined {
  if (value === undefined) return undefined;
  const parsed = parseInt(value, 10);
  return Number.isNaN(parsed) ? undefined : parsed;
}

