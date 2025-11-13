import fs from 'node:fs/promises';
import path from 'node:path';
import pc from 'picocolors';
import { readManifest, writeManifest } from './runId.js';
import { RunManifestEntry } from './types.js';

interface ReviewCommandOptions {
  output?: string;
  show?: boolean;
  list?: boolean;
  note?: string;
  status?: 'pending' | 'approved';
}

export async function reviewCommand(
  runIdArg: string | undefined,
  options: ReviewCommandOptions
): Promise<void> {
  const baseOutputDir = options.output
    ? path.resolve(process.cwd(), options.output)
    : process.cwd();

  const manifestsDir = path.join(baseOutputDir, 'manifests');
  const manifestPath = path.join(manifestsDir, 'runs.json');

  const manifest = await readManifest(manifestPath);
  if (manifest.runs.length === 0) {
    throw new Error(`No runs found in ${manifestPath}.`);
  }

  if (options.list) {
    printRunList(manifest.runs);
    if (!runIdArg) {
      return;
    }
  }

  const runEntry = selectRun(manifest.runs, runIdArg);
  if (!runEntry) {
    throw new Error(runIdArg
      ? `Run ${runIdArg} not found in manifest.`
      : 'Unable to identify run to review.');
  }

  const runDir = path.join(baseOutputDir, runEntry.runId);
  const aggregationDir = path.join(runDir, 'aggregation');
  const summaryPath = path.join(aggregationDir, 'summary.md');
  const clustersPath = path.join(aggregationDir, 'clusters.json');

  console.log(pc.bold(`Reviewing run ${runEntry.runId}`));
  console.log(`Summary: ${summaryPath}`);
  console.log(`Clusters: ${clustersPath}`);

  if (options.show) {
    try {
      const summary = await fs.readFile(summaryPath, 'utf-8');
      console.log('\n' + summary);
    } catch (error) {
      console.warn(pc.yellow(`Could not read summary at ${summaryPath}: ${(error as Error).message}`));
    }
  }

  if (options.note) {
    runEntry.notes = runEntry.notes ?? [];
    runEntry.notes.push(`${new Date().toISOString()}: ${options.note}`);
    console.log(pc.green('✓ Note saved to manifest'));
  }

  if (options.status) {
    if (!['pending', 'approved'].includes(options.status)) {
      throw new Error('Review status must be "pending" or "approved".');
    }
    runEntry.reviewStatus = options.status;
    console.log(pc.green(`✓ Review status set to ${options.status}`));
  }

  if (options.note || options.status) {
    await writeManifest(manifestPath, manifest);
  }
}

function printRunList(runs: RunManifestEntry[]): void {
  console.log(pc.bold('Available runs:'));
  runs.forEach(run => {
    console.log(
      `- ${run.runId} | created ${run.createdAt} | chunks=${run.chunkCount} | raw=${run.rawSourceCount ?? 0} | critical=${run.criticalCount ?? 0} | conflicts=${run.conflictCount ?? 0} | status=${run.reviewStatus ?? 'pending'}`
    );
  });
  console.log('');
}

function selectRun(runs: RunManifestEntry[], runIdArg?: string): RunManifestEntry | undefined {
  if (!runIdArg || runIdArg === 'latest') {
    return runs[runs.length - 1];
  }
  return runs.find(run => run.runId === runIdArg);
}

