import fs from 'node:fs/promises';
import path from 'node:path';
import pc from 'picocolors';
import { resolveRunSelection } from './installer/runResolver.js';
import { collectRuleArtifacts } from './installer/artifactCollector.js';
import { createInstallPlan } from './installer/installPlanner.js';
import { backupPlanTargets } from './installer/backupManager.js';
import { applyInstallPlan } from './installer/fileApplier.js';
import { updateRunManifestEntry } from './runId.js';
import { InstallCommandOptions, InstallPlan, RunSelection } from './types.js';

const DEFAULT_CURSOR_DIR = '.cursor/rules';
const DEFAULT_RUNS_DIR = 'rulefy_rules';

export interface InternalInstallOptions extends InstallCommandOptions {
  runsDir?: string;
}

export async function installCommand(
  runIdArg: string | undefined,
  commandOptions: InternalInstallOptions
): Promise<void> {
  validateOptions(commandOptions);

  const cursorRulesDir = path.resolve(process.cwd(), commandOptions.cursorDir ?? DEFAULT_CURSOR_DIR);
  const runsDir = path.resolve(process.cwd(), commandOptions.runsDir ?? DEFAULT_RUNS_DIR);
  const projectName = path.basename(process.cwd());

  await fs.mkdir(cursorRulesDir, { recursive: true });

  console.log(pc.cyan(`\n🔍 Resolving run selection (base: ${runsDir})`));

  const runSelection = await resolveRunSelection({
    baseRunsDir: runsDir,
    runIdArg,
    force: commandOptions.force,
  });

  console.log(
    pc.green(
      `✓ Using run ${runSelection.id} (status: ${runSelection.status ?? 'pending'}) from ${path.relative(process.cwd(), runSelection.runDir)}`
    )
  );

  console.log(pc.cyan('\n📦 Collecting rule artifacts...'));

  const artifacts = await collectRuleArtifacts({
    run: runSelection,
    cursorRulesDir,
    projectName,
    include: commandOptions.include,
    groups: commandOptions.groups,
    charterOnly: commandOptions.charterOnly,
    categoriesOnly: commandOptions.categoriesOnly,
  });

  if (!artifacts.length) {
    throw new Error('No artifacts matched the provided filters. Nothing to install.');
  }

  console.log(pc.green(`✓ Collected ${artifacts.length} artifacts`));

  console.log(pc.cyan('\n🔄 Generating install plan...'));
  const plan = await createInstallPlan(artifacts, {
    cursorRulesDir,
    pruneStale: commandOptions.pruneStale,
  });

  printPlanSummary(plan, cursorRulesDir, commandOptions.dryRun === true);

  if (commandOptions.dryRun) {
    console.log(pc.yellow('\nDry run enabled. No files were modified.'));
    return;
  }

  let backupDir: string | undefined;
  if (commandOptions.backup) {
    const backupResult = await backupPlanTargets({
      cursorRulesDir,
      actions: plan.actions,
    });
    if (backupResult) {
      backupDir = backupResult.backupDir;
      console.log(pc.green(`\n💾 Backup created at ${backupDir} (${backupResult.entries.length} files)`));
    } else {
      console.log(pc.yellow('\n💾 No files required backup.'));
    }
  }

  const applyResult = await applyInstallPlan(plan, {
    dryRun: false,
  });

  if (applyResult.applied.length === 0) {
    console.log(pc.yellow('\nNo changes applied. Workspace already up to date.'));
  } else {
    console.log(pc.green(`\n✅ Applied ${applyResult.applied.length} changes.`));
  }

  const manifestNote =
    commandOptions.note ??
    `Installed into ${path.relative(process.cwd(), cursorRulesDir) || '.'} at ${new Date().toISOString()}` +
      (backupDir ? ` (backup: ${path.relative(process.cwd(), backupDir)})` : '');

  await appendManifestNote(runSelection, manifestNote);

  console.log(pc.green('\n📝 Manifest updated with deployment note.'));
}

function validateOptions(options: InstallCommandOptions): void {
  if (options.charterOnly && options.categoriesOnly) {
    throw new Error('Cannot use --charter-only and --categories-only together.');
  }
}

function printPlanSummary(plan: InstallPlan, cursorDir: string, dryRun: boolean): void {
  const summaryLines = plan.actions.map(action => formatActionLine(action, cursorDir));
  if (summaryLines.length) {
    console.log(summaryLines.join('\n'));
  }

  const { added, updated, removed, unchanged } = plan.summary;
  const header = dryRun ? 'Planned actions' : 'Actions';
  console.log(
    `\n${header}: ${pc.green(`${added} add`)} • ${pc.yellow(`${updated} update`)} • ${pc.red(
      `${removed} remove`
    )} • ${pc.dim(`${unchanged} unchanged`)}`
  );
}

function formatActionLine(action: InstallPlan['actions'][number], cursorDir: string): string {
  const relativeTarget = path.relative(cursorDir, action.artifact.targetPath).split(path.sep).join('/');
  const prefix = actionPrefix(action.action);
  const hashInfo =
    action.action === 'update'
      ? ` (${(action.previousHash ?? '').slice(0, 8)} → ${action.artifact.hash.slice(0, 8)})`
      : action.action === 'add'
      ? ` (${action.artifact.hash.slice(0, 8)})`
      : action.action === 'remove'
      ? ` (${(action.previousHash ?? '').slice(0, 8)})`
      : '';
  return `${prefix} ${relativeTarget}${hashInfo}`;
}

function actionPrefix(action: InstallPlan['actions'][number]['action']): string {
  switch (action) {
    case 'add':
      return pc.green('➕ add');
    case 'update':
      return pc.yellow('⟳ update');
    case 'remove':
      return pc.red('🗑 remove');
    case 'noop':
    default:
      return pc.dim('➖ noop');
  }
}

async function appendManifestNote(run: RunSelection, note: string): Promise<void> {
  await updateRunManifestEntry(run.manifestsDir, run.id, entry => {
    const notes = Array.isArray(entry.notes) ? entry.notes.slice(0) : [];
    notes.push(note);
    const lastInstalledAt = new Date().toISOString();
    return {
      ...entry,
      notes,
      lastInstalledAt,
    };
  });
}

