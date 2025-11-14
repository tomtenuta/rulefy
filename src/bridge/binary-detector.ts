import { execFile } from 'node:child_process';
import { access, constants } from 'node:fs/promises';
import { promisify } from 'node:util';
import path from 'node:path';
import { homedir } from 'node:os';

const execFileAsync = promisify(execFile);

/**
 * Information about a located binary
 */
export interface BinaryLocation {
  /** Absolute path to the binary */
  path: string;
  /** Version string (e.g., "0.1.4" or "dev") */
  version: string;
  /** Whether the binary is executable and functional */
  isUsable: boolean;
}

/**
 * Version information parsed from binary output
 */
interface VersionInfo {
  version: string;
  commit?: string;
  built?: string;
}

/**
 * Detects and validates the Rulefy Go binary on the user's system.
 * Searches multiple locations and performs health checks to ensure
 * the binary is functional and compatible.
 */
export class BinaryDetector {
  private readonly BINARY_TIMEOUT = 5000; // 5 seconds
  private readonly MIN_VERSION = '0.1.0';

  /**
   * Find the Rulefy binary on the system.
   * Searches in the following order:
   * 1. ~/.rulefy/bin/rulefy-{platform}-{arch}
   * 2. ./bin/rulefy-{platform}-{arch}
   * 3. ./bin/rulefy (generic binary in project bin)
   * 4. PATH (command "rulefy")
   *
   * @param platform - Platform identifier (darwin, linux, windows)
   * @param arch - Architecture identifier (amd64, arm64)
   * @returns Binary location information or null if not found
   */
  async findBinary(platform: string, arch: string): Promise<BinaryLocation | null> {
    const binaryName = this.getBinaryName(platform, arch);
    const searchPaths = this.getSearchPaths(binaryName, platform, arch);

    for (const searchPath of searchPaths) {
      try {
        const isUsable = await this.isBinaryUsable(searchPath);
        if (!isUsable) {
          continue;
        }

        const version = await this.getBinaryVersion(searchPath);
        if (!version) {
          continue;
        }

        const healthCheck = await this.runHealthCheck(searchPath);
        if (!healthCheck) {
          continue;
        }

        return {
          path: searchPath,
          version,
          isUsable: true,
        };
      } catch (error) {
        // Continue searching if this path fails
        continue;
      }
    }

    return null;
  }

  /**
   * Check if a binary file exists and has execute permissions.
   *
   * @param binaryPath - Absolute path to the binary
   * @returns True if binary is executable, false otherwise
   */
  async isBinaryUsable(binaryPath: string): Promise<boolean> {
    try {
      // Check if file exists and is executable
      await access(binaryPath, constants.F_OK | constants.X_OK);
      return true;
    } catch (error) {
      const err = error as NodeJS.ErrnoException;
      if (err.code === 'ENOENT') {
        // File doesn't exist
        return false;
      }
      if (err.code === 'EACCES') {
        // Permission denied
        return false;
      }
      // Unexpected error - throw it
      throw error;
    }
  }

  /**
   * Get the version string from a binary by executing it with --version flag.
   * Parses output like "rulefy version 0.1.4 (commit: abc123, built: 2024-01-01)"
   * or "rulefy version dev (commit: unknown, built: unknown)"
   *
   * @param binaryPath - Absolute path to the binary
   * @returns Version string (e.g., "0.1.4" or "dev") or null if parsing fails
   */
  async getBinaryVersion(binaryPath: string): Promise<string | null> {
    try {
      const { stdout } = await execFileAsync(binaryPath, ['--version'], {
        timeout: this.BINARY_TIMEOUT,
        encoding: 'utf8',
      });

      const versionInfo = this.parseVersionOutput(stdout);
      return versionInfo?.version || null;
    } catch (error) {
      const err = error as NodeJS.ErrnoException & { killed?: boolean };
      if (err.code === 'ETIMEDOUT' || err.killed) {
        // Binary hung or timed out
        return null;
      }
      // Other execution errors
      return null;
    }
  }

  /**
   * Run a health check on the binary by executing --version and verifying output.
   * This ensures the binary is not corrupted and can execute successfully.
   *
   * @param binaryPath - Absolute path to the binary
   * @returns True if binary executes successfully, false otherwise
   */
  async runHealthCheck(binaryPath: string): Promise<boolean> {
    try {
      const { stdout, stderr } = await execFileAsync(binaryPath, ['--version'], {
        timeout: this.BINARY_TIMEOUT,
        encoding: 'utf8',
      });

      // Check that we got valid output
      if (!stdout || stdout.trim().length === 0) {
        return false;
      }

      // Check that version output matches expected format
      const versionInfo = this.parseVersionOutput(stdout);
      if (!versionInfo) {
        return false;
      }

      // No stderr should be present for version check
      if (stderr && stderr.trim().length > 0) {
        return false;
      }

      return true;
    } catch (error) {
      // Any error means the binary is not healthy
      return false;
    }
  }

  /**
   * Check if a binary version is compatible with the minimum required version.
   * Dev versions are always considered compatible.
   *
   * @param current - Current version string (e.g., "0.1.4" or "dev")
   * @param required - Required minimum version (e.g., "0.1.0")
   * @returns True if current version meets requirement
   */
  isVersionCompatible(current: string, required: string): boolean {
    // Dev versions are always compatible
    if (current === 'dev') {
      return true;
    }

    try {
      const currentParts = current.split('.').map(Number);
      const requiredParts = required.split('.').map(Number);

      // Compare major.minor.patch
      for (let i = 0; i < 3; i++) {
        const currentPart = currentParts[i] || 0;
        const requiredPart = requiredParts[i] || 0;

        if (currentPart > requiredPart) {
          return true;
        }
        if (currentPart < requiredPart) {
          return false;
        }
      }

      // Versions are equal
      return true;
    } catch (error) {
      // Invalid version format
      return false;
    }
  }

  /**
   * Get the binary filename for the platform and architecture.
   *
   * @param platform - Platform identifier
   * @param arch - Architecture identifier
   * @returns Binary filename (e.g., "rulefy-darwin-arm64" or "rulefy-windows-amd64.exe")
   */
  private getBinaryName(platform: string, arch: string): string {
    const base = `rulefy-${platform}-${arch}`;
    return platform === 'windows' ? `${base}.exe` : base;
  }

  /**
   * Get ordered list of paths to search for the binary.
   *
   * @param binaryName - Platform-specific binary name
   * @param platform - Platform identifier
   * @param arch - Architecture identifier
   * @returns Array of absolute paths to check
   */
  private getSearchPaths(binaryName: string, platform: string, arch: string): string[] {
    const paths: string[] = [];

    // 1. User installation: ~/.rulefy/bin/rulefy-{platform}-{arch}
    const userBinDir = path.join(homedir(), '.rulefy', 'bin');
    paths.push(path.join(userBinDir, binaryName));

    // 2. Project bundled binary: ./bin/rulefy-{platform}-{arch}
    const projectBinDir = path.join(process.cwd(), 'bin');
    paths.push(path.join(projectBinDir, binaryName));

    // 3. Generic binary in project bin (for development)
    paths.push(path.join(projectBinDir, platform === 'windows' ? 'rulefy.exe' : 'rulefy'));

    // 4. PATH lookup - just use "rulefy" command
    paths.push(platform === 'windows' ? 'rulefy.exe' : 'rulefy');

    return paths;
  }

  /**
   * Parse version information from binary --version output.
   * Expected format: "rulefy version X.Y.Z (commit: abc, built: date)"
   * or "rulefy version dev (commit: unknown, built: unknown)"
   *
   * @param output - Raw stdout from --version command
   * @returns Parsed version info or null if parsing fails
   */
  private parseVersionOutput(output: string): VersionInfo | null {
    try {
      const trimmed = output.trim();

      // Match: rulefy version X.Y.Z or rulefy version dev
      const versionMatch = trimmed.match(/rulefy version ([\w.-]+)/i);
      if (!versionMatch) {
        return null;
      }

      const version = versionMatch[1];

      // Optional: extract commit and built info
      const commitMatch = trimmed.match(/commit:\s*(\S+)/i);
      const builtMatch = trimmed.match(/built:\s*(.+?)(?:\)|$)/i);

      return {
        version,
        commit: commitMatch ? commitMatch[1] : undefined,
        built: builtMatch ? builtMatch[1].trim() : undefined,
      };
    } catch (error) {
      return null;
    }
  }
}

/**
 * Create a new BinaryDetector instance.
 * This is the main export for use by other modules.
 *
 * @returns New BinaryDetector instance
 */
export function createBinaryDetector(): BinaryDetector {
  return new BinaryDetector();
}
