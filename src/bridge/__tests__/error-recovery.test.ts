import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { ErrorRecovery, DEFAULT_RETRY_CONFIG, type RetryConfig } from '../error-recovery.js';
import { unlink } from 'node:fs/promises';

// Mock fs/promises
vi.mock('node:fs/promises', () => ({
  unlink: vi.fn(),
}));

const mockedUnlink = vi.mocked(unlink);

describe('ErrorRecovery', () => {
  let recovery: ErrorRecovery;
  let originalEnv: NodeJS.ProcessEnv;

  beforeEach(() => {
    // Save original environment
    originalEnv = { ...process.env };

    // Create recovery instance
    recovery = new ErrorRecovery();

    // Reset mocks
    vi.clearAllMocks();
  });

  afterEach(() => {
    // Restore original environment
    process.env = originalEnv;
    vi.restoreAllMocks();
  });

  describe('executeWithRetry', () => {
    it('should succeed on first attempt', async () => {
      const fn = vi.fn().mockResolvedValue('success');

      const result = await recovery.executeWithRetry(fn, DEFAULT_RETRY_CONFIG);

      expect(result).toBe('success');
      expect(fn).toHaveBeenCalledTimes(1);
    });

    it('should retry on transient errors', async () => {
      const error = new Error('ETIMEDOUT') as NodeJS.ErrnoException;
      error.code = 'ETIMEDOUT';

      const fn = vi
        .fn()
        .mockRejectedValueOnce(error)
        .mockRejectedValueOnce(error)
        .mockResolvedValue('success');

      const result = await recovery.executeWithRetry(fn, {
        ...DEFAULT_RETRY_CONFIG,
        initialDelayMs: 10, // Speed up test
        maxDelayMs: 50,
      });

      expect(result).toBe('success');
      expect(fn).toHaveBeenCalledTimes(3);
    });

    it('should fail fast on permanent errors', async () => {
      const error = new Error('ENOENT: file not found') as NodeJS.ErrnoException;
      error.code = 'ENOENT';

      const fn = vi.fn().mockRejectedValue(error);

      await expect(
        recovery.executeWithRetry(fn, DEFAULT_RETRY_CONFIG)
      ).rejects.toThrow('ENOENT');

      expect(fn).toHaveBeenCalledTimes(1); // No retries
    });

    it('should respect max retries', async () => {
      const error = new Error('ETIMEDOUT') as NodeJS.ErrnoException;
      error.code = 'ETIMEDOUT';

      const fn = vi.fn().mockRejectedValue(error);

      await expect(
        recovery.executeWithRetry(fn, {
          ...DEFAULT_RETRY_CONFIG,
          maxRetries: 3,
          initialDelayMs: 1,
          maxDelayMs: 10,
        })
      ).rejects.toThrow('ETIMEDOUT');

      expect(fn).toHaveBeenCalledTimes(3);
    });

    it('should apply exponential backoff', async () => {
      const error = new Error('ETIMEDOUT') as NodeJS.ErrnoException;
      error.code = 'ETIMEDOUT';

      const fn = vi.fn().mockRejectedValue(error);

      const delays: number[] = [];
      const originalSetTimeout = global.setTimeout;

      global.setTimeout = vi.fn((callback, delay) => {
        if (typeof delay === 'number' && delay > 0) {
          delays.push(delay);
        }
        return originalSetTimeout(callback as any, 0);
      }) as any;

      try {
        await recovery.executeWithRetry(fn, {
          maxRetries: 3,
          initialDelayMs: 100,
          maxDelayMs: 1000,
          multiplier: 2,
          retryableErrors: ['ETIMEDOUT'],
        });
      } catch (err) {
        // Expected to fail
      }

      // Restore setTimeout
      global.setTimeout = originalSetTimeout;

      // Verify delays are increasing (with jitter, they might not be exact)
      expect(delays.length).toBeGreaterThan(0);
      // First delay should be around 100ms (±25%)
      expect(delays[0]).toBeGreaterThan(50);
      expect(delays[0]).toBeLessThan(150);

      if (delays.length > 1) {
        // Second delay should be around 200ms (±25%)
        expect(delays[1]).toBeGreaterThan(100);
        expect(delays[1]).toBeLessThan(300);
      }
    });

    it('should handle functions that return values', async () => {
      const fn = vi.fn().mockResolvedValue(42);

      const result = await recovery.executeWithRetry(fn, DEFAULT_RETRY_CONFIG);

      expect(result).toBe(42);
    });

    it('should handle functions that return objects', async () => {
      const returnValue = { success: true, data: 'test' };
      const fn = vi.fn().mockResolvedValue(returnValue);

      const result = await recovery.executeWithRetry(fn, DEFAULT_RETRY_CONFIG);

      expect(result).toEqual(returnValue);
    });
  });

  describe('isRetryable', () => {
    it('should retry ECONNREFUSED', () => {
      const error = new Error('Connection refused') as NodeJS.ErrnoException;
      error.code = 'ECONNREFUSED';

      expect(recovery.isRetryable(error)).toBe(true);
    });

    it('should retry ETIMEDOUT', () => {
      const error = new Error('Timeout') as NodeJS.ErrnoException;
      error.code = 'ETIMEDOUT';

      expect(recovery.isRetryable(error)).toBe(true);
    });

    it('should retry ECONNRESET', () => {
      const error = new Error('Connection reset') as NodeJS.ErrnoException;
      error.code = 'ECONNRESET';

      expect(recovery.isRetryable(error)).toBe(true);
    });

    it('should retry EHOSTUNREACH', () => {
      const error = new Error('Host unreachable') as NodeJS.ErrnoException;
      error.code = 'EHOSTUNREACH';

      expect(recovery.isRetryable(error)).toBe(true);
    });

    it('should retry ENETUNREACH', () => {
      const error = new Error('Network unreachable') as NodeJS.ErrnoException;
      error.code = 'ENETUNREACH';

      expect(recovery.isRetryable(error)).toBe(true);
    });

    it('should not retry ENOENT', () => {
      const error = new Error('File not found') as NodeJS.ErrnoException;
      error.code = 'ENOENT';

      expect(recovery.isRetryable(error)).toBe(false);
    });

    it('should not retry EACCES', () => {
      const error = new Error('Permission denied') as NodeJS.ErrnoException;
      error.code = 'EACCES';

      expect(recovery.isRetryable(error)).toBe(false);
    });

    it('should not retry EPERM', () => {
      const error = new Error('Operation not permitted') as NodeJS.ErrnoException;
      error.code = 'EPERM';

      expect(recovery.isRetryable(error)).toBe(false);
    });

    it('should retry 5xx HTTP errors', () => {
      const error = new Error('HTTP 500: Internal Server Error');

      expect(recovery.isRetryable(error)).toBe(true);
    });

    it('should not retry 4xx HTTP errors', () => {
      const error = new Error('HTTP 404: Not Found');

      expect(recovery.isRetryable(error)).toBe(false);
    });

    it('should retry on timeout messages', () => {
      const error = new Error('Request timed out');

      expect(recovery.isRetryable(error)).toBe(true);
    });

    it('should retry on connection refused messages', () => {
      const error = new Error('connection refused by server');

      expect(recovery.isRetryable(error)).toBe(true);
    });

    it('should retry on temporary failure messages', () => {
      const error = new Error('temporary failure in name resolution');

      expect(recovery.isRetryable(error)).toBe(true);
    });

    it('should not retry unknown errors by default', () => {
      const error = new Error('Unknown error');

      expect(recovery.isRetryable(error)).toBe(false);
    });

    it('should respect custom retryable errors', () => {
      const error = new Error('CUSTOM_ERROR') as NodeJS.ErrnoException;
      error.code = 'CUSTOM_ERROR';

      const config: RetryConfig = {
        ...DEFAULT_RETRY_CONFIG,
        retryableErrors: ['CUSTOM_ERROR'],
      };

      expect(recovery.isRetryable(error, config)).toBe(true);
    });
  });

  describe('calculateBackoff', () => {
    it('should use exponential backoff', () => {
      const config: RetryConfig = {
        maxRetries: 5,
        initialDelayMs: 1000,
        maxDelayMs: 10000,
        multiplier: 2,
        retryableErrors: [],
      };

      const delay1 = recovery.calculateBackoff(1, config);
      const delay2 = recovery.calculateBackoff(2, config);
      const delay3 = recovery.calculateBackoff(3, config);

      // Delays should be increasing (with jitter, approximate)
      // Attempt 1: ~1000ms
      expect(delay1).toBeGreaterThan(500);
      expect(delay1).toBeLessThan(1500);

      // Attempt 2: ~2000ms
      expect(delay2).toBeGreaterThan(1000);
      expect(delay2).toBeLessThan(3000);

      // Attempt 3: ~4000ms
      expect(delay3).toBeGreaterThan(2000);
      expect(delay3).toBeLessThan(6000);
    });

    it('should respect max delay', () => {
      const config: RetryConfig = {
        maxRetries: 10,
        initialDelayMs: 1000,
        maxDelayMs: 5000,
        multiplier: 2,
        retryableErrors: [],
      };

      // After many attempts, delay should cap at maxDelayMs
      const delay = recovery.calculateBackoff(10, config);

      // With 25% jitter, max possible is 5000 * 1.25 = 6250
      expect(delay).toBeLessThanOrEqual(6250);
    });

    it('should add jitter', () => {
      const config: RetryConfig = {
        maxRetries: 3,
        initialDelayMs: 1000,
        maxDelayMs: 10000,
        multiplier: 2,
        retryableErrors: [],
      };

      // Calculate multiple delays and verify they differ (jitter is random)
      const delays = Array.from({ length: 10 }, () =>
        recovery.calculateBackoff(1, config)
      );

      // Not all delays should be exactly the same (due to jitter)
      const uniqueDelays = new Set(delays);
      expect(uniqueDelays.size).toBeGreaterThan(1);
    });

    it('should never return negative delay', () => {
      const config: RetryConfig = {
        maxRetries: 3,
        initialDelayMs: 1,
        maxDelayMs: 10,
        multiplier: 2,
        retryableErrors: [],
      };

      for (let attempt = 1; attempt <= 10; attempt++) {
        const delay = recovery.calculateBackoff(attempt, config);
        expect(delay).toBeGreaterThanOrEqual(0);
      }
    });

    it('should handle attempt 1 correctly', () => {
      const config: RetryConfig = {
        maxRetries: 3,
        initialDelayMs: 1000,
        maxDelayMs: 10000,
        multiplier: 2,
        retryableErrors: [],
      };

      const delay = recovery.calculateBackoff(1, config);

      // First attempt: initialDelayMs * (multiplier ^ 0) = 1000ms
      // With ±25% jitter: 750-1250ms
      expect(delay).toBeGreaterThan(500);
      expect(delay).toBeLessThan(1500);
    });
  });

  describe('handleDownloadFailure', () => {
    it('should clean up partial download', async () => {
      const error = new Error('Download failed');
      const filePath = '/tmp/binary.tmp';

      mockedUnlink.mockResolvedValue(undefined);

      await recovery.handleDownloadFailure(error, filePath);

      expect(mockedUnlink).toHaveBeenCalledWith(filePath);
    });

    it('should handle missing file path', async () => {
      const error = new Error('Download failed');

      // Should not throw
      await expect(recovery.handleDownloadFailure(error)).resolves.toBeUndefined();

      expect(mockedUnlink).not.toHaveBeenCalled();
    });

    it('should handle cleanup errors gracefully', async () => {
      const error = new Error('Download failed');
      const filePath = '/tmp/binary.tmp';

      mockedUnlink.mockRejectedValue(new Error('Cleanup failed'));

      // Should not throw
      await expect(
        recovery.handleDownloadFailure(error, filePath)
      ).resolves.toBeUndefined();
    });
  });

  describe('cleanup', () => {
    it('should remove corrupted files', async () => {
      const filePath = '/tmp/corrupted.bin';

      mockedUnlink.mockResolvedValue(undefined);

      await recovery.cleanup(filePath);

      expect(mockedUnlink).toHaveBeenCalledWith(filePath);
    });

    it('should handle missing files gracefully', async () => {
      const filePath = '/tmp/missing.bin';
      const error = new Error('File not found') as NodeJS.ErrnoException;
      error.code = 'ENOENT';

      mockedUnlink.mockRejectedValue(error);

      // Should not throw
      await expect(recovery.cleanup(filePath)).resolves.toBeUndefined();
    });

    it('should handle other cleanup errors gracefully', async () => {
      const filePath = '/tmp/locked.bin';
      const error = new Error('Permission denied') as NodeJS.ErrnoException;
      error.code = 'EPERM';

      mockedUnlink.mockRejectedValue(error);

      // Should not throw - just log and continue
      await expect(recovery.cleanup(filePath)).resolves.toBeUndefined();
    });
  });

  describe('integration scenarios', () => {
    it('should handle intermittent network failures', async () => {
      const networkError = new Error('ECONNREFUSED') as NodeJS.ErrnoException;
      networkError.code = 'ECONNREFUSED';

      let attempts = 0;
      const fn = vi.fn(async () => {
        attempts++;
        if (attempts < 3) {
          throw networkError;
        }
        return 'success';
      });

      const result = await recovery.executeWithRetry(fn, {
        ...DEFAULT_RETRY_CONFIG,
        maxRetries: 5,
        initialDelayMs: 10,
        maxDelayMs: 50,
      });

      expect(result).toBe('success');
      expect(attempts).toBe(3);
    });

    it('should fail fast on authentication errors', async () => {
      const authError = new Error('HTTP 401: Unauthorized');

      const fn = vi.fn().mockRejectedValue(authError);

      await expect(
        recovery.executeWithRetry(fn, DEFAULT_RETRY_CONFIG)
      ).rejects.toThrow('401');

      expect(fn).toHaveBeenCalledTimes(1);
    });

    it('should retry server errors', async () => {
      const serverError = new Error('HTTP 503: Service Unavailable');

      const fn = vi
        .fn()
        .mockRejectedValueOnce(serverError)
        .mockResolvedValue('success');

      const result = await recovery.executeWithRetry(fn, {
        ...DEFAULT_RETRY_CONFIG,
        initialDelayMs: 10,
        maxDelayMs: 50,
      });

      expect(result).toBe('success');
      expect(fn).toHaveBeenCalledTimes(2);
    });

    it('should handle timeout with backoff', async () => {
      const timeoutError = new Error('Request timed out');

      let attempts = 0;
      const fn = vi.fn(async () => {
        attempts++;
        if (attempts < 2) {
          throw timeoutError;
        }
        return 'success';
      });

      const result = await recovery.executeWithRetry(fn, {
        ...DEFAULT_RETRY_CONFIG,
        initialDelayMs: 10,
        maxDelayMs: 50,
      });

      expect(result).toBe('success');
      expect(attempts).toBe(2);
    });
  });

  describe('edge cases', () => {
    it('should handle null error code', () => {
      const error = new Error('Unknown error');

      expect(recovery.isRetryable(error)).toBe(false);
    });

    it('should handle empty error message', () => {
      const error = new Error('');

      expect(recovery.isRetryable(error)).toBe(false);
    });

    it('should handle very large retry counts', () => {
      const config: RetryConfig = {
        maxRetries: 100,
        initialDelayMs: 1000,
        maxDelayMs: 60000,
        multiplier: 2,
        retryableErrors: [],
      };

      const delay = recovery.calculateBackoff(50, config);

      // Should cap at maxDelayMs
      expect(delay).toBeLessThanOrEqual(60000 * 1.25); // Max with jitter
    });

    it('should handle zero initial delay', () => {
      const config: RetryConfig = {
        maxRetries: 3,
        initialDelayMs: 0,
        maxDelayMs: 1000,
        multiplier: 2,
        retryableErrors: [],
      };

      const delay = recovery.calculateBackoff(1, config);

      expect(delay).toBeGreaterThanOrEqual(0);
    });
  });
});
