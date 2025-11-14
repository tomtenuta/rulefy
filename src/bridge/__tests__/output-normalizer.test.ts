/**
 * Tests for OutputNormalizer
 */

import { describe, it, expect } from 'vitest';
import { OutputNormalizer } from '../output-normalizer.js';

describe('OutputNormalizer', () => {
  const normalizer = new OutputNormalizer();

  describe('normalizeTimestamps', () => {
    it('should replace ISO 8601 timestamps', () => {
      const input = '{"createdAt":"2025-01-14T12:34:56.789Z"}';
      const result = normalizer.normalizeTimestamps(input);
      expect(result).toBe('{"createdAt":"<TIMESTAMP>"}');
    });

    it('should handle multiple timestamps', () => {
      const input =
        '{"created":"2025-01-14T12:34:56.789Z","updated":"2025-01-15T09:00:00.000Z"}';
      const result = normalizer.normalizeTimestamps(input);
      expect(result).toBe('{"created":"<TIMESTAMP>","updated":"<TIMESTAMP>"}');
    });

    it('should preserve non-timestamp content', () => {
      const input = '{"name":"test","value":123}';
      const result = normalizer.normalizeTimestamps(input);
      expect(result).toBe(input);
    });

    it('should handle timestamps in arrays', () => {
      const input = '["2025-01-14T12:34:56.789Z","2025-01-15T09:00:00.000Z"]';
      const result = normalizer.normalizeTimestamps(input);
      expect(result).toBe('["<TIMESTAMP>","<TIMESTAMP>"]');
    });
  });

  describe('normalizeRunIds', () => {
    it('should normalize run IDs', () => {
      const input = '{"runId":"run-20250114-123456"}';
      const result = normalizer.normalizeRunIds(input);
      expect(result).toBe('{"runId":"<RUN_ID>"}');
    });

    it('should handle multiple run IDs', () => {
      const input =
        '{"current":"run-20250114-123456","previous":"run-20250113-090000"}';
      const result = normalizer.normalizeRunIds(input);
      expect(result).toBe('{"current":"<RUN_ID>","previous":"<RUN_ID>"}');
    });

    it('should preserve non-run-id content', () => {
      const input = '{"id":"custom-id-123","name":"test"}';
      const result = normalizer.normalizeRunIds(input);
      expect(result).toBe(input);
    });
  });

  describe('normalizePaths', () => {
    it('should replace absolute Unix paths', () => {
      const input = '{"path":"/Users/username/project/file.txt"}';
      const result = normalizer.normalizePaths(input);
      expect(result).toBe('{"path":"<ABS_PATH>"}');
    });

    it('should replace absolute Windows paths', () => {
      const input = '{"path":"C:\\\\Users\\\\username\\\\project\\\\file.txt"}';
      const result = normalizer.normalizePaths(input);
      expect(result).toBe('{"path":"<ABS_PATH>"}');
    });

    it('should not replace URLs', () => {
      const input = '{"url":"https://example.com/path/to/file"}';
      const result = normalizer.normalizePaths(input);
      expect(result).toBe(input);
    });

    it('should replace source dir paths', () => {
      const input = '{"path":"/Users/username/project/src/main.ts"}';
      const sourceDir = '/Users/username/project';
      const result = normalizer.normalizePaths(input, sourceDir);
      expect(result).toBe('{"path":"<SOURCE_DIR>"}');
    });

    it('should replace output dir paths', () => {
      const input = '{"path":"/Users/username/project/output/run-123/file.json"}';
      const outputDir = '/Users/username/project/output';
      const result = normalizer.normalizePaths(input, undefined, outputDir);
      expect(result).toBe('{"path":"<OUTPUT_DIR>"}');
    });

    it('should handle both source and output dirs', () => {
      const input =
        '{"source":"/Users/username/project/src","output":"/Users/username/project/output"}';
      const sourceDir = '/Users/username/project/src';
      const outputDir = '/Users/username/project/output';
      const result = normalizer.normalizePaths(input, sourceDir, outputDir);
      expect(result).toBe('{"source":"<SOURCE_DIR>","output":"<OUTPUT_DIR>"}');
    });
  });

  describe('normalizeManifest', () => {
    it('should normalize complete manifest', () => {
      const input = JSON.stringify({
        runId: 'run-20250114-123456',
        createdAt: '2025-01-14T12:34:56.789Z',
        outputDir: '/Users/username/project/output',
      });

      const result = normalizer.normalizeManifest(input);
      const parsed = JSON.parse(result);

      expect(parsed.runId).toBe('<RUN_ID>');
      expect(parsed.createdAt).toBe('<TIMESTAMP>');
      expect(parsed.outputDir).toBe('<ABS_PATH>');
    });

    it('should preserve structure while normalizing', () => {
      const input = JSON.stringify({
        runId: 'run-20250114-123456',
        createdAt: '2025-01-14T12:34:56.789Z',
        chunkCount: 5,
        options: {
          provider: 'claude',
          synthesisLevel: 8,
        },
      });

      const result = normalizer.normalizeManifest(input);
      const parsed = JSON.parse(result);

      expect(parsed.chunkCount).toBe(5);
      expect(parsed.options.provider).toBe('claude');
      expect(parsed.options.synthesisLevel).toBe(8);
    });
  });

  describe('normalizeCategories', () => {
    it('should normalize category manifest', () => {
      const input = JSON.stringify({
        generatedAt: '2025-01-14T12:35:30.456Z',
        categories: [
          {
            id: 'test',
            rulePath: '/Users/username/project/rules/test.md',
          },
        ],
      });

      const result = normalizer.normalizeCategories(input);
      const parsed = JSON.parse(result);

      expect(parsed.generatedAt).toBe('<TIMESTAMP>');
      expect(parsed.categories[0].rulePath).toBe('<ABS_PATH>');
    });
  });

  describe('normalizeAggregation', () => {
    it('should normalize aggregation data', () => {
      const input = JSON.stringify({
        generatedAt: '2025-01-14T12:40:00.000Z',
        clusters: [
          {
            id: 'cluster-1',
            sources: [
              {
                sourcePath: '/Users/username/project/src/file.ts',
              },
            ],
          },
        ],
      });

      const result = normalizer.normalizeAggregation(input);
      const parsed = JSON.parse(result);

      expect(parsed.generatedAt).toBe('<TIMESTAMP>');
      expect(parsed.clusters[0].sources[0].sourcePath).toBe('<ABS_PATH>');
    });
  });

  describe('deepCompare', () => {
    it('should return empty array for equal objects', () => {
      const obj1 = { name: 'test', value: 123 };
      const obj2 = { name: 'test', value: 123 };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs).toEqual([]);
    });

    it('should detect missing fields', () => {
      const obj1 = { name: 'test', value: 123 };
      const obj2 = { name: 'test' };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs.length).toBeGreaterThan(0);
      expect(diffs[0]).toContain('value');
      expect(diffs[0]).toContain('missing in second object');
    });

    it('should detect type mismatches', () => {
      const obj1 = { value: 123 };
      const obj2 = { value: '123' };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs.length).toBeGreaterThan(0);
      expect(diffs[0]).toContain('type mismatch');
    });

    it('should detect value differences', () => {
      const obj1 = { name: 'test1' };
      const obj2 = { name: 'test2' };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs.length).toBeGreaterThan(0);
      expect(diffs[0]).toContain('value mismatch');
    });

    it('should provide path information', () => {
      const obj1 = { nested: { value: 123 } };
      const obj2 = { nested: { value: 456 } };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs.length).toBeGreaterThan(0);
      expect(diffs[0]).toContain('nested.value');
    });

    it('should handle nested objects', () => {
      const obj1 = {
        level1: {
          level2: {
            level3: 'value1',
          },
        },
      };
      const obj2 = {
        level1: {
          level2: {
            level3: 'value2',
          },
        },
      };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs.length).toBeGreaterThan(0);
      expect(diffs[0]).toContain('level1.level2.level3');
    });

    it('should handle arrays', () => {
      const obj1 = { items: [1, 2, 3] };
      const obj2 = { items: [1, 2, 4] };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs.length).toBeGreaterThan(0);
      expect(diffs[0]).toContain('items.[2]');
    });

    it('should detect array length differences', () => {
      const obj1 = { items: [1, 2, 3] };
      const obj2 = { items: [1, 2] };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs.length).toBeGreaterThan(0);
      expect(diffs[0]).toContain('array length mismatch');
    });

    it('should handle null values', () => {
      const obj1 = { value: null };
      const obj2 = { value: null };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs).toEqual([]);
    });

    it('should detect null vs missing key', () => {
      const obj1 = { value: null };
      const obj2 = {}; // Missing value key

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs.length).toBeGreaterThan(0);
    });

    it('should handle complex nested structures', () => {
      const obj1 = {
        runId: 'run-123',
        categories: [
          { id: 'cat1', items: ['a', 'b'] },
          { id: 'cat2', items: ['c', 'd'] },
        ],
      };
      const obj2 = {
        runId: 'run-123',
        categories: [
          { id: 'cat1', items: ['a', 'b'] },
          { id: 'cat2', items: ['c', 'd'] },
        ],
      };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs).toEqual([]);
    });

    it('should detect differences in arrays of objects', () => {
      const obj1 = {
        categories: [{ id: 'cat1', name: 'Category 1' }],
      };
      const obj2 = {
        categories: [{ id: 'cat1', name: 'Category 2' }],
      };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs.length).toBeGreaterThan(0);
      expect(diffs[0]).toContain('categories.[0].name');
    });

    it('should handle mixed data types', () => {
      const obj1 = {
        string: 'value',
        number: 123,
        boolean: true,
        null: null,
        array: [1, 2, 3],
        object: { nested: 'value' },
      };
      const obj2 = {
        string: 'value',
        number: 123,
        boolean: true,
        null: null,
        array: [1, 2, 3],
        object: { nested: 'value' },
      };

      const diffs = normalizer.deepCompare(obj1, obj2);
      expect(diffs).toEqual([]);
    });
  });
});
