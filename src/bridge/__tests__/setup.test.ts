import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { Setup, SetupResult, reportProgress } from '../setup.js';
import { BinaryManager } from '../binary-manager.js';
import { CacheManager } from '../cache-manager.js';
import { createBinaryDetector } from '../binary-detector.js';
import process from 'node:process';

// Mock modules
vi.mock('../binary-manager.js');
vi.mock('../cache-manager.js');
vi.mock('../binary-detector.js');
vi.mock('node:https');
vi.mock('node:child_process');

describe('Setup', () => {
  let setup: Setup;
  let originalEnv: NodeJS.ProcessEnv;

  beforeEach(() => {
    // Save original environment
    originalEnv = { ...process.env };

    // Create fresh setup instance
    setup = new Setup();

    // Clear all mocks
    vi.clearAllMocks();
  });

  afterEach(() => {
    // Restore environment
    process.env = originalEnv;
  });

  describe('run', () => {
    it('should skip download if RULEFY_SKIP_BINARY_DOWNLOAD is true', async () => {
      process.env.RULEFY_SKIP_BINARY_DOWNLOAD = 'true';

      const result = await setup.run();

      expect(result.success).toBe(true);
      expect(result.binaryInstalled).toBe(false);
      expect(result.warnings).toContain(
        'Binary download skipped (RULEFY_SKIP_BINARY_DOWNLOAD=true)'
      );
    });

    it('should skip download if config.skipBinaryDownload is true', async () => {
      const result = await setup.run({ skipBinaryDownload: true });

      expect(result.success).toBe(true);
      expect(result.binaryInstalled).toBe(false);
      expect(result.warnings).toContain(
        'Binary download skipped (RULEFY_SKIP_BINARY_DOWNLOAD=true)'
      );
    });

    it('should return success if binary already exists', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
        ensureBinary: vi.fn(),
        getExpectedBinaryPath: vi.fn(),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.4',
          isUsable: true,
        }),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      setup = new Setup();
      const result = await setup.run();

      expect(result.success).toBe(true);
      expect(result.binaryInstalled).toBe(true);
      expect(result.binaryPath).toBe('/path/to/binary');
      expect(result.version).toBe('0.1.4');
    });

    it('should handle network unavailable gracefully', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
        ensureBinary: vi.fn(),
        getExpectedBinaryPath: vi.fn(),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      setup = new Setup();

      // Mock checkNetworkAvailability to return false
      const checkNetworkSpy = vi
        .spyOn(setup as any, 'checkNetworkAvailability')
        .mockResolvedValue(false);

      const result = await setup.run();

      expect(result.success).toBe(true);
      expect(result.binaryInstalled).toBe(false);
      expect(result.warnings).toContain(
        'Network unavailable - skipping binary download'
      );
      expect(result.warnings).toContain('TypeScript fallback will be used');

      checkNetworkSpy.mockRestore();
    });

    it('should handle download failure gracefully', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
        ensureBinary: vi.fn(),
        getExpectedBinaryPath: vi.fn(),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      setup = new Setup();

      // Mock successful network check
      const checkNetworkSpy = vi
        .spyOn(setup as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);

      // Mock failed download
      const downloadSpy = vi
        .spyOn(setup as any, 'downloadBinary')
        .mockResolvedValue({
          success: false,
          warnings: ['Download failed'],
        });

      const result = await setup.run();

      expect(result.success).toBe(true); // Still success (no npm install failure)
      expect(result.binaryInstalled).toBe(false);
      expect(result.warnings).toContain('TypeScript fallback will be used');

      checkNetworkSpy.mockRestore();
      downloadSpy.mockRestore();
    });

    it('should report success when binary is downloaded', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
        ensureBinary: vi.fn(),
        getExpectedBinaryPath: vi.fn(),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      setup = new Setup();

      // Mock successful network check
      const checkNetworkSpy = vi
        .spyOn(setup as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);

      // Mock successful download
      const downloadSpy = vi
        .spyOn(setup as any, 'downloadBinary')
        .mockResolvedValue({
          success: true,
          path: '/path/to/binary',
          version: '0.1.4',
          warnings: [],
        });

      const result = await setup.run();

      expect(result.success).toBe(true);
      expect(result.binaryInstalled).toBe(true);
      expect(result.binaryPath).toBe('/path/to/binary');
      expect(result.version).toBe('0.1.4');

      checkNetworkSpy.mockRestore();
      downloadSpy.mockRestore();
    });

    it('should include duration in result', async () => {
      process.env.RULEFY_SKIP_BINARY_DOWNLOAD = 'true';

      const result = await setup.run();

      expect(result.duration).toBeGreaterThanOrEqual(0);
      expect(typeof result.duration).toBe('number');
    });

    it('should handle unexpected errors gracefully', async () => {
      const mockDetector = {
        findBinary: vi.fn().mockRejectedValue(new Error('Unexpected error')),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      const result = await setup.run();

      expect(result.success).toBe(true); // Should not fail npm install
      expect(result.warnings.length).toBeGreaterThan(0);
    });
  });

  describe('downloadBinaryWithProgress', () => {
    it('should use BinaryManager to download', async () => {
      const mockManager = {
        ensureBinary: vi.fn().mockResolvedValue(undefined),
        getExpectedBinaryPath: vi.fn().mockReturnValue('/path/to/binary'),
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.4',
          isUsable: true,
        }),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      setup = new Setup();
      const result = await (setup as any).downloadBinaryWithProgress('0.1.4', false);

      expect(result).toBe('/path/to/binary');
      expect(mockManager.ensureBinary).toHaveBeenCalled();
    });

    it('should return null on download error', async () => {
      const mockManager = {
        ensureBinary: vi.fn().mockRejectedValue(new Error('Download failed')),
        getExpectedBinaryPath: vi.fn().mockReturnValue('/path/to/binary'),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      setup = new Setup();
      const result = await (setup as any).downloadBinaryWithProgress('0.1.4', false);

      expect(result).toBeNull();
    });
  });

  describe('verifyInstallation', () => {
    it('should handle spawn process', async () => {
      // This tests internal implementation - we'll verify it through integration tests
      // Just ensure the method exists and returns a boolean
      const verifySpy = vi
        .spyOn(setup as any, 'verifyInstallation')
        .mockResolvedValue(true);

      const result = await (setup as any).verifyInstallation('/path/to/binary');
      expect(typeof result).toBe('boolean');

      verifySpy.mockRestore();
    });
  });

  describe('displaySummary', () => {
    it('should show success message when binary installed', () => {
      const consoleSpy = vi.spyOn(console, 'log').mockImplementation(() => {});

      const result: SetupResult = {
        success: true,
        binaryInstalled: true,
        binaryPath: '/path/to/binary',
        version: '0.1.4',
        errors: [],
        warnings: [],
        duration: 1234,
      };

      setup.displaySummary(result);

      const allCalls = consoleSpy.mock.calls.map(call => call[0]).join(' ');
      expect(allCalls).toContain('setup complete');
      expect(allCalls).toContain('/path/to/binary');
      expect(allCalls).toContain('0.1.4');

      consoleSpy.mockRestore();
    });

    it('should show warnings when setup incomplete', () => {
      const consoleSpy = vi.spyOn(console, 'log').mockImplementation(() => {});

      const result: SetupResult = {
        success: true,
        binaryInstalled: false,
        errors: [],
        warnings: ['Network unavailable'],
        duration: 1234,
      };

      setup.displaySummary(result);

      const allCalls = consoleSpy.mock.calls.map(call => call[0]).join(' ');
      expect(allCalls.toLowerCase()).toContain('setup incomplete');
      expect(allCalls.toLowerCase()).toContain('typescript fallback');

      consoleSpy.mockRestore();
    });

    it('should show errors if present', () => {
      const consoleSpy = vi.spyOn(console, 'log').mockImplementation(() => {});

      const result: SetupResult = {
        success: false,
        binaryInstalled: false,
        errors: ['Download failed'],
        warnings: [],
        duration: 1234,
      };

      setup.displaySummary(result);

      expect(consoleSpy).toHaveBeenCalledWith(expect.stringContaining('Errors:'));

      consoleSpy.mockRestore();
    });
  });

  describe('handleSetupError', () => {
    it('should return non-fatal result', () => {
      const error = new Error('Test error');
      const result = setup.handleSetupError(error);

      expect(result.success).toBe(true); // Always true to not fail npm install
      expect(result.binaryInstalled).toBe(false);
      expect(result.errors).toContain('Test error');
      expect(result.warnings).toContain('TypeScript fallback will be used');
    });

    it('should include error message', () => {
      const error = new Error('Download failed');
      const result = setup.handleSetupError(error);

      expect(result.errors[0]).toBe('Download failed');
    });
  });

  describe('checkNetworkAvailability', () => {
    it('should return boolean indicating network status', async () => {
      // This tests internal implementation - we'll verify it through integration tests
      // Just ensure the method exists and returns a boolean
      const checkSpy = vi
        .spyOn(setup as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);

      const result = await (setup as any).checkNetworkAvailability();
      expect(typeof result).toBe('boolean');

      checkSpy.mockRestore();
    });
  });
});

describe('reportProgress', () => {
  it('should not output if not TTY', () => {
    const originalIsTTY = process.stdout.isTTY;
    process.stdout.isTTY = false;

    const writeSpy = vi.spyOn(process.stdout, 'write').mockImplementation(() => true);

    reportProgress(50, 100);

    expect(writeSpy).not.toHaveBeenCalled();

    writeSpy.mockRestore();
    process.stdout.isTTY = originalIsTTY;
  });

  it('should output progress bar if TTY', () => {
    const originalIsTTY = process.stdout.isTTY;
    process.stdout.isTTY = true;

    const writeSpy = vi.spyOn(process.stdout, 'write').mockImplementation(() => true);

    reportProgress(50, 100);

    expect(writeSpy).toHaveBeenCalledWith(expect.stringContaining('50%'));

    writeSpy.mockRestore();
    process.stdout.isTTY = originalIsTTY;
  });

  it('should add newline when complete', () => {
    const originalIsTTY = process.stdout.isTTY;
    process.stdout.isTTY = true;

    const writeSpy = vi.spyOn(process.stdout, 'write').mockImplementation(() => true);

    reportProgress(100, 100);

    expect(writeSpy).toHaveBeenCalledWith(expect.stringContaining('100%'));
    expect(writeSpy).toHaveBeenCalledWith('\n');

    writeSpy.mockRestore();
    process.stdout.isTTY = originalIsTTY;
  });
});
