import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import {
  PerformanceTracker,
  CommandTracker,
  type PerformanceMetrics,
} from '../performance-tracker.js';

describe('PerformanceTracker', () => {
  let tracker: PerformanceTracker;
  let originalEnv: NodeJS.ProcessEnv;

  beforeEach(() => {
    tracker = new PerformanceTracker();
    originalEnv = { ...process.env };
  });

  afterEach(() => {
    process.env = originalEnv;
  });

  describe('startTracking', () => {
    it('should create command tracker', () => {
      const commandTracker = tracker.startTracking('generate');

      expect(commandTracker).toBeInstanceOf(CommandTracker);
    });

    it('should create tracker for different commands', () => {
      const tracker1 = tracker.startTracking('generate');
      const tracker2 = tracker.startTracking('init');
      const tracker3 = tracker.startTracking('validate');

      expect(tracker1).toBeInstanceOf(CommandTracker);
      expect(tracker2).toBeInstanceOf(CommandTracker);
      expect(tracker3).toBeInstanceOf(CommandTracker);
    });
  });

  describe('getMetrics', () => {
    it('should return tracked metrics', () => {
      const commandTracker = tracker.startTracking('generate');
      commandTracker.startExecution('go');
      const metrics = commandTracker.finish(0);

      // Report to add to tracker's metrics
      tracker.report(metrics);

      const allMetrics = tracker.getMetrics();

      expect(allMetrics).toHaveLength(1);
      expect(allMetrics[0]).toMatchObject({
        command: 'generate',
        implementation: 'go',
        exitCode: 0,
      });
    });

    it('should return copy of metrics array', () => {
      const commandTracker = tracker.startTracking('generate');
      commandTracker.startExecution('go');
      const metrics = commandTracker.finish(0);
      tracker.report(metrics);

      const metrics1 = tracker.getMetrics();
      const metrics2 = tracker.getMetrics();

      // Should be different array instances
      expect(metrics1).not.toBe(metrics2);
      // But have same content
      expect(metrics1).toEqual(metrics2);
    });

    it('should limit to 100 entries', () => {
      // Add 150 metrics
      for (let i = 0; i < 150; i++) {
        const commandTracker = tracker.startTracking(`command-${i}`);
        commandTracker.startExecution('go');
        const metrics = commandTracker.finish(0);
        tracker.report(metrics);
      }

      const allMetrics = tracker.getMetrics();

      // Should be limited to 100
      expect(allMetrics).toHaveLength(100);

      // Should have the latest 100 (50-149)
      expect(allMetrics[0].command).toBe('command-50');
      expect(allMetrics[99].command).toBe('command-149');
    });

    it('should return empty array initially', () => {
      const metrics = tracker.getMetrics();

      expect(metrics).toEqual([]);
    });
  });

  describe('CommandTracker', () => {
    it('should track binary detection time', () => {
      const commandTracker = tracker.startTracking('generate');

      commandTracker.startBinaryDetection();
      // Simulate some work
      const start = Date.now();
      while (Date.now() - start < 10) {
        // Busy wait
      }
      commandTracker.endBinaryDetection();

      commandTracker.startExecution('go');
      const metrics = commandTracker.finish(0);

      expect(metrics.binaryDetectionTimeMs).toBeDefined();
      expect(metrics.binaryDetectionTimeMs).toBeGreaterThan(0);
    });

    it('should track execution time', () => {
      const commandTracker = tracker.startTracking('generate');

      commandTracker.startExecution('go');

      // Simulate some work
      const start = Date.now();
      while (Date.now() - start < 10) {
        // Busy wait
      }

      const metrics = commandTracker.finish(0);

      expect(metrics.executionTimeMs).toBeGreaterThan(0);
    });

    it('should record implementation used', () => {
      const goTracker = tracker.startTracking('generate');
      goTracker.startExecution('go');
      const goMetrics = goTracker.finish(0);

      expect(goMetrics.implementation).toBe('go');

      const tsTracker = tracker.startTracking('init');
      tsTracker.startExecution('typescript');
      const tsMetrics = tsTracker.finish(0);

      expect(tsMetrics.implementation).toBe('typescript');
    });

    it('should record fallback reason', () => {
      const commandTracker = tracker.startTracking('generate');
      commandTracker.startExecution('typescript');
      const metrics = commandTracker.finish(1, 'binary not found');

      expect(metrics.fallbackReason).toBe('binary not found');
    });

    it('should handle missing binary detection', () => {
      const commandTracker = tracker.startTracking('generate');
      // Don't call startBinaryDetection/endBinaryDetection
      commandTracker.startExecution('typescript');
      const metrics = commandTracker.finish(0);

      expect(metrics.binaryDetectionTimeMs).toBeUndefined();
    });

    it('should include timestamp', () => {
      const commandTracker = tracker.startTracking('generate');
      const beforeTime = Date.now();

      commandTracker.startExecution('go');
      const metrics = commandTracker.finish(0);

      const afterTime = Date.now();

      expect(metrics.timestamp).toBeGreaterThanOrEqual(beforeTime);
      expect(metrics.timestamp).toBeLessThanOrEqual(afterTime);
    });

    it('should record exit code', () => {
      const commandTracker = tracker.startTracking('generate');
      commandTracker.startExecution('go');
      const metrics = commandTracker.finish(42);

      expect(metrics.exitCode).toBe(42);
    });

    it('should default to typescript if implementation not set', () => {
      const commandTracker = tracker.startTracking('generate');
      // Don't call startExecution
      const metrics = commandTracker.finish(0);

      expect(metrics.implementation).toBe('typescript');
    });
  });

  describe('report', () => {
    it('should format output nicely', () => {
      process.env.RULEFY_PERF = 'true';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      const commandTracker = tracker.startTracking('generate');
      commandTracker.startExecution('go');
      const metrics = commandTracker.finish(0);

      tracker.report(metrics);

      expect(consoleErrorSpy).toHaveBeenCalledWith(
        expect.stringContaining('[rulefy-perf]')
      );
      expect(consoleErrorSpy).toHaveBeenCalledWith(
        expect.stringContaining('generate')
      );
      expect(consoleErrorSpy).toHaveBeenCalledWith(expect.stringContaining('Go binary'));
      expect(consoleErrorSpy).toHaveBeenCalledWith(expect.stringContaining('success'));

      consoleErrorSpy.mockRestore();
    });

    it('should only log if RULEFY_PERF=true', () => {
      process.env.RULEFY_PERF = 'false';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      const commandTracker = tracker.startTracking('generate');
      commandTracker.startExecution('go');
      const metrics = commandTracker.finish(0);

      tracker.report(metrics);

      // Should not log
      expect(consoleErrorSpy).not.toHaveBeenCalled();

      consoleErrorSpy.mockRestore();
    });

    it('should include binary detection time when available', () => {
      process.env.RULEFY_PERF = 'true';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      const commandTracker = tracker.startTracking('generate');
      commandTracker.startBinaryDetection();
      commandTracker.endBinaryDetection();
      commandTracker.startExecution('go');
      const metrics = commandTracker.finish(0);

      tracker.report(metrics);

      const output = consoleErrorSpy.mock.calls[0][0];
      expect(output).toContain('Binary detection:');

      consoleErrorSpy.mockRestore();
    });

    it('should include fallback reason when present', () => {
      process.env.RULEFY_PERF = 'true';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      const commandTracker = tracker.startTracking('generate');
      commandTracker.startExecution('typescript');
      const metrics = commandTracker.finish(1, 'binary not found');

      tracker.report(metrics);

      const output = consoleErrorSpy.mock.calls[0][0];
      expect(output).toContain('Fallback reason:');
      expect(output).toContain('binary not found');

      consoleErrorSpy.mockRestore();
    });

    it('should show TypeScript implementation', () => {
      process.env.RULEFY_PERF = 'true';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      const commandTracker = tracker.startTracking('generate');
      commandTracker.startExecution('typescript');
      const metrics = commandTracker.finish(0);

      tracker.report(metrics);

      const output = consoleErrorSpy.mock.calls[0][0];
      expect(output).toContain('TypeScript');

      consoleErrorSpy.mockRestore();
    });

    it('should show error status for non-zero exit codes', () => {
      process.env.RULEFY_PERF = 'true';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      const commandTracker = tracker.startTracking('generate');
      commandTracker.startExecution('go');
      const metrics = commandTracker.finish(1);

      tracker.report(metrics);

      const output = consoleErrorSpy.mock.calls[0][0];
      expect(output).toContain('error (1)');

      consoleErrorSpy.mockRestore();
    });

    it('should format time correctly', () => {
      process.env.RULEFY_PERF = 'true';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      // Create metrics with known execution time
      const metrics: PerformanceMetrics = {
        command: 'test',
        implementation: 'go',
        executionTimeMs: 1234.56,
        exitCode: 0,
        timestamp: Date.now(),
      };

      tracker.report(metrics);

      const output = consoleErrorSpy.mock.calls[0][0];
      expect(output).toContain('1.23s'); // Should format as seconds

      consoleErrorSpy.mockRestore();
    });
  });

  describe('getSummary', () => {
    it('should return correct statistics', () => {
      // Add some metrics
      const tracker1 = tracker.startTracking('generate');
      tracker1.startExecution('go');
      tracker.report(tracker1.finish(0));

      const tracker2 = tracker.startTracking('init');
      tracker2.startExecution('typescript');
      tracker.report(tracker2.finish(0));

      const tracker3 = tracker.startTracking('validate');
      tracker3.startExecution('go');
      tracker.report(tracker3.finish(0));

      const summary = tracker.getSummary();

      expect(summary.totalCommands).toBe(3);
      expect(summary.goCount).toBe(2);
      expect(summary.typescriptCount).toBe(1);
      expect(summary.averageExecutionMs).toBeGreaterThan(0);
    });

    it('should return zero statistics when empty', () => {
      const summary = tracker.getSummary();

      expect(summary.totalCommands).toBe(0);
      expect(summary.goCount).toBe(0);
      expect(summary.typescriptCount).toBe(0);
      expect(summary.averageExecutionMs).toBe(0);
      expect(summary.averageBinaryDetectionMs).toBe(0);
    });

    it('should calculate average binary detection time', () => {
      const tracker1 = tracker.startTracking('generate');
      tracker1.startBinaryDetection();
      tracker1.endBinaryDetection();
      tracker1.startExecution('go');
      tracker.report(tracker1.finish(0));

      const tracker2 = tracker.startTracking('init');
      tracker2.startBinaryDetection();
      tracker2.endBinaryDetection();
      tracker2.startExecution('go');
      tracker.report(tracker2.finish(0));

      const summary = tracker.getSummary();

      expect(summary.averageBinaryDetectionMs).toBeGreaterThan(0);
    });
  });

  describe('clear', () => {
    it('should clear all metrics', () => {
      // Add some metrics
      const commandTracker = tracker.startTracking('generate');
      commandTracker.startExecution('go');
      tracker.report(commandTracker.finish(0));

      expect(tracker.getMetrics()).toHaveLength(1);

      tracker.clear();

      expect(tracker.getMetrics()).toHaveLength(0);
    });

    it('should allow tracking after clear', () => {
      const tracker1 = tracker.startTracking('generate');
      tracker1.startExecution('go');
      tracker.report(tracker1.finish(0));

      tracker.clear();

      const tracker2 = tracker.startTracking('init');
      tracker2.startExecution('typescript');
      tracker.report(tracker2.finish(0));

      expect(tracker.getMetrics()).toHaveLength(1);
    });
  });

  describe('time formatting', () => {
    it('should format milliseconds', () => {
      process.env.RULEFY_PERF = 'true';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      const metrics: PerformanceMetrics = {
        command: 'test',
        implementation: 'go',
        executionTimeMs: 123.45,
        exitCode: 0,
        timestamp: Date.now(),
      };

      tracker.report(metrics);

      const output = consoleErrorSpy.mock.calls[0][0];
      expect(output).toContain('123.45ms');

      consoleErrorSpy.mockRestore();
    });

    it('should format seconds', () => {
      process.env.RULEFY_PERF = 'true';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      const metrics: PerformanceMetrics = {
        command: 'test',
        implementation: 'go',
        executionTimeMs: 5432.1,
        exitCode: 0,
        timestamp: Date.now(),
      };

      tracker.report(metrics);

      const output = consoleErrorSpy.mock.calls[0][0];
      expect(output).toContain('5.43s');

      consoleErrorSpy.mockRestore();
    });

    it('should format minutes and seconds', () => {
      process.env.RULEFY_PERF = 'true';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      const metrics: PerformanceMetrics = {
        command: 'test',
        implementation: 'go',
        executionTimeMs: 125000, // 2m 5s
        exitCode: 0,
        timestamp: Date.now(),
      };

      tracker.report(metrics);

      const output = consoleErrorSpy.mock.calls[0][0];
      expect(output).toContain('2m 5.00s');

      consoleErrorSpy.mockRestore();
    });
  });
});
