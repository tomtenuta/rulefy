import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import {
  FallbackStrategy,
  FallbackReason,
  type FallbackContext,
  type FallbackDecision,
} from '../fallback-strategy.js';

// Mock dependencies
vi.mock('../binary-detector.js', () => ({
  createBinaryDetector: vi.fn(),
}));

vi.mock('../binary-manager.js', () => ({
  createBinaryManager: vi.fn(),
}));

vi.mock('../config.js', () => ({
  getBridgeConfig: vi.fn(() => ({
    version: { currentTypeScriptVersion: '0.1.4' },
    features: { useGoBinary: true },
    download: {
      maxRetries: 3,
      retryDelayMs: 1000,
      timeoutMs: 30000,
    },
  })),
}));

// Get mocked modules
const { createBinaryDetector } = await import('../binary-detector.js');
const { createBinaryManager } = await import('../binary-manager.js');

const mockedCreateBinaryDetector = vi.mocked(createBinaryDetector);
const mockedCreateBinaryManager = vi.mocked(createBinaryManager);

describe('FallbackStrategy', () => {
  let strategy: FallbackStrategy;
  let mockBinaryDetector: any;
  let mockBinaryManager: any;
  let originalEnv: NodeJS.ProcessEnv;

  beforeEach(() => {
    // Save original environment
    originalEnv = { ...process.env };

    // Reset all mocks
    vi.clearAllMocks();

    // Create mock binary detector
    mockBinaryDetector = {
      findBinary: vi.fn(),
    };

    // Create mock binary manager
    mockBinaryManager = {
      getPlatformInfo: vi.fn(() => ({
        os: 'darwin',
        arch: 'arm64',
        binaryName: 'rulefy-darwin-arm64',
      })),
      getLatestVersion: vi.fn(() => Promise.resolve('0.1.4')),
    };

    // Setup mocks
    mockedCreateBinaryDetector.mockReturnValue(mockBinaryDetector);
    mockedCreateBinaryManager.mockReturnValue(mockBinaryManager);

    // Create strategy instance
    strategy = new FallbackStrategy();

    // Mock fetch for network availability checks
    global.fetch = vi.fn(() =>
      Promise.resolve({ ok: true } as Response)
    ) as any;
  });

  afterEach(() => {
    // Restore original environment
    process.env = originalEnv;
    vi.restoreAllMocks();
  });

  describe('decideFallback', () => {
    it('should use Go when binary available and compatible', async () => {
      const context: FallbackContext = {
        command: 'generate',
        args: ['generate', '/path'],
        binaryPath: '/usr/local/bin/rulefy-darwin-arm64',
        binaryVersion: '0.1.4',
        latestVersion: '0.1.4',
      };

      const decision = await strategy.decideFallback(context);

      expect(decision.shouldUseGo).toBe(true);
      expect(decision.action).toBe('use_go');
      expect(decision.message).toContain('Using Go binary');
    });

    it('should fallback when RULEFY_USE_GO=false', async () => {
      process.env.RULEFY_USE_GO = 'false';

      const context: FallbackContext = {
        command: 'generate',
        args: ['generate'],
        binaryPath: '/usr/local/bin/rulefy-darwin-arm64',
      };

      const decision = await strategy.decideFallback(context);

      expect(decision.shouldUseGo).toBe(false);
      expect(decision.reason).toBe(FallbackReason.USER_PREFERENCE);
      expect(decision.action).toBe('fallback');
      expect(decision.message).toContain('RULEFY_USE_GO=false');
    });

    it('should handle binary not found', async () => {
      const context: FallbackContext = {
        command: 'generate',
        args: ['generate'],
        binaryPath: undefined,
      };

      const decision = await strategy.decideFallback(context);

      expect(decision.shouldUseGo).toBe(false);
      expect(decision.action).toBe('download');
    });

    it('should handle outdated binary', async () => {
      const context: FallbackContext = {
        command: 'generate',
        args: ['generate'],
        binaryPath: '/usr/local/bin/rulefy-darwin-arm64',
        binaryVersion: '0.1.3',
        latestVersion: '0.1.4',
      };

      const decision = await strategy.decideFallback(context);

      expect(decision.shouldUseGo).toBe(false);
      expect(decision.reason).toBe(FallbackReason.BINARY_OUTDATED);
      expect(decision.action).toBe('download');
    });

    it('should handle previous errors', async () => {
      const context: FallbackContext = {
        command: 'generate',
        args: ['generate'],
        binaryPath: '/usr/local/bin/rulefy-darwin-arm64',
        previousErrors: [new Error('execution failed')],
        previousExitCode: 1,
      };

      const decision = await strategy.decideFallback(context);

      expect(decision.shouldUseGo).toBe(false);
      expect(decision.reason).toBe(FallbackReason.BINARY_CRASH);
    });
  });

  describe('handleBinaryNotFound', () => {
    it('should attempt download when network available', async () => {
      global.fetch = vi.fn(() =>
        Promise.resolve({ ok: true } as Response)
      ) as any;

      const decision = await strategy.handleBinaryNotFound();

      expect(decision.shouldUseGo).toBe(false);
      expect(decision.action).toBe('download');
      expect(decision.reason).toBe(FallbackReason.BINARY_NOT_FOUND);
    });

    it('should fallback when network unavailable', async () => {
      global.fetch = vi.fn(() => Promise.reject(new Error('Network error'))) as any;

      const decision = await strategy.handleBinaryNotFound();

      expect(decision.shouldUseGo).toBe(false);
      expect(decision.action).toBe('fallback');
      expect(decision.reason).toBe(FallbackReason.NETWORK_UNAVAILABLE);
    });
  });

  describe('handleOutdatedBinary', () => {
    it('should attempt update for production versions', async () => {
      const decision = await strategy.handleOutdatedBinary('0.1.3', '0.1.4');

      expect(decision.action).toBe('download');
      expect(decision.reason).toBe(FallbackReason.BINARY_OUTDATED);
      expect(decision.message).toContain('v0.1.3 → v0.1.4');
    });

    it('should not auto-update dev versions', async () => {
      const decision = await strategy.handleOutdatedBinary('dev', '0.1.4');

      expect(decision.shouldUseGo).toBe(true);
      expect(decision.action).toBe('use_go');
      expect(decision.message).toContain('dev version');
    });

    it('should use existing binary when network unavailable', async () => {
      global.fetch = vi.fn(() => Promise.reject(new Error('Network error'))) as any;

      const decision = await strategy.handleOutdatedBinary('0.1.3', '0.1.4');

      expect(decision.shouldUseGo).toBe(true);
      expect(decision.action).toBe('use_go');
      expect(decision.message).toContain('network unavailable');
    });
  });

  describe('handleCorruptedBinary', () => {
    it('should attempt re-download when network available', async () => {
      const decision = await strategy.handleCorruptedBinary('/path/to/binary');

      expect(decision.action).toBe('download');
      expect(decision.reason).toBe(FallbackReason.BINARY_CORRUPTED);
    });

    it('should fallback when network unavailable', async () => {
      global.fetch = vi.fn(() => Promise.reject(new Error('Network error'))) as any;

      const decision = await strategy.handleCorruptedBinary('/path/to/binary');

      expect(decision.action).toBe('fallback');
      expect(decision.reason).toBe(FallbackReason.NETWORK_UNAVAILABLE);
    });
  });

  describe('handleBinaryCrash', () => {
    it('should retry for retryable errors', async () => {
      const decision = await strategy.handleBinaryCrash(
        1,
        'connection refused - timeout occurred'
      );

      expect(decision.shouldUseGo).toBe(true);
      expect(decision.action).toBe('retry');
      expect(decision.retryCount).toBe(1);
    });

    it('should fallback for fatal errors', async () => {
      const decision = await strategy.handleBinaryCrash(2, 'panic: runtime error');

      expect(decision.shouldUseGo).toBe(false);
      expect(decision.action).toBe('fallback');
      expect(decision.reason).toBe(FallbackReason.BINARY_CRASH);
    });

    it('should fallback for permission denied errors', async () => {
      const decision = await strategy.handleBinaryCrash(126, 'permission denied');

      expect(decision.shouldUseGo).toBe(false);
      expect(decision.action).toBe('fallback');
    });

    it('should fallback for invalid argument errors', async () => {
      const decision = await strategy.handleBinaryCrash(1, 'invalid argument: --foo');

      expect(decision.shouldUseGo).toBe(false);
      expect(decision.action).toBe('fallback');
    });
  });

  describe('handleNetworkUnavailable', () => {
    it('should use existing binary if available', async () => {
      mockBinaryDetector.findBinary.mockResolvedValue({
        path: '/usr/local/bin/rulefy-darwin-arm64',
        version: '0.1.4',
        isUsable: true,
      });

      const decision = await strategy.handleNetworkUnavailable();

      expect(decision.shouldUseGo).toBe(true);
      expect(decision.action).toBe('use_go');
      expect(decision.binaryPath).toBe('/usr/local/bin/rulefy-darwin-arm64');
    });

    it('should fallback if no binary available', async () => {
      mockBinaryDetector.findBinary.mockResolvedValue(null);

      const decision = await strategy.handleNetworkUnavailable();

      expect(decision.shouldUseGo).toBe(false);
      expect(decision.action).toBe('fallback');
      expect(decision.reason).toBe(FallbackReason.NETWORK_UNAVAILABLE);
    });

    it('should fallback if binary not usable', async () => {
      mockBinaryDetector.findBinary.mockResolvedValue({
        path: '/usr/local/bin/rulefy-darwin-arm64',
        version: '0.1.4',
        isUsable: false,
      });

      const decision = await strategy.handleNetworkUnavailable();

      expect(decision.shouldUseGo).toBe(false);
      expect(decision.action).toBe('fallback');
    });
  });

  describe('isCommandCompatible', () => {
    it('should return true for all commands (Phase 5 complete)', () => {
      expect(strategy.isCommandCompatible('generate')).toBe(true);
      expect(strategy.isCommandCompatible('init')).toBe(true);
      expect(strategy.isCommandCompatible('validate')).toBe(true);
      expect(strategy.isCommandCompatible('test')).toBe(true);
    });

    it('should return true for empty command', () => {
      expect(strategy.isCommandCompatible('')).toBe(true);
    });

    it('should return true for unknown commands', () => {
      expect(strategy.isCommandCompatible('unknown')).toBe(true);
    });
  });

  describe('getExplanation', () => {
    it('should use provided message if available', () => {
      const decision: FallbackDecision = {
        shouldUseGo: false,
        message: 'Custom message',
      };

      const explanation = strategy.getExplanation(decision);

      expect(explanation).toBe('Custom message');
    });

    it('should generate explanation for BINARY_NOT_FOUND', () => {
      const decision: FallbackDecision = {
        shouldUseGo: false,
        reason: FallbackReason.BINARY_NOT_FOUND,
      };

      const explanation = strategy.getExplanation(decision);

      expect(explanation).toContain('binary not found');
    });

    it('should generate explanation for BINARY_OUTDATED', () => {
      const decision: FallbackDecision = {
        shouldUseGo: false,
        reason: FallbackReason.BINARY_OUTDATED,
      };

      const explanation = strategy.getExplanation(decision);

      expect(explanation).toContain('outdated');
    });

    it('should generate explanation for BINARY_CORRUPTED', () => {
      const decision: FallbackDecision = {
        shouldUseGo: false,
        reason: FallbackReason.BINARY_CORRUPTED,
      };

      const explanation = strategy.getExplanation(decision);

      expect(explanation).toContain('corrupted');
    });

    it('should generate explanation for BINARY_CRASH', () => {
      const decision: FallbackDecision = {
        shouldUseGo: false,
        reason: FallbackReason.BINARY_CRASH,
      };

      const explanation = strategy.getExplanation(decision);

      expect(explanation).toContain('crashed');
    });

    it('should generate explanation for NETWORK_UNAVAILABLE', () => {
      const decision: FallbackDecision = {
        shouldUseGo: false,
        reason: FallbackReason.NETWORK_UNAVAILABLE,
      };

      const explanation = strategy.getExplanation(decision);

      expect(explanation).toContain('Network unavailable');
    });

    it('should generate explanation for USER_PREFERENCE', () => {
      const decision: FallbackDecision = {
        shouldUseGo: false,
        reason: FallbackReason.USER_PREFERENCE,
      };

      const explanation = strategy.getExplanation(decision);

      expect(explanation).toContain('user preference');
    });

    it('should provide default explanation for Go usage', () => {
      const decision: FallbackDecision = {
        shouldUseGo: true,
      };

      const explanation = strategy.getExplanation(decision);

      expect(explanation).toContain('Using Go binary');
    });

    it('should provide default explanation for TypeScript fallback', () => {
      const decision: FallbackDecision = {
        shouldUseGo: false,
      };

      const explanation = strategy.getExplanation(decision);

      expect(explanation).toContain('TypeScript fallback');
    });
  });

  describe('corruption detection', () => {
    it('should detect exec format errors', async () => {
      const error = new Error('exec format error: bad CPU type');
      const context: FallbackContext = {
        command: 'generate',
        args: ['generate'],
        binaryPath: '/path/to/binary',
        previousErrors: [error],
      };

      const decision = await strategy.decideFallback(context);

      expect(decision.action).toBe('download');
      expect(decision.reason).toBe(FallbackReason.BINARY_CORRUPTED);
    });

    it('should detect invalid executable errors', async () => {
      const error = new Error('invalid executable format');
      const context: FallbackContext = {
        command: 'generate',
        args: ['generate'],
        binaryPath: '/path/to/binary',
        previousErrors: [error],
      };

      const decision = await strategy.decideFallback(context);

      expect(decision.action).toBe('download');
      expect(decision.reason).toBe(FallbackReason.BINARY_CORRUPTED);
    });

    it('should detect EACCES as potential corruption', async () => {
      const error = new Error('EACCES: permission denied') as NodeJS.ErrnoException;
      error.code = 'EACCES';
      const context: FallbackContext = {
        command: 'generate',
        args: ['generate'],
        binaryPath: '/path/to/binary',
        previousErrors: [error],
      };

      const decision = await strategy.decideFallback(context);

      expect(decision.action).toBe('download');
      expect(decision.reason).toBe(FallbackReason.BINARY_CORRUPTED);
    });
  });

  describe('version comparison', () => {
    it('should detect version mismatch', async () => {
      const context: FallbackContext = {
        command: 'generate',
        args: ['generate'],
        binaryPath: '/path/to/binary',
        binaryVersion: '0.1.3',
        latestVersion: '0.1.5',
      };

      const decision = await strategy.decideFallback(context);

      expect(decision.reason).toBe(FallbackReason.BINARY_OUTDATED);
    });

    it('should not update when versions match', async () => {
      const context: FallbackContext = {
        command: 'generate',
        args: ['generate'],
        binaryPath: '/path/to/binary',
        binaryVersion: '0.1.4',
        latestVersion: '0.1.4',
      };

      const decision = await strategy.decideFallback(context);

      expect(decision.shouldUseGo).toBe(true);
      expect(decision.reason).toBeUndefined();
    });

    it('should not update dev versions', async () => {
      const context: FallbackContext = {
        command: 'generate',
        args: ['generate'],
        binaryPath: '/path/to/binary',
        binaryVersion: 'dev',
        latestVersion: '0.1.4',
      };

      const decision = await strategy.decideFallback(context);

      expect(decision.shouldUseGo).toBe(true);
    });
  });

  describe('network availability detection', () => {
    it('should detect online status', async () => {
      global.fetch = vi.fn(() =>
        Promise.resolve({ ok: true } as Response)
      ) as any;

      const decision = await strategy.handleBinaryNotFound();

      expect(decision.action).toBe('download');
    });

    it('should detect offline status', async () => {
      global.fetch = vi.fn(() => Promise.reject(new Error('Network error'))) as any;

      const decision = await strategy.handleBinaryNotFound();

      expect(decision.reason).toBe(FallbackReason.NETWORK_UNAVAILABLE);
    });

    it('should handle 404 as network available', async () => {
      global.fetch = vi.fn(() =>
        Promise.resolve({ ok: false, status: 404 } as Response)
      ) as any;

      const decision = await strategy.handleBinaryNotFound();

      expect(decision.action).toBe('download');
    });

    it('should timeout network check quickly', async () => {
      // Mock fetch to respect AbortController signal
      global.fetch = vi.fn((url, options) => {
        return new Promise((resolve, reject) => {
          const timeoutId = setTimeout(() => {
            resolve({ ok: true } as Response);
          }, 5000);

          // Listen for abort signal
          if (options?.signal) {
            options.signal.addEventListener('abort', () => {
              clearTimeout(timeoutId);
              reject(new Error('Request aborted'));
            });
          }
        });
      }) as any;

      const start = Date.now();
      await strategy.handleBinaryNotFound();
      const duration = Date.now() - start;

      // Should timeout in around 2 seconds, not wait 5 seconds
      expect(duration).toBeLessThan(3000);
    }, 10000); // Increase test timeout to 10 seconds
  });
});
