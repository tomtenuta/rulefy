import { homedir } from 'node:os';
import path from 'node:path';
import process from 'node:process';
import { createHash } from 'node:crypto';
import { createWriteStream } from 'node:fs';
import { mkdir, chmod, rename, unlink, readFile } from 'node:fs/promises';
import https from 'node:https';
import { createBinaryDetector } from './binary-detector.js';
import {
  getBridgeConfig,
  getLatestReleaseUrl,
  getBinaryDownloadUrl,
  getChecksumsUrl,
  type BridgeConfig,
} from './config.js';

/**
 * Platform and architecture information for the current system
 */
export interface PlatformInfo {
  /** Operating system: darwin, linux, or windows */
  os: 'darwin' | 'linux' | 'windows';
  /** Architecture: amd64 or arm64 */
  arch: 'amd64' | 'arm64';
  /** Expected binary name for this platform (e.g., "rulefy-darwin-arm64") */
  binaryName: string;
}

/**
 * Manages platform detection and binary installation for the Rulefy Go binary.
 * Handles cross-platform binary naming and location management.
 */
export class BinaryManager {
  private platformInfo: PlatformInfo | null = null;
  private config: BridgeConfig;

  constructor(config?: BridgeConfig) {
    this.config = config || getBridgeConfig();
  }

  /**
   * Detect the current platform and architecture.
   * Maps Node.js platform/arch values to Go binary naming conventions.
   *
   * @returns Platform information including OS, architecture, and expected binary name
   * @throws Error if platform or architecture is unsupported
   */
  getPlatformInfo(): PlatformInfo {
    // Return cached result if already computed
    if (this.platformInfo) {
      return this.platformInfo;
    }

    const os = this.detectOS();
    const arch = this.detectArchitecture();
    const binaryName = this.constructBinaryName(os, arch);

    this.platformInfo = { os, arch, binaryName };
    return this.platformInfo;
  }

  /**
   * Get the expected binary name for the current platform.
   * Examples: "rulefy-darwin-arm64", "rulefy-linux-amd64", "rulefy-windows-amd64.exe"
   *
   * @returns Binary filename
   */
  getBinaryName(): string {
    const info = this.getPlatformInfo();
    return info.binaryName;
  }

  /**
   * Get the standard installation directory for user-installed binaries.
   * Returns: ~/.rulefy/bin
   *
   * @returns Absolute path to installation directory
   */
  getInstallDir(): string {
    return path.join(homedir(), '.rulefy', 'bin');
  }

  /**
   * Get the full path where the binary should be installed.
   *
   * @returns Absolute path to expected binary location
   */
  getExpectedBinaryPath(): string {
    const installDir = this.getInstallDir();
    const binaryName = this.getBinaryName();
    return path.join(installDir, binaryName);
  }

  /**
   * Ensure the Go binary is available and ready to use.
   * Implements the complete binary lifecycle:
   * 1. Check if binary exists at expected path
   * 2. Validate existing binary (version check, health check)
   * 3. Download latest from GitHub Releases if invalid/missing
   * 4. Verify downloaded binary with checksum
   * 5. Install to ~/.rulefy/bin/ with execute permissions
   *
   * @returns Promise resolving to the absolute path of the binary
   * @throws Error if binary cannot be obtained or validated
   */
  async ensureBinary(): Promise<string> {
    const expectedPath = this.getExpectedBinaryPath();
    const detector = createBinaryDetector();
    const platformInfo = this.getPlatformInfo();

    // Check if binary already exists and is usable
    const existingBinary = await detector.findBinary(platformInfo.os, platformInfo.arch);

    if (existingBinary && existingBinary.isUsable) {
      // Binary exists and is functional
      return existingBinary.path;
    }

    // Binary missing or invalid - download it
    const latestVersion = await this.getLatestVersion();
    if (!latestVersion) {
      throw new Error(
        'Failed to determine latest version from GitHub. Check network connection or try again later.'
      );
    }

    // Download to temporary location
    const tempPath = `${expectedPath}.tmp`;
    const downloadSuccess = await this.downloadBinary(latestVersion, tempPath);

    if (!downloadSuccess) {
      throw new Error(
        `Failed to download binary version ${latestVersion} from GitHub. Check network connection.`
      );
    }

    // Verify checksum
    const checksumValid = await this.verifyBinary(tempPath, latestVersion);
    if (!checksumValid) {
      // Clean up invalid download
      await unlink(tempPath).catch(() => {
        // Ignore cleanup errors
      });
      throw new Error(
        `Downloaded binary failed checksum verification. The download may be corrupted.`
      );
    }

    // Install binary
    await this.installBinary(tempPath, expectedPath);

    return expectedPath;
  }

  /**
   * Download binary from GitHub Releases.
   * URL format: https://github.com/niklub/rulefy/releases/download/v{version}/rulefy-{platform}-{arch}[.exe]
   *
   * @param version - Version to download (e.g., "0.1.4")
   * @param targetPath - Where to save the downloaded binary
   * @returns Promise resolving to true if download successful
   */
  async downloadBinary(version: string, targetPath: string): Promise<boolean> {
    const binaryName = this.getBinaryName();
    const downloadUrl = getBinaryDownloadUrl(this.config, version, binaryName);

    // Retry logic with exponential backoff
    for (let attempt = 1; attempt <= this.config.download.maxRetries; attempt++) {
      try {
        await this.downloadFile(downloadUrl, targetPath);
        return true;
      } catch (error) {
        const err = error as NodeJS.ErrnoException;

        // Don't retry on 404 - binary doesn't exist
        if (err.message?.includes('404')) {
          return false;
        }

        // Last attempt failed
        if (attempt === this.config.download.maxRetries) {
          return false;
        }

        // Wait before retrying (exponential backoff)
        const delay = this.config.download.retryDelayMs * Math.pow(2, attempt - 1);
        await this.sleep(delay);
      }
    }

    return false;
  }

  /**
   * Get the latest release version from GitHub API.
   * API endpoint: https://api.github.com/repos/niklub/rulefy/releases/latest
   *
   * @returns Promise resolving to latest version string (e.g., "0.1.4") or null if unavailable
   */
  async getLatestVersion(): Promise<string | null> {
    const url = getLatestReleaseUrl(this.config);

    try {
      const response = await this.fetchWithTimeout(url, this.config.download.timeoutMs);

      if (!response.ok) {
        return null;
      }

      const data = (await response.json()) as { tag_name: string };

      // Strip "v" prefix from tag name (e.g., "v0.1.4" -> "0.1.4")
      const version = data.tag_name.replace(/^v/, '');
      return version;
    } catch (error) {
      // Network error or timeout - return null for graceful handling
      return null;
    }
  }

  /**
   * Verify downloaded binary using SHA256 checksum.
   * Checksum file URL: https://github.com/niklub/rulefy/releases/download/v{version}/checksums.txt
   *
   * Format of checksums.txt:
   * <sha256>  rulefy-darwin-amd64
   * <sha256>  rulefy-darwin-arm64
   * <sha256>  rulefy-linux-amd64
   * ...
   *
   * @param binaryPath - Path to binary to verify
   * @param version - Version being verified
   * @returns Promise resolving to true if checksum matches
   */
  async verifyBinary(binaryPath: string, version: string): Promise<boolean> {
    try {
      // Compute actual checksum of downloaded binary
      const actualHash = await this.computeSHA256(binaryPath);

      // Download checksums file
      const checksumUrl = getChecksumsUrl(this.config, version);
      const response = await this.fetchWithTimeout(checksumUrl, this.config.download.timeoutMs);

      if (!response.ok) {
        return false;
      }

      const checksumText = await response.text();

      // Parse checksums.txt to find expected hash for our binary
      const binaryName = this.getBinaryName();
      const lines = checksumText.split('\n');

      for (const line of lines) {
        if (line.includes(binaryName)) {
          // Format: "abc123...  rulefy-darwin-arm64"
          const parts = line.split(/\s+/);
          if (parts.length >= 2) {
            const expectedHash = parts[0];
            return actualHash === expectedHash;
          }
        }
      }

      // Binary name not found in checksums file
      return false;
    } catch (error) {
      // Verification failed
      return false;
    }
  }

  /**
   * Install binary to user directory with execute permissions.
   * Creates ~/.rulefy/bin/ if it doesn't exist.
   *
   * @param sourcePath - Path to downloaded binary
   * @param targetPath - Final installation path
   */
  async installBinary(sourcePath: string, targetPath: string): Promise<void> {
    // Ensure installation directory exists
    await this.ensureInstallDir();

    // Set execute permissions on source file
    await chmod(sourcePath, 0o755);

    // Atomic rename (replaces old binary if exists)
    await rename(sourcePath, targetPath);
  }

  /**
   * Check if an update is available.
   * Compares current installed version with latest GitHub release.
   *
   * @returns Promise resolving to latest version if update available, null otherwise
   */
  async shouldUpdate(): Promise<string | null> {
    const detector = createBinaryDetector();
    const platformInfo = this.getPlatformInfo();

    // Find current installed binary
    const existingBinary = await detector.findBinary(platformInfo.os, platformInfo.arch);

    if (!existingBinary) {
      // No binary installed - not an update, but should download
      return null;
    }

    // Get latest version from GitHub
    const latestVersion = await this.getLatestVersion();

    if (!latestVersion) {
      // Can't determine latest version
      return null;
    }

    // Dev versions shouldn't be updated
    if (existingBinary.version === 'dev') {
      return null;
    }

    // Compare versions
    if (existingBinary.version !== latestVersion) {
      // Simple string comparison - could be enhanced with semver
      return latestVersion;
    }

    return null;
  }

  /**
   * Fetch a URL with timeout support using native fetch API.
   *
   * @param url - URL to fetch
   * @param timeoutMs - Timeout in milliseconds
   * @returns Promise resolving to Response object
   */
  private async fetchWithTimeout(url: string, timeoutMs: number): Promise<Response> {
    const controller = new AbortController();
    const timeoutId = setTimeout(() => controller.abort(), timeoutMs);

    try {
      const response = await fetch(url, {
        signal: controller.signal,
        headers: {
          'User-Agent': `rulefy/${this.config.version.currentTypeScriptVersion}`,
        },
      });
      return response;
    } finally {
      clearTimeout(timeoutId);
    }
  }

  /**
   * Download a file from URL to target path using https module.
   *
   * @param url - URL to download from
   * @param targetPath - Where to save the file
   */
  private async downloadFile(url: string, targetPath: string): Promise<void> {
    return new Promise((resolve, reject) => {
      const request = https.get(url, { timeout: this.config.download.timeoutMs }, (response) => {
        // Handle redirects
        if (response.statusCode === 301 || response.statusCode === 302) {
          const redirectUrl = response.headers.location;
          if (redirectUrl) {
            this.downloadFile(redirectUrl, targetPath).then(resolve).catch(reject);
            return;
          }
        }

        // Handle errors
        if (response.statusCode !== 200) {
          reject(new Error(`HTTP ${response.statusCode}: ${response.statusMessage}`));
          return;
        }

        // Write to file
        const fileStream = createWriteStream(targetPath);
        response.pipe(fileStream);

        fileStream.on('finish', () => {
          fileStream.close();
          resolve();
        });

        fileStream.on('error', (err) => {
          // Clean up partial download
          unlink(targetPath).catch(() => {
            // Ignore cleanup errors
          });
          reject(err);
        });
      });

      request.on('error', (err) => {
        reject(err);
      });

      request.on('timeout', () => {
        request.destroy();
        reject(new Error('Download timeout'));
      });
    });
  }

  /**
   * Compute SHA256 hash of a file.
   *
   * @param filePath - Path to file to hash
   * @returns Promise resolving to hex-encoded hash string
   */
  private async computeSHA256(filePath: string): Promise<string> {
    const fileBuffer = await readFile(filePath);
    const hash = createHash('sha256');
    hash.update(fileBuffer);
    return hash.digest('hex');
  }

  /**
   * Ensure the installation directory exists.
   * Creates ~/.rulefy/bin/ if it doesn't exist.
   */
  private async ensureInstallDir(): Promise<void> {
    const installDir = this.getInstallDir();
    await mkdir(installDir, { recursive: true });
  }

  /**
   * Sleep for a specified number of milliseconds.
   *
   * @param ms - Milliseconds to sleep
   */
  private async sleep(ms: number): Promise<void> {
    return new Promise((resolve) => setTimeout(resolve, ms));
  }

  /**
   * Detect the operating system and map to Go binary naming convention.
   *
   * @returns Normalized OS name
   * @throws Error if OS is unsupported
   */
  private detectOS(): 'darwin' | 'linux' | 'windows' {
    const platform = process.platform;

    switch (platform) {
      case 'darwin':
        return 'darwin';
      case 'linux':
        return 'linux';
      case 'win32':
        return 'windows';
      default:
        throw new Error(
          `Unsupported platform: ${platform}. Rulefy supports darwin, linux, and windows.`
        );
    }
  }

  /**
   * Detect the CPU architecture and map to Go binary naming convention.
   *
   * @returns Normalized architecture name
   * @throws Error if architecture is unsupported
   */
  private detectArchitecture(): 'amd64' | 'arm64' {
    const arch = process.arch;

    switch (arch) {
      case 'x64':
        return 'amd64';
      case 'arm64':
        return 'arm64';
      default:
        throw new Error(
          `Unsupported architecture: ${arch}. Rulefy supports x64 (amd64) and arm64.`
        );
    }
  }

  /**
   * Construct the binary filename for a given OS and architecture.
   *
   * @param os - Operating system
   * @param arch - CPU architecture
   * @returns Binary filename with appropriate extension
   */
  private constructBinaryName(os: string, arch: string): string {
    const base = `rulefy-${os}-${arch}`;
    return os === 'windows' ? `${base}.exe` : base;
  }
}

/**
 * Create a new BinaryManager instance.
 *
 * @returns New BinaryManager instance
 */
export function createBinaryManager(): BinaryManager {
  return new BinaryManager();
}
