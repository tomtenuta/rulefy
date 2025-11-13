import fs from 'node:fs/promises';
import path from 'node:path';
import { readManifest } from '../runId.js';
import { RunManifestEntry, RunSelection } from '../types.js';

export interface RunResolverOptions {
  baseRunsDir: string;
  runIdArg?: string;
  force?: boolean;
}

export async function resolveRunSelection(options: RunResolverOptions): Promise<RunSelection> {
  const { baseRunsDir, runIdArg, force } = options;

  const manifestsDir = path.join(baseRunsDir, 'manifests');
  const manifestPath = path.join(manifestsDir, 'runs.json');

  const manifest = await readManifest(manifestPath);
  if (!manifest.runs.length) {
    throw new Error(`No runs found in ${manifestPath}. Run \`rulefy categorize\` before installing.`);
  }

  const selectedEntry = selectRun(manifest.runs, runIdArg);

  if (selectedEntry.reviewStatus !== 'approved' && force !== true) {
    throw new Error(
      `Run ${selectedEntry.runId} is not approved (status: ${selectedEntry.reviewStatus ?? 'pending'}). ` +
        'Re-run `rulefy review` to approve it or pass --force to install anyway.'
    );
  }

  const runDir = path.join(baseRunsDir, selectedEntry.runId);
  const charterDir = path.join(runDir, 'charter');
  const categorizedDir = path.join(runDir, 'categorized');

  await assertDirectoryExists(runDir, `Run directory missing at ${runDir}.`);
  await assertDirectoryExists(charterDir, `Charter directory missing for run ${selectedEntry.runId}. Expected at ${charterDir}.`);
  await assertDirectoryExists(
    categorizedDir,
    `Categorized directory missing for run ${selectedEntry.runId}. Expected at ${categorizedDir}.`
  );

  return {
    id: selectedEntry.runId,
    status: selectedEntry.reviewStatus,
    manifestPath,
    manifestsDir,
    runDir,
    charterDir,
    categorizedDir,
    entry: selectedEntry,
  };
}

function selectRun(runs: RunManifestEntry[], runIdArg?: string): RunManifestEntry {
  if (!runIdArg || runIdArg === 'latest') {
    return runs[runs.length - 1];
  }

  const normalized = runIdArg.trim();
  const match = runs.find(run => run.runId === normalized);
  if (!match) {
    throw new Error(`Run ${normalized} not found in manifest. Run \`rulefy review\` to inspect available runs.`);
  }
  return match;
}

async function assertDirectoryExists(dir: string, message: string): Promise<void> {
  try {
    const stats = await fs.stat(dir);
    if (!stats.isDirectory()) {
      throw new Error(message);
    }
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      throw new Error(message);
    }
    throw error;
  }
}

