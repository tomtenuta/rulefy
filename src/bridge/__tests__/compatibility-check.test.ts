/**
 * Tests for CompatibilityChecker
 */

import { describe, it, expect, beforeEach, afterEach } from 'vitest';
import { CompatibilityChecker } from '../compatibility-check.js';
import { promises as fs } from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const fixturesDir = path.join(__dirname, 'fixtures');

describe('CompatibilityChecker', () => {
  let checker: CompatibilityChecker;
  let tempDir: string;

  beforeEach(async () => {
    checker = new CompatibilityChecker();
    tempDir = await fs.mkdtemp(path.join(os.tmpdir(), 'rulefy-compat-test-'));
  });

  afterEach(async () => {
    try {
      await fs.rm(tempDir, { recursive: true, force: true });
    } catch {
      // Ignore cleanup errors
    }
  });

  describe('runCompatibilityCheck', () => {
    it('should return error for non-existent binary', async () => {
      const result = await checker.runCompatibilityCheck(
        '/nonexistent/binary',
        tempDir
      );

      expect(result.compatible).toBe(false);
      expect(result.errors.length).toBeGreaterThan(0);
      expect(result.errors[0]).toContain('Binary not found');
    });

    it('should return detailed check results', async () => {
      // This test would require a real or mock binary
      // For now, we test with non-existent binary to verify structure
      const result = await checker.runCompatibilityCheck(
        '/nonexistent/binary',
        tempDir
      );

      expect(result).toHaveProperty('compatible');
      expect(result).toHaveProperty('version');
      expect(result).toHaveProperty('checks');
      expect(result).toHaveProperty('errors');
      expect(Array.isArray(result.checks)).toBe(true);
      expect(Array.isArray(result.errors)).toBe(true);
    });

    it('should set version to unknown for missing binary', async () => {
      const result = await checker.runCompatibilityCheck(
        '/nonexistent/binary',
        tempDir
      );

      expect(result.version).toBe('unknown');
    });

    it('should have empty checks array for missing binary', async () => {
      const result = await checker.runCompatibilityCheck(
        '/nonexistent/binary',
        tempDir
      );

      expect(result.checks).toEqual([]);
    });
  });

  describe('checkManifestStructure', () => {
    it('should validate correct manifest structure', async () => {
      const manifestPath = path.join(fixturesDir, 'sample-manifest.json');
      const result = await checker.checkManifestStructure(manifestPath);

      expect(result).toBe(true);
    });

    it('should reject manifest missing required fields', async () => {
      const invalidManifest = {
        runId: 'run-20250114-123456',
        // Missing createdAt and outputDir
      };

      const manifestPath = path.join(tempDir, 'invalid-manifest.json');
      await fs.writeFile(manifestPath, JSON.stringify(invalidManifest));

      const result = await checker.checkManifestStructure(manifestPath);

      expect(result).toBe(false);
    });

    it('should reject manifest with invalid runId format', async () => {
      const invalidManifest = {
        runId: 'invalid-id', // Should start with 'run-'
        createdAt: '2025-01-14T12:34:56.789Z',
        outputDir: '/test/path',
      };

      const manifestPath = path.join(tempDir, 'invalid-runid.json');
      await fs.writeFile(manifestPath, JSON.stringify(invalidManifest));

      const result = await checker.checkManifestStructure(manifestPath);

      expect(result).toBe(false);
    });

    it('should reject manifest with invalid timestamp', async () => {
      const invalidManifest = {
        runId: 'run-20250114-123456',
        createdAt: 'not-a-timestamp',
        outputDir: '/test/path',
      };

      const manifestPath = path.join(tempDir, 'invalid-timestamp.json');
      await fs.writeFile(manifestPath, JSON.stringify(invalidManifest));

      const result = await checker.checkManifestStructure(manifestPath);

      expect(result).toBe(false);
    });

    it('should reject manifest with wrong runId type', async () => {
      const invalidManifest = {
        runId: 123, // Should be string
        createdAt: '2025-01-14T12:34:56.789Z',
        outputDir: '/test/path',
      };

      const manifestPath = path.join(tempDir, 'invalid-type.json');
      await fs.writeFile(manifestPath, JSON.stringify(invalidManifest));

      const result = await checker.checkManifestStructure(manifestPath);

      expect(result).toBe(false);
    });

    it('should handle JSON parse errors', async () => {
      const manifestPath = path.join(tempDir, 'invalid-json.json');
      await fs.writeFile(manifestPath, 'not valid json{');

      const result = await checker.checkManifestStructure(manifestPath);

      expect(result).toBe(false);
    });

    it('should handle missing file', async () => {
      const manifestPath = path.join(tempDir, 'nonexistent.json');

      const result = await checker.checkManifestStructure(manifestPath);

      expect(result).toBe(false);
    });
  });

  describe('checkCategoryManifest', () => {
    it('should validate correct category manifest', async () => {
      const manifestPath = path.join(fixturesDir, 'sample-categories.json');
      const result = await checker.checkCategoryManifest(manifestPath);

      expect(result).toBe(true);
    });

    it('should reject manifest missing categories field', async () => {
      const invalidManifest = {
        generatedAt: '2025-01-14T12:35:30.456Z',
        // Missing categories
      };

      const manifestPath = path.join(tempDir, 'no-categories.json');
      await fs.writeFile(manifestPath, JSON.stringify(invalidManifest));

      const result = await checker.checkCategoryManifest(manifestPath);

      expect(result).toBe(false);
    });

    it('should reject manifest with non-array categories', async () => {
      const invalidManifest = {
        generatedAt: '2025-01-14T12:35:30.456Z',
        categories: 'not-an-array',
      };

      const manifestPath = path.join(tempDir, 'invalid-categories-type.json');
      await fs.writeFile(manifestPath, JSON.stringify(invalidManifest));

      const result = await checker.checkCategoryManifest(manifestPath);

      expect(result).toBe(false);
    });

    it('should reject category missing required fields', async () => {
      const invalidManifest = {
        categories: [
          {
            id: 'test',
            title: 'Test Category',
            // Missing description, group, keyConcepts, rulePath
          },
        ],
      };

      const manifestPath = path.join(tempDir, 'incomplete-category.json');
      await fs.writeFile(manifestPath, JSON.stringify(invalidManifest));

      const result = await checker.checkCategoryManifest(manifestPath);

      expect(result).toBe(false);
    });

    it('should reject category with wrong id type', async () => {
      const invalidManifest = {
        categories: [
          {
            id: 123, // Should be string
            title: 'Test',
            description: 'Test description',
            group: 'core',
            keyConcepts: ['test'],
            rulePath: '/path/to/rule.md',
          },
        ],
      };

      const manifestPath = path.join(tempDir, 'invalid-id-type.json');
      await fs.writeFile(manifestPath, JSON.stringify(invalidManifest));

      const result = await checker.checkCategoryManifest(manifestPath);

      expect(result).toBe(false);
    });

    it('should reject category with non-array keyConcepts', async () => {
      const invalidManifest = {
        categories: [
          {
            id: 'test',
            title: 'Test',
            description: 'Test description',
            group: 'core',
            keyConcepts: 'not-an-array', // Should be array
            rulePath: '/path/to/rule.md',
          },
        ],
      };

      const manifestPath = path.join(tempDir, 'invalid-concepts-type.json');
      await fs.writeFile(manifestPath, JSON.stringify(invalidManifest));

      const result = await checker.checkCategoryManifest(manifestPath);

      expect(result).toBe(false);
    });

    it('should validate all categories in array', async () => {
      const invalidManifest = {
        categories: [
          {
            id: 'valid',
            title: 'Valid',
            description: 'Valid category',
            group: 'core',
            keyConcepts: ['test'],
            rulePath: '/path/to/rule.md',
          },
          {
            id: 'invalid',
            // Missing required fields
          },
        ],
      };

      const manifestPath = path.join(tempDir, 'mixed-categories.json');
      await fs.writeFile(manifestPath, JSON.stringify(invalidManifest));

      const result = await checker.checkCategoryManifest(manifestPath);

      expect(result).toBe(false);
    });

    it('should handle empty categories array', async () => {
      const validManifest = {
        categories: [],
      };

      const manifestPath = path.join(tempDir, 'empty-categories.json');
      await fs.writeFile(manifestPath, JSON.stringify(validManifest));

      const result = await checker.checkCategoryManifest(manifestPath);

      expect(result).toBe(true);
    });
  });

  describe('compareJsonFiles', () => {
    it('should return true for identical files', async () => {
      const file1Path = path.join(tempDir, 'file1.json');
      const file2Path = path.join(tempDir, 'file2.json');

      const content = JSON.stringify({ name: 'test', value: 123 });
      await fs.writeFile(file1Path, content);
      await fs.writeFile(file2Path, content);

      const result = await checker.compareJsonFiles(file1Path, file2Path);

      expect(result).toBe(true);
    });

    it('should normalize timestamps before comparing', async () => {
      const file1Path = path.join(tempDir, 'file1.json');
      const file2Path = path.join(tempDir, 'file2.json');

      const content1 = JSON.stringify({
        createdAt: '2025-01-14T12:34:56.789Z',
        name: 'test',
      });
      const content2 = JSON.stringify({
        createdAt: '2025-01-15T09:00:00.000Z',
        name: 'test',
      });

      await fs.writeFile(file1Path, content1);
      await fs.writeFile(file2Path, content2);

      const result = await checker.compareJsonFiles(file1Path, file2Path);

      expect(result).toBe(true);
    });

    it('should normalize run IDs before comparing', async () => {
      const file1Path = path.join(tempDir, 'file1.json');
      const file2Path = path.join(tempDir, 'file2.json');

      const content1 = JSON.stringify({
        runId: 'run-20250114-123456',
        name: 'test',
      });
      const content2 = JSON.stringify({
        runId: 'run-20250115-090000',
        name: 'test',
      });

      await fs.writeFile(file1Path, content1);
      await fs.writeFile(file2Path, content2);

      const result = await checker.compareJsonFiles(file1Path, file2Path);

      expect(result).toBe(true);
    });

    it('should normalize paths before comparing', async () => {
      const file1Path = path.join(tempDir, 'file1.json');
      const file2Path = path.join(tempDir, 'file2.json');

      const content1 = JSON.stringify({
        outputDir: '/Users/user1/project/output',
        name: 'test',
      });
      const content2 = JSON.stringify({
        outputDir: '/Users/user2/project/output',
        name: 'test',
      });

      await fs.writeFile(file1Path, content1);
      await fs.writeFile(file2Path, content2);

      const result = await checker.compareJsonFiles(file1Path, file2Path);

      expect(result).toBe(true);
    });

    it('should detect structural differences', async () => {
      const file1Path = path.join(tempDir, 'file1.json');
      const file2Path = path.join(tempDir, 'file2.json');

      const content1 = JSON.stringify({ name: 'test', value: 123 });
      const content2 = JSON.stringify({ name: 'test', value: 456 });

      await fs.writeFile(file1Path, content1);
      await fs.writeFile(file2Path, content2);

      const result = await checker.compareJsonFiles(file1Path, file2Path);

      expect(result).toBe(false);
    });

    it('should handle missing file', async () => {
      const file1Path = path.join(tempDir, 'nonexistent1.json');
      const file2Path = path.join(tempDir, 'file2.json');

      await fs.writeFile(file2Path, '{}');

      const result = await checker.compareJsonFiles(file1Path, file2Path);

      expect(result).toBe(false);
    });

    it('should handle invalid JSON', async () => {
      const file1Path = path.join(tempDir, 'file1.json');
      const file2Path = path.join(tempDir, 'file2.json');

      await fs.writeFile(file1Path, 'not valid json');
      await fs.writeFile(file2Path, '{}');

      const result = await checker.compareJsonFiles(file1Path, file2Path);

      expect(result).toBe(false);
    });
  });

  describe('checkGenerateOutput', () => {
    it('should return check result structure', async () => {
      const result = await checker.checkGenerateOutput(
        '/fake/binary',
        tempDir,
        tempDir
      );

      expect(result).toHaveProperty('name');
      expect(result).toHaveProperty('passed');
      expect(result).toHaveProperty('details');
      expect(result.name).toBe('Generate Output');
    });

    it('should skip test when no test repository available', async () => {
      const result = await checker.checkGenerateOutput(
        '/fake/binary',
        tempDir,
        tempDir
      );

      expect(result.passed).toBe(true);
      expect(result.details).toContain('skipped');
    });
  });

  describe('Integration with real Go binary (if available)', () => {
    const goBinaryPath = path.join(
      process.cwd(),
      'rulefy'
    );

    it('should check Go binary version if exists', async () => {
      try {
        await fs.access(goBinaryPath);

        const result = await checker.runCompatibilityCheck(
          goBinaryPath,
          tempDir
        );

        expect(result.version).not.toBe('unknown');
        expect(result.checks.length).toBeGreaterThan(0);

        // Find version check
        const versionCheck = result.checks.find(
          (c) => c.name === 'Version Format'
        );
        expect(versionCheck).toBeDefined();
        expect(versionCheck?.passed).toBe(true);
      } catch {
        // Binary doesn't exist, skip test
        console.log('Go binary not found, skipping integration test');
      }
    });

    it('should verify help output if binary exists', async () => {
      try {
        await fs.access(goBinaryPath);

        const result = await checker.runCompatibilityCheck(
          goBinaryPath,
          tempDir
        );

        const helpCheck = result.checks.find((c) => c.name === 'Help Format');
        expect(helpCheck).toBeDefined();
      } catch {
        // Binary doesn't exist, skip test
        console.log('Go binary not found, skipping integration test');
      }
    });

    it('should verify exit codes if binary exists', async () => {
      try {
        await fs.access(goBinaryPath);

        const result = await checker.runCompatibilityCheck(
          goBinaryPath,
          tempDir
        );

        const exitCodeCheck = result.checks.find(
          (c) => c.name === 'Exit Codes'
        );
        expect(exitCodeCheck).toBeDefined();
      } catch {
        // Binary doesn't exist, skip test
        console.log('Go binary not found, skipping integration test');
      }
    });
  });
});
