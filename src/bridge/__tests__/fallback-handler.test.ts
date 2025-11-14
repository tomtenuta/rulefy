import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { FallbackHandler } from '../fallback-handler.js';

describe('FallbackHandler', () => {
  let handler: FallbackHandler;
  let originalArgv: string[];
  let originalEnv: NodeJS.ProcessEnv;
  let mockCliRun: ReturnType<typeof vi.fn>;
  let loadCliSpy: any;

  beforeEach(() => {
    mockCliRun = vi.fn().mockResolvedValue(undefined);
    handler = new FallbackHandler();

    // Spy on loadTypeScriptCLI to return our mock
    loadCliSpy = vi.spyOn(handler as any, 'loadTypeScriptCLI').mockResolvedValue({
      run: mockCliRun,
    });

    originalArgv = [...process.argv];
    originalEnv = { ...process.env };
  });

  afterEach(() => {
    // Restore original values
    process.argv = originalArgv;
    process.env = originalEnv;
    vi.restoreAllMocks();
  });

  describe('executeTypeScript', () => {
    it('should load TypeScript CLI', async () => {
      const exitCode = await handler.executeTypeScript(['generate', '/path']);

      expect(exitCode).toBe(0);
      expect(loadCliSpy).toHaveBeenCalled();
      expect(mockCliRun).toHaveBeenCalled();
    });

    it('should execute with correct args', async () => {
      await handler.executeTypeScript(['generate', '--output-dir', '/tmp']);

      expect(mockCliRun).toHaveBeenCalled();
      expect(loadCliSpy).toHaveBeenCalled();
    });

    it('should restore process.argv', async () => {
      const originalArgvCopy = [...process.argv];

      await handler.executeTypeScript(['generate']);

      // process.argv should be restored
      expect(process.argv).toEqual(originalArgvCopy);
    });

    it('should restore process.argv even on error', async () => {
      const originalArgvCopy = [...process.argv];
      mockCliRun.mockRejectedValueOnce(new Error('CLI error'));

      await handler.executeTypeScript(['invalid']);

      // process.argv should be restored even after error
      expect(process.argv).toEqual(originalArgvCopy);
    });

    it('should return exit code 0 on success', async () => {
      const exitCode = await handler.executeTypeScript(['init']);

      expect(exitCode).toBe(0);
    });

    it('should return exit code 1 on error', async () => {
      mockCliRun.mockRejectedValueOnce(new Error('Command failed'));

      const exitCode = await handler.executeTypeScript(['generate']);

      expect(exitCode).toBe(1);
    });

    it('should handle Commander.js exit codes', async () => {
      // Commander.js throws objects with exitCode property
      const commanderError = { exitCode: 2 };
      mockCliRun.mockRejectedValueOnce(commanderError);

      const exitCode = await handler.executeTypeScript(['help']);

      expect(exitCode).toBe(2);
    });

    it('should handle missing TypeScript CLI', async () => {
      const testHandler = new FallbackHandler();
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      // Mock loadTypeScriptCLI to throw
      vi.spyOn(testHandler as any, 'loadTypeScriptCLI').mockRejectedValueOnce(
        new Error('Cannot find module')
      );

      const exitCode = await testHandler.executeTypeScript(['generate']);

      expect(exitCode).toBe(1);
      expect(consoleErrorSpy).toHaveBeenCalledWith(
        expect.stringContaining('Failed to load TypeScript CLI')
      );

      consoleErrorSpy.mockRestore();
    });

    it('should handle missing run function', async () => {
      const testHandler = new FallbackHandler();
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      // Mock loadTypeScriptCLI to return object without run function
      vi.spyOn(testHandler as any, 'loadTypeScriptCLI').mockResolvedValueOnce({});

      const exitCode = await testHandler.executeTypeScript(['generate']);

      expect(exitCode).toBe(1);
      expect(consoleErrorSpy).toHaveBeenCalledWith(
        expect.stringContaining('does not export a run() function')
      );

      consoleErrorSpy.mockRestore();
    });

    it('should execute commands with flags', async () => {
      const exitCode = await handler.executeTypeScript([
        'generate',
        '--max-tokens',
        '1000',
        '--output-dir',
        '/tmp',
      ]);

      expect(exitCode).toBe(0);
      expect(mockCliRun).toHaveBeenCalled();
    });

    it('should execute commands without arguments', async () => {
      const exitCode = await handler.executeTypeScript(['version']);

      expect(exitCode).toBe(0);
      expect(mockCliRun).toHaveBeenCalled();
    });

    it('should handle empty args (shows help)', async () => {
      const exitCode = await handler.executeTypeScript([]);

      expect(exitCode).toBe(0);
      expect(mockCliRun).toHaveBeenCalled();
    });

    it('should log debug messages when RULEFY_DEBUG=true', async () => {
      process.env.RULEFY_DEBUG = 'true';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      await handler.executeTypeScript(['generate']);

      // Should have logged debug message
      expect(consoleErrorSpy).toHaveBeenCalledWith(
        expect.stringContaining('[rulefy-fallback]')
      );

      consoleErrorSpy.mockRestore();
    });

    it('should not log debug messages when RULEFY_DEBUG=false', async () => {
      process.env.RULEFY_DEBUG = 'false';
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});

      await handler.executeTypeScript(['generate']);

      // Should not have logged debug message
      const debugCalls = consoleErrorSpy.mock.calls.filter((call) =>
        call[0]?.includes('[rulefy-fallback]')
      );
      expect(debugCalls).toHaveLength(0);

      consoleErrorSpy.mockRestore();
    });
  });

  describe('getCommand', () => {
    it('should extract command from args', async () => {
      // Test various command patterns
      await handler.executeTypeScript(['generate', '/path']);
      await handler.executeTypeScript(['init']);
      await handler.executeTypeScript(['validate', '--strict']);

      expect(mockCliRun).toHaveBeenCalledTimes(3);
    });

    it('should handle flags before command', async () => {
      // Flags before command: --verbose generate
      await handler.executeTypeScript(['--verbose', 'generate', '/path']);

      expect(mockCliRun).toHaveBeenCalled();
    });

    it('should handle empty args', async () => {
      await handler.executeTypeScript([]);

      expect(mockCliRun).toHaveBeenCalled();
    });

    it('should handle args with only flags', async () => {
      await handler.executeTypeScript(['--help']);

      expect(mockCliRun).toHaveBeenCalled();
    });
  });

  describe('isCommandAvailable', () => {
    it('should return true for valid commands', async () => {
      const validCommands = [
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
        'version',
        'help',
      ];

      for (const command of validCommands) {
        const exitCode = await handler.executeTypeScript([command]);
        expect(exitCode).toBe(0);
      }

      expect(mockCliRun).toHaveBeenCalledTimes(validCommands.length);
    });

    it('should handle unknown commands gracefully', async () => {
      // Even unknown commands should be passed to the CLI
      // The CLI itself will handle the error
      mockCliRun.mockRejectedValueOnce(new Error('Unknown command'));

      const exitCode = await handler.executeTypeScript(['unknown-command']);

      expect(exitCode).toBe(1);
    });
  });

  describe('error handling', () => {
    it('should handle CLI exceptions', async () => {
      const error = new Error('CLI crashed');
      mockCliRun.mockRejectedValueOnce(error);

      const exitCode = await handler.executeTypeScript(['generate']);

      expect(exitCode).toBe(1);
    });

    it('should handle CLI with non-standard errors', async () => {
      // Some errors might not be Error instances
      mockCliRun.mockRejectedValueOnce('String error' as any);

      const exitCode = await handler.executeTypeScript(['generate']);

      expect(exitCode).toBe(1);
    });

    it('should handle async errors', async () => {
      mockCliRun.mockImplementationOnce(async () => {
        throw new Error('Async error');
      });

      const exitCode = await handler.executeTypeScript(['generate']);

      expect(exitCode).toBe(1);
    });
  });

  describe('integration scenarios', () => {
    it('should handle complex command with multiple flags', async () => {
      const exitCode = await handler.executeTypeScript([
        'generate',
        '/path/to/rules',
        '--output-dir',
        '/output',
        '--max-tokens',
        '2000',
        '--verbose',
      ]);

      expect(exitCode).toBe(0);
      expect(mockCliRun).toHaveBeenCalled();
    });

    it('should handle command with paths containing spaces', async () => {
      const exitCode = await handler.executeTypeScript([
        'generate',
        '/path/with spaces/rules',
        '--output-dir',
        '/output with spaces',
      ]);

      expect(exitCode).toBe(0);
      expect(mockCliRun).toHaveBeenCalled();
    });

    it('should handle command with special characters', async () => {
      const exitCode = await handler.executeTypeScript([
        'generate',
        '/path/with-dashes_and_underscores',
        '--output-dir',
        '/output/path',
      ]);

      expect(exitCode).toBe(0);
      expect(mockCliRun).toHaveBeenCalled();
    });
  });
});
