#!/usr/bin/env node

/**
 * npm postinstall hook
 * Automatically downloads Go binary after `npm install`
 *
 * This script runs after npm install completes and attempts to download
 * the Go binary for improved performance. If download fails, installation
 * continues normally and TypeScript fallback will be used.
 *
 * Environment variables:
 * - RULEFY_SKIP_BINARY_DOWNLOAD=true: Skip binary download entirely
 * - RULEFY_USE_GO=false: Disable Go binary usage
 * - RULEFY_BINARY_PATH=/path: Use specific binary location
 */

import { Setup } from '../lib/bridge/setup.js';

/**
 * Main postinstall function
 */
async function main() {
  // Check if we should skip
  if (process.env.RULEFY_SKIP_BINARY_DOWNLOAD === 'true') {
    console.log('Skipping binary download (RULEFY_SKIP_BINARY_DOWNLOAD=true)');
    return;
  }

  console.log('Setting up Rulefy...');

  try {
    const setup = new Setup();
    const result = await setup.run({ interactive: true });

    if (!result.success) {
      console.warn('\n⚠️  Setup incomplete');

      if (result.warnings.length > 0) {
        for (const warning of result.warnings) {
          console.warn(`   ${warning}`);
        }
      }

      if (result.errors.length > 0) {
        console.error('\n   Errors:');
        for (const error of result.errors) {
          console.error(`   - ${error}`);
        }
      }

      console.log('\n   TypeScript fallback will be used.');
    } else {
      if (result.binaryInstalled && result.binaryPath) {
        console.log('\n✅ Setup complete!');
        console.log(`   Binary installed: ${result.binaryPath}`);
        if (result.version) {
          console.log(`   Version: ${result.version}`);
        }
        console.log('\n   You can now use the rulefy command.');
      } else if (result.warnings.length > 0) {
        console.log('\n⚠️  Setup incomplete');
        for (const warning of result.warnings) {
          console.warn(`   ${warning}`);
        }
        console.log('\n   TypeScript fallback will be used.');
      } else {
        console.log('\n✅ Setup complete!');
      }
    }
  } catch (error) {
    // Handle unexpected errors gracefully
    console.warn('\n⚠️  Setup encountered an error:', error.message);
    console.log('   TypeScript fallback will be used.');
    // Don't exit with error - let install continue
  }
}

// Run postinstall
main().catch((err) => {
  console.error('Setup failed:', err.message);
  // Don't exit with error - let install continue
  // User can still use TypeScript fallback
});
