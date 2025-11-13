import fs from 'node:fs/promises';
import path from 'node:path';
import { computeFileHash } from './utils/hash.js';
import { RuleArtifact, InstallPlan, InstallPlanAction } from '../types.js';

export interface InstallPlannerOptions {
  cursorRulesDir: string;
  pruneStale?: boolean;
}

export async function createInstallPlan(
  artifacts: RuleArtifact[],
  options: InstallPlannerOptions
): Promise<InstallPlan> {
  const planActions: InstallPlanAction[] = [];
  const summary = {
    added: 0,
    updated: 0,
    removed: 0,
    unchanged: 0,
  };

  const targetMap = new Map<string, RuleArtifact>();
  for (const artifact of artifacts) {
    targetMap.set(path.resolve(artifact.targetPath), artifact);
  }

  const existingHashes = new Map<string, string>();

  for (const artifact of artifacts) {
    const resolvedTarget = path.resolve(artifact.targetPath);
    const existingHash = await readExistingHash(resolvedTarget);

    if (!existingHash) {
      planActions.push({
        artifact,
        action: 'add',
        reason: 'Target file missing',
      });
      summary.added += 1;
      continue;
    }

    existingHashes.set(resolvedTarget, existingHash);

    if (existingHash === artifact.hash) {
      planActions.push({
        artifact,
        action: 'noop',
        previousHash: existingHash,
        reason: 'Already up to date',
      });
      summary.unchanged += 1;
    } else {
      planActions.push({
        artifact,
        action: 'update',
        previousHash: existingHash,
        reason: 'Hash mismatch',
      });
      summary.updated += 1;
    }
  }

  if (options.pruneStale) {
    const managedGroups = new Set(
      artifacts.filter(artifact => artifact.type === 'category' && artifact.group).map(artifact => artifact.group!.toLowerCase())
    );
    const charterTargets = new Set(
      artifacts.filter(artifact => artifact.type === 'charter').map(artifact => path.resolve(artifact.targetPath))
    );

    const staleTargets = await findStaleTargets(options.cursorRulesDir, targetMap, managedGroups, charterTargets);
    for (const stalePath of staleTargets) {
      const previousHash =
        existingHashes.get(stalePath) ?? (await computeFileHash(stalePath).catch(() => undefined));
      const artifact = buildRemovalArtifact(options.cursorRulesDir, stalePath, previousHash);
      planActions.push({
        artifact,
        action: 'remove',
        previousHash: previousHash,
        reason: 'Stale file (not present in source artifacts)',
      });
      summary.removed += 1;
    }
  }

  return {
    actions: planActions,
    summary,
  };
}

async function readExistingHash(targetPath: string): Promise<string | undefined> {
  try {
    const stats = await fs.stat(targetPath);
    if (!stats.isFile()) {
      return undefined;
    }
    return await computeFileHash(targetPath);
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      return undefined;
    }
    throw error;
  }
}

async function findStaleTargets(
  cursorDir: string,
  targetMap: Map<string, RuleArtifact>,
  managedGroups: Set<string>,
  charterTargets: Set<string>
): Promise<string[]> {
  const stale: string[] = [];
  const existingFiles = await listRulesDirectory(cursorDir);

  for (const existingFile of existingFiles) {
    const resolved = path.resolve(existingFile);
    if (targetMap.has(resolved)) {
      continue;
    }

    const rel = normalizeRelativePath(cursorDir, resolved);
    if (!rel) {
      continue;
    }

    if (rel.startsWith('.backup/')) {
      continue;
    }

    if (charterTargets.has(resolved)) {
      stale.push(resolved);
      continue;
    }

    const group = path.dirname(rel);
    if (group === '.' || !group) {
      continue;
    }

    const normalizedGroup = group.toLowerCase();
    if (managedGroups.has(normalizedGroup) || isGroupPrefixMatch(managedGroups, normalizedGroup)) {
      stale.push(resolved);
    }
  }

  return stale;
}

async function listRulesDirectory(cursorDir: string): Promise<string[]> {
  const results: string[] = [];

  async function walk(dir: string): Promise<void> {
    let dirents;
    try {
      dirents = await fs.readdir(dir, { withFileTypes: true });
    } catch (error) {
      if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
        return;
      }
      throw error;
    }

    for (const dirent of dirents) {
      if (dirent.name.startsWith('.backup')) {
        continue;
      }

      const absolutePath = path.join(dir, dirent.name);

      if (dirent.isDirectory()) {
        await walk(absolutePath);
      } else if (dirent.isFile() && dirent.name.endsWith('.rules.mdc')) {
        results.push(absolutePath);
      }
    }
  }

  await walk(cursorDir);
  return results;
}

function normalizeRelativePath(baseDir: string, targetPath: string): string | undefined {
  const relative = path.relative(baseDir, targetPath);
  if (relative.startsWith('..')) {
    return undefined;
  }
  return relative.split(path.sep).join('/');
}

function isGroupPrefixMatch(groups: Set<string>, candidate: string): boolean {
  for (const group of groups) {
    if (candidate === group) {
      return true;
    }
    if (candidate.startsWith(`${group}/`)) {
      return true;
    }
  }
  return false;
}

function buildRemovalArtifact(
  cursorDir: string,
  targetPath: string,
  previousHash: string | undefined
): RuleArtifact {
  const relative = normalizeRelativePath(cursorDir, targetPath) ?? path.basename(targetPath);
  const id = relative.replace(/\\/g, '/').split('/').pop()!.replace(/\.rules\.mdc$/i, '');
  const dirName = path.dirname(relative).replace(/\\/g, '/');
  const isCharter = /^00-[a-z0-9-]+-charter\.rules\.mdc$/i.test(path.basename(relative));

  return {
    id,
    type: isCharter ? 'charter' : 'category',
    group: isCharter ? 'charter' : dirName !== '.' ? dirName : undefined,
    sourcePath: targetPath,
    targetPath,
    hash: previousHash ?? '',
  };
}

