/**
 * Output normalization utilities for comparing Go and TypeScript outputs.
 * Removes volatile fields (timestamps, paths, run IDs) to enable structural comparison.
 */

/**
 * OutputNormalizer handles normalization of various Rulefy output formats
 * to enable comparison between Go and TypeScript implementations.
 */
export class OutputNormalizer {
  /**
   * Normalize JSON manifest for comparison.
   * Removes timestamps, paths, and other volatile fields.
   *
   * @param content - Raw JSON manifest content
   * @returns Normalized content with volatile fields replaced
   */
  normalizeManifest(content: string): string {
    let normalized = content;

    // Normalize timestamps
    normalized = this.normalizeTimestamps(normalized);

    // Normalize run IDs
    normalized = this.normalizeRunIds(normalized);

    // Normalize absolute paths
    normalized = this.normalizeAbsolutePaths(normalized);

    return normalized;
  }

  /**
   * Normalize category output.
   * Removes timestamps and paths from category manifests.
   *
   * @param content - Raw category JSON content
   * @returns Normalized content
   */
  normalizeCategories(content: string): string {
    let normalized = content;

    // Normalize timestamps
    normalized = this.normalizeTimestamps(normalized);

    // Normalize file paths in rulePath fields
    normalized = this.normalizeAbsolutePaths(normalized);

    return normalized;
  }

  /**
   * Normalize aggregation output.
   * Removes timestamps and paths from aggregation results.
   *
   * @param content - Raw aggregation JSON content
   * @returns Normalized content
   */
  normalizeAggregation(content: string): string {
    let normalized = content;

    // Normalize timestamps
    normalized = this.normalizeTimestamps(normalized);

    // Normalize paths
    normalized = this.normalizeAbsolutePaths(normalized);

    return normalized;
  }

  /**
   * Normalize file paths in output.
   * Replaces absolute paths with placeholders.
   *
   * @param content - Content with paths
   * @param sourceDir - Source directory to replace (optional)
   * @param outputDir - Output directory to replace (optional)
   * @returns Content with normalized paths
   */
  normalizePaths(
    content: string,
    sourceDir?: string,
    outputDir?: string
  ): string {
    let normalized = content;

    // Replace specific directories first (most specific to least specific)
    if (outputDir) {
      const escapedOutputDir = this.escapeRegex(outputDir);
      normalized = normalized.replace(
        new RegExp(`"${escapedOutputDir}[^"]*"`, 'g'),
        '"<OUTPUT_DIR>"'
      );
    }

    if (sourceDir) {
      const escapedSourceDir = this.escapeRegex(sourceDir);
      normalized = normalized.replace(
        new RegExp(`"${escapedSourceDir}[^"]*"`, 'g'),
        '"<SOURCE_DIR>"'
      );
    }

    // Then replace generic absolute paths
    normalized = this.normalizeAbsolutePaths(normalized);

    return normalized;
  }

  /**
   * Normalize timestamps.
   * Replaces ISO 8601 timestamps with placeholder.
   *
   * @param content - Content with timestamps
   * @returns Content with normalized timestamps
   */
  normalizeTimestamps(content: string): string {
    // Match ISO 8601 timestamps: "2025-01-14T12:34:56.789Z"
    return content.replace(
      /"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z"/g,
      '"<TIMESTAMP>"'
    );
  }

  /**
   * Normalize run IDs.
   * Replaces run-YYYYMMDD-HHMMSS with placeholder.
   *
   * @param content - Content with run IDs
   * @returns Content with normalized run IDs
   */
  normalizeRunIds(content: string): string {
    // Match run IDs: "run-20250114-123456"
    return content.replace(/"run-\d{8}-\d{6}"/g, '"<RUN_ID>"');
  }

  /**
   * Normalize absolute paths.
   * Replaces absolute Unix and Windows paths with placeholder.
   *
   * @param content - Content with absolute paths
   * @returns Content with normalized paths
   */
  private normalizeAbsolutePaths(content: string): string {
    let normalized = content;

    // Unix absolute paths: "/Users/...", "/home/...", "/var/..."
    normalized = normalized.replace(/"\/[^"]+"/g, (match) => {
      // Don't replace if it looks like a URL
      if (match.includes('://')) {
        return match;
      }
      return '"<ABS_PATH>"';
    });

    // Windows absolute paths: "C:\Users\...", "D:\..."
    normalized = normalized.replace(/"[A-Z]:\\[^"]+"/g, '"<ABS_PATH>"');

    return normalized;
  }

  /**
   * Escape special regex characters in a string.
   *
   * @param str - String to escape
   * @returns Escaped string safe for use in RegExp
   */
  private escapeRegex(str: string): string {
    return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  }

  /**
   * Deep compare normalized JSON objects.
   * Returns array of difference descriptions.
   *
   * @param obj1 - First object to compare
   * @param obj2 - Second object to compare
   * @param path - Current path in object tree (for error messages)
   * @returns Array of difference descriptions (empty if equal)
   */
  deepCompare(obj1: any, obj2: any, path: string[] = []): string[] {
    const differences: string[] = [];

    // Handle null/undefined
    if (obj1 === null || obj1 === undefined) {
      if (obj2 !== null && obj2 !== undefined) {
        differences.push(
          this.formatDiff(path, obj1, obj2, 'null/undefined mismatch')
        );
      }
      return differences;
    }

    if (obj2 === null || obj2 === undefined) {
      differences.push(
        this.formatDiff(path, obj1, obj2, 'null/undefined mismatch')
      );
      return differences;
    }

    // Handle different types
    const type1 = typeof obj1;
    const type2 = typeof obj2;

    if (type1 !== type2) {
      differences.push(this.formatDiff(path, obj1, obj2, 'type mismatch'));
      return differences;
    }

    // Handle arrays
    if (Array.isArray(obj1)) {
      if (!Array.isArray(obj2)) {
        differences.push(
          this.formatDiff(path, 'array', 'non-array', 'array mismatch')
        );
        return differences;
      }

      if (obj1.length !== obj2.length) {
        differences.push(
          this.formatDiff(
            path,
            `array[${obj1.length}]`,
            `array[${obj2.length}]`,
            'array length mismatch'
          )
        );
      }

      const minLength = Math.min(obj1.length, obj2.length);
      for (let i = 0; i < minLength; i++) {
        const arrayDiffs = this.deepCompare(obj1[i], obj2[i], [
          ...path,
          `[${i}]`,
        ]);
        differences.push(...arrayDiffs);
      }

      return differences;
    }

    // Handle objects
    if (type1 === 'object') {
      const keys1 = Object.keys(obj1).sort();
      const keys2 = Object.keys(obj2).sort();

      // Check for missing keys
      const missingInObj2 = keys1.filter((k) => !(k in obj2));
      const missingInObj1 = keys2.filter((k) => !(k in obj1));

      for (const key of missingInObj2) {
        differences.push(
          this.formatDiff([...path, key], obj1[key], undefined, 'missing in second object')
        );
      }

      for (const key of missingInObj1) {
        differences.push(
          this.formatDiff([...path, key], undefined, obj2[key], 'missing in first object')
        );
      }

      // Compare common keys
      const commonKeys = keys1.filter((k) => k in obj2);
      for (const key of commonKeys) {
        const nestedDiffs = this.deepCompare(obj1[key], obj2[key], [
          ...path,
          key,
        ]);
        differences.push(...nestedDiffs);
      }

      return differences;
    }

    // Handle primitives
    if (obj1 !== obj2) {
      differences.push(this.formatDiff(path, obj1, obj2, 'value mismatch'));
    }

    return differences;
  }

  /**
   * Format a difference message.
   *
   * @param path - Path to the differing value
   * @param expected - Expected value
   * @param actual - Actual value
   * @param reason - Reason for the difference
   * @returns Formatted difference message
   */
  private formatDiff(
    path: string[],
    expected: any,
    actual: any,
    reason: string
  ): string {
    const pathStr = path.length > 0 ? path.join('.') : 'root';
    const expectedStr = this.formatValue(expected);
    const actualStr = this.formatValue(actual);
    return `At ${pathStr}: ${reason} (expected: ${expectedStr}, actual: ${actualStr})`;
  }

  /**
   * Format a value for display in error messages.
   *
   * @param value - Value to format
   * @returns Formatted string representation
   */
  private formatValue(value: any): string {
    if (value === null) return 'null';
    if (value === undefined) return 'undefined';
    if (typeof value === 'string') return `"${value}"`;
    if (typeof value === 'object') {
      if (Array.isArray(value)) {
        return `array[${value.length}]`;
      }
      return `object{${Object.keys(value).length} keys}`;
    }
    return String(value);
  }
}
