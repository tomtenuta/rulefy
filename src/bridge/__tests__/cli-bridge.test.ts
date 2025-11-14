import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { CliBridge } from '../cli-bridge.js';
import type { BinaryLocation } from '../binary-detector.js';
import type { BridgeConfig } from '../config.js';
import { spawn } from 'node:child_process';
import { EventEmitter } from 'node:events';

// Mock dependencies
vi.mock('node:child_process', () => ({
  spawn: vi.fn(),
}));

vi.mock('../binary-detector.js', () => ({
  createBinaryDetector: vi.fn(),
}));

vi.mock('../binary-manager.js', () => ({
  createBinaryManager: vi.fn(),
}));

vi.mock('../fallback-handler.js', () => ({
  FallbackHandler: vi.fn(),
}));

vi.mock('../performance-tracker.js', () => ({
  PerformanceTracker: vi.fn(),
}));

// Get mocked modules
const mockedSpawn = vi.mocked(spawn);
const { createBinaryDetector } = await import('../binary-detector.js');
const { createBinaryManager } = await import('../binary-manager.js');
const { FallbackHandler } = await import('../fallback-handler.js');
const { PerformanceTracker } = await import('../performance-tracker.js');

const mockedCreateBinaryDetector = vi.mocked(createBinaryDetector);
const mockedCreateBinaryManager = vi.mocked(createBinaryManager);
const MockedFallbackHandler = vi.mocked(FallbackHandler);
const MockedPerformanceTracker = vi.mocked(PerformanceTracker);

/**
 * Create a mock child process for testing
 */
function createMockChildProcess(): EventEmitter & {
  killed: boolean;
  kill: (signal?: NodeJS.Signals) => boolean;
} {
  const emitter = new EventEmitter() as any;
  emitter.killed = false;
  emitter.kill = vi.fn((signal?: NodeJS.Signals) => {
    emitter.killed = true;
    // Simulate signal delivery
    setTimeout(() => emitter.emit('exit', null, signal || 'SIGTERM'), 10);
    return true;
  });
  return emitter;
}

describe('CliBridge', () => {
  let bridge: CliBridge;
  let mockBinaryDetector: any;
  let mockBinaryManager: any;
  let mockFallbackHandler: any;
  let mockPerformanceTracker: any;
  let mockCommandTracker: any;
  let originalEnv: NodeJS.ProcessEnv;

  beforeEach(() => {
    // Save original environment
    originalEnv = { ...process.env };

    // Reset all mocks
    vi.clearAllMocks();

    // Create mock command tracker
    mockCommandTracker = {
      startBinaryDetection: vi.fn(),
      endBinaryDetection: vi.fn(),
      startExecution: vi.fn(),
      finish: vi.fn(() => ({
        command: 'test',
        implementation: 'go',
        executionTimeMs: 100,
        exitCode: 0,
        timestamp: Date.now(),
      })),
    };

    // Create mock performance tracker
    mockPerformanceTracker = {
      startTracking: vi.fn(() => mockCommandTracker),
      report: vi.fn(),
      getMetrics: vi.fn(() => []),
      getSummary: vi.fn(() => ({
        totalCommands: 0,
        goCount: 0,
        typescriptCount: 0,
        averageExecutionMs: 0,
        averageBinaryDetectionMs: 0,
      })),
      clear: vi.fn(),
    };

    MockedPerformanceTracker.mockImplementation(() => mockPerformanceTracker);

    // Create mock fallback handler
    mockFallbackHandler = {
      executeTypeScript: vi.fn(async () => 0),
    };

    MockedFallbackHandler.mockImplementation(() => mockFallbackHandler);

    // Create mock binary detector
    mockBinaryDetector = {
      findBinary: vi.fn(async () => null),
      isBinaryUsable: vi.fn(async () => false),
      getBinaryVersion: vi.fn(async () => null),
      runHealthCheck: vi.fn(async () => false),
      isVersionCompatible: vi.fn(() => true),
    };

    mockedCreateBinaryDetector.mockReturnValue(mockBinaryDetector);

    // Create mock binary manager
    mockBinaryManager = {
      getPlatformInfo: vi.fn(() => ({
        os: 'darwin',
        arch: 'arm64',
        binaryName: 'rulefy-darwin-arm64',
      })),
      getBinaryName: vi.fn(() => 'rulefy-darwin-arm64'),
      getInstallDir: vi.fn(() => '/Users/test/.rulefy/bin'),
      getExpectedBinaryPath: vi.fn(() => '/Users/test/.rulefy/bin/rulefy-darwin-arm64'),
      ensureBinary: vi.fn(async () => '/Users/test/.rulefy/bin/rulefy-darwin-arm64'),
    };

    mockedCreateBinaryManager.mockReturnValue(mockBinaryManager);

    // Create bridge instance
    bridge = new CliBridge();
  });

  afterEach(() => {
    // Restore environment
    process.env = originalEnv;
  });

  describe('execute', () => {
    it('should use Go binary when available', async () => {
      // Mock binary found
      const binaryLocation: BinaryLocation = {
        path: '/Users/test/.rulefy/bin/rulefy-darwin-arm64',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      // Mock successful spawn
      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);

      // Simulate successful exit
      setTimeout(() => mockChild.emit('exit', 0, null), 10);

      const exitCode = await bridge.execute(['generate', '/path']);

      expect(exitCode).toBe(0);
      expect(mockedSpawn).toHaveBeenCalledWith(
        binaryLocation.path,
        ['generate', '/path'],
        expect.objectContaining({
          stdio: 'inherit',
          env: process.env,
        })
      );
      expect(mockFallbackHandler.executeTypeScript).not.toHaveBeenCalled();
    });

    it('should fall back to TypeScript when Go unavailable', async () => {
      // Mock binary not found
      mockBinaryDetector.findBinary.mockResolvedValue(null);

      // Mock TypeScript success
      mockFallbackHandler.executeTypeScript.mockResolvedValue(0);

      const exitCode = await bridge.execute(['init']);

      expect(exitCode).toBe(0);
      expect(mockFallbackHandler.executeTypeScript).toHaveBeenCalledWith(['init']);
      expect(mockedSpawn).not.toHaveBeenCalled();
    });

    it('should respect RULEFY_USE_GO=false', async () => {
      process.env.RULEFY_USE_GO = 'false';

      // Create new bridge to pick up env change
      const testConfig: Partial<BridgeConfig> = {
        features: {
          useGoBinary: false,
          strictVersionCheck: false,
        },
      } as any;

      const configBridge = new CliBridge(testConfig as BridgeConfig);
      mockFallbackHandler.executeTypeScript.mockResolvedValue(0);

      const exitCode = await configBridge.execute(['generate', '/path']);

      expect(exitCode).toBe(0);
      expect(mockFallbackHandler.executeTypeScript).toHaveBeenCalled();
      expect(mockedSpawn).not.toHaveBeenCalled();
    });

    it('should forward exit codes correctly', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/Users/test/.rulefy/bin/rulefy-darwin-arm64',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);

      // Simulate error exit
      setTimeout(() => mockChild.emit('exit', 1, null), 10);

      const exitCode = await bridge.execute(['invalid-command']);

      expect(exitCode).toBe(1);
    });

    it('should handle SIGINT gracefully', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/Users/test/.rulefy/bin/rulefy-darwin-arm64',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);

      // Simulate SIGINT
      setTimeout(() => mockChild.emit('exit', null, 'SIGINT'), 10);

      const exitCode = await bridge.execute(['generate', '/path']);

      // SIGINT should result in exit code 130 (128 + 2)
      expect(exitCode).toBe(130);
    });

    it('should track performance metrics', async () => {
      mockBinaryDetector.findBinary.mockResolvedValue(null);
      mockFallbackHandler.executeTypeScript.mockResolvedValue(0);

      await bridge.execute(['test']);

      expect(mockPerformanceTracker.startTracking).toHaveBeenCalledWith('test');
      expect(mockCommandTracker.startExecution).toHaveBeenCalledWith('typescript');
      expect(mockCommandTracker.finish).toHaveBeenCalledWith(0, 'binary not found');
      expect(mockPerformanceTracker.report).toHaveBeenCalled();
    });
  });

  describe('tryGoBinary', () => {
    it('should spawn Go binary with correct args', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/usr/local/bin/rulefy',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);

      setTimeout(() => mockChild.emit('exit', 0, null), 10);

      const exitCode = await bridge.execute(['generate', '--output-dir', '/tmp']);

      expect(mockedSpawn).toHaveBeenCalledWith(
        binaryLocation.path,
        ['generate', '--output-dir', '/tmp'],
        expect.any(Object)
      );
      expect(exitCode).toBe(0);
    });

    it('should return null on ENOENT', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/nonexistent/binary',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);

      // Simulate ENOENT error
      const error: NodeJS.ErrnoException = new Error('spawn ENOENT');
      error.code = 'ENOENT';
      setTimeout(() => mockChild.emit('error', error), 10);

      mockFallbackHandler.executeTypeScript.mockResolvedValue(0);

      const exitCode = await bridge.execute(['generate']);

      // Should fall back to TypeScript
      expect(mockFallbackHandler.executeTypeScript).toHaveBeenCalled();
      expect(exitCode).toBe(0);
    });

    it('should inherit stdio streams', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/usr/local/bin/rulefy',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);

      setTimeout(() => mockChild.emit('exit', 0, null), 10);

      await bridge.execute(['generate']);

      expect(mockedSpawn).toHaveBeenCalledWith(
        expect.any(String),
        expect.any(Array),
        expect.objectContaining({
          stdio: 'inherit',
        })
      );
    });

    it('should forward environment variables', async () => {
      process.env.CUSTOM_VAR = 'test-value';

      const binaryLocation: BinaryLocation = {
        path: '/usr/local/bin/rulefy',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);

      setTimeout(() => mockChild.emit('exit', 0, null), 10);

      await bridge.execute(['generate']);

      expect(mockedSpawn).toHaveBeenCalledWith(
        expect.any(String),
        expect.any(Array),
        expect.objectContaining({
          env: expect.objectContaining({
            CUSTOM_VAR: 'test-value',
          }),
        })
      );
    });
  });

  describe('fallbackToTypeScript', () => {
    it('should execute TypeScript CLI', async () => {
      mockBinaryDetector.findBinary.mockResolvedValue(null);
      mockFallbackHandler.executeTypeScript.mockResolvedValue(0);

      const exitCode = await bridge.execute(['init']);

      expect(mockFallbackHandler.executeTypeScript).toHaveBeenCalledWith(['init']);
      expect(exitCode).toBe(0);
    });

    it('should return correct exit code', async () => {
      mockBinaryDetector.findBinary.mockResolvedValue(null);
      mockFallbackHandler.executeTypeScript.mockResolvedValue(42);

      const exitCode = await bridge.execute(['test']);

      expect(exitCode).toBe(42);
    });

    it('should handle TypeScript errors', async () => {
      mockBinaryDetector.findBinary.mockResolvedValue(null);
      mockFallbackHandler.executeTypeScript.mockRejectedValue(new Error('TypeScript error'));

      const exitCode = await bridge.execute(['generate']);

      expect(exitCode).toBe(1);
    });
  });

  describe('shouldUseGoBinary', () => {
    it('should return true when binary available', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/usr/local/bin/rulefy',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);
      setTimeout(() => mockChild.emit('exit', 0, null), 10);

      const exitCode = await bridge.execute(['generate']);

      expect(mockedSpawn).toHaveBeenCalled();
      expect(exitCode).toBe(0);
    });

    it('should return false when RULEFY_USE_GO=false', async () => {
      const testConfig: Partial<BridgeConfig> = {
        features: {
          useGoBinary: false,
          strictVersionCheck: false,
        },
      } as any;

      const configBridge = new CliBridge(testConfig as BridgeConfig);
      mockFallbackHandler.executeTypeScript.mockResolvedValue(0);

      await configBridge.execute(['generate']);

      expect(mockFallbackHandler.executeTypeScript).toHaveBeenCalled();
      expect(mockedSpawn).not.toHaveBeenCalled();
    });

    it('should return true for all commands (Phase 5 complete)', async () => {
      const commands = ['init', 'generate', 'validate', 'test', 'bundle'];

      for (const command of commands) {
        vi.clearAllMocks();

        const binaryLocation: BinaryLocation = {
          path: '/usr/local/bin/rulefy',
          version: '0.1.4',
          isUsable: true,
        };
        mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

        const mockChild = createMockChildProcess();
        mockedSpawn.mockReturnValue(mockChild as any);
        setTimeout(() => mockChild.emit('exit', 0, null), 10);

        await bridge.execute([command]);

        expect(mockedSpawn).toHaveBeenCalled();
      }
    });
  });

  describe('transformFlags', () => {
    it('should pass through flags unchanged', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/usr/local/bin/rulefy',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);
      setTimeout(() => mockChild.emit('exit', 0, null), 10);

      const args = ['generate', '--max-tokens', '1000', '--output-dir', '/tmp'];
      await bridge.execute(args);

      expect(mockedSpawn).toHaveBeenCalledWith(
        binaryLocation.path,
        args,
        expect.any(Object)
      );
    });

    it('should handle edge cases', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/usr/local/bin/rulefy',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);
      setTimeout(() => mockChild.emit('exit', 0, null), 10);

      // Test with flags containing special characters
      const args = ['generate', '--output-dir', '/tmp/path with spaces'];
      await bridge.execute(args);

      expect(mockedSpawn).toHaveBeenCalledWith(
        binaryLocation.path,
        args,
        expect.any(Object)
      );
    });
  });

  describe('spawnGoBinary', () => {
    it('should spawn process with stdio inherit', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/usr/local/bin/rulefy',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);
      setTimeout(() => mockChild.emit('exit', 0, null), 10);

      await bridge.execute(['generate']);

      expect(mockedSpawn).toHaveBeenCalledWith(
        expect.any(String),
        expect.any(Array),
        expect.objectContaining({
          stdio: 'inherit',
        })
      );
    });

    it('should handle process exit', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/usr/local/bin/rulefy',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);

      // Test various exit codes
      for (const code of [0, 1, 2, 127]) {
        setTimeout(() => mockChild.emit('exit', code, null), 10);
        const exitCode = await bridge.execute(['test']);
        expect(exitCode).toBe(code);
        vi.clearAllMocks();
        mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);
        mockedSpawn.mockReturnValue(mockChild as any);
      }
    });

    it('should handle process errors', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/usr/local/bin/rulefy',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);

      const error: NodeJS.ErrnoException = new Error('Permission denied');
      error.code = 'EACCES';
      setTimeout(() => mockChild.emit('error', error), 10);

      mockFallbackHandler.executeTypeScript.mockResolvedValue(0);

      const exitCode = await bridge.execute(['generate']);

      // Should fall back to TypeScript
      expect(mockFallbackHandler.executeTypeScript).toHaveBeenCalled();
      expect(exitCode).toBe(0);
    });

    it('should forward signals', async () => {
      const binaryLocation: BinaryLocation = {
        path: '/usr/local/bin/rulefy',
        version: '0.1.4',
        isUsable: true,
      };
      mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

      const mockChild = createMockChildProcess();
      mockedSpawn.mockReturnValue(mockChild as any);

      // Simulate SIGTERM
      setTimeout(() => mockChild.emit('exit', null, 'SIGTERM'), 10);

      const exitCode = await bridge.execute(['generate']);

      // SIGTERM should result in exit code 143 (128 + 15)
      expect(exitCode).toBe(143);
    });
  });

  describe('isCommandCompatible', () => {
    it('should return true for all commands (Phase 5 complete)', async () => {
      const commands = [
        'init',
        'generate',
        'validate',
        'test',
        'bundle',
        'publish',
        'install',
        'upgrade',
        'list',
        'info',
      ];

      for (const command of commands) {
        vi.clearAllMocks();

        const binaryLocation: BinaryLocation = {
          path: '/usr/local/bin/rulefy',
          version: '0.1.4',
          isUsable: true,
        };
        mockBinaryDetector.findBinary.mockResolvedValue(binaryLocation);

        const mockChild = createMockChildProcess();
        mockedSpawn.mockReturnValue(mockChild as any);
        setTimeout(() => mockChild.emit('exit', 0, null), 10);

        await bridge.execute([command]);

        // All commands should use Go binary when available
        expect(mockedSpawn).toHaveBeenCalled();
      }
    });
  });
});
