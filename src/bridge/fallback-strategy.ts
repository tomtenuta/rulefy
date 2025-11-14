import { createBinaryDetector } from './binary-detector.js';
import { createBinaryManager } from './binary-manager.js';
import { getBridgeConfig, type BridgeConfig } from './config.js';

/**
 * Reasons why fallback to TypeScript was necessary.
 * Used for tracking, debugging, and user feedback.
 */
export enum FallbackReason {
  /** Binary file not found on system */
  BINARY_NOT_FOUND = 'binary_not_found',
  /** Binary version is older than latest release */
  BINARY_OUTDATED = 'binary_outdated',
  /** Binary failed checksum verification or other corruption check */
  BINARY_CORRUPTED = 'binary_corrupted',
  /** Binary crashed during execution */
  BINARY_CRASH = 'binary_crash',
  /** Failed to download binary from GitHub */
  DOWNLOAD_FAILED = 'download_failed',
  /** Network is unavailable (offline mode) */
  NETWORK_UNAVAILABLE = 'network_unavailable',
  /** Command not yet supported in Go implementation */
  INCOMPATIBLE_COMMAND = 'incompatible_command',
  /** User explicitly disabled Go binary via environment variable */
  USER_PREFERENCE = 'user_preference',
  /** Compatibility check failed */
  COMPATIBILITY_FAILED = 'compatibility_failed',
}

/**
 * Actions that can be taken in response to a fallback scenario.
 */
export type FallbackAction = 'retry' | 'download' | 'fallback' | 'fail' | 'use_go';

/**
 * Decision about whether to use Go binary or fall back to TypeScript.
 * Includes reasoning and recommended action.
 */
export interface FallbackDecision {
  /** Whether to use Go binary (true) or TypeScript (false) */
  shouldUseGo: boolean;
  /** Reason for the decision, if falling back */
  reason?: FallbackReason;
  /** Recommended action to take */
  action?: FallbackAction;
  /** Number of times this operation has been retried */
  retryCount?: number;
  /** Human-readable explanation of the decision */
  message?: string;
  /** Path to binary if available */
  binaryPath?: string;
}

/**
 * Context information for making fallback decisions.
 * Provides all relevant state for decision-making.
 */
export interface FallbackContext {
  /** Command being executed (e.g., "generate", "init") */
  command: string;
  /** Command line arguments */
  args: string[];
  /** Path to Go binary if available */
  binaryPath?: string;
  /** Version of installed binary if available */
  binaryVersion?: string;
  /** Latest available version from GitHub */
  latestVersion?: string;
  /** Previous errors encountered during execution */
  previousErrors?: Error[];
  /** Number of times execution has been retried */
  retryCount?: number;
  /** Whether network is currently available */
  networkAvailable?: boolean;
  /** Exit code from previous execution attempt */
  previousExitCode?: number;
}

/**
 * Implements intelligent fallback logic for Go binary execution.
 *
 * This class centralizes all fallback decision-making:
 * - When to download missing binaries
 * - When to update outdated binaries
 * - When to retry failed executions
 * - When to fall back to TypeScript
 * - How to handle network failures
 *
 * The strategy prioritizes reliability and user experience:
 * 1. Never block on network issues
 * 2. Always allow TypeScript fallback
 * 3. Provide clear feedback about why fallback occurred
 * 4. Retry transient errors automatically
 * 5. Fail fast on permanent errors
 */
export class FallbackStrategy {
  private config: BridgeConfig;
  private binaryManager = createBinaryManager();
  private binaryDetector = createBinaryDetector();

  constructor(config?: BridgeConfig) {
    this.config = config || getBridgeConfig();
  }

  /**
   * Decide whether to use Go binary or fall back to TypeScript.
   *
   * This is the main decision-making function that considers:
   * - User preferences (environment variables)
   * - Command compatibility
   * - Binary availability and version
   * - Previous errors and retry attempts
   * - Network availability
   *
   * Decision flow:
   * 1. Check user preference (RULEFY_USE_GO=false)
   * 2. Check command compatibility
   * 3. Check binary availability
   * 4. Check binary version
   * 5. Handle previous errors
   *
   * @param context - Current execution context
   * @returns Decision about whether to use Go or fall back
   */
  async decideFallback(context: FallbackContext): Promise<FallbackDecision> {
    // 1. Check user preference (RULEFY_USE_GO=false)
    if (process.env.RULEFY_USE_GO === 'false') {
      return {
        shouldUseGo: false,
        reason: FallbackReason.USER_PREFERENCE,
        action: 'fallback',
        message: 'Go binary disabled via RULEFY_USE_GO=false environment variable',
      };
    }

    // 2. Check command compatibility
    if (!this.isCommandCompatible(context.command)) {
      return {
        shouldUseGo: false,
        reason: FallbackReason.INCOMPATIBLE_COMMAND,
        action: 'fallback',
        message: `Command "${context.command}" not yet available in Go implementation`,
      };
    }

    // 3. Check binary availability
    if (!context.binaryPath) {
      return await this.handleBinaryNotFound();
    }

    // 4. Check binary version (if outdated, may try update)
    if (context.binaryVersion && context.latestVersion) {
      if (this.isOutdated(context.binaryVersion, context.latestVersion)) {
        return await this.handleOutdatedBinary(context.binaryVersion, context.latestVersion);
      }
    }

    // 5. Handle previous errors (crash, corruption)
    if (context.previousErrors && context.previousErrors.length > 0) {
      const lastError = context.previousErrors[context.previousErrors.length - 1];
      const exitCode = context.previousExitCode ?? 1;

      // Check if this looks like corruption
      if (this.looksLikeCorruption(lastError)) {
        return await this.handleCorruptedBinary(context.binaryPath);
      }

      // Otherwise handle as crash
      return await this.handleBinaryCrash(exitCode, lastError.message);
    }

    // Default: Use Go binary
    return {
      shouldUseGo: true,
      action: 'use_go',
      message: 'Using Go binary',
      binaryPath: context.binaryPath,
    };
  }

  /**
   * Handle scenario where binary is not found.
   *
   * Strategy:
   * 1. Check if network is available
   * 2. If online, attempt to download
   * 3. If offline or download fails, fall back to TypeScript
   *
   * This ensures the CLI never blocks on network issues.
   *
   * @returns Decision to download or fall back
   */
  async handleBinaryNotFound(): Promise<FallbackDecision> {
    this.debugLog('Binary not found, checking if download is possible');

    // Check network availability
    const networkAvailable = await this.isNetworkAvailable();

    if (!networkAvailable) {
      return {
        shouldUseGo: false,
        reason: FallbackReason.NETWORK_UNAVAILABLE,
        action: 'fallback',
        message: 'Network unavailable, using TypeScript fallback',
      };
    }

    // Network available - attempt download
    return {
      shouldUseGo: false,
      reason: FallbackReason.BINARY_NOT_FOUND,
      action: 'download',
      message: 'Binary not found, attempting download',
    };
  }

  /**
   * Handle scenario where binary version is outdated.
   *
   * Strategy:
   * 1. For production releases: attempt update
   * 2. For dev versions: continue with existing binary (don't auto-update dev builds)
   * 3. If update fails: continue with existing binary (graceful degradation)
   *
   * @param currentVersion - Currently installed version
   * @param latestVersion - Latest available version
   * @returns Decision to update or continue with current version
   */
  async handleOutdatedBinary(
    currentVersion: string,
    latestVersion: string
  ): Promise<FallbackDecision> {
    this.debugLog(
      `Binary outdated: current=${currentVersion}, latest=${latestVersion}`
    );

    // Don't auto-update dev versions
    if (currentVersion === 'dev') {
      return {
        shouldUseGo: true,
        action: 'use_go',
        message: 'Using dev version (auto-update disabled)',
      };
    }

    // Check network availability
    const networkAvailable = await this.isNetworkAvailable();

    if (!networkAvailable) {
      // Network unavailable - use existing binary
      return {
        shouldUseGo: true,
        action: 'use_go',
        message: `Using outdated binary v${currentVersion} (network unavailable)`,
      };
    }

    // Attempt update
    return {
      shouldUseGo: false,
      reason: FallbackReason.BINARY_OUTDATED,
      action: 'download',
      message: `Binary outdated (v${currentVersion} → v${latestVersion}), attempting update`,
    };
  }

  /**
   * Handle scenario where binary appears corrupted.
   *
   * Strategy:
   * 1. Delete corrupted binary
   * 2. Attempt to re-download
   * 3. If download fails, fall back to TypeScript
   *
   * Corruption can occur due to:
   * - Partial downloads
   * - Filesystem errors
   * - Manual modification
   *
   * @param binaryPath - Path to corrupted binary
   * @returns Decision to re-download or fall back
   */
  async handleCorruptedBinary(binaryPath: string): Promise<FallbackDecision> {
    this.debugLog(`Binary appears corrupted: ${binaryPath}`);

    // Check network availability
    const networkAvailable = await this.isNetworkAvailable();

    if (!networkAvailable) {
      return {
        shouldUseGo: false,
        reason: FallbackReason.NETWORK_UNAVAILABLE,
        action: 'fallback',
        message: 'Binary corrupted and network unavailable, using TypeScript fallback',
      };
    }

    // Network available - attempt re-download
    return {
      shouldUseGo: false,
      reason: FallbackReason.BINARY_CORRUPTED,
      action: 'download',
      message: 'Binary corrupted, attempting re-download',
    };
  }

  /**
   * Handle scenario where binary crashed during execution.
   *
   * Strategy:
   * 1. Retry once (in case of transient error)
   * 2. If retry fails, fall back to TypeScript
   *
   * This handles:
   * - Segmentation faults
   * - Panic/fatal errors
   * - Unexpected termination
   *
   * @param exitCode - Exit code from crashed execution
   * @param stderr - Error output from crashed execution
   * @returns Decision to retry or fall back
   */
  async handleBinaryCrash(exitCode: number, stderr: string): Promise<FallbackDecision> {
    this.debugLog(`Binary crashed with exit code ${exitCode}: ${stderr}`);

    // Parse error to determine if retryable
    const isRetryable = this.isErrorRetryable(stderr);

    if (isRetryable) {
      return {
        shouldUseGo: true,
        reason: FallbackReason.BINARY_CRASH,
        action: 'retry',
        message: 'Binary crashed with retryable error, attempting retry',
        retryCount: 1,
      };
    }

    // Non-retryable error - fall back
    return {
      shouldUseGo: false,
      reason: FallbackReason.BINARY_CRASH,
      action: 'fallback',
      message: `Binary crashed with exit code ${exitCode}, using TypeScript fallback`,
    };
  }

  /**
   * Handle scenario where network is unavailable.
   *
   * Strategy:
   * 1. If binary exists, use it (even if outdated)
   * 2. If no binary, fall back to TypeScript
   *
   * This ensures the CLI works offline.
   *
   * @returns Decision to use existing binary or fall back
   */
  async handleNetworkUnavailable(): Promise<FallbackDecision> {
    this.debugLog('Network unavailable');

    // Try to find existing binary
    const platformInfo = this.binaryManager.getPlatformInfo();
    const existingBinary = await this.binaryDetector.findBinary(
      platformInfo.os,
      platformInfo.arch
    );

    if (existingBinary && existingBinary.isUsable) {
      return {
        shouldUseGo: true,
        action: 'use_go',
        message: 'Network unavailable, using existing binary',
        binaryPath: existingBinary.path,
      };
    }

    // No binary available - fall back
    return {
      shouldUseGo: false,
      reason: FallbackReason.NETWORK_UNAVAILABLE,
      action: 'fallback',
      message: 'Network unavailable and no binary found, using TypeScript fallback',
    };
  }

  /**
   * Check if command is compatible with Go implementation.
   *
   * During migration, some commands might only work in TypeScript.
   * Once Phase 5 is complete, all commands should be compatible.
   *
   * For gradual rollout, maintain a whitelist of compatible commands.
   *
   * @param command - Command name to check
   * @returns True if command can be executed by Go binary
   */
  isCommandCompatible(command: string): boolean {
    // Phase 5 complete - all commands are compatible
    // This method exists for future-proofing in case we need
    // to temporarily disable specific commands

    // Empty command (shows help) is always compatible
    if (!command || command === '') {
      return true;
    }

    // For now, all commands are compatible
    return true;

    // Example of maintaining a whitelist for gradual rollout:
    // const COMPATIBLE_COMMANDS = [
    //   'generate',
    //   'init',
    //   'version',
    //   'help',
    // ];
    // return COMPATIBLE_COMMANDS.includes(command);
  }

  /**
   * Get human-readable explanation for a fallback decision.
   *
   * Provides clear feedback to users about why fallback occurred
   * and what action was taken.
   *
   * @param decision - The fallback decision
   * @returns Human-readable explanation
   */
  getExplanation(decision: FallbackDecision): string {
    // Use the message if provided
    if (decision.message) {
      return decision.message;
    }

    // Generate explanation based on reason
    if (!decision.shouldUseGo && decision.reason) {
      switch (decision.reason) {
        case FallbackReason.BINARY_NOT_FOUND:
          return 'Go binary not found, using TypeScript fallback';
        case FallbackReason.BINARY_OUTDATED:
          return 'Go binary outdated, using TypeScript fallback';
        case FallbackReason.BINARY_CORRUPTED:
          return 'Go binary corrupted, using TypeScript fallback';
        case FallbackReason.BINARY_CRASH:
          return 'Go binary crashed, using TypeScript fallback';
        case FallbackReason.DOWNLOAD_FAILED:
          return 'Failed to download Go binary, using TypeScript fallback';
        case FallbackReason.NETWORK_UNAVAILABLE:
          return 'Network unavailable, using TypeScript fallback';
        case FallbackReason.INCOMPATIBLE_COMMAND:
          return 'Command not compatible with Go binary, using TypeScript fallback';
        case FallbackReason.USER_PREFERENCE:
          return 'Go binary disabled by user preference';
        case FallbackReason.COMPATIBILITY_FAILED:
          return 'Compatibility check failed, using TypeScript fallback';
      }
    }

    // Default messages
    return decision.shouldUseGo
      ? 'Using Go binary'
      : 'Using TypeScript fallback';
  }

  /**
   * Check if binary version is outdated compared to latest.
   *
   * Simple string comparison for now.
   * Could be enhanced with semver comparison.
   *
   * @param current - Current version
   * @param latest - Latest version
   * @returns True if current version is older than latest
   */
  private isOutdated(current: string, latest: string): boolean {
    // Dev versions are never outdated
    if (current === 'dev') {
      return false;
    }

    // Simple string comparison
    // This works for versions like "0.1.4" vs "0.1.5"
    // but may not handle all semver cases correctly
    return current !== latest;
  }

  /**
   * Check if error indicates binary corruption.
   *
   * Looks for common corruption indicators:
   * - Invalid executable format
   * - Permission denied (but file exists)
   * - Exec format error
   *
   * @param error - Error that occurred
   * @returns True if error suggests corruption
   */
  private looksLikeCorruption(error: Error): boolean {
    const message = error.message.toLowerCase();
    const errCode = (error as NodeJS.ErrnoException).code;

    // Check for corruption indicators
    const corruptionIndicators = [
      'exec format error',
      'invalid executable',
      'bad cpu type',
      'cannot execute binary',
    ];

    if (corruptionIndicators.some(indicator => message.includes(indicator))) {
      return true;
    }

    // EACCES can indicate corruption or permission issues
    // If the file exists but can't be executed, might be corrupted
    if (errCode === 'EACCES') {
      return true;
    }

    return false;
  }

  /**
   * Check if error is retryable.
   *
   * Retryable errors:
   * - Temporary resource issues
   * - Transient failures
   *
   * Non-retryable errors:
   * - Logic errors
   * - Invalid input
   * - Fatal errors
   *
   * @param stderr - Error output
   * @returns True if error should be retried
   */
  private isErrorRetryable(stderr: string): boolean {
    const message = stderr.toLowerCase();

    // Non-retryable indicators
    const nonRetryable = [
      'invalid argument',
      'file not found',
      'permission denied',
      'panic:',
      'fatal error:',
    ];

    if (nonRetryable.some(indicator => message.includes(indicator))) {
      return false;
    }

    // Retryable indicators
    const retryable = [
      'timeout',
      'connection refused',
      'temporary failure',
      'resource temporarily unavailable',
    ];

    return retryable.some(indicator => message.includes(indicator));
  }

  /**
   * Check if network is available.
   *
   * Simple check: try to resolve a DNS name.
   * This is a heuristic and not 100% reliable.
   *
   * @returns Promise resolving to true if network appears available
   */
  private async isNetworkAvailable(): Promise<boolean> {
    try {
      // Try to fetch GitHub API with a short timeout
      const controller = new AbortController();
      const timeoutId = setTimeout(() => controller.abort(), 2000);

      try {
        const response = await fetch('https://api.github.com', {
          signal: controller.signal,
          method: 'HEAD',
        });
        clearTimeout(timeoutId);
        return response.ok || response.status === 404; // Both indicate network works
      } catch (err) {
        clearTimeout(timeoutId);
        return false;
      }
    } catch (error) {
      return false;
    }
  }

  /**
   * Log debug message if RULEFY_DEBUG=true.
   *
   * @param message - Message to log
   */
  private debugLog(message: string): void {
    if (process.env.RULEFY_DEBUG === 'true') {
      console.error(`[rulefy-fallback-strategy] ${message}`);
    }
  }
}

/**
 * Create a new FallbackStrategy instance.
 *
 * @returns New FallbackStrategy instance
 */
export function createFallbackStrategy(): FallbackStrategy {
  return new FallbackStrategy();
}
