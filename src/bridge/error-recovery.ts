import { unlink } from 'node:fs/promises';
import { getBridgeConfig, type BridgeConfig } from './config.js';

/**
 * Configuration for retry behavior.
 * Controls exponential backoff and retry limits.
 */
export interface RetryConfig {
  /** Maximum number of retry attempts */
  maxRetries: number;
  /** Initial delay in milliseconds before first retry */
  initialDelayMs: number;
  /** Maximum delay in milliseconds between retries */
  maxDelayMs: number;
  /** Multiplier for exponential backoff (typically 2) */
  multiplier: number;
  /** List of error codes/messages that are retryable */
  retryableErrors: string[];
}

/**
 * Default retry configuration.
 * Reasonable defaults for most scenarios.
 */
export const DEFAULT_RETRY_CONFIG: RetryConfig = {
  maxRetries: 3,
  initialDelayMs: 1000, // 1 second
  maxDelayMs: 10000, // 10 seconds
  multiplier: 2,
  retryableErrors: [
    'ECONNREFUSED',
    'ETIMEDOUT',
    'ECONNRESET',
    'EHOSTUNREACH',
    'ENETUNREACH',
    'EAI_AGAIN',
    'ENOTFOUND',
  ],
};

/**
 * Error codes that should never be retried.
 * These represent permanent failures that won't be resolved by retrying.
 */
const PERMANENT_ERROR_CODES = [
  'ENOENT', // File not found
  'EACCES', // Permission denied
  'EPERM', // Operation not permitted
  'EISDIR', // Is a directory
  'ENOTDIR', // Not a directory
  'EINVAL', // Invalid argument
];

/**
 * Implements intelligent error recovery with retry logic.
 *
 * This class handles:
 * - Retry with exponential backoff
 * - Error classification (retryable vs permanent)
 * - Download failure recovery
 * - Cleanup of corrupted files
 *
 * Design principles:
 * 1. Retry transient errors automatically
 * 2. Fail fast on permanent errors
 * 3. Use exponential backoff to avoid overwhelming services
 * 4. Add jitter to prevent thundering herd
 * 5. Clean up partial downloads and corrupted files
 */
export class ErrorRecovery {
  private config: BridgeConfig;

  constructor(config?: BridgeConfig) {
    this.config = config || getBridgeConfig();
  }

  /**
   * Execute a function with automatic retry logic.
   *
   * This method:
   * 1. Attempts to execute the function
   * 2. If it fails with a retryable error, waits and retries
   * 3. Uses exponential backoff with jitter
   * 4. Fails fast on permanent errors
   * 5. Returns the result or throws the last error
   *
   * Example:
   * ```typescript
   * const result = await recovery.executeWithRetry(
   *   async () => await downloadFile(url),
   *   DEFAULT_RETRY_CONFIG
   * );
   * ```
   *
   * @param fn - Function to execute
   * @param config - Retry configuration
   * @returns Promise resolving to function result
   * @throws Last error if all retries exhausted
   */
  async executeWithRetry<T>(
    fn: () => Promise<T>,
    config: RetryConfig = DEFAULT_RETRY_CONFIG
  ): Promise<T> {
    let lastError: Error | null = null;

    for (let attempt = 1; attempt <= config.maxRetries; attempt++) {
      try {
        this.debugLog(`Attempt ${attempt}/${config.maxRetries}`);
        return await fn();
      } catch (err) {
        lastError = err as Error;

        // Check if error is retryable
        if (!this.isRetryable(lastError, config)) {
          this.debugLog(`Non-retryable error: ${lastError.message}`);
          throw lastError; // Fail fast on permanent errors
        }

        // Last attempt - throw error
        if (attempt === config.maxRetries) {
          this.debugLog(`All ${config.maxRetries} attempts exhausted`);
          throw lastError;
        }

        // Calculate backoff delay
        const delay = this.calculateBackoff(attempt, config);
        this.debugLog(
          `Retryable error: ${lastError.message}. Retrying in ${delay}ms (attempt ${attempt}/${config.maxRetries})`
        );

        // Wait before retry
        await this.sleep(delay);
      }
    }

    // This should never be reached, but TypeScript requires it
    throw lastError || new Error('Retry failed with unknown error');
  }

  /**
   * Check if an error is retryable.
   *
   * Retryable errors:
   * - Network timeouts (ETIMEDOUT)
   * - Connection refused (ECONNREFUSED)
   * - Connection reset (ECONNRESET)
   * - Host unreachable (EHOSTUNREACH)
   * - Network unreachable (ENETUNREACH)
   * - Temporary DNS failure (EAI_AGAIN)
   * - DNS lookup failed (ENOTFOUND)
   *
   * Non-retryable errors:
   * - File not found (ENOENT)
   * - Permission denied (EACCES)
   * - Invalid argument (EINVAL)
   * - HTTP 4xx errors
   *
   * @param error - Error to check
   * @param config - Retry configuration (optional, for custom retryable errors)
   * @returns True if error should be retried
   */
  isRetryable(error: Error, config?: RetryConfig): boolean {
    const errCode = (error as NodeJS.ErrnoException).code;
    const message = error.message.toLowerCase();

    // Check if error code is in permanent error list
    if (errCode && PERMANENT_ERROR_CODES.includes(errCode)) {
      return false;
    }

    // Check if error code is in retryable list
    const retryableErrors = config?.retryableErrors || DEFAULT_RETRY_CONFIG.retryableErrors;
    if (errCode && retryableErrors.includes(errCode)) {
      return true;
    }

    // Check for HTTP status codes in error message
    // 4xx errors are client errors (not retryable)
    if (message.includes('http 4') || /\b4\d{2}\b/.test(message)) {
      return false;
    }

    // 5xx errors are server errors (retryable)
    if (message.includes('http 5') || /\b5\d{2}\b/.test(message)) {
      return true;
    }

    // Check for common retryable error messages
    const retryableMessages = [
      'timeout',
      'timed out',
      'connection refused',
      'connection reset',
      'host unreachable',
      'network unreachable',
      'temporary failure',
      'try again',
    ];

    if (retryableMessages.some(msg => message.includes(msg))) {
      return true;
    }

    // Default: not retryable
    return false;
  }

  /**
   * Calculate backoff delay using exponential backoff with jitter.
   *
   * Formula:
   * - Base delay: initialDelayMs * (multiplier ^ (attempt - 1))
   * - Capped at: maxDelayMs
   * - Jitter: ±25% random variation
   *
   * Example (with default config):
   * - Attempt 1: 1000ms ± 250ms = 750-1250ms
   * - Attempt 2: 2000ms ± 500ms = 1500-2500ms
   * - Attempt 3: 4000ms ± 1000ms = 3000-5000ms
   *
   * Jitter prevents the "thundering herd" problem where many
   * clients retry at exactly the same time.
   *
   * @param attempt - Current attempt number (1-based)
   * @param config - Retry configuration
   * @returns Delay in milliseconds
   */
  calculateBackoff(attempt: number, config: RetryConfig): number {
    // Exponential backoff: delay = initial * (multiplier ^ (attempt - 1))
    const baseDelay = config.initialDelayMs * Math.pow(config.multiplier, attempt - 1);

    // Cap at max delay
    const cappedDelay = Math.min(baseDelay, config.maxDelayMs);

    // Add jitter (±25%)
    const jitterRange = cappedDelay * 0.25;
    const jitter = jitterRange * (Math.random() * 2 - 1);

    const finalDelay = cappedDelay + jitter;

    // Ensure delay is positive
    return Math.max(Math.floor(finalDelay), 0);
  }

  /**
   * Handle download failure with recovery strategies.
   *
   * Strategies:
   * 1. Clean up partial downloads
   * 2. Try alternative download sources (if configured)
   * 3. Log detailed error information
   *
   * This method is called when a download fails after all retries.
   * It ensures no corrupted files are left behind.
   *
   * @param error - Download error
   * @param filePath - Path to file being downloaded (optional, for cleanup)
   */
  async handleDownloadFailure(error: Error, filePath?: string): Promise<void> {
    this.debugLog(`Download failed: ${error.message}`);

    // Clean up partial download if path provided
    if (filePath) {
      await this.cleanup(filePath);
    }

    // Log detailed error for debugging
    const errCode = (error as NodeJS.ErrnoException).code;
    if (errCode) {
      this.debugLog(`Error code: ${errCode}`);
    }

    // Could implement alternative download sources here:
    // - Try different GitHub mirrors
    // - Fall back to CDN
    // - Use cached version from package registry
    //
    // For now, we just log and let the caller handle the fallback
  }

  /**
   * Clean up corrupted or partial files.
   *
   * Safely removes a file, ignoring errors if the file doesn't exist.
   * Used to clean up:
   * - Partial downloads
   * - Corrupted binaries
   * - Temporary files
   *
   * @param filePath - Path to file to remove
   */
  async cleanup(filePath: string): Promise<void> {
    try {
      await unlink(filePath);
      this.debugLog(`Cleaned up file: ${filePath}`);
    } catch (err) {
      const error = err as NodeJS.ErrnoException;

      // Ignore if file doesn't exist
      if (error.code === 'ENOENT') {
        this.debugLog(`File already removed: ${filePath}`);
        return;
      }

      // Log other errors but don't throw
      this.debugLog(`Failed to clean up ${filePath}: ${error.message}`);
    }
  }

  /**
   * Sleep for a specified number of milliseconds.
   *
   * @param ms - Milliseconds to sleep
   */
  private async sleep(ms: number): Promise<void> {
    return new Promise(resolve => setTimeout(resolve, ms));
  }

  /**
   * Log debug message if RULEFY_DEBUG=true.
   *
   * @param message - Message to log
   */
  private debugLog(message: string): void {
    if (process.env.RULEFY_DEBUG === 'true') {
      console.error(`[rulefy-error-recovery] ${message}`);
    }
  }
}

/**
 * Create a new ErrorRecovery instance.
 *
 * @returns New ErrorRecovery instance
 */
export function createErrorRecovery(): ErrorRecovery {
  return new ErrorRecovery();
}
