import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { CacheManager, CacheEntry } from '../cache-manager.js';
import { mkdir, writeFile, rm, access } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { constants } from 'node:fs';

describe('CacheManager', () => {
  let cacheManager: CacheManager;
  let testCacheDir: string;
  let originalHomedir: string;

  beforeEach(async () => {
    // Create temporary cache directory for testing
    testCacheDir = path.join(tmpdir(), `rulefy-test-cache-${Date.now()}`);
    await mkdir(testCacheDir, { recursive: true });

    // Mock homedir to use test directory
    originalHomedir = process.env.HOME || '';
    const testHome = path.join(testCacheDir, 'home');
    await mkdir(testHome, { recursive: true });
    process.env.HOME = testHome;

    cacheManager = new CacheManager();
  });

  afterEach(async () => {
    // Restore original homedir
    process.env.HOME = originalHomedir;

    // Clean up test directory
    try {
      await rm(testCacheDir, { recursive: true, force: true });
    } catch (error) {
      // Ignore cleanup errors
    }
  });

  describe('getCacheDir', () => {
    it('should return cache directory path', () => {
      const cacheDir = cacheManager.getCacheDir();
      expect(cacheDir).toContain('.rulefy/cache');
    });

    it('should be under user home directory', () => {
      const cacheDir = cacheManager.getCacheDir();
      expect(cacheDir).toContain(process.env.HOME || '');
    });
  });

  describe('getCachedBinary', () => {
    it('should return null if version not cached', async () => {
      const result = await cacheManager.getCachedBinary('0.1.4');
      expect(result).toBeNull();
    });

    it('should return cached binary path if valid', async () => {
      // Create test binary
      const version = '0.1.4';
      const testBinaryPath = path.join(testCacheDir, 'test-binary');
      const testContent = 'test binary content';
      await writeFile(testBinaryPath, testContent);

      // Cache it
      await cacheManager.cacheBinary(testBinaryPath, version);

      // Retrieve it
      const result = await cacheManager.getCachedBinary(version);
      expect(result).toBeTruthy();
      expect(result).toContain(version);
    });

    it('should return null if checksum validation fails', async () => {
      // Create test binary
      const version = '0.1.4';
      const testBinaryPath = path.join(testCacheDir, 'test-binary');
      await writeFile(testBinaryPath, 'original content');

      // Cache it
      await cacheManager.cacheBinary(testBinaryPath, version);

      // Modify the cached binary (corrupt it)
      const cachedPath = await cacheManager.getCachedBinary(version);
      if (cachedPath) {
        await writeFile(cachedPath, 'corrupted content');
      }

      // Try to retrieve - should fail checksum
      const result = await cacheManager.getCachedBinary(version);
      expect(result).toBeNull();
    });

    it('should update last used timestamp when retrieved', async () => {
      const version = '0.1.4';
      const testBinaryPath = path.join(testCacheDir, 'test-binary');
      await writeFile(testBinaryPath, 'test content');

      await cacheManager.cacheBinary(testBinaryPath, version);

      // Wait a bit
      await new Promise((resolve) => setTimeout(resolve, 100));

      const cached = await cacheManager.listCached();
      const entry1 = cached.find((e) => e.version === version);
      const timestamp1 = entry1?.lastUsedAt;

      // Retrieve binary
      await cacheManager.getCachedBinary(version);

      // Check timestamp updated
      const cached2 = await cacheManager.listCached();
      const entry2 = cached2.find((e) => e.version === version);
      const timestamp2 = entry2?.lastUsedAt;

      expect(timestamp2).not.toBe(timestamp1);
    });
  });

  describe('cacheBinary', () => {
    it('should store binary in cache', async () => {
      const version = '0.1.4';
      const testBinaryPath = path.join(testCacheDir, 'test-binary');
      const testContent = 'test binary content';
      await writeFile(testBinaryPath, testContent);

      await cacheManager.cacheBinary(testBinaryPath, version);

      const cached = await cacheManager.getCachedBinary(version);
      expect(cached).toBeTruthy();
    });

    it('should store metadata with version info', async () => {
      const version = '0.1.4';
      const testBinaryPath = path.join(testCacheDir, 'test-binary');
      await writeFile(testBinaryPath, 'test content');

      await cacheManager.cacheBinary(testBinaryPath, version);

      const cached = await cacheManager.listCached();
      const entry = cached.find((e) => e.version === version);

      expect(entry).toBeDefined();
      expect(entry?.version).toBe(version);
      expect(entry?.downloadedAt).toBeDefined();
      expect(entry?.lastUsedAt).toBeDefined();
      expect(entry?.size).toBeGreaterThan(0);
      expect(entry?.checksum).toBeDefined();
    });

    it('should create cache directory if not exists', async () => {
      const version = '0.1.5';
      const testBinaryPath = path.join(testCacheDir, 'test-binary');
      await writeFile(testBinaryPath, 'test content');

      // Cache directory shouldn't exist yet
      const cacheDir = cacheManager.getCacheDir();
      await rm(cacheDir, { recursive: true, force: true });

      await cacheManager.cacheBinary(testBinaryPath, version);

      // Verify directory was created
      await access(cacheDir, constants.R_OK);
    });

    it('should accept custom checksum', async () => {
      const version = '0.1.4';
      const testBinaryPath = path.join(testCacheDir, 'test-binary');
      await writeFile(testBinaryPath, 'test content');
      const customChecksum = 'abc123';

      await cacheManager.cacheBinary(testBinaryPath, version, customChecksum);

      const cached = await cacheManager.listCached();
      const entry = cached.find((e) => e.version === version);

      expect(entry?.checksum).toBe(customChecksum);
    });
  });

  describe('listCached', () => {
    it('should return empty array if no cache', async () => {
      const cached = await cacheManager.listCached();
      expect(cached).toEqual([]);
    });

    it('should list all cached versions', async () => {
      // Cache multiple versions
      const versions = ['0.1.4', '0.1.5', '0.1.6'];

      for (const version of versions) {
        const testBinaryPath = path.join(testCacheDir, `test-binary-${version}`);
        await writeFile(testBinaryPath, `content for ${version}`);
        await cacheManager.cacheBinary(testBinaryPath, version);
      }

      const cached = await cacheManager.listCached();
      expect(cached).toHaveLength(3);

      const cachedVersions = cached.map((e) => e.version).sort();
      expect(cachedVersions).toEqual(versions.sort());
    });

    it('should include complete metadata for each entry', async () => {
      const version = '0.1.4';
      const testBinaryPath = path.join(testCacheDir, 'test-binary');
      await writeFile(testBinaryPath, 'test content');

      await cacheManager.cacheBinary(testBinaryPath, version);

      const cached = await cacheManager.listCached();
      const entry = cached[0];

      expect(entry.version).toBeDefined();
      expect(entry.downloadedAt).toBeDefined();
      expect(entry.lastUsedAt).toBeDefined();
      expect(entry.size).toBeGreaterThan(0);
      expect(entry.checksum).toBeDefined();
    });
  });

  describe('cleanup', () => {
    it('should keep latest N versions by last used', async () => {
      // Cache 5 versions
      const versions = ['0.1.1', '0.1.2', '0.1.3', '0.1.4', '0.1.5'];

      for (const version of versions) {
        const testBinaryPath = path.join(testCacheDir, `test-binary-${version}`);
        await writeFile(testBinaryPath, `content for ${version}`);
        await cacheManager.cacheBinary(testBinaryPath, version);

        // Small delay to ensure different timestamps
        await new Promise((resolve) => setTimeout(resolve, 10));
      }

      // Keep only 3 latest
      const removed = await cacheManager.cleanup(3);
      expect(removed).toBe(2);

      const cached = await cacheManager.listCached();
      expect(cached).toHaveLength(3);
    });

    it('should remove oldest versions first', async () => {
      // Cache versions with different timestamps
      const versions = ['0.1.1', '0.1.2', '0.1.3'];

      for (const version of versions) {
        const testBinaryPath = path.join(testCacheDir, `test-binary-${version}`);
        await writeFile(testBinaryPath, `content for ${version}`);
        await cacheManager.cacheBinary(testBinaryPath, version);
        await new Promise((resolve) => setTimeout(resolve, 50));
      }

      // Access 0.1.1 to update its lastUsed timestamp
      await cacheManager.getCachedBinary('0.1.1');

      // Cleanup, keeping 2
      await cacheManager.cleanup(2);

      const cached = await cacheManager.listCached();
      const cachedVersions = cached.map((e) => e.version);

      // Should keep 0.1.1 (recently used) and 0.1.3 (newest)
      expect(cachedVersions).toContain('0.1.1');
      expect(cachedVersions).toContain('0.1.3');
    });

    it('should return count of removed entries', async () => {
      // Cache 4 versions
      for (let i = 1; i <= 4; i++) {
        const version = `0.1.${i}`;
        const testBinaryPath = path.join(testCacheDir, `test-binary-${version}`);
        await writeFile(testBinaryPath, 'content');
        await cacheManager.cacheBinary(testBinaryPath, version);
      }

      const removed = await cacheManager.cleanup(2);
      expect(removed).toBe(2);
    });

    it('should not remove anything if count is sufficient', async () => {
      // Cache 2 versions
      for (let i = 1; i <= 2; i++) {
        const version = `0.1.${i}`;
        const testBinaryPath = path.join(testCacheDir, `test-binary-${version}`);
        await writeFile(testBinaryPath, 'content');
        await cacheManager.cacheBinary(testBinaryPath, version);
      }

      const removed = await cacheManager.cleanup(3);
      expect(removed).toBe(0);

      const cached = await cacheManager.listCached();
      expect(cached).toHaveLength(2);
    });

    it('should default to keeping 3 versions', async () => {
      // Cache 5 versions
      for (let i = 1; i <= 5; i++) {
        const version = `0.1.${i}`;
        const testBinaryPath = path.join(testCacheDir, `test-binary-${version}`);
        await writeFile(testBinaryPath, 'content');
        await cacheManager.cacheBinary(testBinaryPath, version);
      }

      const removed = await cacheManager.cleanup();
      expect(removed).toBe(2);

      const cached = await cacheManager.listCached();
      expect(cached).toHaveLength(3);
    });
  });

  describe('getCacheSize', () => {
    it('should return 0 for empty cache', async () => {
      const size = await cacheManager.getCacheSize();
      expect(size).toBe(0);
    });

    it('should calculate total size of cached binaries', async () => {
      // Cache binaries of known sizes
      const versions = ['0.1.4', '0.1.5'];
      const contentSizes = [1000, 2000];

      for (let i = 0; i < versions.length; i++) {
        const version = versions[i];
        const content = 'x'.repeat(contentSizes[i]);
        const testBinaryPath = path.join(testCacheDir, `test-binary-${version}`);
        await writeFile(testBinaryPath, content);
        await cacheManager.cacheBinary(testBinaryPath, version);
      }

      const totalSize = await cacheManager.getCacheSize();
      expect(totalSize).toBe(3000);
    });
  });

  describe('clearAll', () => {
    it('should remove all cached entries', async () => {
      // Cache multiple versions
      for (let i = 1; i <= 3; i++) {
        const version = `0.1.${i}`;
        const testBinaryPath = path.join(testCacheDir, `test-binary-${version}`);
        await writeFile(testBinaryPath, 'content');
        await cacheManager.cacheBinary(testBinaryPath, version);
      }

      const cleared = await cacheManager.clearAll();
      expect(cleared).toBe(3);

      const cached = await cacheManager.listCached();
      expect(cached).toHaveLength(0);
    });

    it('should return 0 if cache is already empty', async () => {
      const cleared = await cacheManager.clearAll();
      expect(cleared).toBe(0);
    });
  });

  describe('getStats', () => {
    it('should return statistics for empty cache', async () => {
      const stats = await cacheManager.getStats();

      expect(stats.totalEntries).toBe(0);
      expect(stats.totalSize).toBe(0);
      expect(stats.oldestEntry).toBeUndefined();
      expect(stats.newestEntry).toBeUndefined();
    });

    it('should return correct statistics', async () => {
      // Cache versions at different times
      const versions = ['0.1.1', '0.1.2', '0.1.3'];

      for (const version of versions) {
        const testBinaryPath = path.join(testCacheDir, `test-binary-${version}`);
        await writeFile(testBinaryPath, 'x'.repeat(1000));
        await cacheManager.cacheBinary(testBinaryPath, version);
        await new Promise((resolve) => setTimeout(resolve, 50));
      }

      const stats = await cacheManager.getStats();

      expect(stats.totalEntries).toBe(3);
      expect(stats.totalSize).toBe(3000);
      expect(stats.oldestEntry).toBe('0.1.1');
      expect(stats.newestEntry).toBe('0.1.3');
    });

    it('should include last cleanup timestamp', async () => {
      // Cache and cleanup
      const version = '0.1.4';
      const testBinaryPath = path.join(testCacheDir, 'test-binary');
      await writeFile(testBinaryPath, 'content');
      await cacheManager.cacheBinary(testBinaryPath, version);

      await cacheManager.cleanup(1);

      const stats = await cacheManager.getStats();
      expect(stats.lastCleanup).toBeDefined();
    });
  });
});
