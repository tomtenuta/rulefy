#!/usr/bin/env node

/**
 * CLI tool for checking migration status
 * Usage: rulefy migration-status [--diagnostics] [--json]
 *
 * Shows current implementation status and provides recommendations
 * for optimal setup.
 */

import { MigrationHelper } from './migration-helper.js';
import process from 'node:process';

/**
 * Parse command line arguments
 */
function parseArgs(): {
  showDiagnostics: boolean;
  jsonOutput: boolean;
  help: boolean;
} {
  const args = process.argv.slice(2);

  return {
    showDiagnostics: args.includes('--diagnostics') || args.includes('-d'),
    jsonOutput: args.includes('--json') || args.includes('-j'),
    help: args.includes('--help') || args.includes('-h'),
  };
}

/**
 * Display help message
 */
function showHelp(): void {
  console.log(`
Rulefy Migration Status

Usage:
  rulefy migration-status [options]

Options:
  --diagnostics, -d    Show detailed diagnostic information
  --json, -j          Output in JSON format
  --help, -h          Show this help message

Examples:
  rulefy migration-status              # Show basic status
  rulefy migration-status -d           # Show with diagnostics
  rulefy migration-status --json       # JSON output for scripts

Environment Variables:
  RULEFY_USE_GO                  Enable/disable Go binary (true/false)
  RULEFY_BINARY_PATH             Path to custom binary location
  RULEFY_SKIP_BINARY_DOWNLOAD    Skip automatic binary download
  RULEFY_DEBUG                   Enable debug logging
`);
}

/**
 * Format bytes to human-readable size
 */
function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B';

  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));

  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(2))} ${sizes[i]}`;
}

/**
 * Format duration in milliseconds
 */
function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms}ms`;
  if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`;
  return `${(ms / 60000).toFixed(1)}m`;
}

/**
 * Display diagnostic report
 */
function displayDiagnostics(report: any): void {
  console.log('\n🔍 Diagnostic Information\n');
  console.log('='.repeat(60));

  console.log('\nSystem:');
  console.log(`  Platform: ${report.platform}`);
  console.log(`  Architecture: ${report.arch}`);
  console.log(`  Node.js: ${report.nodeVersion}`);
  console.log(`  npm: ${report.npmVersion}`);
  console.log(`  Timestamp: ${report.timestamp}`);

  console.log('\nBinary:');
  console.log(`  Path: ${report.binaryPath || 'Not found'}`);
  console.log(`  Exists: ${report.binaryExists ? 'Yes' : 'No'}`);
  console.log(`  Executable: ${report.binaryExecutable ? 'Yes' : 'No'}`);
  console.log(`  Version: ${report.binaryVersion || 'Unknown'}`);

  console.log('\nNetwork:');
  console.log(`  Available: ${report.networkAvailable ? 'Yes' : 'No'}`);
  console.log(`  GitHub Reachable: ${report.canReachGitHub ? 'Yes' : 'No'}`);

  console.log('\nEnvironment Variables:');
  const envVars = report.environment;
  const hasEnvVars = Object.values(envVars).some((v) => v !== undefined);

  if (hasEnvVars) {
    for (const [key, value] of Object.entries(envVars)) {
      if (value !== undefined) {
        console.log(`  ${key}: ${value}`);
      }
    }
  } else {
    console.log('  (none set)');
  }

  if (report.lastCompatibilityCheck) {
    console.log('\nCompatibility:');
    console.log(`  Last Check: ${report.lastCompatibilityCheck}`);
    console.log(`  Result: ${report.compatibilityResult || 'Unknown'}`);
  }

  if (report.issues.length > 0) {
    console.log('\n⚠️  Issues Detected:');
    for (const issue of report.issues) {
      console.log(`  - ${issue}`);
    }
  }

  if (report.fixes.length > 0) {
    console.log('\n💡 Suggested Fixes:');
    for (const fix of report.fixes) {
      console.log(`  • ${fix}`);
    }
  }

  console.log('\n' + '='.repeat(60));
}

/**
 * Main function
 */
async function main() {
  const args = parseArgs();

  // Show help if requested
  if (args.help) {
    showHelp();
    return;
  }

  try {
    const helper = new MigrationHelper();

    // Get status
    const status = await helper.getStatus();

    // JSON output
    if (args.jsonOutput) {
      if (args.showDiagnostics) {
        const diagnostics = await helper.runDiagnostics();
        console.log(
          JSON.stringify(
            {
              status,
              diagnostics,
            },
            null,
            2
          )
        );
      } else {
        console.log(JSON.stringify(status, null, 2));
      }
      return;
    }

    // Human-readable output
    console.log('\n📊 Rulefy Migration Status\n');
    console.log('='.repeat(60));
    console.log('\n' + helper.formatStatus(status));
    console.log('\n' + '='.repeat(60));

    // Show recommendations
    if (status.recommendations.length > 0) {
      console.log('\n💡 Recommendations:\n');
      for (const rec of status.recommendations) {
        console.log(`   • ${rec}`);
      }
    }

    // Show diagnostics if requested
    if (args.showDiagnostics) {
      const report = await helper.runDiagnostics();
      displayDiagnostics(report);
    }

    // Show usage tip
    console.log('\nTip: Run with --diagnostics for detailed information');
    console.log('     Run with --json for machine-readable output\n');
  } catch (error) {
    console.error('Error:', error instanceof Error ? error.message : String(error));
    process.exit(1);
  }
}

// Run CLI
main().catch((err) => {
  console.error('Fatal error:', err.message);
  process.exit(1);
});
