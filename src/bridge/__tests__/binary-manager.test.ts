import { describe, it, expect, beforeEach, vi } from 'vitest';
import { BinaryManager, PlatformInfo } from '../binary-manager.js';
import { homedir } from 'node:os';
import path from 'node:path';

describe('BinaryManager', () => {
  let manager: BinaryManager;

  beforeEach(() => {
    manager = new BinaryManager();
  });

  describe('getPlatformInfo', () => {
    it('should detect darwin-arm64 correctly', () => {
      // Mock process values
      const originalPlatform = process.platform;
      const originalArch = process.arch;

      Object.defineProperty(process, 'platform', {
        value: 'darwin',
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: 'arm64',
        writable: true,
        configurable: true,
      });

      const manager = new BinaryManager();
      const info = manager.getPlatformInfo();

      expect(info.os).toBe('darwin');
      expect(info.arch).toBe('arm64');
      expect(info.binaryName).toBe('rulefy-darwin-arm64');

      // Restore
      Object.defineProperty(process, 'platform', {
        value: originalPlatform,
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: originalArch,
        writable: true,
        configurable: true,
      });
    });

    it('should detect darwin-amd64 correctly', () => {
      const originalPlatform = process.platform;
      const originalArch = process.arch;

      Object.defineProperty(process, 'platform', {
        value: 'darwin',
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: 'x64',
        writable: true,
        configurable: true,
      });

      const manager = new BinaryManager();
      const info = manager.getPlatformInfo();

      expect(info.os).toBe('darwin');
      expect(info.arch).toBe('amd64');
      expect(info.binaryName).toBe('rulefy-darwin-amd64');

      // Restore
      Object.defineProperty(process, 'platform', {
        value: originalPlatform,
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: originalArch,
        writable: true,
        configurable: true,
      });
    });

    it('should detect linux-amd64 correctly', () => {
      const originalPlatform = process.platform;
      const originalArch = process.arch;

      Object.defineProperty(process, 'platform', {
        value: 'linux',
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: 'x64',
        writable: true,
        configurable: true,
      });

      const manager = new BinaryManager();
      const info = manager.getPlatformInfo();

      expect(info.os).toBe('linux');
      expect(info.arch).toBe('amd64');
      expect(info.binaryName).toBe('rulefy-linux-amd64');

      // Restore
      Object.defineProperty(process, 'platform', {
        value: originalPlatform,
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: originalArch,
        writable: true,
        configurable: true,
      });
    });

    it('should detect linux-arm64 correctly', () => {
      const originalPlatform = process.platform;
      const originalArch = process.arch;

      Object.defineProperty(process, 'platform', {
        value: 'linux',
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: 'arm64',
        writable: true,
        configurable: true,
      });

      const manager = new BinaryManager();
      const info = manager.getPlatformInfo();

      expect(info.os).toBe('linux');
      expect(info.arch).toBe('arm64');
      expect(info.binaryName).toBe('rulefy-linux-arm64');

      // Restore
      Object.defineProperty(process, 'platform', {
        value: originalPlatform,
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: originalArch,
        writable: true,
        configurable: true,
      });
    });

    it('should detect windows-amd64 correctly', () => {
      const originalPlatform = process.platform;
      const originalArch = process.arch;

      Object.defineProperty(process, 'platform', {
        value: 'win32',
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: 'x64',
        writable: true,
        configurable: true,
      });

      const manager = new BinaryManager();
      const info = manager.getPlatformInfo();

      expect(info.os).toBe('windows');
      expect(info.arch).toBe('amd64');
      expect(info.binaryName).toBe('rulefy-windows-amd64.exe');

      // Restore
      Object.defineProperty(process, 'platform', {
        value: originalPlatform,
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: originalArch,
        writable: true,
        configurable: true,
      });
    });

    it('should throw on unsupported platform', () => {
      const originalPlatform = process.platform;
      const originalArch = process.arch;

      Object.defineProperty(process, 'platform', {
        value: 'freebsd',
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: 'x64',
        writable: true,
        configurable: true,
      });

      const manager = new BinaryManager();

      expect(() => manager.getPlatformInfo()).toThrow(/Unsupported platform: freebsd/);

      // Restore
      Object.defineProperty(process, 'platform', {
        value: originalPlatform,
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: originalArch,
        writable: true,
        configurable: true,
      });
    });

    it('should throw on unsupported architecture', () => {
      const originalPlatform = process.platform;
      const originalArch = process.arch;

      Object.defineProperty(process, 'platform', {
        value: 'linux',
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: 'ia32',
        writable: true,
        configurable: true,
      });

      const manager = new BinaryManager();

      expect(() => manager.getPlatformInfo()).toThrow(/Unsupported architecture: ia32/);

      // Restore
      Object.defineProperty(process, 'platform', {
        value: originalPlatform,
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: originalArch,
        writable: true,
        configurable: true,
      });
    });

    it('should cache platform info on subsequent calls', () => {
      const info1 = manager.getPlatformInfo();
      const info2 = manager.getPlatformInfo();

      expect(info1).toBe(info2); // Same object reference
    });
  });

  describe('getBinaryName', () => {
    it('should return correct binary name for darwin', () => {
      const originalPlatform = process.platform;
      const originalArch = process.arch;

      Object.defineProperty(process, 'platform', {
        value: 'darwin',
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: 'arm64',
        writable: true,
        configurable: true,
      });

      const manager = new BinaryManager();
      const binaryName = manager.getBinaryName();

      expect(binaryName).toBe('rulefy-darwin-arm64');

      // Restore
      Object.defineProperty(process, 'platform', {
        value: originalPlatform,
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: originalArch,
        writable: true,
        configurable: true,
      });
    });

    it('should return correct binary name for linux', () => {
      const originalPlatform = process.platform;
      const originalArch = process.arch;

      Object.defineProperty(process, 'platform', {
        value: 'linux',
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: 'x64',
        writable: true,
        configurable: true,
      });

      const manager = new BinaryManager();
      const binaryName = manager.getBinaryName();

      expect(binaryName).toBe('rulefy-linux-amd64');

      // Restore
      Object.defineProperty(process, 'platform', {
        value: originalPlatform,
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: originalArch,
        writable: true,
        configurable: true,
      });
    });

    it('should add .exe extension on Windows', () => {
      const originalPlatform = process.platform;
      const originalArch = process.arch;

      Object.defineProperty(process, 'platform', {
        value: 'win32',
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: 'x64',
        writable: true,
        configurable: true,
      });

      const manager = new BinaryManager();
      const binaryName = manager.getBinaryName();

      expect(binaryName).toBe('rulefy-windows-amd64.exe');

      // Restore
      Object.defineProperty(process, 'platform', {
        value: originalPlatform,
        writable: true,
        configurable: true,
      });
      Object.defineProperty(process, 'arch', {
        value: originalArch,
        writable: true,
        configurable: true,
      });
    });
  });

  describe('getInstallDir', () => {
    it('should return ~/.rulefy/bin path', () => {
      const installDir = manager.getInstallDir();
      const expectedDir = path.join(homedir(), '.rulefy', 'bin');

      expect(installDir).toBe(expectedDir);
    });

    it('should return absolute path', () => {
      const installDir = manager.getInstallDir();

      expect(path.isAbsolute(installDir)).toBe(true);
    });
  });

  describe('getExpectedBinaryPath', () => {
    it('should combine install dir with binary name', () => {
      const binaryPath = manager.getExpectedBinaryPath();
      const installDir = manager.getInstallDir();
      const binaryName = manager.getBinaryName();
      const expectedPath = path.join(installDir, binaryName);

      expect(binaryPath).toBe(expectedPath);
    });

    it('should return absolute path', () => {
      const binaryPath = manager.getExpectedBinaryPath();

      expect(path.isAbsolute(binaryPath)).toBe(true);
    });
  });

  describe('ensureBinary', () => {
    it('should attempt to download binary if not found', async () => {
      // This test verifies that ensureBinary is now implemented
      // It will fail to get latest version (no network mocking) which is expected
      await expect(manager.ensureBinary()).rejects.toThrow(
        /Failed to determine latest version/
      );
    });
  });
});
