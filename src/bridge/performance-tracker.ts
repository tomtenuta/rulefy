/**
 * Tracks and reports performance metrics for CLI bridge operations.
 *
 * This module helps monitor the performance of the bridge system by tracking:
 * - Command execution time
 * - Implementation used (Go vs TypeScript)
 * - Binary detection time
 * - Fallback reasons
 *
 * Metrics are optionally reported to console when RULEFY_PERF=true.
 */

/**
 * Performance metrics for a single command execution
 */
export interface PerformanceMetrics {
  /** Command name (e.g., "generate", "init") */
  command: string;
  /** Implementation used */
  implementation: 'go' | 'typescript';
  /** Total execution time in milliseconds */
  executionTimeMs: number;
  /** Exit code from command execution */
  exitCode: number;
  /** Time spent detecting binary in milliseconds */
  binaryDetectionTimeMs?: number;
  /** Reason for falling back to TypeScript (if applicable) */
  fallbackReason?: string;
  /** Timestamp when execution started */
  timestamp: number;
}

/**
 * Tracks performance for a single command execution.
 *
 * Usage:
 * ```typescript
 * const tracker = new CommandTracker('generate');
 * tracker.startBinaryDetection();
 * // ... detect binary ...
 * tracker.endBinaryDetection();
 * tracker.startExecution('go');
 * // ... execute command ...
 * const metrics = tracker.finish(0);
 * ```
 */
export class CommandTracker {
  private command: string;
  private startTime: bigint;
  private binaryDetectionStart?: bigint;
  private binaryDetectionEnd?: bigint;
  private executionStart?: bigint;
  private implementation?: 'go' | 'typescript';

  constructor(command: string) {
    this.command = command;
    this.startTime = process.hrtime.bigint();
  }

  /**
   * Mark the start of binary detection.
   */
  startBinaryDetection(): void {
    this.binaryDetectionStart = process.hrtime.bigint();
  }

  /**
   * Mark the end of binary detection.
   */
  endBinaryDetection(): void {
    this.binaryDetectionEnd = process.hrtime.bigint();
  }

  /**
   * Mark the start of command execution.
   *
   * @param implementation - Which implementation is being used
   */
  startExecution(implementation: 'go' | 'typescript'): void {
    this.executionStart = process.hrtime.bigint();
    this.implementation = implementation;
  }

  /**
   * Finish tracking and return metrics.
   *
   * @param exitCode - Exit code from command execution
   * @param fallbackReason - Reason for fallback (if TypeScript used)
   * @returns Complete performance metrics
   */
  finish(exitCode: number, fallbackReason?: string): PerformanceMetrics {
    const endTime = process.hrtime.bigint();

    // Calculate total execution time
    const totalNs = endTime - this.startTime;
    const executionTimeMs = Number(totalNs) / 1_000_000;

    // Calculate binary detection time if available
    let binaryDetectionTimeMs: number | undefined;
    if (this.binaryDetectionStart && this.binaryDetectionEnd) {
      const detectionNs = this.binaryDetectionEnd - this.binaryDetectionStart;
      binaryDetectionTimeMs = Number(detectionNs) / 1_000_000;
    }

    return {
      command: this.command,
      implementation: this.implementation || 'typescript',
      executionTimeMs,
      exitCode,
      binaryDetectionTimeMs,
      fallbackReason,
      timestamp: Date.now(),
    };
  }
}

/**
 * Manages performance tracking for CLI bridge operations.
 *
 * Maintains a circular buffer of recent metrics and provides
 * reporting capabilities for debugging and optimization.
 */
export class PerformanceTracker {
  private static readonly MAX_METRICS = 100;
  private metrics: PerformanceMetrics[] = [];

  /**
   * Start tracking a command execution.
   *
   * @param command - Command name being executed
   * @returns CommandTracker instance for this execution
   */
  startTracking(command: string): CommandTracker {
    return new CommandTracker(command);
  }

  /**
   * Get all tracked metrics.
   *
   * Returns a copy of the metrics array to prevent external modification.
   *
   * @returns Array of performance metrics
   */
  getMetrics(): PerformanceMetrics[] {
    return [...this.metrics];
  }

  /**
   * Report metrics to console if RULEFY_PERF=true.
   *
   * Formats the output in a human-readable way:
   * - Shows implementation used (Go/TypeScript)
   * - Shows execution time
   * - Shows fallback reason if applicable
   * - Shows binary detection time if available
   *
   * @param metrics - Metrics to report
   */
  report(metrics: PerformanceMetrics): void {
    // Add to metrics buffer (circular buffer)
    this.metrics.push(metrics);
    if (this.metrics.length > PerformanceTracker.MAX_METRICS) {
      this.metrics.shift();
    }

    // Only log if RULEFY_PERF=true
    if (process.env.RULEFY_PERF !== 'true') {
      return;
    }

    // Format the report
    const impl = metrics.implementation === 'go' ? 'Go binary' : 'TypeScript';
    const time = this.formatTime(metrics.executionTimeMs);
    const exitStatus = metrics.exitCode === 0 ? 'success' : `error (${metrics.exitCode})`;

    let report = `[rulefy-perf] Command '${metrics.command}' completed in ${time} using ${impl} (${exitStatus})`;

    // Add binary detection time if available
    if (metrics.binaryDetectionTimeMs !== undefined) {
      const detectionTime = this.formatTime(metrics.binaryDetectionTimeMs);
      report += `\n  Binary detection: ${detectionTime}`;
    }

    // Add fallback reason if applicable
    if (metrics.fallbackReason) {
      report += `\n  Fallback reason: ${metrics.fallbackReason}`;
    }

    console.error(report);
  }

  /**
   * Get summary statistics from tracked metrics.
   *
   * Useful for analyzing performance over time.
   *
   * @returns Summary statistics
   */
  getSummary(): {
    totalCommands: number;
    goCount: number;
    typescriptCount: number;
    averageExecutionMs: number;
    averageBinaryDetectionMs: number;
  } {
    if (this.metrics.length === 0) {
      return {
        totalCommands: 0,
        goCount: 0,
        typescriptCount: 0,
        averageExecutionMs: 0,
        averageBinaryDetectionMs: 0,
      };
    }

    const goCount = this.metrics.filter((m) => m.implementation === 'go').length;
    const typescriptCount = this.metrics.filter((m) => m.implementation === 'typescript').length;

    const totalExecutionMs = this.metrics.reduce((sum, m) => sum + m.executionTimeMs, 0);
    const averageExecutionMs = totalExecutionMs / this.metrics.length;

    const detectionMetrics = this.metrics.filter((m) => m.binaryDetectionTimeMs !== undefined);
    const totalDetectionMs = detectionMetrics.reduce(
      (sum, m) => sum + (m.binaryDetectionTimeMs || 0),
      0
    );
    const averageBinaryDetectionMs =
      detectionMetrics.length > 0 ? totalDetectionMs / detectionMetrics.length : 0;

    return {
      totalCommands: this.metrics.length,
      goCount,
      typescriptCount,
      averageExecutionMs,
      averageBinaryDetectionMs,
    };
  }

  /**
   * Clear all tracked metrics.
   *
   * Useful for testing or resetting state.
   */
  clear(): void {
    this.metrics = [];
  }

  /**
   * Format time in milliseconds to human-readable string.
   *
   * Examples:
   * - 0.5ms → "0.50ms"
   * - 50ms → "50.00ms"
   * - 1234ms → "1.23s"
   * - 65000ms → "1m 5.00s"
   *
   * @param ms - Time in milliseconds
   * @returns Formatted time string
   */
  private formatTime(ms: number): string {
    if (ms < 1000) {
      return `${ms.toFixed(2)}ms`;
    }

    if (ms < 60000) {
      const seconds = ms / 1000;
      return `${seconds.toFixed(2)}s`;
    }

    const minutes = Math.floor(ms / 60000);
    const seconds = (ms % 60000) / 1000;
    return `${minutes}m ${seconds.toFixed(2)}s`;
  }
}

/**
 * Create a new PerformanceTracker instance.
 *
 * @returns New PerformanceTracker instance
 */
export function createPerformanceTracker(): PerformanceTracker {
  return new PerformanceTracker();
}
