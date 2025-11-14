import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import {
  loadBridgeConfig,
  getEnvironmentOverrides,
  getBridgeConfig,
  resetBridgeConfig,
  getLatestReleaseUrl,
  getBinaryDownloadUrl,
  getChecksumsUrl,
  type BridgeConfig,
} from '../config.js';
import { homedir } from 'node:os';
import path from 'node:path';

describe('BridgeConfig', () => {
  let originalEnv: NodeJS.ProcessEnv;

  beforeEach(() => {
    // Save original environment
    originalEnv = { ...process.env };

    // Reset singleton
    resetBridgeConfig();
  });

  afterEach(() => {
    // Restore original environment
    process.env = originalEnv;

    // Reset singleton
    resetBridgeConfig();
  });

  describe('loadBridgeConfig', () => {
    it('should load default configuration', () => {
      const config = loadBridgeConfig();

      expect(config).toBeDefined();
      expect(config.github.owner).toBe('niklub');
      expect(config.github.repo).toBe('rulefy');
      expect(config.github.apiBaseUrl).toBe('https://api.github.com');
      expect(config.github.releasesBaseUrl).toBe(
        'https://github.com/niklub/rulefy/releases/download'
      );
    });

    it('should set sensible download defaults', () => {
      const config = loadBridgeConfig();

      expect(config.download.timeoutMs).toBe(30000);
      expect(config.download.maxRetries).toBe(3);
      expect(config.download.retryDelayMs).toBe(1000);
    });

    it('should set binary defaults', () => {
      const config = loadBridgeConfig();

      expect(config.binary.installDir).toContain('.rulefy/bin');
      expect(config.binary.fallbackToTypeScript).toBe(true);
      expect(config.binary.autoUpdate).toBe(false);
    });

    it('should expand tilde in installDir', () => {
      const config = loadBridgeConfig();
      const expectedPath = path.join(homedir(), '.rulefy', 'bin');

      expect(config.binary.installDir).toBe(expectedPath);
    });

    it('should read version from package.json', () => {
      const config = loadBridgeConfig();

      // Should match version in package.json or fallback to 0.1.0
      expect(config.version.currentTypeScriptVersion).toMatch(/^\d+\.\d+\.\d+$/);
    });

    it('should set minimum Go version', () => {
      const config = loadBridgeConfig();

      expect(config.version.minimumGoVersion).toBe('0.1.4');
    });

    it('should set feature flags', () => {
      const config = loadBridgeConfig();

      expect(config.features.useGoBinary).toBe(true);
      expect(config.features.strictVersionCheck).toBe(false);
    });
  });

  describe('getEnvironmentOverrides', () => {
    it('should return empty object when no env vars set', () => {
      delete process.env.RULEFY_USE_GO;
      delete process.env.RULEFY_BINARY_PATH;
      delete process.env.RULEFY_AUTO_UPDATE;

      const overrides = getEnvironmentOverrides();

      expect(overrides).toEqual({});
    });

    it('should respect RULEFY_USE_GO=true', () => {
      process.env.RULEFY_USE_GO = 'true';

      const overrides = getEnvironmentOverrides();

      expect(overrides.useGoBinary).toBe(true);
    });

    it('should respect RULEFY_USE_GO=false', () => {
      process.env.RULEFY_USE_GO = 'false';

      const overrides = getEnvironmentOverrides();

      expect(overrides.useGoBinary).toBe(false);
    });

    it('should handle RULEFY_USE_GO case-insensitively', () => {
      process.env.RULEFY_USE_GO = 'TRUE';

      const overrides = getEnvironmentOverrides();

      expect(overrides.useGoBinary).toBe(true);

      process.env.RULEFY_USE_GO = 'FALSE';
      const overrides2 = getEnvironmentOverrides();

      expect(overrides2.useGoBinary).toBe(false);
    });

    it('should respect RULEFY_BINARY_PATH', () => {
      const customPath = '/custom/path/to/binary';
      process.env.RULEFY_BINARY_PATH = customPath;

      const overrides = getEnvironmentOverrides();

      expect(overrides.binaryPath).toBe(customPath);
    });

    it('should expand tilde in RULEFY_BINARY_PATH', () => {
      process.env.RULEFY_BINARY_PATH = '~/custom/binary';

      const overrides = getEnvironmentOverrides();
      const expectedPath = path.join(homedir(), 'custom', 'binary');

      expect(overrides.binaryPath).toBe(expectedPath);
    });

    it('should trim whitespace from RULEFY_BINARY_PATH', () => {
      process.env.RULEFY_BINARY_PATH = '  /path/to/binary  ';

      const overrides = getEnvironmentOverrides();

      expect(overrides.binaryPath).toBe('/path/to/binary');
    });

    it('should ignore empty RULEFY_BINARY_PATH', () => {
      process.env.RULEFY_BINARY_PATH = '   ';

      const overrides = getEnvironmentOverrides();

      expect(overrides.binaryPath).toBeUndefined();
    });

    it('should respect RULEFY_AUTO_UPDATE=true', () => {
      process.env.RULEFY_AUTO_UPDATE = 'true';

      const overrides = getEnvironmentOverrides();

      expect(overrides.autoUpdate).toBe(true);
    });

    it('should respect RULEFY_AUTO_UPDATE=false', () => {
      process.env.RULEFY_AUTO_UPDATE = 'false';

      const overrides = getEnvironmentOverrides();

      expect(overrides.autoUpdate).toBe(false);
    });

    it('should handle multiple environment variables together', () => {
      process.env.RULEFY_USE_GO = 'false';
      process.env.RULEFY_BINARY_PATH = '/custom/binary';
      process.env.RULEFY_AUTO_UPDATE = 'true';

      const overrides = getEnvironmentOverrides();

      expect(overrides.useGoBinary).toBe(false);
      expect(overrides.binaryPath).toBe('/custom/binary');
      expect(overrides.autoUpdate).toBe(true);
    });
  });

  describe('getBridgeConfig', () => {
    it('should return singleton instance', () => {
      const config1 = getBridgeConfig();
      const config2 = getBridgeConfig();

      expect(config1).toBe(config2);
    });

    it('should apply environment overrides', () => {
      process.env.RULEFY_USE_GO = 'false';

      const config = getBridgeConfig();

      expect(config.features.useGoBinary).toBe(false);
    });

    it('should use custom binary path from environment', () => {
      const customPath = '/custom/path/to/binary';
      process.env.RULEFY_BINARY_PATH = customPath;

      resetBridgeConfig(); // Clear singleton
      const config = getBridgeConfig();

      expect(config.binary.installDir).toBe(path.dirname(customPath));
    });

    it('should apply auto-update from environment', () => {
      process.env.RULEFY_AUTO_UPDATE = 'true';

      resetBridgeConfig(); // Clear singleton
      const config = getBridgeConfig();

      expect(config.binary.autoUpdate).toBe(true);
    });
  });

  describe('resetBridgeConfig', () => {
    it('should clear singleton instance', () => {
      const config1 = getBridgeConfig();
      resetBridgeConfig();
      const config2 = getBridgeConfig();

      // Should be different instances after reset
      expect(config1).not.toBe(config2);
    });

    it('should allow re-reading environment variables', () => {
      process.env.RULEFY_USE_GO = 'true';
      const config1 = getBridgeConfig();
      expect(config1.features.useGoBinary).toBe(true);

      process.env.RULEFY_USE_GO = 'false';
      resetBridgeConfig();
      const config2 = getBridgeConfig();
      expect(config2.features.useGoBinary).toBe(false);
    });
  });

  describe('GitHub URL builders', () => {
    let config: BridgeConfig;

    beforeEach(() => {
      config = loadBridgeConfig();
    });

    it('should construct correct latest release URL', () => {
      const url = getLatestReleaseUrl(config);

      expect(url).toBe(
        'https://api.github.com/repos/niklub/rulefy/releases/latest'
      );
    });

    it('should construct correct binary download URL', () => {
      const url = getBinaryDownloadUrl(config, '0.1.4', 'rulefy-darwin-arm64');

      expect(url).toBe(
        'https://github.com/niklub/rulefy/releases/download/v0.1.4/rulefy-darwin-arm64'
      );
    });

    it('should construct correct checksums URL', () => {
      const url = getChecksumsUrl(config, '0.1.4');

      expect(url).toBe(
        'https://github.com/niklub/rulefy/releases/download/v0.1.4/checksums.txt'
      );
    });

    it('should handle different versions in URLs', () => {
      const url1 = getBinaryDownloadUrl(config, '1.2.3', 'rulefy-linux-amd64');
      expect(url1).toContain('/v1.2.3/');

      const url2 = getChecksumsUrl(config, '2.0.0');
      expect(url2).toContain('/v2.0.0/');
    });

    it('should handle different binary names', () => {
      const url1 = getBinaryDownloadUrl(config, '0.1.4', 'rulefy-darwin-arm64');
      expect(url1).toContain('rulefy-darwin-arm64');

      const url2 = getBinaryDownloadUrl(
        config,
        '0.1.4',
        'rulefy-windows-amd64.exe'
      );
      expect(url2).toContain('rulefy-windows-amd64.exe');
    });

    it('should use custom GitHub URLs if configured', () => {
      const customConfig: BridgeConfig = {
        ...config,
        github: {
          owner: 'custom-owner',
          repo: 'custom-repo',
          apiBaseUrl: 'https://custom-api.github.com',
          releasesBaseUrl:
            'https://custom-github.com/custom-owner/custom-repo/releases/download',
        },
      };

      const apiUrl = getLatestReleaseUrl(customConfig);
      expect(apiUrl).toBe(
        'https://custom-api.github.com/repos/custom-owner/custom-repo/releases/latest'
      );

      const downloadUrl = getBinaryDownloadUrl(
        customConfig,
        '0.1.4',
        'rulefy-darwin-arm64'
      );
      expect(downloadUrl).toBe(
        'https://custom-github.com/custom-owner/custom-repo/releases/download/v0.1.4/rulefy-darwin-arm64'
      );
    });
  });

  describe('Configuration validation', () => {
    it('should have valid timeout values', () => {
      const config = loadBridgeConfig();

      expect(config.download.timeoutMs).toBeGreaterThan(0);
      expect(config.download.maxRetries).toBeGreaterThan(0);
      expect(config.download.retryDelayMs).toBeGreaterThan(0);
    });

    it('should have valid version strings', () => {
      const config = loadBridgeConfig();

      expect(config.version.currentTypeScriptVersion).toMatch(/^\d+\.\d+\.\d+$/);
      expect(config.version.minimumGoVersion).toMatch(/^\d+\.\d+\.\d+$/);
    });

    it('should have boolean feature flags', () => {
      const config = loadBridgeConfig();

      expect(typeof config.features.useGoBinary).toBe('boolean');
      expect(typeof config.features.strictVersionCheck).toBe('boolean');
      expect(typeof config.binary.fallbackToTypeScript).toBe('boolean');
      expect(typeof config.binary.autoUpdate).toBe('boolean');
    });

    it('should have absolute install directory path', () => {
      const config = loadBridgeConfig();

      expect(path.isAbsolute(config.binary.installDir)).toBe(true);
    });
  });

  describe('Environment override edge cases', () => {
    it('should handle RULEFY_USE_GO with invalid value', () => {
      process.env.RULEFY_USE_GO = 'maybe';

      const overrides = getEnvironmentOverrides();

      // Invalid value should be treated as falsy
      expect(overrides.useGoBinary).toBe(false);
    });

    it('should handle RULEFY_AUTO_UPDATE with invalid value', () => {
      process.env.RULEFY_AUTO_UPDATE = 'sometimes';

      const overrides = getEnvironmentOverrides();

      // Invalid value should be treated as falsy
      expect(overrides.autoUpdate).toBe(false);
    });

    it('should handle relative paths in RULEFY_BINARY_PATH', () => {
      process.env.RULEFY_BINARY_PATH = './relative/path';

      const overrides = getEnvironmentOverrides();

      // Relative paths should be passed through as-is
      expect(overrides.binaryPath).toBe('./relative/path');
    });

    it('should handle tilde-only path', () => {
      process.env.RULEFY_BINARY_PATH = '~';

      const overrides = getEnvironmentOverrides();

      expect(overrides.binaryPath).toBe(homedir());
    });
  });
});
