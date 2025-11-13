import fs from 'node:fs/promises';
import path from 'node:path';
import { InstallPlan, InstallPlanAction } from '../types.js';

export interface ApplyInstallPlanOptions {
  dryRun?: boolean;
}

export interface ApplyInstallPlanResult {
  applied: InstallPlanAction[];
  skipped: InstallPlanAction[];
}

export async function applyInstallPlan(
  plan: InstallPlan,
  options: ApplyInstallPlanOptions
): Promise<ApplyInstallPlanResult> {
  const applied: InstallPlanAction[] = [];
  const skipped: InstallPlanAction[] = [];

  for (const action of plan.actions) {
    if (action.action === 'noop') {
      skipped.push(action);
      continue;
    }

    if (options.dryRun) {
      skipped.push(action);
      continue;
    }

    if (action.action === 'add' || action.action === 'update') {
      await applyWriteAction(action);
      applied.push(action);
      continue;
    }

    if (action.action === 'remove') {
      await applyRemoveAction(action);
      applied.push(action);
      continue;
    }

    skipped.push(action);
  }

  return {
    applied,
    skipped,
  };
}

async function applyWriteAction(action: InstallPlanAction): Promise<void> {
  const sourcePath = path.resolve(action.artifact.sourcePath);
  const targetPath = path.resolve(action.artifact.targetPath);

  if (sourcePath === targetPath) {
    throw new Error(`Source and target path are identical (${sourcePath}). Refusing to overwrite file in place.`);
  }

  await ensureParentDir(targetPath);
  await fs.copyFile(sourcePath, targetPath);
}

async function applyRemoveAction(action: InstallPlanAction): Promise<void> {
  const targetPath = path.resolve(action.artifact.targetPath);
  await fs.rm(targetPath, { force: true });
}

async function ensureParentDir(targetPath: string): Promise<void> {
  const dir = path.dirname(targetPath);
  await fs.mkdir(dir, { recursive: true });
}

