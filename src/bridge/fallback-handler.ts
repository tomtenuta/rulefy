/**
 * Handles fallback to the TypeScript CLI implementation when the Go binary
 * is unavailable or disabled.
 *
 * This module acts as a wrapper around the original TypeScript CLI (src/index.ts),
 * providing a clean interface for the bridge to execute TypeScript code.
 */

/**
 * List of commands supported by the TypeScript CLI.
 * This matches the commands defined in src/index.ts.
 */
const SUPPORTED_COMMANDS = [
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

/**
 * Handles execution of the TypeScript CLI implementation.
 *
 * This class provides a clean abstraction for running the original
 * TypeScript CLI when the Go binary is unavailable. It:
 * 1. Dynamically imports the TypeScript CLI
 * 2. Sets up process.argv correctly
 * 3. Executes the CLI
 * 4. Handles errors and returns appropriate exit codes
 */
export class FallbackHandler {
  /**
   * Execute TypeScript CLI implementation.
   *
   * This method loads and runs the original src/index.ts CLI logic.
   * It manipulates process.argv to simulate command-line invocation,
   * then restores the original argv afterwards.
   *
   * The TypeScript CLI uses Commander.js which reads from process.argv,
   * so we need to set it up correctly before execution.
   *
   * @param args - Command line arguments (without node and script name)
   * @returns Exit code (0 = success, non-zero = error)
   */
  async executeTypeScript(args: string[]): Promise<number> {
    this.debugLog('Falling back to TypeScript CLI implementation');

    try {
      // Load the TypeScript CLI module
      const cli = await this.loadTypeScriptCLI();

      if (!cli || typeof cli.run !== 'function') {
        throw new Error(
          'TypeScript CLI module does not export a run() function. ' +
            'The bridge expects src/index.ts to export: async function run(): Promise<void>'
        );
      }

      // Save original argv
      const originalArgv = process.argv;

      try {
        // Set up argv for Commander.js
        // Format: ['node', 'rulefy', ...args]
        process.argv = ['node', 'rulefy', ...args];

        this.debugLog(`Executing TypeScript CLI with args: ${args.join(' ')}`);

        // Execute the CLI
        // The CLI should handle its own error reporting
        await cli.run();

        // Success
        return 0;
      } catch (error) {
        // The CLI threw an error
        const err = error as Error;

        // Check if this is a Commander.js exit (they throw objects with exitCode)
        if (typeof err === 'object' && 'exitCode' in err) {
          const exitCode = (err as any).exitCode;
          if (typeof exitCode === 'number') {
            return exitCode;
          }
        }

        // Regular error - CLI should have already logged it
        // Just return error exit code
        this.debugLog(`TypeScript CLI error: ${err.message}`);
        return 1;
      } finally {
        // Restore original argv
        process.argv = originalArgv;
      }
    } catch (error) {
      const err = error as Error;
      console.error(`[rulefy] Failed to load TypeScript CLI: ${err.message}`);
      return 1;
    }
  }

  /**
   * Import the TypeScript CLI dynamically.
   *
   * Uses dynamic import() to load the CLI module. This avoids
   * bundling issues and allows the bridge to work even if the
   * TypeScript CLI is not yet compiled.
   *
   * NOTE: This is a protected method (not truly private) to allow
   * testing with mocks. In production, this should be treated as private.
   *
   * @returns The CLI module with a run() function
   */
  protected async loadTypeScriptCLI(): Promise<{ run: () => Promise<void> }> {
    try {
      // Dynamic import of the TypeScript CLI
      // Path is relative to the compiled output (dist/bridge/)
      const cli = await import('../index.js');

      return cli;
    } catch (error) {
      const err = error as Error;

      // Check if this is a module not found error
      if (err.message.includes('Cannot find module')) {
        throw new Error(
          'TypeScript CLI not found. Please ensure the project is built: npm run build'
        );
      }

      // Re-throw other errors
      throw err;
    }
  }

  /**
   * Parse command from args.
   *
   * Extracts the command name from the argument list by finding
   * the first non-flag argument.
   *
   * Examples:
   * - ["generate", "/path"] → "generate"
   * - ["--help", "init"] → "init"
   * - ["--version"] → "" (no command)
   * - [] → "" (no command)
   *
   * @param args - Command line arguments
   * @returns Command name or empty string
   */
  private getCommand(args: string[]): string {
    for (const arg of args) {
      if (!arg.startsWith('-')) {
        return arg;
      }
    }
    return '';
  }

  /**
   * Check if TypeScript implementation supports this command.
   *
   * Validates that the command is in the list of known commands
   * supported by the TypeScript CLI.
   *
   * @param command - Command name to check
   * @returns True if command is supported
   */
  private isCommandAvailable(command: string): boolean {
    // Empty command is valid (shows help)
    if (command === '') {
      return true;
    }

    return SUPPORTED_COMMANDS.includes(command);
  }

  /**
   * Log debug message if RULEFY_DEBUG=true.
   *
   * @param message - Message to log
   */
  private debugLog(message: string): void {
    if (process.env.RULEFY_DEBUG === 'true') {
      console.error(`[rulefy-fallback] ${message}`);
    }
  }
}

/**
 * Create a new FallbackHandler instance.
 *
 * @returns New FallbackHandler instance
 */
export function createFallbackHandler(): FallbackHandler {
  return new FallbackHandler();
}
