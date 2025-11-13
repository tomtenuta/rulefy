import { createHash } from 'node:crypto';
import fs from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
import pc from 'picocolors';
import { countTokens } from '../utils/tokenCounter.js';

export type SpecDocumentType = 'docsearch-json' | 'markdown';

export interface SpecSegment {
  id: string;
  title: string;
  location?: string;
  tags: string[];
  content: string;
  tokenEstimate: number;
  metadata?: Record<string, unknown>;
}

export interface SpecManifest {
  version: number;
  id: string;
  title: string;
  description?: string;
  tags: string[];
  docType: SpecDocumentType;
  createdAt: string;
  updatedAt: string;
  segmentsPath: string;
  segmentsFile: string;
  stats: {
    segmentCount: number;
    tokenEstimate: number;
  };
  source: {
    path: string;
    uri: string;
    checksum: string;
    size: number;
    modifiedTime?: string;
  };
  metadata?: Record<string, unknown>;
}

export interface SpecRegistrationOptions {
  id: string;
  sourcePath: string;
  outputRoot?: string;
  title?: string;
  description?: string;
  tags?: string[];
  docType?: SpecDocumentType;
  metadata?: Record<string, unknown>;
  force?: boolean;
}

interface DocSearchEntry {
  location?: string;
  title?: string;
  text?: string;
}

interface DocSearchFile {
  config?: Record<string, unknown>;
  docs?: DocSearchEntry[];
}

interface ParsedSpec {
  docType: SpecDocumentType;
  title?: string;
  description?: string;
  tags?: string[];
  segments: SpecSegment[];
  metadata?: Record<string, unknown>;
}

export const DEFAULT_SPEC_ROOT = 'rulefy_specs';

export async function registerSpec(options: SpecRegistrationOptions): Promise<SpecManifest> {
  const outputRoot = options.outputRoot
    ? path.resolve(options.outputRoot)
    : path.join(process.cwd(), DEFAULT_SPEC_ROOT);

  const specId = slugify(options.id);
  const targetDir = path.join(outputRoot, specId);

  await fs.mkdir(targetDir, { recursive: true });

  const manifestPath = path.join(targetDir, 'manifest.json');
  if (!options.force && (await fileExists(manifestPath))) {
    throw new Error(
      `Spec "${specId}" already registered at ${manifestPath}. Use --force to overwrite.`,
    );
  }

  const resolvedSourcePath = path.resolve(options.sourcePath);
  const sourceBuffer = await fs.readFile(resolvedSourcePath);
  const sourceStat = await fs.stat(resolvedSourcePath);
  const sourceChecksum = createHash('sha256').update(sourceBuffer).digest('hex');
  const inferredDocType = options.docType ?? inferDocType(resolvedSourcePath);

  const parsed = await parseSpecDocument(sourceBuffer.toString('utf-8'), inferredDocType);

  const mergedMeta = {
    ...parsed.metadata,
    ...(options.metadata ?? {}),
  };

  const segmentsDir = path.join(targetDir, 'segments');
  await fs.rm(segmentsDir, { recursive: true, force: true });
  await fs.mkdir(segmentsDir, { recursive: true });

  const segmentsFileName = 'segments.json';
  const segmentsFilePath = path.join(targetDir, segmentsFileName);

  const segmentsToWrite = parsed.segments.map((segment, index) => {
    const segmentId = segment.id || `seg-${String(index + 1).padStart(4, '0')}`;
    const safeId = slugify(segmentId, { allowSlashes: false });
    const normalized: SpecSegment = {
      ...segment,
      id: safeId,
      tags: segment.tags ?? [],
      content: segment.content ?? '',
      tokenEstimate: segment.tokenEstimate ?? countTokens(segment.content ?? ''),
    };
    const segmentFilePath = path.join(segmentsDir, `${normalized.id}.md`);
    const fileContent = [
      `# ${normalized.title || 'Untitled Segment'}`,
      '',
      normalized.location ? `_Location: ${normalized.location}_` : undefined,
      normalized.tags.length ? `_Tags: ${normalized.tags.join(', ')}_` : undefined,
      '',
      normalized.content,
      '',
    ]
      .filter(Boolean)
      .join('\n');
    return {
      normalized,
      fileContent,
      filePath: segmentFilePath,
    };
  });

  const segmentsJson: SpecSegment[] = [];
  for (const { normalized, fileContent, filePath } of segmentsToWrite) {
    await fs.writeFile(filePath, ensureTrailingNewline(fileContent), 'utf-8');
    segmentsJson.push(normalized);
  }

  await fs.writeFile(
    segmentsFilePath,
    JSON.stringify(segmentsJson, null, 2),
    'utf-8',
  );

  const nowIso = new Date().toISOString();
  const manifest: SpecManifest = {
    version: 1,
    id: specId,
    title: options.title ?? parsed.title ?? deriveTitleFromId(specId),
    description: options.description ?? parsed.description,
    tags: dedupeStrings(options.tags ?? parsed.tags ?? []),
    docType: inferredDocType,
    createdAt: nowIso,
    updatedAt: nowIso,
    segmentsPath: path.relative(targetDir, segmentsDir) || '.',
    segmentsFile: segmentsFileName,
    stats: {
      segmentCount: segmentsJson.length,
      tokenEstimate: segmentsJson.reduce((total, seg) => total + (seg.tokenEstimate ?? 0), 0),
    },
    source: {
      path: resolvedSourcePath,
      uri: pathToFileURL(resolvedSourcePath).toString(),
      checksum: sourceChecksum,
      size: sourceStat.size,
      modifiedTime: sourceStat.mtime.toISOString(),
    },
    metadata: Object.keys(mergedMeta).length ? mergedMeta : undefined,
  };

  await fs.writeFile(manifestPath, JSON.stringify(manifest, null, 2), 'utf-8');

  console.log(pc.green(`\nSpec "${specId}" registered with ${manifest.stats.segmentCount} segments.`));
  console.log(pc.gray(`Output directory: ${targetDir}`));

  return manifest;
}

export async function loadSpecManifest(
  specId: string,
  options: { outputRoot?: string } = {},
): Promise<SpecManifest | undefined> {
  const outputRoot = options.outputRoot
    ? path.resolve(options.outputRoot)
    : path.join(process.cwd(), DEFAULT_SPEC_ROOT);
  const manifestPath = path.join(outputRoot, slugify(specId), 'manifest.json');
  if (!(await fileExists(manifestPath))) return undefined;
  const manifestContent = await fs.readFile(manifestPath, 'utf-8');
  return JSON.parse(manifestContent) as SpecManifest;
}

export async function loadSpecSegments(
  specId: string,
  options: { outputRoot?: string } = {},
): Promise<SpecSegment[]> {
  const manifest = await loadSpecManifest(specId, options);
  if (!manifest) {
    throw new Error(`Spec "${specId}" is not registered.`);
  }
  const outputRoot = options.outputRoot
    ? path.resolve(options.outputRoot)
    : path.join(process.cwd(), DEFAULT_SPEC_ROOT);
  const specDir = path.join(outputRoot, manifest.id);
  const segmentsFilePath = path.join(specDir, manifest.segmentsFile);
  const content = await fs.readFile(segmentsFilePath, 'utf-8');
  const segments = JSON.parse(content) as SpecSegment[];
  return segments;
}

function inferDocType(filePath: string): SpecDocumentType {
  const ext = path.extname(filePath).toLowerCase();
  if (ext === '.json') {
    return 'docsearch-json';
  }
  if (ext === '.md' || ext === '.markdown' || ext === '.mdx') {
    return 'markdown';
  }
  throw new Error(
    `Unable to infer document type from extension "${ext}". Specify --doc-type explicitly.`,
  );
}

async function parseSpecDocument(
  content: string,
  docType: SpecDocumentType,
): Promise<ParsedSpec> {
  if (docType === 'docsearch-json') {
    const parsed: DocSearchFile = JSON.parse(content);
    const docs = parsed.docs ?? [];
    const segments: SpecSegment[] = docs.map((entry, index) => {
      const cleaned = cleanHtml(entry.text ?? '');
      const id = `doc-${String(index + 1).padStart(4, '0')}`;
      const tags = deriveTags(entry);
      return {
        id,
        title: entry.title?.trim() || deriveTitleFromLocation(entry.location),
        location: entry.location,
        tags,
        content: cleaned,
        tokenEstimate: countTokens(cleaned),
      };
    });
    const metadata: Record<string, unknown> = {};
    if (parsed.config) {
      metadata.config = parsed.config;
    }
    return {
      docType,
      segments,
      metadata: Object.keys(metadata).length ? metadata : undefined,
    };
  }

  // markdown (basic heading-based segmentation)
  const segments = segmentMarkdown(content);
  return {
    docType,
    segments,
  };
}

function segmentMarkdown(content: string): SpecSegment[] {
  const lines = content.split(/\r?\n/);
  const segments: SpecSegment[] = [];
  let current: { title: string; lines: string[]; index: number } | undefined;

  const flush = () => {
    if (!current) return;
    const text = current.lines.join('\n').trim();
    if (!text) return;
    const tokenEstimate = countTokens(text);
    segments.push({
      id: `sec-${String(current.index + 1).padStart(4, '0')}`,
      title: current.title,
      tags: deriveTagsFromHeading(current.title),
      content: text,
      tokenEstimate,
    });
  };

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const headingMatch = /^(#{1,6})\s+(.*)$/.exec(line);
    if (headingMatch) {
      if (current) {
        flush();
      }
      const title = headingMatch[2].trim();
      current = {
        title,
        lines: [],
        index: segments.length,
      };
      continue;
    }
    if (!current) {
      current = {
        title: 'Introduction',
        lines: [],
        index: segments.length,
      };
    }
    current.lines.push(line);
  }
  flush();

  return segments;
}

function cleanHtml(input: string): string {
  if (!input) return '';
  let normalized = input
    .replace(/<br\s*\/?>/gi, '\n')
    .replace(/<\/p>/gi, '\n\n')
    .replace(/<\/li>/gi, '\n')
    .replace(/<\/(h\d)>/gi, '\n\n')
    .replace(/<li>/gi, '- ')
    .replace(/<\/ul>/gi, '\n')
    .replace(/<\/ol>/gi, '\n')
    .replace(/&nbsp;/gi, ' ')
    .replace(/&amp;/gi, '&')
    .replace(/&lt;/gi, '<')
    .replace(/&gt;/gi, '>');
  normalized = normalized.replace(/<[^>]+>/g, '');
  return normalized
    .replace(/\r/g, '')
    .replace(/\n{3,}/g, '\n\n')
    .trim();
}

function deriveTags(entry: DocSearchEntry): string[] {
  const tags = new Set<string>();
  if (entry.location) {
    entry.location
      .split(/[\/#]/)
      .map(part => part.trim().toLowerCase())
      .filter(Boolean)
      .forEach(part => tags.add(part));
  }
  if (entry.title) {
    entry.title
      .split(/\s+/)
      .map(word => toSlug(word))
      .filter(Boolean)
      .forEach(word => tags.add(word));
  }
  return Array.from(tags);
}

function deriveTagsFromHeading(heading: string): string[] {
  return heading
    .split(/\s+/)
    .map(word => toSlug(word))
    .filter(Boolean);
}

function deriveTitleFromLocation(location?: string): string {
  if (!location) return 'Untitled Section';
  const trimmed = location.replace(/^#/, '').replace(/[-_/]/g, ' ');
  return trimmed
    .split(/\s+/)
    .map(word => word[0]?.toUpperCase() + word.slice(1))
    .join(' ')
    .trim();
}

function deriveTitleFromId(id: string): string {
  return id
    .split(/[-_/]/)
    .map(part => part ? part[0].toUpperCase() + part.slice(1) : '')
    .join(' ')
    .trim() || 'Specification';
}

function toSlug(value: string): string {
  return value
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .trim();
}

function slugify(
  value: string,
  options: { allowSlashes?: boolean } = {},
): string {
  const normalized = value
    .toLowerCase()
    .replace(/\s+/g, '-')
    .replace(options.allowSlashes ? /[^a-z0-9/_-]/g : /[^a-z0-9_-]/g, '-')
    .replace(/-+/g, '-')
    .replace(/^-+|-+$/g, '');
  return normalized || 'spec';
}

function dedupeStrings(values: string[]): string[] {
  const unique = new Set<string>();
  for (const value of values) {
    if (!value) continue;
    unique.add(value.trim());
  }
  return Array.from(unique);
}

function ensureTrailingNewline(content: string): string {
  return content.endsWith('\n') ? content : `${content}\n`;
}

async function fileExists(filePath: string): Promise<boolean> {
  try {
    await fs.access(filePath);
    return true;
  } catch {
    return false;
  }
}


