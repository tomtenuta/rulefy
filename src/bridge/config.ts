import { homedir } from 'node:os';
import path from 'node:path';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

/**
 * Configuration for the TypeScript-Go bridge
 */
export interface BridgeConfig {
  /** GitHub repository information */
  github: {
    /** Repository owner (e.g., "niklub") */
    owner: string;
    /** Repository name (e.g., "rulefy") */
    repo: string;
    /** GitHub API base URL */
    apiBaseUrl: string;
    /** GitHub releases download base URL */
    releasesBaseUrl: string;
  };

  /** Binary download settings */
  download: {
    /** Network request timeout in milliseconds */
    timeoutMs: number;
    /** Maximum number of retry attempts for failed downloads */
    maxRetries: number;
    /** Initial retry delay in milliseconds (uses exponential backoff) */
    retryDelayMs: number;
  };

  /** Binary management settings */
  binary: {
    /** Installation directory (e.g., "~/.rulefy/bin") */
    installDir: string;
    /** Whether to fallback to TypeScript implementation if Go binary unavailable */
    fallbackToTypeScript: boolean;
    /** Whether to automatically update binary (future feature) */
    autoUpdate: boolean;
  };

  /** Version compatibility settings */
  version: {
    /** Current TypeScript package version */
    currentTypeScriptVersion: string;
    /** Minimum required Go binary version */
    minimumGoVersion: string;
  };

  /** Feature flags for gradual rollout */
  features: {
    /** Whether to use Go binary (can be overridden by RULEFY_USE_GO env var) */
    useGoBinary: boolean;
    /** Whether to enforce strict version compatibility checking */
    strictVersionCheck: boolean;
  };
}

/**
 * Environment variable overrides for bridge configuration
 */
export interface EnvironmentOverrides {
  /** Override for useGoBinary feature flag */
  useGoBinary?: boolean;
  /** Override for binary installation path */
  binaryPath?: string;
  /** Override for auto-update feature */
  autoUpdate?: boolean;
}

/**
 * Get the package.json version for the current TypeScript implementation.
 * Reads from the package.json file in the project root.
 *
 * @returns Package version string (e.g., "0.1.4")
 */
function getPackageVersion(): string {
  try {
    // Get the directory of this module
    const currentDir = path.dirname(fileURLToPath(import.meta.url));

    // Navigate up to project root (from src/bridge to root)
    const packageJsonPath = path.join(currentDir, '..', '..', 'package.json');

    const packageJson = JSON.parse(readFileSync(packageJsonPath, 'utf-8'));
    return packageJson.version || '0.1.0';
  } catch (error) {
    // Fallback version if package.json can't be read
    return '0.1.0';
  }
}

/**
 * Expand tilde (~) in file paths to the user's home directory.
 *
 * @param filepath - Path potentially containing ~
 * @returns Expanded absolute path
 */
function expandTilde(filepath: string): string {
  if (filepath.startsWith('~/') || filepath === '~') {
    return path.join(homedir(), filepath.slice(2));
  }
  return filepath;
}

/**
 * Parse environment variables for bridge configuration overrides.
 * Supports:
 * - RULEFY_USE_GO: "true" | "false" - Force Go binary on/off
 * - RULEFY_BINARY_PATH: "/path/to/binary" - Use specific binary
 * - RULEFY_AUTO_UPDATE: "true" | "false" - Enable auto-updates
 *
 * @returns Partial configuration with environment overrides
 */
export function getEnvironmentOverrides(): EnvironmentOverrides {
  const overrides: EnvironmentOverrides = {};

  // Check RULEFY_USE_GO environment variable
  const useGoEnv = process.env.RULEFY_USE_GO;
  if (useGoEnv !== undefined) {
    overrides.useGoBinary = useGoEnv.toLowerCase() === 'true';
  }

  // Check RULEFY_BINARY_PATH environment variable
  const binaryPathEnv = process.env.RULEFY_BINARY_PATH;
  if (binaryPathEnv && binaryPathEnv.trim().length > 0) {
    overrides.binaryPath = expandTilde(binaryPathEnv.trim());
  }

  // Check RULEFY_AUTO_UPDATE environment variable
  const autoUpdateEnv = process.env.RULEFY_AUTO_UPDATE;
  if (autoUpdateEnv !== undefined) {
    overrides.autoUpdate = autoUpdateEnv.toLowerCase() === 'true';
  }

  return overrides;
}

/**
 * Load the bridge configuration with sensible defaults.
 * Applies environment variable overrides if present.
 *
 * @returns Complete bridge configuration
 */
export function loadBridgeConfig(): BridgeConfig {
  const currentVersion = getPackageVersion();
  const envOverrides = getEnvironmentOverrides();

  const config: BridgeConfig = {
    github: {
      owner: 'niklub',
      repo: 'rulefy',
      apiBaseUrl: 'https://api.github.com',
      releasesBaseUrl: 'https://github.com/niklub/rulefy/releases/download',
    },

    download: {
      timeoutMs: 30000, // 30 seconds
      maxRetries: 3,
      retryDelayMs: 1000, // 1 second initial delay, exponential backoff
    },

    binary: {
      installDir: envOverrides.binaryPath
        ? path.dirname(envOverrides.binaryPath)
        : expandTilde('~/.rulefy/bin'),
      fallbackToTypeScript: true,
      autoUpdate: envOverrides.autoUpdate ?? false,
    },

    version: {
      currentTypeScriptVersion: currentVersion,
      minimumGoVersion: '0.1.4',
    },

    features: {
      useGoBinary: envOverrides.useGoBinary ?? true,
      strictVersionCheck: false,
    },
  };

  return config;
}

/**
 * Get the full URL for the latest release API endpoint.
 *
 * @param config - Bridge configuration
 * @returns GitHub API URL for latest release
 */
export function getLatestReleaseUrl(config: BridgeConfig): string {
  return `${config.github.apiBaseUrl}/repos/${config.github.owner}/${config.github.repo}/releases/latest`;
}

/**
 * Get the download URL for a specific binary version.
 *
 * @param config - Bridge configuration
 * @param version - Version to download (e.g., "0.1.4")
 * @param binaryName - Platform-specific binary name (e.g., "rulefy-darwin-arm64")
 * @returns Download URL for the binary
 */
export function getBinaryDownloadUrl(
  config: BridgeConfig,
  version: string,
  binaryName: string
): string {
  return `${config.github.releasesBaseUrl}/v${version}/${binaryName}`;
}

/**
 * Get the download URL for the checksums file.
 *
 * @param config - Bridge configuration
 * @param version - Version to download (e.g., "0.1.4")
 * @returns Download URL for checksums.txt
 */
export function getChecksumsUrl(config: BridgeConfig, version: string): string {
  return `${config.github.releasesBaseUrl}/v${version}/checksums.txt`;
}

/**
 * Singleton instance of the bridge configuration.
 * Loaded once and reused throughout the application lifecycle.
 */
let configInstance: BridgeConfig | null = null;

/**
 * Get the singleton bridge configuration instance.
 * Loads the configuration on first access and caches it.
 *
 * @returns Bridge configuration instance
 */
export function getBridgeConfig(): BridgeConfig {
  if (!configInstance) {
    configInstance = loadBridgeConfig();
  }
  return configInstance;
}

/**
 * Reset the configuration instance (useful for testing).
 * Forces configuration to be reloaded on next access.
 */
export function resetBridgeConfig(): void {
  configInstance = null;
}
