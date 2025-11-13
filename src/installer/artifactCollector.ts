import fs from 'node:fs/promises';
import path from 'node:path';
import { computeFileHash } from './utils/hash.js';
import { buildCharterTargetPath, buildCategoryTargetPath } from './utils/naming.js';
import { RuleArtifact, RunSelection } from '../types.js';

export interface ArtifactCollectorOptions {
  run: RunSelection;
  cursorRulesDir: string;
  projectName: string;
  include?: string[];
  groups?: string[];
  charterOnly?: boolean;
  categoriesOnly?: boolean;
}

export async function collectRuleArtifacts(options: ArtifactCollectorOptions): Promise<RuleArtifact[]> {
  const includeSet = toNormalizedSet(options.include);
  const groupSet = toNormalizedSet(options.groups);
  const artifacts: RuleArtifact[] = [];

  if (options.categoriesOnly !== true) {
    const charterArtifacts = await collectCharterArtifacts(options, includeSet, groupSet);
    artifacts.push(...charterArtifacts);
  }

  if (options.charterOnly !== true) {
    const categoryArtifacts = await collectCategoryArtifacts(options, includeSet, groupSet);
    artifacts.push(...categoryArtifacts);
  }

  artifacts.sort((a, b) => a.targetPath.localeCompare(b.targetPath));
  return artifacts;
}

async function collectCharterArtifacts(
  options: ArtifactCollectorOptions,
  includeSet: Set<string> | undefined,
  groupSet: Set<string> | undefined
): Promise<RuleArtifact[]> {
  const charterEntries: RuleArtifact[] = [];
  const dirents = await fs.readdir(options.run.charterDir, { withFileTypes: true });

  for (const entry of dirents) {
    if (!entry.isFile() || !entry.name.endsWith('.rules.mdc')) {
      continue;
    }

    const id = entry.name.replace(/\.rules\.mdc$/i, '');
    const sourcePath = path.join(options.run.charterDir, entry.name);
    const targetPath = buildCharterTargetPath(options.cursorRulesDir, options.projectName);
    const hash = await computeFileHash(sourcePath);

    const artifact: RuleArtifact = {
      id,
      type: 'charter',
      group: 'charter',
      sourcePath,
      targetPath,
      hash,
    };

    if (shouldIncludeArtifact(artifact, includeSet, groupSet)) {
      charterEntries.push(artifact);
    }
  }

  return charterEntries;
}

async function collectCategoryArtifacts(
  options: ArtifactCollectorOptions,
  includeSet: Set<string> | undefined,
  groupSet: Set<string> | undefined
): Promise<RuleArtifact[]> {
  const artifacts: RuleArtifact[] = [];

  await walkDirectory(options.run.categorizedDir, async (absolutePath, relativePath) => {
    if (!relativePath.endsWith('.rules.mdc')) {
      return;
    }

    const normalizedRelative = relativePath.replace(/\\/g, '/');
    const dirName = path.dirname(normalizedRelative);
    const id = path.basename(normalizedRelative, '.rules.mdc');
    const group = dirName === '.' ? undefined : dirName;

    const targetPath = buildCategoryTargetPath(options.cursorRulesDir, group, id);
    const hash = await computeFileHash(absolutePath);

    const artifact: RuleArtifact = {
      id,
      type: 'category',
      group,
      sourcePath: absolutePath,
      targetPath,
      hash,
    };

    if (shouldIncludeArtifact(artifact, includeSet, groupSet)) {
      artifacts.push(artifact);
    }
  });

  return artifacts;
}

function shouldIncludeArtifact(
  artifact: RuleArtifact,
  includeSet: Set<string> | undefined,
  groupSet: Set<string> | undefined
): boolean {
  if (includeSet && includeSet.size > 0) {
    const composite = artifact.group ? `${artifact.group}/${artifact.id}` : artifact.id;
    if (!includeSet.has(artifact.id.toLowerCase()) && (!artifact.group || !includeSet.has(artifact.group.toLowerCase())) && !includeSet.has(composite.toLowerCase())) {
      return false;
    }
  }

  if (artifact.type === 'category' && groupSet && groupSet.size > 0) {
    if (!artifact.group || (!groupSet.has(artifact.group.toLowerCase()) && !isGroupPrefixMatch(groupSet, artifact.group))) {
      return false;
    }
  }

  if (artifact.type === 'charter' && groupSet && groupSet.size > 0) {
    return groupSet.has('charter');
  }

  return true;
}

function toNormalizedSet(values?: string[]): Set<string> | undefined {
  if (!values || values.length === 0) {
    return undefined;
  }
  return new Set(values.flatMap(value => value.split(',')).map(value => value.trim().toLowerCase()).filter(Boolean));
}

async function walkDirectory(baseDir: string, visitor: (absolutePath: string, relativePath: string) => Promise<void>): Promise<void> {
  const stack: Array<{ dir: string; relative: string }> = [{ dir: baseDir, relative: '.' }];

  while (stack.length) {
    const { dir, relative } = stack.pop()!;
    const dirents = await fs.readdir(dir, { withFileTypes: true });

    for (const dirent of dirents) {
      if (dirent.name === 'manifest.json') {
        continue;
      }

      const absolutePath = path.join(dir, dirent.name);
      const relativePath = relative === '.' ? dirent.name : path.join(relative, dirent.name);

      if (dirent.isDirectory()) {
        stack.push({ dir: absolutePath, relative: relativePath });
      } else if (dirent.isFile()) {
        await visitor(absolutePath, relativePath);
      }
    }
  }
}

function isGroupPrefixMatch(groupSet: Set<string>, group: string): boolean {
  const normalizedGroup = group.toLowerCase();
  for (const candidate of groupSet) {
    if (normalizedGroup === candidate) {
      return true;
    }
    if (normalizedGroup.startsWith(`${candidate}/`)) {
      return true;
    }
  }
  return false;
}

