import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { BinaryDetector, BinaryLocation } from '../binary-detector.js';
import { mkdtemp, writeFile, chmod, rm, mkdir } from 'node:fs/promises';
import { tmpdir, homedir } from 'node:os';
import path from 'node:path';
import { execFile } from 'node:child_process';

// Mock child_process.execFile
vi.mock('node:child_process', () => ({
  execFile: vi.fn(),
}));

const mockedExecFile = vi.mocked(execFile);

describe('BinaryDetector', () => {
  let detector: BinaryDetector;
  let tempDir: string;

  beforeEach(async () => {
    detector = new BinaryDetector();
    tempDir = await mkdtemp(path.join(tmpdir(), 'rulefy-test-'));
    vi.clearAllMocks();
  });

  afterEach(async () => {
    try {
      await rm(tempDir, { recursive: true, force: true });
    } catch (error) {
      // Ignore cleanup errors
    }
  });

  describe('findBinary', () => {
    it('should find binary in ~/.rulefy/bin/', async () => {
      const homeDir = homedir();
      const rulefyBinDir = path.join(homeDir, '.rulefy', 'bin');
      const binaryName = 'rulefy-darwin-arm64';
      const binaryPath = path.join(rulefyBinDir, binaryName);

      // Mock successful version check
      mockedExecFile.mockImplementation((file, args, options, callback) => {
        if (typeof callback === 'function') {
          callback(null, { stdout: 'rulefy version 0.1.4 (commit: abc123, built: 2024-01-01)', stderr: '' });
        }
        return {} as any;
      });

      // Create test binary
      await mkdir(rulefyBinDir, { recursive: true });
      await writeFile(binaryPath, '#!/bin/sh\necho "rulefy version 0.1.4"', 'utf8');
      await chmod(binaryPath, 0o755);

      try {
        const result = await detector.findBinary('darwin', 'arm64');

        expect(result).not.toBeNull();
        expect(result?.path).toBe(binaryPath);
        expect(result?.version).toBe('0.1.4');
        expect(result?.isUsable).toBe(true);
      } finally {
        // Cleanup
        await rm(binaryPath, { force: true });
      }
    });

    it('should find binary in ./bin/', async () => {
      const projectBinDir = path.join(process.cwd(), 'bin');
      const binaryName = 'rulefy-darwin-arm64';
      const binaryPath = path.join(projectBinDir, binaryName);

      // Mock successful version check
      mockedExecFile.mockImplementation((file, args, options, callback) => {
        if (typeof callback === 'function') {
          callback(null, { stdout: 'rulefy version 0.1.5 (commit: def456, built: 2024-02-01)', stderr: '' });
        }
        return {} as any;
      });

      // Create test binary
      await mkdir(projectBinDir, { recursive: true });
      await writeFile(binaryPath, '#!/bin/sh\necho "rulefy version 0.1.5"', 'utf8');
      await chmod(binaryPath, 0o755);

      try {
        const result = await detector.findBinary('darwin', 'arm64');

        expect(result).not.toBeNull();
        expect(result?.path).toBe(binaryPath);
        expect(result?.version).toBe('0.1.5');
        expect(result?.isUsable).toBe(true);
      } finally {
        // Cleanup
        await rm(binaryPath, { force: true });
      }
    });

    it('should find generic binary in ./bin/rulefy', async () => {
      const projectBinDir = path.join(process.cwd(), 'bin');
      const binaryPath = path.join(projectBinDir, 'rulefy');

      // Mock successful version check
      mockedExecFile.mockImplementation((file, args, options, callback) => {
        if (typeof callback === 'function') {
          callback(null, { stdout: 'rulefy version dev (commit: unknown, built: unknown)', stderr: '' });
        }
        return {} as any;
      });

      // Create test binary
      await mkdir(projectBinDir, { recursive: true });
      await writeFile(binaryPath, '#!/bin/sh\necho "rulefy version dev"', 'utf8');
      await chmod(binaryPath, 0o755);

      try {
        const result = await detector.findBinary('darwin', 'arm64');

        expect(result).not.toBeNull();
        expect(result?.path).toBe(binaryPath);
        expect(result?.version).toBe('dev');
        expect(result?.isUsable).toBe(true);
      } finally {
        // Cleanup
        await rm(binaryPath, { force: true });
      }
    });

    it('should return null if binary not found anywhere', async () => {
      // Mock execFile to fail
      mockedExecFile.mockImplementation((file, args, options, callback) => {
        const error = new Error('Command failed') as NodeJS.ErrnoException;
        error.code = 'ENOENT';
        if (typeof callback === 'function') {
          callback(error, { stdout: '', stderr: '' });
        }
        return {} as any;
      });

      const result = await detector.findBinary('linux', 'amd64');

      expect(result).toBeNull();
    });

    it('should check locations in correct order (user -> project -> PATH)', async () => {
      const homeDir = homedir();
      const userBinDir = path.join(homeDir, '.rulefy', 'bin');
      const userBinaryPath = path.join(userBinDir, 'rulefy-darwin-arm64');
      const projectBinDir = path.join(process.cwd(), 'bin');
      const projectBinaryPath = path.join(projectBinDir, 'rulefy-darwin-arm64');

      // Mock to succeed only for the project binary we create
      mockedExecFile.mockImplementation((file, args, options, callback) => {
        if (typeof callback === 'function') {
          if (file === projectBinaryPath) {
            // Project binary - succeed
            callback(null, { stdout: 'rulefy version 0.2.0 (commit: xyz, built: 2024-03-01)', stderr: '' });
          } else {
            // All other paths - fail
            const error = new Error('ENOENT') as NodeJS.ErrnoException;
            error.code = 'ENOENT';
            callback(error, { stdout: '', stderr: '' });
          }
        }
        return {} as any;
      });

      // Create only project binary
      await mkdir(projectBinDir, { recursive: true });
      await writeFile(projectBinaryPath, '#!/bin/sh\necho "rulefy version 0.2.0"', 'utf8');
      await chmod(projectBinaryPath, 0o755);

      try {
        const result = await detector.findBinary('darwin', 'arm64');

        expect(result).not.toBeNull();
        expect(result?.path).toBe(projectBinaryPath);
      } finally {
        // Cleanup
        await rm(projectBinaryPath, { force: true });
      }
    });
  });

  describe('isBinaryUsable', () => {
    it('should return true for executable binary', async () => {
      const binaryPath = path.join(tempDir, 'test-binary');
      await writeFile(binaryPath, '#!/bin/sh\necho "test"', 'utf8');
      await chmod(binaryPath, 0o755);

      const result = await detector.isBinaryUsable(binaryPath);

      expect(result).toBe(true);
    });

    it('should return false for non-executable file', async () => {
      const binaryPath = path.join(tempDir, 'non-executable');
      await writeFile(binaryPath, 'not executable', 'utf8');
      await chmod(binaryPath, 0o644);

      const result = await detector.isBinaryUsable(binaryPath);

      expect(result).toBe(false);
    });

    it('should return false for non-existent file', async () => {
      const binaryPath = path.join(tempDir, 'does-not-exist');

      const result = await detector.isBinaryUsable(binaryPath);

      expect(result).toBe(false);
    });

    it('should throw on unexpected errors', async () => {
      // Test with invalid path that causes unexpected error
      const invalidPath = '\0invalid';

      await expect(detector.isBinaryUsable(invalidPath)).rejects.toThrow();
    });
  });

  describe('getBinaryVersion', () => {
    it('should parse version from standard output', async () => {
      const binaryPath = path.join(tempDir, 'test-binary');

      mockedExecFile.mockImplementation((file, args, options, callback) => {
        if (typeof callback === 'function') {
          callback(null, {
            stdout: 'rulefy version 1.2.3 (commit: abc123, built: 2024-01-15)',
            stderr: ''
          });
        }
        return {} as any;
      });

      const version = await detector.getBinaryVersion(binaryPath);

      expect(version).toBe('1.2.3');
    });

    it('should parse dev version', async () => {
      const binaryPath = path.join(tempDir, 'test-binary');

      mockedExecFile.mockImplementation((file, args, options, callback) => {
        if (typeof callback === 'function') {
          callback(null, {
            stdout: 'rulefy version dev (commit: unknown, built: unknown)',
            stderr: ''
          });
        }
        return {} as any;
      });

      const version = await detector.getBinaryVersion(binaryPath);

      expect(version).toBe('dev');
    });

    it('should handle invalid output', async () => {
      const binaryPath = path.join(tempDir, 'test-binary');

      mockedExecFile.mockImplementation((file, args, options, callback) => {
        if (typeof callback === 'function') {
          callback(null, { stdout: 'invalid output format', stderr: '' });
        }
        return {} as any;
      });

      const version = await detector.getBinaryVersion(binaryPath);

      expect(version).toBeNull();
    });

    it('should timeout on hung process', async () => {
      const binaryPath = path.join(tempDir, 'test-binary');

      mockedExecFile.mockImplementation((file, args, options, callback) => {
        const error = new Error('Timeout') as NodeJS.ErrnoException & { killed?: boolean };
        error.code = 'ETIMEDOUT';
        error.killed = true;
        if (typeof callback === 'function') {
          callback(error, { stdout: '', stderr: '' });
        }
        return {} as any;
      });

      const version = await detector.getBinaryVersion(binaryPath);

      expect(version).toBeNull();
    });

    it('should handle execution errors gracefully', async () => {
      const binaryPath = path.join(tempDir, 'test-binary');

      mockedExecFile.mockImplementation((file, args, options, callback) => {
        const error = new Error('Execution failed') as NodeJS.ErrnoException;
        error.code = 'ENOENT';
        if (typeof callback === 'function') {
          callback(error, { stdout: '', stderr: '' });
        }
        return {} as any;
      });

      const version = await detector.getBinaryVersion(binaryPath);

      expect(version).toBeNull();
    });
  });

  describe('runHealthCheck', () => {
    it('should return true for healthy binary', async () => {
      const binaryPath = path.join(tempDir, 'test-binary');

      mockedExecFile.mockImplementation((file, args, options, callback) => {
        if (typeof callback === 'function') {
          callback(null, {
            stdout: 'rulefy version 0.1.4 (commit: abc123, built: 2024-01-01)',
            stderr: ''
          });
        }
        return {} as any;
      });

      const result = await detector.runHealthCheck(binaryPath);

      expect(result).toBe(true);
    });

    it('should return false for broken binary with no output', async () => {
      const binaryPath = path.join(tempDir, 'test-binary');

      mockedExecFile.mockImplementation((file, args, options, callback) => {
        if (typeof callback === 'function') {
          callback(null, { stdout: '', stderr: '' });
        }
        return {} as any;
      });

      const result = await detector.runHealthCheck(binaryPath);

      expect(result).toBe(false);
    });

    it('should return false for binary with invalid output format', async () => {
      const binaryPath = path.join(tempDir, 'test-binary');

      mockedExecFile.mockImplementation((file, args, options, callback) => {
        if (typeof callback === 'function') {
          callback(null, { stdout: 'not a valid version string', stderr: '' });
        }
        return {} as any;
      });

      const result = await detector.runHealthCheck(binaryPath);

      expect(result).toBe(false);
    });

    it('should return false for binary that outputs to stderr', async () => {
      const binaryPath = path.join(tempDir, 'test-binary');

      mockedExecFile.mockImplementation((file, args, options, callback) => {
        if (typeof callback === 'function') {
          callback(null, {
            stdout: 'rulefy version 0.1.4 (commit: abc, built: 2024)',
            stderr: 'warning: something went wrong'
          });
        }
        return {} as any;
      });

      const result = await detector.runHealthCheck(binaryPath);

      expect(result).toBe(false);
    });

    it('should return false on execution errors', async () => {
      const binaryPath = path.join(tempDir, 'test-binary');

      mockedExecFile.mockImplementation((file, args, options, callback) => {
        const error = new Error('Failed to execute');
        if (typeof callback === 'function') {
          callback(error, { stdout: '', stderr: '' });
        }
        return {} as any;
      });

      const result = await detector.runHealthCheck(binaryPath);

      expect(result).toBe(false);
    });
  });

  describe('isVersionCompatible', () => {
    it('should return true for exact version match', () => {
      const result = detector.isVersionCompatible('0.1.4', '0.1.4');
      expect(result).toBe(true);
    });

    it('should return true for higher major version', () => {
      const result = detector.isVersionCompatible('1.0.0', '0.1.4');
      expect(result).toBe(true);
    });

    it('should return true for higher minor version', () => {
      const result = detector.isVersionCompatible('0.2.0', '0.1.4');
      expect(result).toBe(true);
    });

    it('should return true for higher patch version', () => {
      const result = detector.isVersionCompatible('0.1.5', '0.1.4');
      expect(result).toBe(true);
    });

    it('should return false for lower major version', () => {
      const result = detector.isVersionCompatible('0.1.4', '1.0.0');
      expect(result).toBe(false);
    });

    it('should return false for lower minor version', () => {
      const result = detector.isVersionCompatible('0.0.9', '0.1.0');
      expect(result).toBe(false);
    });

    it('should return false for lower patch version', () => {
      const result = detector.isVersionCompatible('0.1.3', '0.1.4');
      expect(result).toBe(false);
    });

    it('should return true for dev version (always compatible)', () => {
      const result = detector.isVersionCompatible('dev', '0.1.4');
      expect(result).toBe(true);
    });

    it('should handle versions with missing parts', () => {
      const result1 = detector.isVersionCompatible('1.0', '0.1.4');
      expect(result1).toBe(true);

      const result2 = detector.isVersionCompatible('1', '0.1.4');
      expect(result2).toBe(true);
    });

    it('should return false for invalid version formats', () => {
      const result = detector.isVersionCompatible('invalid', '0.1.4');
      expect(result).toBe(false);
    });
  });
});
