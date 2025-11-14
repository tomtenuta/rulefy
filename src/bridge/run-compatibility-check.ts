#!/usr/bin/env node
/**
 * Standalone script to run compatibility checks for Go binary.
 *
 * Usage:
 *   node lib/bridge/run-compatibility-check.js [binary-path]
 *   npm run build && node lib/bridge/run-compatibility-check.js ./rulefy
 *
 * If no binary path is provided, defaults to './rulefy' in current directory.
 */

import { CompatibilityChecker } from './compatibility-check.js';
import { promises as fs } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import process from 'node:process';
import pc from 'picocolors';

interface RunOptions {
  binaryPath: string;
  verbose: boolean;
  jsonOutput: boolean;
}

/**
 * Parse command line arguments.
 */
function parseArgs(): RunOptions {
  const args = process.argv.slice(2);

  let binaryPath = './rulefy';
  let verbose = false;
  let jsonOutput = false;

  for (let i = 0; i < args.length; i++) {
    const arg = args[i];

    if (arg === '--verbose' || arg === '-v') {
      verbose = true;
    } else if (arg === '--json') {
      jsonOutput = true;
    } else if (arg === '--help' || arg === '-h') {
      printHelp();
      process.exit(0);
    } else if (!arg.startsWith('--')) {
      binaryPath = arg;
    }
  }

  return { binaryPath, verbose, jsonOutput };
}

/**
 * Print help message.
 */
function printHelp(): void {
  console.log(`
${pc.bold('Rulefy Compatibility Checker')}

${pc.dim('Usage:')}
  node lib/bridge/run-compatibility-check.js [options] [binary-path]

${pc.dim('Arguments:')}
  binary-path    Path to Go binary to test (default: ./rulefy)

${pc.dim('Options:')}
  -v, --verbose  Show detailed check information
  --json         Output results as JSON
  -h, --help     Show this help message

${pc.dim('Examples:')}
  ${pc.cyan('# Test binary in current directory')}
  node lib/bridge/run-compatibility-check.js

  ${pc.cyan('# Test binary at specific path')}
  node lib/bridge/run-compatibility-check.js /usr/local/bin/rulefy

  ${pc.cyan('# Verbose output')}
  node lib/bridge/run-compatibility-check.js --verbose ./rulefy

  ${pc.cyan('# JSON output for CI/CD')}
  node lib/bridge/run-compatibility-check.js --json ./rulefy
`);
}

/**
 * Format check status symbol.
 */
function getCheckSymbol(passed: boolean): string {
  return passed ? pc.green('✓') : pc.red('✗');
}

/**
 * Print results in human-readable format.
 */
function printHumanResults(
  binaryPath: string,
  result: any,
  verbose: boolean
): void {
  console.log();
  console.log(pc.bold('Rulefy Compatibility Check'));
  console.log(pc.dim('━'.repeat(60)));
  console.log();

  // Binary info
  console.log(pc.bold('Binary:'), binaryPath);
  console.log(pc.bold('Version:'), result.version);
  console.log();

  // Check results
  console.log(pc.bold('Checks:'));
  for (const check of result.checks) {
    const symbol = getCheckSymbol(check.passed);
    console.log(`  ${symbol} ${check.name}`);

    if (verbose && check.details) {
      console.log(pc.dim(`    ${check.details}`));
    } else if (!check.passed && check.details) {
      console.log(pc.red(`    ${check.details}`));
    }
  }

  // Errors
  if (result.errors.length > 0) {
    console.log();
    console.log(pc.bold(pc.red('Errors:')));
    for (const error of result.errors) {
      console.log(pc.red(`  • ${error}`));
    }
  }

  // Summary
  console.log();
  console.log(pc.dim('━'.repeat(60)));

  if (result.compatible) {
    console.log(pc.green(pc.bold('✓ COMPATIBLE')));
    console.log(pc.green('Go binary is compatible with TypeScript implementation'));
  } else {
    console.log(pc.red(pc.bold('✗ INCOMPATIBLE')));
    console.log(pc.red('Go binary has compatibility issues'));
  }

  console.log();
}

/**
 * Print results in JSON format.
 */
function printJsonResults(binaryPath: string, result: any): void {
  const output = {
    binaryPath,
    ...result,
    timestamp: new Date().toISOString(),
  };

  console.log(JSON.stringify(output, null, 2));
}

/**
 * Main execution function.
 */
async function main(): Promise<void> {
  const options = parseArgs();
  const { binaryPath, verbose, jsonOutput } = options;

  // Resolve binary path
  const resolvedBinaryPath = path.resolve(binaryPath);

  if (!jsonOutput) {
    console.log(pc.dim(`Running compatibility checks for: ${resolvedBinaryPath}`));
  }

  // Create temp directory
  const tempDir = await fs.mkdtemp(
    path.join(os.tmpdir(), 'rulefy-compat-')
  );

  try {
    // Run checks
    const checker = new CompatibilityChecker();
    const result = await checker.runCompatibilityCheck(
      resolvedBinaryPath,
      tempDir
    );

    // Print results
    if (jsonOutput) {
      printJsonResults(resolvedBinaryPath, result);
    } else {
      printHumanResults(resolvedBinaryPath, result, verbose);
    }

    // Exit with appropriate code
    process.exit(result.compatible ? 0 : 1);
  } catch (error) {
    if (jsonOutput) {
      console.error(
        JSON.stringify({
          error: error instanceof Error ? error.message : 'Unknown error',
          timestamp: new Date().toISOString(),
        })
      );
    } else {
      console.error();
      console.error(pc.red(pc.bold('Error:')), error instanceof Error ? error.message : 'Unknown error');
      console.error();
    }
    process.exit(1);
  } finally {
    // Cleanup temp directory
    try {
      await fs.rm(tempDir, { recursive: true, force: true });
    } catch {
      // Ignore cleanup errors
    }
  }
}

// Run if executed directly
if (import.meta.url === `file://${process.argv[1]}`) {
  main().catch((err) => {
    console.error('Fatal error:', err);
    process.exit(1);
  });
}

export { main };
