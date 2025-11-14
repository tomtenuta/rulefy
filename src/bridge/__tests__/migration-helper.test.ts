import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { MigrationHelper, MigrationStatus, DiagnosticReport } from '../migration-helper.js';
import { createBinaryDetector } from '../binary-detector.js';
import { BinaryManager } from '../binary-manager.js';
import process from 'node:process';

// Mock modules
vi.mock('../binary-detector.js');
vi.mock('../binary-manager.js');
vi.mock('node:https');
vi.mock('node:child_process');
vi.mock('node:fs/promises');

describe('MigrationHelper', () => {
  let helper: MigrationHelper;
  let originalEnv: NodeJS.ProcessEnv;

  beforeEach(() => {
    // Save original environment
    originalEnv = { ...process.env };

    // Create fresh helper instance
    helper = new MigrationHelper();

    // Clear all mocks
    vi.clearAllMocks();
  });

  afterEach(() => {
    // Restore environment
    process.env = originalEnv;
  });

  describe('getStatus', () => {
    it('should detect when Go binary is available', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.4',
          isUsable: true,
        }),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      // Mock getLatestVersion
      const getLatestVersionSpy = vi
        .spyOn(helper as any, 'getLatestVersion')
        .mockResolvedValue('0.1.4');

      const status = await helper.getStatus();

      expect(status.binaryAvailable).toBe(true);
      expect(status.binaryVersion).toBe('0.1.4');
      expect(status.usingGoBinary).toBe(true);

      getLatestVersionSpy.mockRestore();
    });

    it('should detect when Go binary is not available', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      // Mock network methods
      const getLatestVersionSpy = vi
        .spyOn(helper as any, 'getLatestVersion')
        .mockResolvedValue(undefined);
      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(false);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(false);

      const status = await helper.getStatus();

      expect(status.binaryAvailable).toBe(false);
      expect(status.usingGoBinary).toBe(false);

      getLatestVersionSpy.mockRestore();
      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
    });

    it('should check for updates', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.4',
          isUsable: true,
        }),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      const getLatestVersionSpy = vi
        .spyOn(helper as any, 'getLatestVersion')
        .mockResolvedValue('0.1.5');

      const status = await helper.getStatus();

      expect(status.needsUpdate).toBe(true);
      expect(status.latestVersion).toBe('0.1.5');

      getLatestVersionSpy.mockRestore();
    });

    it('should provide recommendations', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      // Mock network methods
      const getLatestVersionSpy = vi
        .spyOn(helper as any, 'getLatestVersion')
        .mockResolvedValue('0.1.4');
      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);

      const status = await helper.getStatus();

      expect(status.recommendations.length).toBeGreaterThan(0);
      expect(status.recommendations[0]).toContain('performance');

      getLatestVersionSpy.mockRestore();
      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
    });

    it('should check compatibility', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.4',
          isUsable: true,
        }),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      // Mock network methods
      const getLatestVersionSpy = vi
        .spyOn(helper as any, 'getLatestVersion')
        .mockResolvedValue('0.2.0');
      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);

      const status = await helper.getStatus();

      expect(status.compatibilityStatus).toBeDefined();
      expect(['compatible', 'incompatible', 'unknown']).toContain(
        status.compatibilityStatus
      );

      getLatestVersionSpy.mockRestore();
      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
    });

    it('should respect RULEFY_USE_GO=false', async () => {
      process.env.RULEFY_USE_GO = 'false';

      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.4',
          isUsable: true,
        }),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      // Mock network methods
      const getLatestVersionSpy = vi
        .spyOn(helper as any, 'getLatestVersion')
        .mockResolvedValue('0.1.4');
      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);

      const status = await helper.getStatus();

      expect(status.usingGoBinary).toBe(false);
      expect(status.binaryAvailable).toBe(true); // Binary exists but not used

      getLatestVersionSpy.mockRestore();
      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
    });
  });

  describe('runDiagnostics', () => {
    it('should check binary availability', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.4',
          isUsable: true,
        }),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      // Mock utility methods to avoid actual system calls
      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);
      const getNpmVersionSpy = vi
        .spyOn(helper as any, 'getNpmVersion')
        .mockResolvedValue('8.0.0');

      const report = await helper.runDiagnostics();

      expect(report.binaryPath).toBe('/path/to/binary');
      expect(report.binaryExists).toBe(true);
      expect(report.binaryExecutable).toBe(true);

      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
      getNpmVersionSpy.mockRestore();
    });

    it('should check network connectivity', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      // Mock network checks
      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);

      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);

      const getNpmVersionSpy = vi
        .spyOn(helper as any, 'getNpmVersion')
        .mockResolvedValue('8.0.0');

      const report = await helper.runDiagnostics();

      expect(report.networkAvailable).toBe(true);
      expect(report.canReachGitHub).toBe(true);

      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
      getNpmVersionSpy.mockRestore();
    });

    it('should check permissions', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.4',
          isUsable: false, // Not executable
        }),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);
      const getNpmVersionSpy = vi
        .spyOn(helper as any, 'getNpmVersion')
        .mockResolvedValue('8.0.0');

      const report = await helper.runDiagnostics();

      expect(report.binaryExists).toBe(true);
      expect(report.binaryExecutable).toBe(false);

      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
      getNpmVersionSpy.mockRestore();
    });

    it('should detect environment variables', async () => {
      process.env.RULEFY_USE_GO = 'true';
      process.env.RULEFY_DEBUG = 'true';

      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);
      const getNpmVersionSpy = vi
        .spyOn(helper as any, 'getNpmVersion')
        .mockResolvedValue('8.0.0');

      const report = await helper.runDiagnostics();

      expect(report.environment.RULEFY_USE_GO).toBe('true');
      expect(report.environment.RULEFY_DEBUG).toBe('true');

      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
      getNpmVersionSpy.mockRestore();
    });

    it('should generate issues and fixes', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);
      const getNpmVersionSpy = vi
        .spyOn(helper as any, 'getNpmVersion')
        .mockResolvedValue('8.0.0');

      const report = await helper.runDiagnostics();

      expect(report.issues).toContain('Go binary not found');
      expect(report.fixes.length).toBeGreaterThan(0);

      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
      getNpmVersionSpy.mockRestore();
    });

    it('should include system information', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);
      const getNpmVersionSpy = vi
        .spyOn(helper as any, 'getNpmVersion')
        .mockResolvedValue('8.0.0');

      const report = await helper.runDiagnostics();

      expect(report.timestamp).toBeDefined();
      expect(report.platform).toBe(process.platform);
      expect(report.arch).toBe(process.arch);
      expect(report.nodeVersion).toBe(process.version);

      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
      getNpmVersionSpy.mockRestore();
    });

    it('should detect binary not executable issue', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue({
          path: '/path/to/binary',
          version: '0.1.4',
          isUsable: false,
        }),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);
      const getNpmVersionSpy = vi
        .spyOn(helper as any, 'getNpmVersion')
        .mockResolvedValue('8.0.0');

      const report = await helper.runDiagnostics();

      expect(report.issues).toContain('Binary exists but is not executable');
      expect(report.fixes.some((fix) => fix.includes('chmod'))).toBe(true);

      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
      getNpmVersionSpy.mockRestore();
    });

    it('should detect network issues', async () => {
      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(false);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(false);
      const getNpmVersionSpy = vi
        .spyOn(helper as any, 'getNpmVersion')
        .mockResolvedValue('8.0.0');

      const report = await helper.runDiagnostics();

      expect(report.issues).toContain('Network is not available');
      expect(report.networkAvailable).toBe(false);

      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
      getNpmVersionSpy.mockRestore();
    });

    it('should detect RULEFY_USE_GO=false', async () => {
      process.env.RULEFY_USE_GO = 'false';

      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      // Mock network checks to avoid actual network calls
      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);
      const getNpmVersionSpy = vi
        .spyOn(helper as any, 'getNpmVersion')
        .mockResolvedValue('8.0.0');

      const report = await helper.runDiagnostics();

      expect(report.issues).toContain(
        'Go binary is disabled via RULEFY_USE_GO=false'
      );

      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
      getNpmVersionSpy.mockRestore();
    });

    it('should detect RULEFY_SKIP_BINARY_DOWNLOAD=true', async () => {
      process.env.RULEFY_SKIP_BINARY_DOWNLOAD = 'true';

      const mockManager = {
        getPlatformInfo: vi.fn().mockReturnValue({
          os: 'darwin',
          arch: 'arm64',
          binaryName: 'rulefy-darwin-arm64',
        }),
      };
      vi.mocked(BinaryManager).mockImplementation(() => mockManager as any);

      const mockDetector = {
        findBinary: vi.fn().mockResolvedValue(null),
      };
      vi.mocked(createBinaryDetector).mockReturnValue(mockDetector as any);

      helper = new MigrationHelper();

      // Mock network checks to avoid actual network calls
      const checkNetworkSpy = vi
        .spyOn(helper as any, 'checkNetworkAvailability')
        .mockResolvedValue(true);
      const checkGitHubSpy = vi
        .spyOn(helper as any, 'checkGitHubReachability')
        .mockResolvedValue(true);
      const getNpmVersionSpy = vi
        .spyOn(helper as any, 'getNpmVersion')
        .mockResolvedValue('8.0.0');

      const report = await helper.runDiagnostics();

      expect(report.issues).toContain(
        'Binary download is skipped via RULEFY_SKIP_BINARY_DOWNLOAD=true'
      );

      checkNetworkSpy.mockRestore();
      checkGitHubSpy.mockRestore();
      getNpmVersionSpy.mockRestore();
    });
  });

  describe('formatStatus', () => {
    it('should format status nicely', () => {
      const status: MigrationStatus = {
        usingGoBinary: true,
        binaryAvailable: true,
        binaryVersion: '0.1.4',
        latestVersion: '0.1.4',
        needsUpdate: false,
        typeScriptVersion: '0.1.4',
        compatibilityStatus: 'compatible',
        recommendations: [],
      };

      const formatted = helper.formatStatus(status);

      expect(formatted).toContain('Go (Native)');
      expect(formatted).toContain('0.1.4');
      expect(formatted).toContain('COMPATIBLE');
    });

    it('should show version info', () => {
      const status: MigrationStatus = {
        usingGoBinary: false,
        binaryAvailable: false,
        needsUpdate: false,
        typeScriptVersion: '0.1.4',
        compatibilityStatus: 'unknown',
        recommendations: [],
      };

      const formatted = helper.formatStatus(status);

      expect(formatted).toContain('TypeScript');
      expect(formatted).toContain('0.1.4');
    });

    it('should show compatibility status', () => {
      const status: MigrationStatus = {
        usingGoBinary: true,
        binaryAvailable: true,
        binaryVersion: '0.1.3',
        latestVersion: '0.1.4',
        needsUpdate: true,
        typeScriptVersion: '0.1.4',
        compatibilityStatus: 'incompatible',
        recommendations: [],
      };

      const formatted = helper.formatStatus(status);

      expect(formatted).toContain('INCOMPATIBLE');
    });
  });

  describe('generateReport', () => {
    it('should generate comprehensive report', () => {
      const status: MigrationStatus = {
        usingGoBinary: true,
        binaryAvailable: true,
        binaryVersion: '0.1.4',
        latestVersion: '0.1.4',
        needsUpdate: false,
        typeScriptVersion: '0.1.4',
        compatibilityStatus: 'compatible',
        recommendations: ['Everything is up to date'],
      };

      const report = helper.generateReport(status);

      expect(report).toContain('Migration Status Report');
      expect(report).toContain('Go (Native)');
      expect(report).toContain('compatible');
      expect(report).toContain('Everything is up to date');
    });

    it('should show update available section', () => {
      const status: MigrationStatus = {
        usingGoBinary: true,
        binaryAvailable: true,
        binaryVersion: '0.1.4',
        latestVersion: '0.1.5',
        needsUpdate: true,
        typeScriptVersion: '0.1.4',
        compatibilityStatus: 'compatible',
        recommendations: [],
      };

      const report = helper.generateReport(status);

      expect(report).toContain('Update Available');
      expect(report).toContain('0.1.5');
    });

    it('should show performance comparison', () => {
      const status: MigrationStatus = {
        usingGoBinary: false,
        binaryAvailable: false,
        needsUpdate: false,
        typeScriptVersion: '0.1.4',
        compatibilityStatus: 'unknown',
        recommendations: [],
      };

      const report = helper.generateReport(status);

      expect(report).toContain('Performance');
      expect(report).toContain('TypeScript implementation');
    });
  });

  describe('getRecommendations', () => {
    it('should recommend download if binary not available', () => {
      const status: MigrationStatus = {
        usingGoBinary: false,
        binaryAvailable: false,
        needsUpdate: false,
        typeScriptVersion: '0.1.4',
        compatibilityStatus: 'unknown',
        recommendations: [],
      };

      const recommendations = (helper as any).getRecommendations(status);

      expect(recommendations.length).toBeGreaterThan(0);
      expect(recommendations[0]).toContain('performance');
    });

    it('should recommend update if available', () => {
      const status: MigrationStatus = {
        usingGoBinary: true,
        binaryAvailable: true,
        binaryVersion: '0.1.4',
        latestVersion: '0.1.5',
        needsUpdate: true,
        typeScriptVersion: '0.1.4',
        compatibilityStatus: 'compatible',
        recommendations: [],
      };

      const recommendations = (helper as any).getRecommendations(status);

      expect(recommendations.some((r) => r.includes('0.1.5'))).toBe(true);
    });

    it('should warn about incompatibility', () => {
      const status: MigrationStatus = {
        usingGoBinary: true,
        binaryAvailable: true,
        binaryVersion: '0.1.3',
        latestVersion: '0.1.4',
        needsUpdate: true,
        typeScriptVersion: '0.1.4',
        compatibilityStatus: 'incompatible',
        recommendations: [],
      };

      const recommendations = (helper as any).getRecommendations(status);

      expect(
        recommendations.some((r) => r.toLowerCase().includes('compatibility'))
      ).toBe(true);
    });

    it('should acknowledge when everything is good', () => {
      const status: MigrationStatus = {
        usingGoBinary: true,
        binaryAvailable: true,
        binaryVersion: '0.1.4',
        latestVersion: '0.1.4',
        needsUpdate: false,
        typeScriptVersion: '0.1.4',
        compatibilityStatus: 'compatible',
        recommendations: [],
      };

      const recommendations = (helper as any).getRecommendations(status);

      expect(
        recommendations.some((r) => r.toLowerCase().includes('up to date'))
      ).toBe(true);
    });
  });

  describe('shouldUpdate', () => {
    it('should return true when update available', () => {
      const result = (helper as any).shouldUpdate('0.1.4', '0.1.5');
      expect(result).toBe(true);
    });

    it('should return false when current is latest', () => {
      const result = (helper as any).shouldUpdate('0.1.5', '0.1.5');
      expect(result).toBe(false);
    });

    it('should return false when current is newer', () => {
      const result = (helper as any).shouldUpdate('0.1.6', '0.1.5');
      expect(result).toBe(false);
    });

    it('should handle major version differences', () => {
      const result = (helper as any).shouldUpdate('0.1.4', '1.0.0');
      expect(result).toBe(true);
    });

    it('should return false if versions are undefined', () => {
      const result = (helper as any).shouldUpdate(undefined, '0.1.5');
      expect(result).toBe(false);
    });
  });

  describe('checkCompatibility', () => {
    it('should return compatible for same major.minor', async () => {
      const result = await (helper as any).checkCompatibility('0.1.4', '0.1.5');
      expect(result).toBe('compatible');
    });

    it('should return incompatible for different major.minor', async () => {
      const result = await (helper as any).checkCompatibility('0.1.4', '0.2.0');
      expect(result).toBe('incompatible');
    });

    it('should return unknown if Go version is undefined', async () => {
      const result = await (helper as any).checkCompatibility('0.1.4', undefined);
      expect(result).toBe('unknown');
    });
  });
});
