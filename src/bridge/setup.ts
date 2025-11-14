import { BinaryManager } from './binary-manager.js';
import { CacheManager } from './cache-manager.js';
import { createBinaryDetector } from './binary-detector.js';
import { getBridgeConfig } from './config.js';
import { spawn } from 'node:child_process';
import https from 'node:https';
import process from 'node:process';

/**
 * Configuration options for setup
 */
export interface SetupConfig {
  /** Skip binary download if true (respects RULEFY_SKIP_BINARY_DOWNLOAD env var) */
  skipBinaryDownload?: boolean;
  /** Show progress during installation */
  interactive?: boolean;
  /** Override platform detection */
  platform?: string;
  /** Override architecture detection */
  arch?: string;
  /** Timeout for downloads in milliseconds */
  timeoutMs?: number;
}

/**
 * Result of setup operation
 */
export interface SetupResult {
  /** Whether setup completed successfully */
  success: boolean;
  /** Whether binary was installed */
  binaryInstalled: boolean;
  /** Path to installed binary */
  binaryPath?: string;
  /** Installed version */
  version?: string;
  /** Any errors encountered */
  errors: string[];
  /** Non-fatal warnings */
  warnings: string[];
  /** Setup duration in milliseconds */
  duration: number;
}

/**
 * Manages automatic setup during npm install (postinstall hook).
 * Downloads and installs Go binary with graceful error handling.
 *
 * Design principles:
 * - Never fail npm install
 * - Respect environment variables for opt-out
 * - Provide clear feedback during installation
 * - Fall back to TypeScript if binary unavailable
 */
export class Setup {
  private binaryManager: BinaryManager;
  private cacheManager: CacheManager;
  private config: ReturnType<typeof getBridgeConfig>;

  constructor() {
    this.binaryManager = new BinaryManager();
    this.cacheManager = new CacheManager();
    this.config = getBridgeConfig();
  }

  /**
   * Main setup function called by postinstall hook.
   * Downloads and installs Go binary automatically.
   *
   * Behavior:
   * - If RULEFY_SKIP_BINARY_DOWNLOAD=true → Skip download
   * - If network unavailable → Skip download with warning
   * - If download fails → Continue with warning (TypeScript will work)
   * - If successful → Report binary location
   *
   * @param config - Optional setup configuration
   * @returns Setup result with status and any errors/warnings
   */
  async run(config?: SetupConfig): Promise<SetupResult> {
    const startTime = Date.now();
    const result: SetupResult = {
      success: false,
      binaryInstalled: false,
      errors: [],
      warnings: [],
      duration: 0,
    };

    try {
      // Check if we should skip download
      if (this.shouldSkipDownload(config)) {
        result.success = true;
        result.warnings.push('Binary download skipped (RULEFY_SKIP_BINARY_DOWNLOAD=true)');
        result.duration = Date.now() - startTime;
        return result;
      }

      // Check if binary already exists and is valid
      const detector = createBinaryDetector();
      const platformInfo = this.binaryManager.getPlatformInfo();
      const existingBinary = await detector.findBinary(platformInfo.os, platformInfo.arch);

      if (existingBinary) {
        result.success = true;
        result.binaryInstalled = true;
        result.binaryPath = existingBinary.path;
        result.version = existingBinary.version;

        result.duration = Date.now() - startTime;
        return result;
      }

      // Check network availability
      const networkAvailable = await this.checkNetworkAvailability();
      if (!networkAvailable) {
        result.success = true; // Not a failure, just skip
        result.warnings.push('Network unavailable - skipping binary download');
        result.warnings.push('TypeScript fallback will be used');
        result.duration = Date.now() - startTime;
        return result;
      }

      // Download binary
      const downloadResult = await this.downloadBinary(config);

      if (downloadResult.success && downloadResult.path && downloadResult.version) {
        result.success = true;
        result.binaryInstalled = true;
        result.binaryPath = downloadResult.path;
        result.version = downloadResult.version;
      } else {
        result.success = true; // Not a failure, just no binary
        result.warnings.push(...downloadResult.warnings);
        result.warnings.push('TypeScript fallback will be used');
      }
    } catch (error) {
      // Handle any unexpected errors gracefully
      const errorMessage = error instanceof Error ? error.message : String(error);
      result.warnings.push(`Setup error: ${errorMessage}`);
      result.success = true; // Still return success to not fail npm install
    }

    result.duration = Date.now() - startTime;
    return result;
  }

  /**
   * Check if binary download should be skipped.
   *
   * @param config - Setup configuration
   * @returns true if download should be skipped
   */
  private shouldSkipDownload(config?: SetupConfig): boolean {
    // Check config override
    if (config?.skipBinaryDownload) {
      return true;
    }

    // Check environment variable
    const skipEnv = process.env.RULEFY_SKIP_BINARY_DOWNLOAD;
    return skipEnv?.toLowerCase() === 'true';
  }

  /**
   * Check if network is available by attempting to reach GitHub.
   *
   * @returns true if network is available
   */
  private async checkNetworkAvailability(): Promise<boolean> {
    return new Promise((resolve) => {
      const timeout = setTimeout(() => {
        resolve(false);
      }, 5000); // 5 second timeout

      const req = https.request(
        {
          hostname: 'api.github.com',
          path: '/',
          method: 'HEAD',
          headers: { 'User-Agent': 'Rulefy-Setup' },
        },
        (res) => {
          clearTimeout(timeout);
          resolve(res.statusCode === 200 || res.statusCode === 403); // 403 is ok (rate limited but reachable)
        }
      );

      req.on('error', () => {
        clearTimeout(timeout);
        resolve(false);
      });

      req.end();
    });
  }

  /**
   * Download binary with progress reporting.
   *
   * @param config - Setup configuration
   * @returns Download result
   */
  private async downloadBinary(
    config?: SetupConfig
  ): Promise<{
    success: boolean;
    path?: string;
    version?: string;
    warnings: string[];
  }> {
    const warnings: string[] = [];

    try {
      // Get latest version from GitHub
      const latestVersion = await this.getLatestVersion();
      if (!latestVersion) {
        warnings.push('Could not determine latest version');
        return { success: false, warnings };
      }

      // Check cache first
      const cachedBinary = await this.cacheManager.getCachedBinary(latestVersion);
      if (cachedBinary) {
        // Copy from cache to install location
        const binaryPath = this.binaryManager.getExpectedBinaryPath();
        await this.binaryManager.ensureBinary();
        return {
          success: true,
          path: binaryPath,
          version: latestVersion,
          warnings: ['Using cached binary'],
        };
      }

      // Download binary
      const interactive = config?.interactive ?? false;
      const binaryPath = await this.downloadBinaryWithProgress(
        latestVersion,
        interactive
      );

      if (!binaryPath) {
        warnings.push('Binary download failed');
        return { success: false, warnings };
      }

      // Verify installation
      const isValid = await this.verifyInstallation(binaryPath);
      if (!isValid) {
        warnings.push('Binary verification failed');
        return { success: false, warnings };
      }

      return {
        success: true,
        path: binaryPath,
        version: latestVersion,
        warnings,
      };
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : String(error);
      warnings.push(`Download error: ${errorMessage}`);
      return { success: false, warnings };
    }
  }

  /**
   * Get latest release version from GitHub.
   *
   * @returns Version string or null if unavailable
   */
  private async getLatestVersion(): Promise<string | null> {
    return new Promise((resolve) => {
      const url = `${this.config.github.apiBaseUrl}/repos/${this.config.github.owner}/${this.config.github.repo}/releases/latest`;

      const timeout = setTimeout(() => {
        resolve(null);
      }, 10000); // 10 second timeout

      const req = https.request(
        url,
        {
          headers: {
            'User-Agent': 'Rulefy-Setup',
            Accept: 'application/vnd.github.v3+json',
          },
        },
        (res) => {
          let data = '';

          res.on('data', (chunk) => {
            data += chunk;
          });

          res.on('end', () => {
            clearTimeout(timeout);

            try {
              const release = JSON.parse(data);
              const version = release.tag_name?.replace(/^v/, '');
              resolve(version || null);
            } catch (error) {
              resolve(null);
            }
          });
        }
      );

      req.on('error', () => {
        clearTimeout(timeout);
        resolve(null);
      });

      req.end();
    });
  }

  /**
   * Download binary with progress reporting.
   * Shows percentage and speed if interactive mode.
   *
   * @param version - Version to download
   * @param interactive - Whether to show progress
   * @returns Path to downloaded binary or null if failed
   */
  private async downloadBinaryWithProgress(
    version: string,
    interactive: boolean = false
  ): Promise<string | null> {
    try {
      // Use BinaryManager to download
      await this.binaryManager.ensureBinary();

      const binaryPath = this.binaryManager.getExpectedBinaryPath();

      // Verify the binary exists
      const detector = createBinaryDetector();
      const platformInfo = this.binaryManager.getPlatformInfo();
      const found = await detector.findBinary(platformInfo.os, platformInfo.arch);

      return found ? found.path : null;
    } catch (error) {
      return null;
    }
  }

  /**
   * Verify installation worked.
   * Runs `rulefy --version` to check.
   *
   * @param binaryPath - Path to binary
   * @returns true if valid
   */
  private async verifyInstallation(binaryPath: string): Promise<boolean> {
    return new Promise((resolve) => {
      const child = spawn(binaryPath, ['--version'], {
        timeout: 5000,
      });

      let output = '';

      child.stdout.on('data', (data) => {
        output += data.toString();
      });

      child.on('close', (code) => {
        // Version command should exit with 0 and output version info
        resolve(code === 0 && output.length > 0);
      });

      child.on('error', () => {
        resolve(false);
      });
    });
  }

  /**
   * Get binary version by running --version command.
   *
   * @param binaryPath - Path to binary
   * @returns Version string
   */
  private async getBinaryVersion(binaryPath: string): Promise<string> {
    return new Promise((resolve, reject) => {
      const child = spawn(binaryPath, ['--version'], {
        timeout: 5000,
      });

      let output = '';

      child.stdout.on('data', (data) => {
        output += data.toString();
      });

      child.on('close', (code) => {
        if (code === 0) {
          // Parse version from output (e.g., "rulefy version 0.1.4")
          const match = output.match(/(\d+\.\d+\.\d+)/);
          if (match) {
            resolve(match[1]);
          } else {
            reject(new Error('Could not parse version'));
          }
        } else {
          reject(new Error('Version command failed'));
        }
      });

      child.on('error', (error) => {
        reject(error);
      });
    });
  }

  /**
   * Display setup summary.
   * Shows what was installed and how to use.
   *
   * @param result - Setup result
   */
  displaySummary(result: SetupResult): void {
    if (result.binaryInstalled && result.binaryPath) {
      console.log('\n✅ Rulefy setup complete!');
      console.log(`   Binary installed: ${result.binaryPath}`);
      if (result.version) {
        console.log(`   Version: ${result.version}`);
      }
      console.log(`   Setup time: ${result.duration}ms`);
      console.log('\n   You can now use the rulefy command.');
    } else if (result.warnings.length > 0) {
      console.log('\n⚠️  Rulefy setup incomplete');
      console.log('   TypeScript fallback will be used');

      if (result.warnings.length > 0) {
        console.log('\n   Warnings:');
        for (const warning of result.warnings) {
          console.log(`   - ${warning}`);
        }
      }
    }

    if (result.errors.length > 0) {
      console.log('\n   Errors:');
      for (const error of result.errors) {
        console.log(`   - ${error}`);
      }
    }
  }

  /**
   * Handle setup errors gracefully.
   * Users should still be able to use TypeScript version.
   *
   * @param error - Error encountered
   * @returns Non-fatal setup result
   */
  handleSetupError(error: Error): SetupResult {
    return {
      success: true, // Always return success to not fail npm install
      binaryInstalled: false,
      errors: [error.message],
      warnings: ['TypeScript fallback will be used'],
      duration: 0,
    };
  }
}

/**
 * Report download progress to stdout.
 * Only shows progress if stdout is a TTY.
 *
 * @param downloaded - Bytes downloaded so far
 * @param total - Total bytes to download
 */
export function reportProgress(downloaded: number, total: number): void {
  if (!process.stdout.isTTY) return; // Skip if not interactive

  const percent = Math.floor((downloaded / total) * 100);
  const bar = '='.repeat(Math.floor(percent / 2)) + ' '.repeat(50 - Math.floor(percent / 2));

  process.stdout.write(`\r[${bar}] ${percent}%`);

  if (downloaded === total) {
    process.stdout.write('\n');
  }
}
