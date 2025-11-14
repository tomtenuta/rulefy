import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { BinaryManager } from '../binary-manager.js';
import { writeFile, mkdir, rm, readFile } from 'node:fs/promises';
import { createHash } from 'node:crypto';
import path from 'node:path';
import { tmpdir } from 'node:os';
import type { BridgeConfig } from '../config.js';

describe('BinaryManager - Download & Verification', () => {
  let manager: BinaryManager;
  let testDir: string;
  let mockConfig: BridgeConfig;

  beforeEach(async () => {
    // Create temporary test directory
    testDir = path.join(tmpdir(), `rulefy-test-${Date.now()}`);
    await mkdir(testDir, { recursive: true });

    // Mock configuration for testing
    mockConfig = {
      github: {
        owner: 'niklub',
        repo: 'rulefy',
        apiBaseUrl: 'https://api.github.com',
        releasesBaseUrl: 'https://github.com/niklub/rulefy/releases/download',
      },
      download: {
        timeoutMs: 5000,
        maxRetries: 3,
        retryDelayMs: 100,
      },
      binary: {
        installDir: testDir,
        fallbackToTypeScript: true,
        autoUpdate: false,
      },
      version: {
        currentTypeScriptVersion: '0.1.4',
        minimumGoVersion: '0.1.4',
      },
      features: {
        useGoBinary: true,
        strictVersionCheck: false,
      },
    };

    manager = new BinaryManager(mockConfig);
  });

  afterEach(async () => {
    // Clean up test directory
    await rm(testDir, { recursive: true, force: true });
    vi.restoreAllMocks();
  });

  describe('ensureBinary', () => {
    it('should return existing binary if valid', async () => {
      // Create a valid binary file
      const binaryName = manager.getBinaryName();
      const binaryPath = path.join(testDir, binaryName);
      await writeFile(binaryPath, '#!/bin/sh\necho "rulefy version 0.1.4"');

      // Import and spy on createBinaryDetector after manager is created
      const binaryDetectorModule = await import('../binary-detector.js');
      const mockFindBinary = vi.fn().mockResolvedValue({
        path: binaryPath,
        version: '0.1.4',
        isUsable: true,
      });

      vi.spyOn(binaryDetectorModule, 'createBinaryDetector').mockReturnValue({
        findBinary: mockFindBinary,
        isBinaryUsable: vi.fn().mockResolvedValue(true),
        getBinaryVersion: vi.fn().mockResolvedValue('0.1.4'),
        runHealthCheck: vi.fn().mockResolvedValue(true),
        isVersionCompatible: vi.fn().mockReturnValue(true),
      } as any);

      const result = await manager.ensureBinary();
      expect(result).toBe(binaryPath);
      expect(mockFindBinary).toHaveBeenCalled();
    });

    it('should throw if getLatestVersion fails', async () => {
      // Mock detector to return no binary
      const binaryDetectorModule = await import('../binary-detector.js');
      vi.spyOn(binaryDetectorModule, 'createBinaryDetector').mockReturnValue({
        findBinary: vi.fn().mockResolvedValue(null),
        isBinaryUsable: vi.fn().mockResolvedValue(false),
        getBinaryVersion: vi.fn().mockResolvedValue(null),
        runHealthCheck: vi.fn().mockResolvedValue(false),
        isVersionCompatible: vi.fn().mockReturnValue(false),
      } as any);

      // Mock fetch to fail
      global.fetch = vi.fn().mockResolvedValue({
        ok: false,
        status: 500,
      });

      await expect(manager.ensureBinary()).rejects.toThrow(
        /Failed to determine latest version/
      );
    });

    it('should throw if download fails', async () => {
      // Mock detector to return no binary
      const binaryDetectorModule = await import('../binary-detector.js');
      vi.spyOn(binaryDetectorModule, 'createBinaryDetector').mockReturnValue({
        findBinary: vi.fn().mockResolvedValue(null),
        isBinaryUsable: vi.fn().mockResolvedValue(false),
        getBinaryVersion: vi.fn().mockResolvedValue(null),
        runHealthCheck: vi.fn().mockResolvedValue(false),
        isVersionCompatible: vi.fn().mockReturnValue(false),
      } as any);

      // Mock successful version fetch
      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ tag_name: 'v0.1.4' }),
      });

      // Mock download failure
      vi.spyOn(manager as any, 'downloadFile').mockRejectedValue(
        new Error('Network error')
      );

      await expect(manager.ensureBinary()).rejects.toThrow(
        /Failed to download binary/
      );
    });

    it('should throw if checksum verification fails', async () => {
      // Mock detector to return no binary
      const binaryDetectorModule = await import('../binary-detector.js');
      vi.spyOn(binaryDetectorModule, 'createBinaryDetector').mockReturnValue({
        findBinary: vi.fn().mockResolvedValue(null),
        isBinaryUsable: vi.fn().mockResolvedValue(false),
        getBinaryVersion: vi.fn().mockResolvedValue(null),
        runHealthCheck: vi.fn().mockResolvedValue(false),
        isVersionCompatible: vi.fn().mockReturnValue(false),
      } as any);

      // Mock successful version fetch
      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ tag_name: 'v0.1.4' }),
      });

      // Mock successful download
      vi.spyOn(manager as any, 'downloadFile').mockResolvedValue(undefined);

      // Mock failed verification
      vi.spyOn(manager, 'verifyBinary').mockResolvedValue(false);

      await expect(manager.ensureBinary()).rejects.toThrow(
        /checksum verification/
      );
    });
  });

  describe('downloadBinary', () => {
    it('should return true on successful download', async () => {
      const targetPath = path.join(testDir, 'test-binary');

      // Mock successful download
      vi.spyOn(manager as any, 'downloadFile').mockResolvedValue(undefined);

      const result = await manager.downloadBinary('0.1.4', targetPath);
      expect(result).toBe(true);
    });

    it('should return false on 404 error', async () => {
      const targetPath = path.join(testDir, 'test-binary');

      // Mock 404 error
      vi.spyOn(manager as any, 'downloadFile').mockRejectedValue(
        new Error('HTTP 404: Not Found')
      );

      const result = await manager.downloadBinary('0.1.4', targetPath);
      expect(result).toBe(false);
    });

    it('should retry on transient failures', async () => {
      const targetPath = path.join(testDir, 'test-binary');

      // Mock first two attempts fail, third succeeds
      const downloadFileSpy = vi
        .spyOn(manager as any, 'downloadFile')
        .mockRejectedValueOnce(new Error('Network error'))
        .mockRejectedValueOnce(new Error('Network error'))
        .mockResolvedValueOnce(undefined);

      const result = await manager.downloadBinary('0.1.4', targetPath);
      expect(result).toBe(true);
      expect(downloadFileSpy).toHaveBeenCalledTimes(3);
    });

    it('should return false after max retries exhausted', async () => {
      const targetPath = path.join(testDir, 'test-binary');

      // Mock all attempts fail
      vi.spyOn(manager as any, 'downloadFile').mockRejectedValue(
        new Error('Network error')
      );

      const result = await manager.downloadBinary('0.1.4', targetPath);
      expect(result).toBe(false);
    });
  });

  describe('getLatestVersion', () => {
    it('should fetch latest version from GitHub API', async () => {
      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({
          tag_name: 'v0.1.5',
        }),
      });

      const version = await manager.getLatestVersion();
      expect(version).toBe('0.1.5');
    });

    it('should strip "v" prefix from tag name', async () => {
      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({
          tag_name: 'v1.2.3',
        }),
      });

      const version = await manager.getLatestVersion();
      expect(version).toBe('1.2.3');
    });

    it('should handle API errors gracefully', async () => {
      global.fetch = vi.fn().mockResolvedValue({
        ok: false,
        status: 500,
      });

      const version = await manager.getLatestVersion();
      expect(version).toBeNull();
    });

    it('should handle network errors gracefully', async () => {
      global.fetch = vi.fn().mockRejectedValue(new Error('Network error'));

      const version = await manager.getLatestVersion();
      expect(version).toBeNull();
    });

    it('should timeout after configured duration', async () => {
      // Create a manager with very short timeout for testing
      const fastConfig = {
        ...mockConfig,
        download: {
          ...mockConfig.download,
          timeoutMs: 50, // Very short timeout
        },
      };
      const fastManager = new BinaryManager(fastConfig);

      // Mock fetch to throw timeout error (simulating AbortController behavior)
      global.fetch = vi.fn().mockImplementation(
        () =>
          new Promise((_, reject) => {
            setTimeout(() => {
              const error = new Error('The operation was aborted');
              error.name = 'AbortError';
              reject(error);
            }, 100); // Longer than timeout
          })
      );

      const version = await fastManager.getLatestVersion();
      expect(version).toBeNull();
    });
  });

  describe('verifyBinary', () => {
    it('should verify correct checksum', async () => {
      // Create a test file
      const testContent = 'test binary content';
      const testPath = path.join(testDir, 'test-binary');
      await writeFile(testPath, testContent);

      // Compute expected hash
      const hash = createHash('sha256');
      hash.update(testContent);
      const expectedHash = hash.digest('hex');

      // Mock checksums.txt response
      const binaryName = manager.getBinaryName();
      const checksumText = `${expectedHash}  ${binaryName}\nabc123  other-binary`;

      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        text: async () => checksumText,
      });

      const result = await manager.verifyBinary(testPath, '0.1.4');
      expect(result).toBe(true);
    });

    it('should reject incorrect checksum', async () => {
      // Create a test file
      const testContent = 'test binary content';
      const testPath = path.join(testDir, 'test-binary');
      await writeFile(testPath, testContent);

      // Mock checksums.txt with wrong hash
      const binaryName = manager.getBinaryName();
      const wrongHash = 'deadbeef123456789';
      const checksumText = `${wrongHash}  ${binaryName}`;

      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        text: async () => checksumText,
      });

      const result = await manager.verifyBinary(testPath, '0.1.4');
      expect(result).toBe(false);
    });

    it('should handle missing checksum file', async () => {
      const testPath = path.join(testDir, 'test-binary');
      await writeFile(testPath, 'test content');

      global.fetch = vi.fn().mockResolvedValue({
        ok: false,
        status: 404,
      });

      const result = await manager.verifyBinary(testPath, '0.1.4');
      expect(result).toBe(false);
    });

    it('should handle binary not in checksums file', async () => {
      const testPath = path.join(testDir, 'test-binary');
      await writeFile(testPath, 'test content');

      // Checksums file without our binary
      const checksumText = 'abc123  other-binary\ndef456  another-binary';

      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        text: async () => checksumText,
      });

      const result = await manager.verifyBinary(testPath, '0.1.4');
      expect(result).toBe(false);
    });

    it('should parse checksums.txt correctly', async () => {
      const testContent = 'test binary';
      const testPath = path.join(testDir, 'test-binary');
      await writeFile(testPath, testContent);

      // Compute expected hash
      const hash = createHash('sha256');
      hash.update(testContent);
      const expectedHash = hash.digest('hex');

      const binaryName = manager.getBinaryName();
      // Test various formats (spaces, tabs, etc.)
      const checksumText = `abc123  other-binary
${expectedHash}  ${binaryName}
def456\tanother-binary`;

      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        text: async () => checksumText,
      });

      const result = await manager.verifyBinary(testPath, '0.1.4');
      expect(result).toBe(true);
    });
  });

  describe('installBinary', () => {
    it('should install binary with execute permissions', async () => {
      const sourcePath = path.join(testDir, 'source-binary');
      const targetPath = path.join(testDir, 'target-binary');

      await writeFile(sourcePath, '#!/bin/sh\necho "test"');

      await manager.installBinary(sourcePath, targetPath);

      // Check file exists at target
      const content = await readFile(targetPath, 'utf-8');
      expect(content).toBe('#!/bin/sh\necho "test"');

      // Check permissions (on Unix-like systems)
      if (process.platform !== 'win32') {
        const { stat } = await import('node:fs/promises');
        const stats = await stat(targetPath);
        // 0o755 = rwxr-xr-x
        expect(stats.mode & 0o777).toBe(0o755);
      }
    });

    it('should create install directory if missing', async () => {
      const newDir = path.join(testDir, 'new-install-dir');
      const sourcePath = path.join(testDir, 'source-binary');
      const targetPath = path.join(newDir, 'target-binary');

      await writeFile(sourcePath, 'test content');

      // Override getInstallDir to return new directory
      vi.spyOn(manager, 'getInstallDir').mockReturnValue(newDir);

      await manager.installBinary(sourcePath, targetPath);

      // Check directory was created
      const { stat } = await import('node:fs/promises');
      const stats = await stat(newDir);
      expect(stats.isDirectory()).toBe(true);
    });

    it('should replace existing binary atomically', async () => {
      const sourcePath = path.join(testDir, 'source-binary');
      const targetPath = path.join(testDir, 'target-binary');

      // Create existing binary
      await writeFile(targetPath, 'old content');

      // Install new binary
      await writeFile(sourcePath, 'new content');
      await manager.installBinary(sourcePath, targetPath);

      // Check new content
      const content = await readFile(targetPath, 'utf-8');
      expect(content).toBe('new content');
    });
  });

  describe('shouldUpdate', () => {
    it('should return version if update available', async () => {
      // Mock detector to return existing binary
      const binaryDetectorModule = await import('../binary-detector.js');
      vi.spyOn(binaryDetectorModule, 'createBinaryDetector').mockReturnValue({
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.3',
          isUsable: true,
        }),
      } as any);

      // Mock latest version
      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ tag_name: 'v0.1.4' }),
      });

      const updateVersion = await manager.shouldUpdate();
      expect(updateVersion).toBe('0.1.4');
    });

    it('should return null if already latest', async () => {
      // Mock detector to return existing binary
      const binaryDetectorModule = await import('../binary-detector.js');
      vi.spyOn(binaryDetectorModule, 'createBinaryDetector').mockReturnValue({
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.4',
          isUsable: true,
        }),
      } as any);

      // Mock latest version
      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ tag_name: 'v0.1.4' }),
      });

      const updateVersion = await manager.shouldUpdate();
      expect(updateVersion).toBeNull();
    });

    it('should return null for dev versions', async () => {
      // Mock detector to return dev binary
      const binaryDetectorModule = await import('../binary-detector.js');
      vi.spyOn(binaryDetectorModule, 'createBinaryDetector').mockReturnValue({
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: 'dev',
          isUsable: true,
        }),
      } as any);

      // Mock latest version
      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ tag_name: 'v0.1.4' }),
      });

      const updateVersion = await manager.shouldUpdate();
      expect(updateVersion).toBeNull();
    });

    it('should return null if no binary installed', async () => {
      // Mock detector to return no binary
      const binaryDetectorModule = await import('../binary-detector.js');
      vi.spyOn(binaryDetectorModule, 'createBinaryDetector').mockReturnValue({
        findBinary: vi.fn().mockResolvedValue(null),
      } as any);

      const updateVersion = await manager.shouldUpdate();
      expect(updateVersion).toBeNull();
    });

    it('should return null if cannot get latest version', async () => {
      // Mock detector to return existing binary
      const binaryDetectorModule = await import('../binary-detector.js');
      vi.spyOn(binaryDetectorModule, 'createBinaryDetector').mockReturnValue({
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.3',
          isUsable: true,
        }),
      } as any);

      // Mock API error
      global.fetch = vi.fn().mockResolvedValue({
        ok: false,
        status: 500,
      });

      const updateVersion = await manager.shouldUpdate();
      expect(updateVersion).toBeNull();
    });
  });

  describe('computeSHA256', () => {
    it('should compute correct hash', async () => {
      const testContent = 'test file content';
      const testPath = path.join(testDir, 'test-file');
      await writeFile(testPath, testContent);

      // Compute expected hash
      const expectedHash = createHash('sha256')
        .update(testContent)
        .digest('hex');

      const actualHash = await (manager as any).computeSHA256(testPath);
      expect(actualHash).toBe(expectedHash);
    });

    it('should handle empty files', async () => {
      const testPath = path.join(testDir, 'empty-file');
      await writeFile(testPath, '');

      const expectedHash = createHash('sha256').update('').digest('hex');

      const actualHash = await (manager as any).computeSHA256(testPath);
      expect(actualHash).toBe(expectedHash);
    });

    it('should handle binary content', async () => {
      const testPath = path.join(testDir, 'binary-file');
      const binaryContent = Buffer.from([0x00, 0x01, 0x02, 0xff, 0xfe]);
      await writeFile(testPath, binaryContent);

      const expectedHash = createHash('sha256')
        .update(binaryContent)
        .digest('hex');

      const actualHash = await (manager as any).computeSHA256(testPath);
      expect(actualHash).toBe(expectedHash);
    });
  });

  describe('ensureInstallDir', () => {
    it('should create install directory if missing', async () => {
      const newDir = path.join(testDir, 'new-dir', 'nested', 'path');

      // Override getInstallDir
      vi.spyOn(manager, 'getInstallDir').mockReturnValue(newDir);

      await (manager as any).ensureInstallDir();

      // Check directory exists
      const { stat } = await import('node:fs/promises');
      const stats = await stat(newDir);
      expect(stats.isDirectory()).toBe(true);
    });

    it('should not fail if directory already exists', async () => {
      const existingDir = path.join(testDir, 'existing-dir');
      await mkdir(existingDir, { recursive: true });

      // Override getInstallDir
      vi.spyOn(manager, 'getInstallDir').mockReturnValue(existingDir);

      await expect((manager as any).ensureInstallDir()).resolves.not.toThrow();
    });
  });
});
