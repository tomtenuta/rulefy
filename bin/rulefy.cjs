#!/usr/bin/env node

/**
 * rulefy CLI entry point
 *
 * This is the main entry point for the rulefy npm package.
 * It uses the CliBridge to:
 * 1. Attempt to use the Go binary for better performance
 * 2. Fall back to TypeScript implementation if Go binary unavailable
 *
 * The bridge handles all detection, validation, and fallback logic.
 * See src/bridge/cli-bridge.ts for implementation details.
 */

// Use dynamic import for ESM modules
(async () => {
  try {
    const { CliBridge } = await import('../lib/bridge/cli-bridge.js');

    // Create bridge instance
    const bridge = new CliBridge();

    // Execute with command line arguments
    const args = process.argv.slice(2);
    const exitCode = await bridge.execute(args);

    // Exit with the returned code
    process.exit(exitCode);
  } catch (error) {
    console.error('Fatal error starting rulefy:', error.message);
    if (process.env.RULEFY_DEBUG === 'true') {
      console.error(error.stack);
    }
    process.exit(1);
  }
})();
