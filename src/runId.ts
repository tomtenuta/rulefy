import fs from 'node:fs/promises';
import path from 'node:path';
import type { PromptedRuleSummary } from './types.js';

export interface RunPaths {
  runId: string;
  baseRunDir: string;
  aggregationDir: string;
  categorizedDir: string;
  manifestsDir: string;
  charterDir: string;
  promptedDir: string;
}

interface ManifestEntry {
  runId: string;
  createdAt: string;
  chunkCount: number;
  categoriesCount: number;
  outputDir: string;
  aggregationEnabled: boolean;
  options: Record<string, unknown>;
  rawSourceCount?: number;
  criticalCount?: number;
  conflictCount?: number;
  reviewStatus?: 'pending' | 'approved';
  notes?: string[];
  charterGenerated?: boolean;
  charterPath?: string;
  charterProvider?: string;
  charterUpdatedAt?: string;
  promptedRules?: PromptedRuleSummary[];
}

interface RunManifest {
  runs: ManifestEntry[];
}

export function generateRunId(customId?: string): string {
  if (customId) {
    return sanitizeRunId(customId);
  }
  return `run-${new Date().toISOString().replace(/[:.]/g, '-')}`;
}

export async function prepareRunDirectories(
  baseOutputDir: string,
  runId: string,
  options?: { categorized?: boolean }
): Promise<RunPaths> {
  const baseRunDir = path.join(baseOutputDir, runId);
  const aggregationDir = path.join(baseRunDir, 'aggregation');
  const categorizedDir = path.join(baseRunDir, 'categorized');
  const manifestsDir = path.join(baseOutputDir, 'manifests');
  const charterDir = path.join(baseRunDir, 'charter');
  const promptedDir = path.join(baseRunDir, 'prompted');

  await fs.mkdir(baseRunDir, { recursive: true });
  await fs.mkdir(aggregationDir, { recursive: true });
  if (options?.categorized !== false) {
    await fs.mkdir(categorizedDir, { recursive: true });
  } else {
    await fs.mkdir(path.dirname(categorizedDir), { recursive: true });
  }
  await fs.mkdir(manifestsDir, { recursive: true });
  await fs.mkdir(charterDir, { recursive: true });
  await fs.mkdir(promptedDir, { recursive: true });

  return {
    runId,
    baseRunDir,
    aggregationDir,
    categorizedDir,
    manifestsDir,
    charterDir,
    promptedDir,
  };
}

export async function writeRunManifest(
  runPaths: RunPaths,
  manifestEntry: ManifestEntry,
  options?: {
    keepRuns?: number;
    updateLatest?: boolean;
  }
): Promise<void> {
  const manifestPath = path.join(runPaths.manifestsDir, 'runs.json');
  const manifest = await readManifest(manifestPath);

  manifest.runs.push(manifestEntry);
  manifest.runs.sort((a, b) => a.createdAt.localeCompare(b.createdAt));

  const keepRuns = options?.keepRuns;
  if (keepRuns !== undefined && keepRuns > 0 && manifest.runs.length > keepRuns) {
    const baseOutputDir = path.resolve(runPaths.baseRunDir, '..');
    while (manifest.runs.length > keepRuns) {
      const removed = manifest.runs.shift();
      if (removed && removed.runId !== runPaths.runId) {
        const dirToRemove = path.join(baseOutputDir, removed.runId);
        await removeDirectorySafe(dirToRemove);
      }
    }
  }

  await writeManifest(manifestPath, manifest);
  if (options?.updateLatest !== false) {
    await updateLatestSymlink(path.join(runPaths.baseRunDir, '..', 'latest'), runPaths.baseRunDir);
  }
}

export async function updateLatestSymlink(latestPath: string, targetDir: string): Promise<void> {
  try {
    await fs.rm(latestPath, { recursive: false, force: true });
  } catch {
    // ignore
  }

  await fs.symlink(targetDir, latestPath);
}

export async function readManifest(manifestPath: string): Promise<RunManifest> {
  try {
    const contents = await fs.readFile(manifestPath, 'utf-8');
    const parsed = JSON.parse(contents) as RunManifest;
    if (!Array.isArray(parsed.runs)) {
      throw new Error('Invalid manifest format');
    }
    return parsed;
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      return { runs: [] };
    }
    throw error;
  }
}

export async function updateRunManifestEntry(
  manifestsDir: string,
  runId: string,
  updater: (entry: ManifestEntry) => ManifestEntry | void
): Promise<ManifestEntry> {
  const manifestPath = path.join(manifestsDir, 'runs.json');
  const manifest = await readManifest(manifestPath);
  const index = manifest.runs.findIndex(entry => entry.runId === runId);
  if (index === -1) {
    throw new Error(`Run ${runId} not found in manifest`);
  }

  const existing = manifest.runs[index];
  const updated = updater({ ...existing }) ?? { ...existing };

  manifest.runs[index] = updated;
  await writeManifest(manifestPath, manifest);
  return updated;
}

function sanitizeRunId(runId: string): string {
  return runId.trim().replace(/[^a-zA-Z0-9-_]/g, '-');
}

async function removeDirectorySafe(dir: string): Promise<void> {
  try {
    await fs.rm(dir, { recursive: true, force: true });
  } catch {
    // ignore clean-up errors
  }
}

export async function writeManifest(manifestPath: string, manifest: RunManifest): Promise<void> {
  await fs.mkdir(path.dirname(manifestPath), { recursive: true });
  await fs.writeFile(manifestPath, JSON.stringify(manifest, null, 2), 'utf-8');
}

