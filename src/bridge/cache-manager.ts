import { homedir } from 'node:os';
import path from 'node:path';
import { createHash } from 'node:crypto';
import {
  mkdir,
  readFile,
  writeFile,
  readdir,
  stat,
  rm,
  copyFile,
  access,
} from 'node:fs/promises';
import { constants } from 'node:fs';

/**
 * Metadata for a cached binary version
 */
export interface CacheEntry {
  /** Version string (e.g., "0.1.4") */
  version: string;
  /** ISO timestamp when binary was downloaded */
  downloadedAt: string;
  /** ISO timestamp when binary was last used */
  lastUsedAt: string;
  /** Size in bytes */
  size: number;
  /** SHA-256 checksum for integrity verification */
  checksum: string;
}

/**
 * Cache index structure stored in cache.json
 */
interface CacheIndex {
  /** Map of version to cache metadata */
  entries: Record<string, CacheEntry>;
  /** Last cleanup timestamp */
  lastCleanup?: string;
}

/**
 * Manages cache for downloaded Rulefy Go binaries.
 * Implements LRU (Least Recently Used) cleanup policy.
 *
 * Cache structure:
 * ~/.rulefy/
 * ├── bin/                    # Installed binaries
 * │   └── rulefy-darwin-arm64
 * ├── cache/                  # Cached downloads
 * │   ├── 0.1.4/
 * │   │   ├── binary
 * │   │   └── metadata.json
 * │   ├── 0.1.5/
 * │   │   ├── binary
 * │   │   └── metadata.json
 * │   └── cache.json         # Cache index
 * └── config.json            # User config
 */
export class CacheManager {
  /**
   * Get the cache directory path.
   * Returns: ~/.rulefy/cache/
   *
   * @returns Absolute path to cache directory
   */
  getCacheDir(): string {
    return path.join(homedir(), '.rulefy', 'cache');
  }

  /**
   * Get the path to a specific version's cache directory.
   *
   * @param version - Version string (e.g., "0.1.4")
   * @returns Path to version-specific cache directory
   */
  private getCachePath(version: string): string {
    return path.join(this.getCacheDir(), version);
  }

  /**
   * Get the path to a cached binary file.
   *
   * @param version - Version string
   * @returns Path to cached binary
   */
  private getBinaryPath(version: string): string {
    return path.join(this.getCachePath(version), 'binary');
  }

  /**
   * Get the path to a version's metadata file.
   *
   * @param version - Version string
   * @returns Path to metadata.json
   */
  private getMetadataPath(version: string): string {
    return path.join(this.getCachePath(version), 'metadata.json');
  }

  /**
   * Get the path to the cache index file.
   *
   * @returns Path to cache.json
   */
  private getIndexPath(): string {
    return path.join(this.getCacheDir(), 'cache.json');
  }

  /**
   * Load the cache index.
   * Creates empty index if file doesn't exist.
   *
   * @returns Cache index
   */
  private async loadIndex(): Promise<CacheIndex> {
    try {
      const indexPath = this.getIndexPath();
      const content = await readFile(indexPath, 'utf-8');
      return JSON.parse(content);
    } catch (error) {
      // Return empty index if file doesn't exist or is invalid
      return { entries: {} };
    }
  }

  /**
   * Save the cache index.
   *
   * @param index - Cache index to save
   */
  private async saveIndex(index: CacheIndex): Promise<void> {
    await mkdir(this.getCacheDir(), { recursive: true });
    const indexPath = this.getIndexPath();
    await writeFile(indexPath, JSON.stringify(index, null, 2), 'utf-8');
  }

  /**
   * Calculate SHA-256 checksum of a file.
   *
   * @param filePath - Path to file
   * @returns Hex-encoded checksum
   */
  private async calculateChecksum(filePath: string): Promise<string> {
    const content = await readFile(filePath);
    const hash = createHash('sha256');
    hash.update(content);
    return hash.digest('hex');
  }

  /**
   * Verify cached binary integrity.
   * Checks that file exists and checksum matches.
   *
   * @param binaryPath - Path to binary
   * @param expectedChecksum - Expected SHA-256 checksum
   * @returns true if valid, false otherwise
   */
  private async verifyCached(
    binaryPath: string,
    expectedChecksum: string
  ): Promise<boolean> {
    try {
      // Check file exists and is readable
      await access(binaryPath, constants.R_OK);

      // Calculate and compare checksum
      const actualChecksum = await this.calculateChecksum(binaryPath);
      return actualChecksum === expectedChecksum;
    } catch (error) {
      return false;
    }
  }

  /**
   * Get cached binary for version.
   * Returns path if exists and passes integrity check, null otherwise.
   *
   * @param version - Version string (e.g., "0.1.4")
   * @returns Path to cached binary or null if not available
   */
  async getCachedBinary(version: string): Promise<string | null> {
    try {
      const index = await this.loadIndex();
      const entry = index.entries[version];

      if (!entry) {
        return null;
      }

      const binaryPath = this.getBinaryPath(version);

      // Verify integrity
      const isValid = await this.verifyCached(binaryPath, entry.checksum);
      if (!isValid) {
        // Remove invalid cache entry
        await this.removeCacheEntry(version);
        return null;
      }

      // Update last used timestamp
      await this.updateLastUsed(version);

      return binaryPath;
    } catch (error) {
      return null;
    }
  }

  /**
   * Store binary in cache.
   * Saves with version tag and checksum for integrity verification.
   *
   * @param binaryPath - Path to binary file to cache
   * @param version - Version string
   * @param checksum - SHA-256 checksum (optional - will calculate if not provided)
   */
  async cacheBinary(
    binaryPath: string,
    version: string,
    checksum?: string
  ): Promise<void> {
    // Ensure cache directory exists
    const versionCacheDir = this.getCachePath(version);
    await mkdir(versionCacheDir, { recursive: true });

    // Calculate checksum if not provided
    const finalChecksum = checksum || (await this.calculateChecksum(binaryPath));

    // Copy binary to cache
    const cachedBinaryPath = this.getBinaryPath(version);
    await copyFile(binaryPath, cachedBinaryPath);

    // Get file stats
    const stats = await stat(cachedBinaryPath);
    const now = new Date().toISOString();

    // Create cache entry
    const entry: CacheEntry = {
      version,
      downloadedAt: now,
      lastUsedAt: now,
      size: stats.size,
      checksum: finalChecksum,
    };

    // Save metadata
    const metadataPath = this.getMetadataPath(version);
    await writeFile(metadataPath, JSON.stringify(entry, null, 2), 'utf-8');

    // Update index
    const index = await this.loadIndex();
    index.entries[version] = entry;
    await this.saveIndex(index);
  }

  /**
   * Update last used timestamp for a cached version.
   * Helps LRU cleanup policy.
   *
   * @param version - Version string
   */
  private async updateLastUsed(version: string): Promise<void> {
    const index = await this.loadIndex();
    const entry = index.entries[version];

    if (entry) {
      entry.lastUsedAt = new Date().toISOString();
      index.entries[version] = entry;
      await this.saveIndex(index);

      // Update metadata file too
      const metadataPath = this.getMetadataPath(version);
      try {
        await writeFile(metadataPath, JSON.stringify(entry, null, 2), 'utf-8');
      } catch (error) {
        // Ignore metadata update errors
      }
    }
  }

  /**
   * List all cached binaries.
   * Returns metadata for each cached version.
   *
   * @returns Array of cache entries
   */
  async listCached(): Promise<CacheEntry[]> {
    try {
      const index = await this.loadIndex();
      return Object.values(index.entries);
    } catch (error) {
      return [];
    }
  }

  /**
   * Remove a specific cache entry.
   *
   * @param version - Version to remove
   */
  private async removeCacheEntry(version: string): Promise<void> {
    try {
      // Remove directory
      const versionPath = this.getCachePath(version);
      await rm(versionPath, { recursive: true, force: true });

      // Update index
      const index = await this.loadIndex();
      delete index.entries[version];
      await this.saveIndex(index);
    } catch (error) {
      // Ignore removal errors
    }
  }

  /**
   * Clean old cached binaries.
   * Keeps latest N versions based on last used timestamp (LRU policy).
   *
   * @param keepCount - Number of versions to keep (default: 3)
   * @returns Number of entries removed
   */
  async cleanup(keepCount: number = 3): Promise<number> {
    try {
      const cached = await this.listCached();

      // Sort by last used (most recent first)
      cached.sort(
        (a, b) =>
          new Date(b.lastUsedAt).getTime() - new Date(a.lastUsedAt).getTime()
      );

      // Determine which entries to remove
      const toRemove = cached.slice(keepCount);
      let removed = 0;

      // Remove old versions
      for (const entry of toRemove) {
        await this.removeCacheEntry(entry.version);
        removed++;
      }

      // Update last cleanup timestamp
      if (removed > 0) {
        const index = await this.loadIndex();
        index.lastCleanup = new Date().toISOString();
        await this.saveIndex(index);
      }

      return removed;
    } catch (error) {
      return 0;
    }
  }

  /**
   * Get total cache size.
   * Returns total disk space used by all cached binaries.
   *
   * @returns Size in bytes
   */
  async getCacheSize(): Promise<number> {
    try {
      const cached = await this.listCached();
      return cached.reduce((total, entry) => total + entry.size, 0);
    } catch (error) {
      return 0;
    }
  }

  /**
   * Clear all cache.
   * Removes all cached binaries and index.
   *
   * @returns Number of entries removed
   */
  async clearAll(): Promise<number> {
    try {
      const cached = await this.listCached();
      const count = cached.length;

      // Remove entire cache directory
      const cacheDir = this.getCacheDir();
      await rm(cacheDir, { recursive: true, force: true });

      return count;
    } catch (error) {
      return 0;
    }
  }

  /**
   * Get cache statistics.
   *
   * @returns Cache statistics
   */
  async getStats(): Promise<{
    totalEntries: number;
    totalSize: number;
    oldestEntry?: string;
    newestEntry?: string;
    lastCleanup?: string;
  }> {
    const cached = await this.listCached();
    const totalSize = await this.getCacheSize();
    const index = await this.loadIndex();

    // Find oldest and newest
    let oldest: CacheEntry | undefined;
    let newest: CacheEntry | undefined;

    for (const entry of cached) {
      const entryTime = new Date(entry.downloadedAt).getTime();

      if (!oldest || entryTime < new Date(oldest.downloadedAt).getTime()) {
        oldest = entry;
      }

      if (!newest || entryTime > new Date(newest.downloadedAt).getTime()) {
        newest = entry;
      }
    }

    return {
      totalEntries: cached.length,
      totalSize,
      oldestEntry: oldest?.version,
      newestEntry: newest?.version,
      lastCleanup: index.lastCleanup,
    };
  }
}
