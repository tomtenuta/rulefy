import fs from 'node:fs/promises';
import path from 'node:path';
import { InstallPlanAction } from '../types.js';

export interface BackupRequest {
  cursorRulesDir: string;
  actions: InstallPlanAction[];
  timestamp?: string;
}

export interface BackupEntry {
  originalPath: string;
  backupPath: string;
}

export interface BackupResult {
  backupDir: string;
  entries: BackupEntry[];
}

export async function backupPlanTargets(request: BackupRequest): Promise<BackupResult | undefined> {
  const candidates = new Set<string>();

  for (const action of request.actions) {
    if (action.action === 'update' || action.action === 'remove') {
      candidates.add(path.resolve(action.artifact.targetPath));
    }
  }

  if (!candidates.size) {
    return undefined;
  }

  const timestamp = request.timestamp ?? new Date().toISOString().replace(/[:.]/g, '-');
  const backupDir = path.join(request.cursorRulesDir, '.backup', timestamp);
  await fs.mkdir(backupDir, { recursive: true });

  const entries: BackupEntry[] = [];

  for (const targetPath of candidates) {
    const relative = path.relative(request.cursorRulesDir, targetPath);
    if (relative.startsWith('..')) {
      continue;
    }

    const sourceExists = await pathExists(targetPath);
    if (!sourceExists) {
      continue;
    }

    const backupPath = path.join(backupDir, ...relative.split(path.sep));
    await fs.mkdir(path.dirname(backupPath), { recursive: true });
    await fs.copyFile(targetPath, backupPath);
    entries.push({
      originalPath: targetPath,
      backupPath,
    });
  }

  if (!entries.length) {
    // Remove the empty backup directory to avoid clutter.
    await fs.rm(backupDir, { recursive: true, force: true });
    return undefined;
  }

  return {
    backupDir,
    entries,
  };
}

async function pathExists(filePath: string): Promise<boolean> {
  try {
    const stats = await fs.stat(filePath);
    return stats.isFile();
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      return false;
    }
    throw error;
  }
}

