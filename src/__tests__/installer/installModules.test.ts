import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { collectRuleArtifacts } from '../../installer/artifactCollector.js';
import { backupPlanTargets } from '../../installer/backupManager.js';
import { applyInstallPlan } from '../../installer/fileApplier.js';
import { createInstallPlan } from '../../installer/installPlanner.js';
import { resolveRunSelection } from '../../installer/runResolver.js';
import { computeFileHash, computeStringHash } from '../../installer/utils/hash.js';
import { buildCategoryTargetPath, buildCharterTargetPath } from '../../installer/utils/naming.js';
import { RuleArtifact, RunManifestEntry } from '../../types.js';

describe('installer modules', () => {
  let tempRoot: string;
  let caseDir: string;
  let runsDir: string;
  let cursorDir: string;

  beforeAll(async () => {
    tempRoot = await fs.mkdtemp(path.join(os.tmpdir(), 'rulefy-install-'));
  });

  afterAll(async () => {
    if (tempRoot) {
      await fs.rm(tempRoot, { recursive: true, force: true });
    }
  });

  beforeEach(async () => {
    caseDir = path.join(tempRoot, `${Date.now()}-${Math.random().toString(16).slice(2)}`);
    runsDir = path.join(caseDir, 'runs');
    cursorDir = path.join(caseDir, 'cursor');
    await fs.mkdir(runsDir, { recursive: true });
    await fs.mkdir(cursorDir, { recursive: true });
  });

  afterEach(async () => {
    if (caseDir) {
      await fs.rm(caseDir, { recursive: true, force: true });
    }
  });

  it('computes deterministic hashes', () => {
    const hashA = computeStringHash('rulefy');
    const hashB = computeStringHash('rulefy');
    const hashC = computeStringHash('install');

    expect(hashA).toBe(hashB);
    expect(hashA).not.toBe(hashC);
  });

  it('resolves the latest approved run by default', async () => {
    const runOld = await setupRun('run-old', 'approved', 'old charter', [
      { group: 'quality', id: 'testing', content: 'old testing' },
    ]);
    await writeManifest([runOld]);

    const runNew = await setupRun('run-new', 'approved', 'new charter', [
      { group: 'quality', id: 'testing', content: 'new testing' },
    ]);
    await writeManifest([runOld, { ...runNew, createdAt: new Date(Date.now() + 1000).toISOString() }]);

    const selection = await resolveRunSelection({
      baseRunsDir: runsDir,
      force: false,
    });

    expect(selection.id).toBe('run-new');
    expect(selection.charterDir.endsWith(path.join('run-new', 'charter'))).toBe(true);
  });

  it('rejects unapproved runs unless forced', async () => {
    const runPending = await setupRun('run-pending', 'pending', 'charter content', [
      { group: 'quality', id: 'testing', content: 'pending testing' },
    ]);
    await writeManifest([runPending]);

    await expect(
      resolveRunSelection({
        baseRunsDir: runsDir,
        force: false,
      })
    ).rejects.toThrow(/not approved/);

    const selection = await resolveRunSelection({
      baseRunsDir: runsDir,
      force: true,
    });

    expect(selection.id).toBe('run-pending');
  });

  it('collects charter and category artifacts', async () => {
    const runEntry = await setupRun('run-artifacts', 'approved', 'charter body', [
      { group: 'quality', id: 'testing', content: 'test guidance' },
      { group: 'infrastructure', id: 'llm', content: 'llm guidance' },
    ]);
    await writeManifest([runEntry]);

    const runSelection = await resolveRunSelection({
      baseRunsDir: runsDir,
      force: false,
    });

    const projectName = 'sample-app';
    const artifacts = await collectRuleArtifacts({
      run: runSelection,
      cursorRulesDir: cursorDir,
      projectName,
      include: undefined,
      groups: undefined,
    });

    expect(artifacts).toHaveLength(3);

    const charterTarget = buildCharterTargetPath(cursorDir, projectName);
    const charter = artifacts.find(item => item.type === 'charter');
    expect(charter?.targetPath).toBe(charterTarget);

    const qualityRule = artifacts.find(item => item.group === 'quality');
    expect(qualityRule?.targetPath).toBe(buildCategoryTargetPath(cursorDir, 'quality', 'testing'));
  });

  it('creates an install plan with add, update, and prune operations', async () => {
    const sourceDir = path.join(caseDir, 'source-run');
    const categoryDir = path.join(sourceDir, 'categorized', 'quality');
    await fs.mkdir(categoryDir, { recursive: true });

    const addSource = path.join(categoryDir, 'new-guidelines.rules.mdc');
    const updateSource = path.join(categoryDir, 'existing-guidelines.rules.mdc');

    await fs.writeFile(addSource, 'New guidelines', 'utf-8');
    await fs.writeFile(updateSource, 'Updated content', 'utf-8');

    const updateTarget = path.join(cursorDir, 'quality', 'existing-guidelines.rules.mdc');
    const staleTarget = path.join(cursorDir, 'quality', 'stale.rules.mdc');
    const manualTarget = path.join(cursorDir, 'manual', 'keep.rules.mdc');

    await fs.mkdir(path.dirname(updateTarget), { recursive: true });
    await fs.writeFile(updateTarget, 'Outdated content', 'utf-8');
    await fs.writeFile(staleTarget, 'Remove me', 'utf-8');
    await fs.mkdir(path.dirname(manualTarget), { recursive: true });
    await fs.writeFile(manualTarget, 'Manual rule should remain', 'utf-8');

    const artifacts: RuleArtifact[] = [
      {
        id: 'new-guidelines',
        type: 'category',
        group: 'quality',
        sourcePath: addSource,
        targetPath: path.join(cursorDir, 'quality', 'new-guidelines.rules.mdc'),
        hash: await computeFileHash(addSource),
      },
      {
        id: 'existing-guidelines',
        type: 'category',
        group: 'quality',
        sourcePath: updateSource,
        targetPath: updateTarget,
        hash: await computeFileHash(updateSource),
      },
    ];

    const plan = await createInstallPlan(artifacts, {
      cursorRulesDir: cursorDir,
      pruneStale: true,
    });

    expect(plan.summary).toEqual({
      added: 1,
      updated: 1,
      removed: 1,
      unchanged: 0,
    });

    const removeAction = plan.actions.find(action => action.action === 'remove');
    expect(removeAction?.artifact.targetPath).toBe(staleTarget);
    expect(plan.actions.some(action => action.artifact.targetPath === manualTarget)).toBe(false);
  });

  it('creates backups for files slated for mutation', async () => {
    const updateTarget = path.join(cursorDir, 'quality', 'to-update.rules.mdc');
    const removeTarget = path.join(cursorDir, 'quality', 'to-remove.rules.mdc');

    await fs.mkdir(path.dirname(updateTarget), { recursive: true });
    await fs.writeFile(updateTarget, 'Old content', 'utf-8');
    await fs.writeFile(removeTarget, 'Remove this', 'utf-8');

    const sourceUpdate = path.join(caseDir, 'update-source.rules.mdc');
    await fs.writeFile(sourceUpdate, 'New content', 'utf-8');

    const artifacts: RuleArtifact[] = [
      {
        id: 'to-update',
        type: 'category',
        group: 'quality',
        sourcePath: sourceUpdate,
        targetPath: updateTarget,
        hash: await computeFileHash(sourceUpdate),
      },
    ];

    const plan = await createInstallPlan(artifacts, {
      cursorRulesDir: cursorDir,
      pruneStale: true,
    });

    const backupResult = await backupPlanTargets({
      cursorRulesDir: cursorDir,
      actions: plan.actions,
      timestamp: 'test-backup',
    });

    expect(backupResult).toBeDefined();
    expect(backupResult?.entries).toHaveLength(2);
    const backupPaths = backupResult?.entries.map(entry => entry.backupPath) ?? [];
    expect(backupPaths.every(backup => backup.includes('.backup/test-backup/'))).toBe(true);
  });

  it('applies install plans to the cursor directory', async () => {
    const addSource = path.join(caseDir, 'add.rules.mdc');
    const updateSource = path.join(caseDir, 'update.rules.mdc');
    await fs.writeFile(addSource, 'Add me', 'utf-8');
    await fs.writeFile(updateSource, 'Updated', 'utf-8');

    const addTarget = path.join(cursorDir, 'quality', 'add.rules.mdc');
    const updateTarget = path.join(cursorDir, 'quality', 'update.rules.mdc');
    const removeTarget = path.join(cursorDir, 'quality', 'remove.rules.mdc');

    await fs.mkdir(path.dirname(updateTarget), { recursive: true });
    await fs.writeFile(updateTarget, 'Old version', 'utf-8');
    await fs.writeFile(removeTarget, 'Remove this', 'utf-8');

    const artifacts: RuleArtifact[] = [
      {
        id: 'add',
        type: 'category',
        group: 'quality',
        sourcePath: addSource,
        targetPath: addTarget,
        hash: await computeFileHash(addSource),
      },
      {
        id: 'update',
        type: 'category',
        group: 'quality',
        sourcePath: updateSource,
        targetPath: updateTarget,
        hash: await computeFileHash(updateSource),
      },
    ];

    const plan = await createInstallPlan(artifacts, {
      cursorRulesDir: cursorDir,
      pruneStale: true,
    });

    await applyInstallPlan(plan, { dryRun: false });

    const addContents = await fs.readFile(addTarget, 'utf-8');
    const updateContents = await fs.readFile(updateTarget, 'utf-8');
    const removeExists = await pathExists(removeTarget);

    expect(addContents).toBe('Add me');
    expect(updateContents).toBe('Updated');
    expect(removeExists).toBe(false);
  });

  async function setupRun(
    runId: string,
    status: 'pending' | 'approved',
    charterContent: string,
    categories: Array<{ group: string; id: string; content: string }>
  ): Promise<RunManifestEntry> {
    const runDir = path.join(runsDir, runId);
    const charterDir = path.join(runDir, 'charter');
    const categorizedDir = path.join(runDir, 'categorized');

    await fs.mkdir(charterDir, { recursive: true });
    await fs.mkdir(categorizedDir, { recursive: true });

    await fs.writeFile(path.join(charterDir, 'overarching.rules.mdc'), charterContent, 'utf-8');

    for (const category of categories) {
      const targetDir = path.join(categorizedDir, category.group);
      await fs.mkdir(targetDir, { recursive: true });
      await fs.writeFile(path.join(targetDir, `${category.id}.rules.mdc`), category.content, 'utf-8');
    }

    return {
      runId,
      createdAt: new Date().toISOString(),
      chunkCount: 1,
      categoriesCount: categories.length,
      aggregationEnabled: false,
      outputDir: path.relative(process.cwd(), runDir),
      options: {},
      reviewStatus: status,
      notes: [],
      charterGenerated: true,
      charterPath: path.relative(process.cwd(), path.join(charterDir, 'overarching.rules.mdc')),
      charterProvider: 'test-provider',
      charterUpdatedAt: new Date().toISOString(),
    };
  }

  async function writeManifest(entries: RunManifestEntry[]): Promise<void> {
    const manifestDir = path.join(runsDir, 'manifests');
    await fs.mkdir(manifestDir, { recursive: true });
    const manifestPath = path.join(manifestDir, 'runs.json');
    const manifest = {
      runs: entries.sort((a, b) => a.createdAt.localeCompare(b.createdAt)),
    };
    await fs.writeFile(manifestPath, JSON.stringify(manifest, null, 2), 'utf-8');
  }

  async function pathExists(targetPath: string): Promise<boolean> {
    try {
      const stats = await fs.stat(targetPath);
      return stats.isFile();
    } catch (error) {
      if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
        return false;
      }
      throw error;
    }
  }
});

