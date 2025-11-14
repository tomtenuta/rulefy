import { createBinaryDetector } from './binary-detector.js';
import { BinaryManager } from './binary-manager.js';
import { getBridgeConfig } from './config.js';
import { spawn } from 'node:child_process';
import { access, readFile } from 'node:fs/promises';
import { constants } from 'node:fs';
import https from 'node:https';
import process from 'node:process';
import { homedir } from 'node:os';
import path from 'node:path';

/**
 * Migration status information
 */
export interface MigrationStatus {
  /** Currently using Go binary implementation */
  usingGoBinary: boolean;
  /** Go binary is available on system */
  binaryAvailable: boolean;
  /** Installed binary version */
  binaryVersion?: string;
  /** Latest available version from GitHub */
  latestVersion?: string;
  /** Whether an update is available */
  needsUpdate: boolean;
  /** Current TypeScript package version */
  typeScriptVersion: string;
  /** Compatibility status between TS and Go versions */
  compatibilityStatus: 'compatible' | 'incompatible' | 'unknown';
  /** Recommendations for user */
  recommendations: string[];
}

/**
 * Diagnostic report for troubleshooting
 */
export interface DiagnosticReport {
  /** Timestamp of diagnostic run */
  timestamp: string;
  /** Operating system */
  platform: string;
  /** CPU architecture */
  arch: string;
  /** Node.js version */
  nodeVersion: string;
  /** npm version */
  npmVersion: string;

  // Binary checks
  /** Path to binary if found */
  binaryPath?: string;
  /** Whether binary file exists */
  binaryExists: boolean;
  /** Whether binary is executable */
  binaryExecutable: boolean;
  /** Binary version if available */
  binaryVersion?: string;

  // Network checks
  /** Whether network is available */
  networkAvailable: boolean;
  /** Whether GitHub can be reached */
  canReachGitHub: boolean;

  // Environment
  /** Relevant environment variables */
  environment: {
    RULEFY_USE_GO?: string;
    RULEFY_BINARY_PATH?: string;
    RULEFY_DEBUG?: string;
    NODE_ENV?: string;
    RULEFY_SKIP_BINARY_DOWNLOAD?: string;
  };

  // Compatibility
  /** Last compatibility check timestamp */
  lastCompatibilityCheck?: string;
  /** Result of last compatibility check */
  compatibilityResult?: string;

  // Issues and recommendations
  /** Problems detected */
  issues: string[];
  /** Suggested fixes */
  fixes: string[];
}

/**
 * Helps users understand migration status and provides diagnostic information.
 * Shows which implementation is being used and provides troubleshooting guidance.
 */
export class MigrationHelper {
  private binaryManager: BinaryManager;
  private config: ReturnType<typeof getBridgeConfig>;

  constructor() {
    this.binaryManager = new BinaryManager();
    this.config = getBridgeConfig();
  }

  /**
   * Get current migration status.
   * Shows what implementation is being used and why.
   *
   * @returns Complete migration status
   */
  async getStatus(): Promise<MigrationStatus> {
    const detector = createBinaryDetector();
    const platformInfo = this.binaryManager.getPlatformInfo();

    // Check if binary is available
    const binaryLocation = await detector.findBinary(platformInfo.os, platformInfo.arch);
    const binaryAvailable = binaryLocation !== null;

    // Get binary version if available
    let binaryVersion: string | undefined;
    if (binaryLocation) {
      binaryVersion = binaryLocation.version;
    }

    // Get latest version from GitHub
    const latestVersion = await this.getLatestVersion();

    // Determine if update is needed
    const needsUpdate = this.shouldUpdate(binaryVersion, latestVersion);

    // Check if currently using Go binary
    const usingGoBinary = this.isUsingGoBinary(binaryAvailable);

    // Get TypeScript version
    const typeScriptVersion = this.config.version.currentTypeScriptVersion;

    // Check compatibility
    const compatibilityStatus = await this.checkCompatibility(
      typeScriptVersion,
      binaryVersion
    );

    // Generate recommendations
    const recommendations = this.getRecommendations({
      usingGoBinary,
      binaryAvailable,
      binaryVersion,
      latestVersion,
      needsUpdate,
      typeScriptVersion,
      compatibilityStatus,
      recommendations: [], // Will be filled
    });

    return {
      usingGoBinary,
      binaryAvailable,
      binaryVersion,
      latestVersion,
      needsUpdate,
      typeScriptVersion,
      compatibilityStatus,
      recommendations,
    };
  }

  /**
   * Run diagnostics to help debug issues.
   * Checks binary, network, permissions, environment, etc.
   *
   * @returns Comprehensive diagnostic report
   */
  async runDiagnostics(): Promise<DiagnosticReport> {
    const detector = createBinaryDetector();
    const platformInfo = this.binaryManager.getPlatformInfo();
    const binaryLocation = await detector.findBinary(platformInfo.os, platformInfo.arch);

    // Binary checks
    const binaryExists = binaryLocation !== null;
    let binaryExecutable = false;
    let binaryVersion: string | undefined;
    let binaryPath: string | undefined;

    if (binaryLocation) {
      binaryPath = binaryLocation.path;
      binaryVersion = binaryLocation.version;
      binaryExecutable = binaryLocation.isUsable;
    }

    // Network checks
    const networkAvailable = await this.checkNetworkAvailability();
    const canReachGitHub = await this.checkGitHubReachability();

    // Environment variables
    const environment = {
      RULEFY_USE_GO: process.env.RULEFY_USE_GO,
      RULEFY_BINARY_PATH: process.env.RULEFY_BINARY_PATH,
      RULEFY_DEBUG: process.env.RULEFY_DEBUG,
      NODE_ENV: process.env.NODE_ENV,
      RULEFY_SKIP_BINARY_DOWNLOAD: process.env.RULEFY_SKIP_BINARY_DOWNLOAD,
    };

    // Get npm version
    const npmVersion = await this.getNpmVersion();

    // Compatibility info
    const compatibilityInfo = await this.getCompatibilityInfo();

    // Analyze issues
    const issues: string[] = [];
    const fixes: string[] = [];

    if (!binaryExists) {
      issues.push('Go binary not found');
      fixes.push('Run: npm install to download binary');
      fixes.push('Or manually download from: https://github.com/niklub/rulefy/releases');
    } else if (!binaryExecutable) {
      issues.push('Binary exists but is not executable');
      fixes.push(`Run: chmod +x ${binaryPath}`);
    }

    if (!networkAvailable) {
      issues.push('Network is not available');
      fixes.push('Check your internet connection');
      fixes.push('TypeScript fallback will be used');
    } else if (!canReachGitHub) {
      issues.push('Cannot reach GitHub');
      fixes.push('Check firewall or proxy settings');
      fixes.push('GitHub may be experiencing issues');
    }

    if (environment.RULEFY_USE_GO === 'false') {
      issues.push('Go binary is disabled via RULEFY_USE_GO=false');
      fixes.push('Remove or set RULEFY_USE_GO=true to enable Go binary');
    }

    if (environment.RULEFY_SKIP_BINARY_DOWNLOAD === 'true') {
      issues.push('Binary download is skipped via RULEFY_SKIP_BINARY_DOWNLOAD=true');
      fixes.push('Remove this variable to enable binary download');
    }

    return {
      timestamp: new Date().toISOString(),
      platform: process.platform,
      arch: process.arch,
      nodeVersion: process.version,
      npmVersion,
      binaryPath: binaryPath || undefined,
      binaryExists,
      binaryExecutable,
      binaryVersion,
      networkAvailable,
      canReachGitHub,
      environment,
      lastCompatibilityCheck: compatibilityInfo.lastCheck,
      compatibilityResult: compatibilityInfo.result,
      issues,
      fixes,
    };
  }

  /**
   * Generate migration report for users.
   * Shows benefits of Go vs TypeScript.
   *
   * @param status - Migration status
   * @returns Formatted report
   */
  generateReport(status: MigrationStatus): string {
    const lines: string[] = [];

    lines.push('='.repeat(60));
    lines.push('Rulefy Migration Status Report');
    lines.push('='.repeat(60));
    lines.push('');

    // Current status
    lines.push('Current Status:');
    lines.push(
      `  Implementation: ${status.usingGoBinary ? 'Go (Native)' : 'TypeScript (Fallback)'}`
    );
    lines.push(
      `  Binary Available: ${status.binaryAvailable ? 'Yes' : 'No'}`
    );
    lines.push(`  TypeScript Version: ${status.typeScriptVersion}`);

    if (status.binaryVersion) {
      lines.push(`  Go Binary Version: ${status.binaryVersion}`);
    }

    if (status.latestVersion) {
      lines.push(`  Latest Version: ${status.latestVersion}`);
    }

    lines.push('');

    // Compatibility
    lines.push('Compatibility:');
    lines.push(`  Status: ${status.compatibilityStatus.toUpperCase()}`);

    if (status.compatibilityStatus === 'incompatible') {
      lines.push('  ⚠️  Version mismatch detected');
    } else if (status.compatibilityStatus === 'compatible') {
      lines.push('  ✅ Versions are compatible');
    }

    lines.push('');

    // Update status
    if (status.needsUpdate) {
      lines.push('Update Available:');
      lines.push(
        `  A new version (${status.latestVersion}) is available!`
      );
      lines.push('  Run: npm install rulefy@latest');
      lines.push('');
    }

    // Recommendations
    if (status.recommendations.length > 0) {
      lines.push('Recommendations:');
      for (const rec of status.recommendations) {
        lines.push(`  • ${rec}`);
      }
      lines.push('');
    }

    // Performance comparison
    lines.push('Performance:');
    if (status.usingGoBinary) {
      lines.push('  ✅ Using optimized Go implementation');
      lines.push('     - Faster execution (3-5x speedup)');
      lines.push('     - Lower memory usage');
      lines.push('     - Better concurrency');
    } else {
      lines.push('  ℹ️  Using TypeScript implementation');
      lines.push('     - Full feature compatibility');
      lines.push('     - Consider installing Go binary for better performance');
    }

    lines.push('');
    lines.push('='.repeat(60));

    return lines.join('\n');
  }

  /**
   * Format status for display.
   * Creates human-readable output.
   *
   * @param status - Migration status
   * @returns Formatted status string
   */
  formatStatus(status: MigrationStatus): string {
    const lines: string[] = [];

    const icon = status.usingGoBinary ? '⚡' : '📦';
    const impl = status.usingGoBinary ? 'Go (Native)' : 'TypeScript';

    lines.push(`${icon} Current Implementation: ${impl}`);
    lines.push(
      `${status.binaryAvailable ? '✅' : '❌'} Binary Available: ${status.binaryAvailable ? 'Yes' : 'No'}`
    );

    if (status.binaryVersion) {
      lines.push(`📌 Installed Version: ${status.binaryVersion}`);
    }

    if (status.latestVersion) {
      lines.push(`🌐 Latest Version: ${status.latestVersion}`);
    }

    lines.push(`📝 TypeScript Version: ${status.typeScriptVersion}`);

    if (status.needsUpdate) {
      lines.push(`⬆️  Update Available`);
    }

    const compatIcon =
      status.compatibilityStatus === 'compatible'
        ? '✅'
        : status.compatibilityStatus === 'incompatible'
          ? '⚠️'
          : '❓';
    lines.push(
      `${compatIcon} Compatibility: ${status.compatibilityStatus.toUpperCase()}`
    );

    return lines.join('\n');
  }

  /**
   * Provide recommendations based on status.
   *
   * @param status - Migration status
   * @returns Array of recommendations
   */
  private getRecommendations(status: MigrationStatus): string[] {
    const recommendations: string[] = [];

    // Recommend download if not available
    if (!status.binaryAvailable) {
      recommendations.push(
        'Install Go binary for 3-5x performance improvement: npm install'
      );
    }

    // Recommend update if available
    if (status.needsUpdate && status.latestVersion) {
      recommendations.push(
        `Update to latest version (${status.latestVersion}): npm install rulefy@latest`
      );
    }

    // Warn about incompatibility
    if (status.compatibilityStatus === 'incompatible') {
      recommendations.push(
        'Version mismatch detected - update to ensure compatibility'
      );
    }

    // Suggest enabling if disabled
    if (!status.usingGoBinary && status.binaryAvailable) {
      recommendations.push(
        'Go binary is available but not being used - check RULEFY_USE_GO environment variable'
      );
    }

    // If everything is good, acknowledge it
    if (
      status.usingGoBinary &&
      status.binaryAvailable &&
      !status.needsUpdate &&
      status.compatibilityStatus === 'compatible'
    ) {
      recommendations.push('Everything is up to date and working optimally!');
    }

    return recommendations;
  }

  /**
   * Check if user should update.
   * Compares installed vs latest version.
   *
   * @param current - Current version
   * @param latest - Latest available version
   * @returns true if update recommended
   */
  private shouldUpdate(
    current: string | undefined,
    latest: string | undefined
  ): boolean {
    if (!current || !latest) {
      return false;
    }

    // Simple version comparison (assumes semver)
    const currentParts = current.split('.').map(Number);
    const latestParts = latest.split('.').map(Number);

    for (let i = 0; i < 3; i++) {
      const curr = currentParts[i] || 0;
      const lat = latestParts[i] || 0;

      if (lat > curr) {
        return true;
      } else if (lat < curr) {
        return false;
      }
    }

    return false;
  }

  /**
   * Check if currently using Go binary.
   *
   * @param binaryAvailable - Whether binary is available
   * @returns true if using Go
   */
  private isUsingGoBinary(binaryAvailable: boolean): boolean {
    // Check feature flag
    if (!this.config.features.useGoBinary) {
      return false;
    }

    // Check environment variable
    const useGoEnv = process.env.RULEFY_USE_GO;
    if (useGoEnv?.toLowerCase() === 'false') {
      return false;
    }

    // If binary available and not disabled, we're using it
    return binaryAvailable;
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
   * Get latest release version from GitHub.
   *
   * @returns Version string or undefined
   */
  private async getLatestVersion(): Promise<string | undefined> {
    return new Promise((resolve) => {
      const url = `${this.config.github.apiBaseUrl}/repos/${this.config.github.owner}/${this.config.github.repo}/releases/latest`;

      const timeout = setTimeout(() => {
        resolve(undefined);
      }, 10000);

      const req = https.request(
        url,
        {
          headers: {
            'User-Agent': 'Rulefy-MigrationHelper',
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
              resolve(version);
            } catch (error) {
              resolve(undefined);
            }
          });
        }
      );

      req.on('error', () => {
        clearTimeout(timeout);
        resolve(undefined);
      });

      req.end();
    });
  }

  /**
   * Check compatibility between TypeScript and Go versions.
   *
   * @param tsVersion - TypeScript version
   * @param goVersion - Go version
   * @returns Compatibility status
   */
  private async checkCompatibility(
    tsVersion: string,
    goVersion: string | undefined
  ): Promise<'compatible' | 'incompatible' | 'unknown'> {
    if (!goVersion) {
      return 'unknown';
    }

    // For now, consider same major.minor version as compatible
    const tsParts = tsVersion.split('.');
    const goParts = goVersion.split('.');

    if (tsParts[0] === goParts[0] && tsParts[1] === goParts[1]) {
      return 'compatible';
    }

    return 'incompatible';
  }

  /**
   * Check if network is available.
   *
   * @returns true if available
   */
  private async checkNetworkAvailability(): Promise<boolean> {
    return new Promise((resolve) => {
      const timeout = setTimeout(() => {
        resolve(false);
      }, 5000);

      const req = https.request(
        'https://www.google.com',
        { method: 'HEAD' },
        (res) => {
          clearTimeout(timeout);
          resolve(res.statusCode === 200);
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
   * Check if GitHub is reachable.
   *
   * @returns true if reachable
   */
  private async checkGitHubReachability(): Promise<boolean> {
    return new Promise((resolve) => {
      const timeout = setTimeout(() => {
        resolve(false);
      }, 5000);

      const req = https.request(
        {
          hostname: 'api.github.com',
          path: '/',
          method: 'HEAD',
          headers: { 'User-Agent': 'Rulefy-Diagnostics' },
        },
        (res) => {
          clearTimeout(timeout);
          resolve(res.statusCode === 200 || res.statusCode === 403);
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
   * Get npm version.
   *
   * @returns npm version string
   */
  private async getNpmVersion(): Promise<string> {
    return new Promise((resolve) => {
      const child = spawn('npm', ['--version'], {
        timeout: 5000,
      });

      let output = '';

      child.stdout.on('data', (data) => {
        output += data.toString().trim();
      });

      child.on('close', () => {
        resolve(output || 'unknown');
      });

      child.on('error', () => {
        resolve('unknown');
      });
    });
  }

  /**
   * Get compatibility check information.
   *
   * @returns Compatibility info
   */
  private async getCompatibilityInfo(): Promise<{
    lastCheck?: string;
    result?: string;
  }> {
    try {
      const configPath = path.join(homedir(), '.rulefy', 'config.json');
      const content = await readFile(configPath, 'utf-8');
      const config = JSON.parse(content);

      return {
        lastCheck: config.lastCompatibilityCheck,
        result: config.compatibilityResult,
      };
    } catch (error) {
      return {};
    }
  }
}
