import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import process from 'node:process';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { installCommand } from '../../install.js';

describe('installCommand integration', () => {
  let originalCwd: string;
  let tempRoot: string;
  let caseDir: string;
  let runsDir: string;
  let cursorDir: string;

  beforeAll(() => {
    originalCwd = process.cwd();
  });

  afterAll(() => {
    process.chdir(originalCwd);
  });

  beforeEach(async () => {
    tempRoot = await fs.mkdtemp(path.join(os.tmpdir(), 'rulefy-install-int-'));
    caseDir = path.join(tempRoot, 'workspace');
    runsDir = path.join(caseDir, 'rulefy_runs');
    cursorDir = path.join(caseDir, '.cursor', 'rules');

    await fs.mkdir(path.join(caseDir, '.cursor'), { recursive: true });
    await fs.mkdir(runsDir, { recursive: true });
    process.chdir(caseDir);

    await setupRunArtifacts('run-001', {
      charter: 'Initial charter content',
      categories: [
        { group: 'quality', id: 'testing', content: 'Initial testing guidance' },
      ],
    });
    await writeManifest([
      createManifestEntry('run-001', {
        reviewStatus: 'approved',
        charterPath: path.join('rulefy_runs', 'run-001', 'charter', 'overarching.rules.mdc'),
        categoriesCount: 1,
      }),
    ]);
  });

  afterEach(async () => {
    process.chdir(originalCwd);
    await fs.rm(tempRoot, { recursive: true, force: true });
  });

  it('performs dry-run and full install with backups and manifest updates', async () => {
    const charterTarget = path.join(cursorDir, '00-workspace-charter.rules.mdc');
    const categoryTarget = path.join(cursorDir, 'quality', 'testing.rules.mdc');

    await installCommand(undefined, {
      runsDir,
      cursorDir,
      dryRun: true,
    });

    expect(await fileExists(charterTarget)).toBe(false);

    await installCommand(undefined, {
      runsDir,
      cursorDir,
      note: 'initial install',
    });

    expect(await fileExists(charterTarget)).toBe(true);
    expect(await fileExists(categoryTarget)).toBe(true);
    expect(await fs.readFile(charterTarget, 'utf-8')).toContain('Initial charter content');
    expect(await fs.readFile(categoryTarget, 'utf-8')).toContain('Initial testing guidance');

    const manifestPath = path.join(runsDir, 'manifests', 'runs.json');
    let manifest = await readManifestFile(manifestPath);
    expect(manifest.runs[0].notes).toContain('initial install');
    expect(manifest.runs[0].lastInstalledAt).toBeDefined();

    // modify source artifacts to trigger updates and backups
    await fs.writeFile(
      path.join(runsDir, 'run-001', 'charter', 'overarching.rules.mdc'),
      'Updated charter content',
      'utf-8'
    );
    await fs.writeFile(
      path.join(runsDir, 'run-001', 'categorized', 'quality', 'testing.rules.mdc'),
      'Updated testing guidance',
      'utf-8'
    );

    const staleRule = path.join(cursorDir, 'quality', 'stale.rules.mdc');
    await fs.mkdir(path.dirname(staleRule), { recursive: true });
    await fs.writeFile(staleRule, 'Stale content', 'utf-8');

    await installCommand(undefined, {
      runsDir,
      cursorDir,
      backup: true,
      pruneStale: true,
      note: 'second install',
    });

    const backupsDir = path.join(cursorDir, '.backup');
    const backupContents = await fs.readdir(backupsDir);
    expect(backupContents.length).toBeGreaterThanOrEqual(1);
    const latestBackupDir = path.join(backupsDir, backupContents.sort().pop()!);
    const backupFiles = await listFiles(latestBackupDir);
    expect(backupFiles.some(file => file.endsWith('quality/testing.rules.mdc'))).toBe(true);

    const updatedCharter = await fs.readFile(charterTarget, 'utf-8');
    const updatedCategory = await fs.readFile(categoryTarget, 'utf-8');
    expect(updatedCharter).toContain('Updated charter content');
    expect(updatedCategory).toContain('Updated testing guidance');
    expect(await fileExists(staleRule)).toBe(false);

    manifest = await readManifestFile(manifestPath);
    expect(manifest.runs[0].notes).toContain('second install');
    expect(manifest.runs[0].notes).toHaveLength(2);
    expect(manifest.runs[0].lastInstalledAt).toBeDefined();
  });

  async function setupRunArtifacts(
    runId: string,
    contents: {
      charter: string;
      categories: Array<{ group: string; id: string; content: string }>;
    }
  ): Promise<void> {
    const runDir = path.join(runsDir, runId);
    const charterDir = path.join(runDir, 'charter');
    const categorizedDir = path.join(runDir, 'categorized');

    await fs.mkdir(charterDir, { recursive: true });
    await fs.mkdir(categorizedDir, { recursive: true });

    await fs.writeFile(path.join(charterDir, 'overarching.rules.mdc'), contents.charter, 'utf-8');

    for (const category of contents.categories) {
      const categoryDir = path.join(categorizedDir, category.group);
      await fs.mkdir(categoryDir, { recursive: true });
      await fs.writeFile(path.join(categoryDir, `${category.id}.rules.mdc`), category.content, 'utf-8');
    }
  }

  function createManifestEntry(
    runId: string,
    overrides: Partial<{
      reviewStatus: 'pending' | 'approved';
      charterPath: string;
      categoriesCount: number;
    }> = {}
  ) {
    return {
      runId,
      createdAt: new Date().toISOString(),
      chunkCount: 1,
      categoriesCount: overrides.categoriesCount ?? 1,
      aggregationEnabled: false,
      outputDir: path.join('rulefy_runs', runId),
      options: {},
      reviewStatus: overrides.reviewStatus ?? 'approved',
      notes: [],
      charterGenerated: true,
      charterPath: overrides.charterPath ?? path.join('rulefy_runs', runId, 'charter', 'overarching.rules.mdc'),
      charterProvider: 'test-provider',
      charterUpdatedAt: new Date().toISOString(),
    };
  }

  async function writeManifest(entries: Array<Record<string, unknown>>): Promise<void> {
    const manifestDir = path.join(runsDir, 'manifests');
    await fs.mkdir(manifestDir, { recursive: true });
    const manifestPath = path.join(manifestDir, 'runs.json');
    await fs.writeFile(manifestPath, JSON.stringify({ runs: entries }, null, 2), 'utf-8');
  }

  async function fileExists(filePath: string): Promise<boolean> {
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

  async function listFiles(baseDir: string): Promise<string[]> {
    const results: string[] = [];
    async function walk(dir: string): Promise<void> {
      const entries = await fs.readdir(dir, { withFileTypes: true });
      for (const entry of entries) {
        const entryPath = path.join(dir, entry.name);
        if (entry.isDirectory()) {
          await walk(entryPath);
        } else {
          results.push(entryPath);
        }
      }
    }
    await walk(baseDir);
    return results;
  }

  async function readManifestFile(manifestPath: string): Promise<any> {
    const contents = await fs.readFile(manifestPath, 'utf-8');
    return JSON.parse(contents);
  }
});

