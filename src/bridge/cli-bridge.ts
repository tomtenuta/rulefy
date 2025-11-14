import { spawn, type ChildProcess } from 'node:child_process';
import { createBinaryDetector, type BinaryLocation } from './binary-detector.js';
import { createBinaryManager } from './binary-manager.js';
import { getBridgeConfig, type BridgeConfig } from './config.js';
import { FallbackHandler } from './fallback-handler.js';
import { PerformanceTracker } from './performance-tracker.js';
import { FallbackStrategy, type FallbackContext } from './fallback-strategy.js';
import { ErrorRecovery, DEFAULT_RETRY_CONFIG } from './error-recovery.js';

/**
 * Exit codes for signals
 * Following POSIX convention: 128 + signal number
 */
const SIGNAL_EXIT_CODES: Record<string, number> = {
  SIGINT: 130, // Ctrl+C (128 + 2)
  SIGTERM: 143, // Termination (128 + 15)
  SIGKILL: 137, // Force kill (128 + 9)
  SIGHUP: 129, // Hangup (128 + 1)
};

/**
 * Result of attempting to use the Go binary
 */
interface BinaryAttemptResult {
  /** Exit code if successful, null if Go binary unavailable */
  exitCode: number | null;
  /** Reason for fallback if applicable */
  fallbackReason?: string;
}

/**
 * Main CLI bridge that orchestrates routing between Go binary and TypeScript fallback.
 *
 * This is the heart of the bridge system. It:
 * 1. Detects and validates the Go binary
 * 2. Determines whether to use Go or TypeScript based on availability and configuration
 * 3. Spawns the Go binary with proper stdio inheritance
 * 4. Falls back to TypeScript if Go is unavailable or disabled
 * 5. Tracks performance metrics for debugging
 *
 * Usage:
 * ```typescript
 * const bridge = new CliBridge();
 * const exitCode = await bridge.execute(process.argv.slice(2));
 * process.exit(exitCode);
 * ```
 */
export class CliBridge {
  private config: BridgeConfig;
  private binaryManager = createBinaryManager();
  private binaryDetector = createBinaryDetector();
  private fallbackHandler = new FallbackHandler();
  private performanceTracker = new PerformanceTracker();
  private fallbackStrategy = new FallbackStrategy();
  private errorRecovery = new ErrorRecovery();
  private cachedBinaryLocation: BinaryLocation | null = null;

  constructor(config?: BridgeConfig) {
    this.config = config || getBridgeConfig();
  }

  /**
   * Main entry point for CLI execution.
   * Routes command to Go binary or TypeScript fallback based on availability and configuration.
   *
   * Execution flow:
   * 1. Check if Go binary should be used (config + environment variables)
   * 2. Try Go binary if enabled
   * 3. Fall back to TypeScript if Go unavailable or failed
   * 4. Return exit code
   *
   * @param args - Command line arguments (from process.argv.slice(2))
   * @returns Exit code (0 = success, non-zero = error)
   */
  async execute(args: string[]): Promise<number> {
    const command = this.getCommand(args);
    const tracker = this.performanceTracker.startTracking(command);

    // Check if we should use the Go binary
    if (!this.shouldUseGoBinary(args)) {
      this.debugLog('Go binary disabled by configuration or environment');
      tracker.startExecution('typescript');
      const exitCode = await this.fallbackToTypeScript(args);
      const metrics = tracker.finish(exitCode, 'disabled by configuration');
      this.performanceTracker.report(metrics);
      return exitCode;
    }

    // Try to use Go binary
    tracker.startBinaryDetection();
    const binaryResult = await this.tryGoBinary(args);
    tracker.endBinaryDetection();

    if (binaryResult.exitCode !== null) {
      // Go binary executed successfully
      const metrics = tracker.finish(binaryResult.exitCode);
      this.performanceTracker.report(metrics);
      return binaryResult.exitCode;
    }

    // Fall back to TypeScript
    const fallbackReason = binaryResult.fallbackReason || 'binary not available';
    this.warnLog(`Go binary unavailable (${fallbackReason}), using TypeScript fallback`);

    tracker.startExecution('typescript');
    const exitCode = await this.fallbackToTypeScript(args);
    const metrics = tracker.finish(exitCode, fallbackReason);
    this.performanceTracker.report(metrics);

    return exitCode;
  }

  /**
   * Try executing command with Go binary.
   * Returns exit code if successful, null if Go binary unavailable.
   *
   * This method:
   * 1. Locates the Go binary (using cache if available)
   * 2. Transforms flags if necessary
   * 3. Spawns the binary with stdio inheritance
   * 4. Returns the exit code or null if binary not found
   *
   * @param args - Command line arguments
   * @returns Result containing exit code (if successful) and fallback reason (if failed)
   */
  private async tryGoBinary(args: string[]): Promise<BinaryAttemptResult> {
    try {
      // Locate the binary
      const binaryPath = await this.locateBinary();
      if (!binaryPath) {
        return {
          exitCode: null,
          fallbackReason: 'binary not found',
        };
      }

      this.debugLog(`Using Go binary at ${binaryPath}`);

      // Transform flags if necessary
      const transformedArgs = this.transformFlags(args);

      // Spawn the binary
      const exitCode = await this.spawnGoBinary(binaryPath, transformedArgs);

      return { exitCode };
    } catch (error) {
      const err = error as NodeJS.ErrnoException;
      this.debugLog(`Go binary execution failed: ${err.message}`);

      return {
        exitCode: null,
        fallbackReason: err.code || 'execution error',
      };
    }
  }

  /**
   * Fall back to TypeScript implementation.
   * Executes the original TypeScript CLI logic.
   *
   * @param args - Command line arguments
   * @returns Exit code from TypeScript execution
   */
  private async fallbackToTypeScript(args: string[]): Promise<number> {
    try {
      return await this.fallbackHandler.executeTypeScript(args);
    } catch (error) {
      const err = error as Error;
      console.error(`[rulefy] TypeScript fallback failed: ${err.message}`);
      return 1;
    }
  }

  /**
   * Transform TypeScript-style flags to Go-style flags if needed.
   *
   * NOTE: Both CLIs currently use kebab-case flags, so this is mostly
   * a passthrough for now. This method exists for future-proofing in case
   * we need to handle flag differences during migration.
   *
   * Examples of potential transformations:
   * - --max-tokens → --max-tokens (identity)
   * - --output-dir → --output-dir (identity)
   *
   * @param args - Original command line arguments
   * @returns Transformed arguments for Go binary
   */
  private transformFlags(args: string[]): string[] {
    // Currently both CLIs use the same flag format
    // This is a placeholder for future transformations
    return args;
  }

  /**
   * Determine if Go binary should be used based on:
   * - RULEFY_USE_GO environment variable
   * - Binary availability (checked lazily during execution)
   * - Command compatibility
   * - Bridge configuration
   *
   * @param args - Command line arguments
   * @returns True if Go binary should be attempted
   */
  private shouldUseGoBinary(args: string[]): boolean {
    // Check if explicitly disabled by configuration
    if (!this.config.features.useGoBinary) {
      return false;
    }

    // Check command compatibility
    const command = this.getCommand(args);
    if (!this.isCommandCompatible(command)) {
      this.debugLog(`Command '${command}' not compatible with Go implementation`);
      return false;
    }

    return true;
  }

  /**
   * Spawn Go binary as child process with stdio inheritance.
   *
   * This method:
   * 1. Creates a child process using spawn()
   * 2. Inherits stdio streams (stdin, stdout, stderr)
   * 3. Forwards environment variables
   * 4. Sets up signal handlers to forward SIGINT/SIGTERM
   * 5. Returns the exit code
   *
   * @param binaryPath - Absolute path to Go binary
   * @param args - Command line arguments
   * @returns Promise resolving to exit code
   */
  private async spawnGoBinary(binaryPath: string, args: string[]): Promise<number> {
    return new Promise((resolve, reject) => {
      let child: ChildProcess;

      try {
        // Spawn the Go binary
        child = spawn(binaryPath, args, {
          stdio: 'inherit', // Forward stdin/stdout/stderr
          env: process.env, // Inherit all environment variables
        });
      } catch (error) {
        // Spawn failed (binary not found, permission denied, etc.)
        reject(error);
        return;
      }

      // Handle child process exit
      child.on('exit', (code, signal) => {
        // Clean up signal handlers
        process.removeListener('SIGINT', signalHandler);
        process.removeListener('SIGTERM', signalHandler);

        if (signal) {
          // Process was killed by a signal
          const exitCode = SIGNAL_EXIT_CODES[signal] || 128;
          this.debugLog(`Go binary killed by signal ${signal} (exit code ${exitCode})`);
          resolve(exitCode);
        } else {
          // Process exited normally
          const exitCode = code ?? 1;
          this.debugLog(`Go binary exited with code ${exitCode}`);
          resolve(exitCode);
        }
      });

      // Handle spawn errors (ENOENT, EACCES, etc.)
      child.on('error', (err: NodeJS.ErrnoException) => {
        // Clean up signal handlers
        process.removeListener('SIGINT', signalHandler);
        process.removeListener('SIGTERM', signalHandler);

        if (err.code === 'ENOENT') {
          // Binary not found - this shouldn't happen since we checked,
          // but handle gracefully
          this.debugLog('Go binary not found (ENOENT)');
          reject(err);
        } else if (err.code === 'EACCES') {
          // Permission denied
          this.debugLog('Go binary permission denied (EACCES)');
          reject(err);
        } else {
          // Other error
          this.debugLog(`Go binary spawn error: ${err.message}`);
          reject(err);
        }
      });

      // Forward signals to child process
      const signalHandler = (signal: NodeJS.Signals) => {
        if (child && !child.killed) {
          this.debugLog(`Forwarding signal ${signal} to Go binary`);
          child.kill(signal);
        }
      };

      process.on('SIGINT', signalHandler);
      process.on('SIGTERM', signalHandler);
    });
  }

  /**
   * Check if command is compatible with Go implementation.
   *
   * During the migration, some commands might only work in TypeScript.
   * Once Phase 5 is complete, all commands should be compatible.
   *
   * For now, we assume all commands are compatible since Phase 5
   * has already implemented feature parity.
   *
   * @param command - Command name (e.g., "generate", "init")
   * @returns True if command can be executed by Go binary
   */
  private isCommandCompatible(command: string): boolean {
    // Phase 5 complete - all commands are compatible
    // Future: maintain a whitelist if needed
    return true;
  }

  /**
   * Locate the Go binary on the system.
   * Uses caching to avoid repeated filesystem checks.
   *
   * @returns Absolute path to binary or null if not found
   */
  private async locateBinary(): Promise<string | null> {
    // Return cached location if available
    if (this.cachedBinaryLocation) {
      return this.cachedBinaryLocation.path;
    }

    const platformInfo = this.binaryManager.getPlatformInfo();

    // Try to find existing binary
    const existingBinary = await this.binaryDetector.findBinary(
      platformInfo.os,
      platformInfo.arch
    );

    if (existingBinary && existingBinary.isUsable) {
      // Cache the location
      this.cachedBinaryLocation = existingBinary;
      return existingBinary.path;
    }

    // Binary not found or not usable
    return null;
  }

  /**
   * Extract command name from arguments.
   *
   * @param args - Command line arguments
   * @returns Command name or empty string
   */
  private getCommand(args: string[]): string {
    if (args.length === 0) {
      return '';
    }

    // First non-flag argument is the command
    for (const arg of args) {
      if (!arg.startsWith('-')) {
        return arg;
      }
    }

    return '';
  }

  /**
   * Log debug message if RULEFY_DEBUG=true.
   *
   * @param message - Message to log
   */
  private debugLog(message: string): void {
    if (process.env.RULEFY_DEBUG === 'true') {
      console.error(`[rulefy-bridge] ${message}`);
    }
  }

  /**
   * Log warning message to stderr.
   *
   * @param message - Warning message
   */
  private warnLog(message: string): void {
    console.error(`[rulefy] ${message}`);
  }

  /**
   * Execute with intelligent fallback strategy.
   *
   * Enhanced version of execute() that uses the FallbackStrategy
   * to make intelligent decisions about when to use Go vs TypeScript,
   * when to retry, and when to download binaries.
   *
   * This method:
   * 1. Builds fallback context (binary info, versions, etc.)
   * 2. Asks FallbackStrategy for a decision
   * 3. Executes the recommended action (download, retry, fallback, etc.)
   * 4. Tracks performance metrics
   *
   * @param args - Command line arguments
   * @returns Exit code
   */
  async executeWithFallback(args: string[]): Promise<number> {
    const command = this.getCommand(args);
    const tracker = this.performanceTracker.startTracking(command);

    try {
      // 1. Build fallback context
      tracker.startBinaryDetection();
      const context = await this.buildFallbackContext(args);
      tracker.endBinaryDetection();

      // 2. Decide fallback strategy
      const decision = await this.fallbackStrategy.decideFallback(context);

      // 3. Log decision if debug enabled
      if (process.env.RULEFY_DEBUG === 'true') {
        const explanation = this.fallbackStrategy.getExplanation(decision);
        console.error(`[rulefy] ${explanation}`);
      }

      // 4. Handle decision
      const exitCode = await this.handleFallbackDecision(decision, args, tracker);

      // 5. Report metrics
      const metrics = tracker.finish(exitCode);
      this.performanceTracker.report(metrics);

      return exitCode;
    } catch (error) {
      const err = error as Error;
      console.error(`[rulefy] Unexpected error: ${err.message}`);
      const metrics = tracker.finish(1, 'unexpected error');
      this.performanceTracker.report(metrics);
      return 1;
    }
  }

  /**
   * Build fallback context from current state.
   *
   * Gathers all information needed for fallback decision:
   * - Command being executed
   * - Binary path and version
   * - Latest available version
   * - Network availability
   *
   * @param args - Command line arguments
   * @returns Fallback context
   */
  private async buildFallbackContext(args: string[]): Promise<FallbackContext> {
    const command = this.getCommand(args);
    const platformInfo = this.binaryManager.getPlatformInfo();

    // Try to find existing binary
    const existingBinary = await this.binaryDetector.findBinary(
      platformInfo.os,
      platformInfo.arch
    );

    // Get latest version (with timeout to avoid blocking)
    let latestVersion: string | null = null;
    try {
      latestVersion = await this.binaryManager.getLatestVersion();
    } catch (err) {
      // Ignore errors - we'll handle version comparison in strategy
      this.debugLog('Failed to get latest version');
    }

    return {
      command,
      args,
      binaryPath: existingBinary?.path,
      binaryVersion: existingBinary?.version,
      latestVersion: latestVersion || undefined,
      retryCount: 0,
    };
  }

  /**
   * Handle fallback decision by executing the recommended action.
   *
   * Actions:
   * - 'download': Attempt to download/update binary, then retry or fallback
   * - 'retry': Retry execution with error recovery
   * - 'fallback': Use TypeScript implementation
   * - 'fail': Exit with error
   * - 'use_go': Use Go binary
   *
   * @param decision - Fallback decision from strategy
   * @param args - Command line arguments
   * @param tracker - Performance tracker
   * @returns Exit code
   */
  private async handleFallbackDecision(
    decision: any,
    args: string[],
    tracker: any
  ): Promise<number> {
    switch (decision.action) {
      case 'download':
        // Try to download/update binary
        try {
          this.debugLog('Attempting to download binary');
          const binaryPath = await this.errorRecovery.executeWithRetry(
            () => this.binaryManager.ensureBinary(),
            DEFAULT_RETRY_CONFIG
          );

          // Clear cache and retry execution
          this.cachedBinaryLocation = null;
          this.debugLog('Download successful, retrying with Go binary');
          tracker.startExecution('go');
          return await this.tryGoBinary(args).then(result => result.exitCode || 1);
        } catch (err) {
          const error = err as Error;
          // Download failed - fall back to TypeScript
          this.warnLog(`Download failed: ${error.message}. Using TypeScript fallback`);
          await this.errorRecovery.handleDownloadFailure(error);

          tracker.startExecution('typescript');
          const exitCode = await this.fallbackToTypeScript(args);
          return exitCode;
        }

      case 'retry':
        // Retry with error recovery
        this.debugLog('Retrying execution');
        try {
          tracker.startExecution('go');
          const binaryPath = decision.binaryPath || (await this.locateBinary());
          if (!binaryPath) {
            throw new Error('Binary not found');
          }

          const exitCode = await this.spawnGoBinary(binaryPath, args);
          return exitCode;
        } catch (err) {
          // Retry failed - fall back
          this.warnLog('Retry failed, using TypeScript fallback');
          tracker.startExecution('typescript');
          return await this.fallbackToTypeScript(args);
        }

      case 'fallback':
        // Use TypeScript
        tracker.startExecution('typescript');
        return await this.fallbackToTypeScript(args);

      case 'fail':
        // Fail with error
        console.error(`[rulefy] Error: ${decision.message}`);
        return 1;

      case 'use_go':
      default:
        // Use Go binary
        tracker.startExecution('go');
        const binaryPath = decision.binaryPath || (await this.locateBinary());
        if (!binaryPath) {
          // Binary disappeared - fall back
          this.warnLog('Binary not found, using TypeScript fallback');
          tracker.startExecution('typescript');
          return await this.fallbackToTypeScript(args);
        }

        const exitCode = await this.spawnGoBinary(binaryPath, args);
        return exitCode;
    }
  }

  /**
   * Try executing with error recovery.
   *
   * Wraps execution with retry logic to handle transient failures.
   * Catches crashes and retries if appropriate.
   *
   * @param binaryPath - Path to Go binary
   * @param args - Command line arguments
   * @returns Exit code
   */
  private async tryWithRecovery(binaryPath: string, args: string[]): Promise<number> {
    const errors: Error[] = [];

    try {
      return await this.errorRecovery.executeWithRetry(async () => {
        try {
          return await this.spawnGoBinary(binaryPath, args);
        } catch (err) {
          errors.push(err as Error);
          throw err;
        }
      }, DEFAULT_RETRY_CONFIG);
    } catch (err) {
      // All retries failed
      this.debugLog('All retries exhausted');

      // Build context with errors
      const context = await this.buildFallbackContext(args);
      context.previousErrors = errors;

      // Ask strategy what to do
      const decision = await this.fallbackStrategy.decideFallback(context);

      if (decision.action === 'fallback') {
        // Fall back to TypeScript
        return await this.fallbackToTypeScript(args);
      }

      // Give up
      return 1;
    }
  }
}

/**
 * Create a new CliBridge instance.
 *
 * @returns New CliBridge instance
 */
export function createCliBridge(): CliBridge {
  return new CliBridge();
}
