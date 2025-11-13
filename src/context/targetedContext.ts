import fs from 'node:fs/promises';
import path from 'node:path';
import pc from 'picocolors';
import { resolveSeedGuidance } from '../prompts/categorySeeds.js';
import {
  DEFAULT_SPEC_ROOT,
  loadSpecManifest,
  loadSpecSegments,
} from '../specs/specRegistry.js';
import { readManifest } from '../runId.js';
import type {
  AggregatedCluster,
  CategoryManifestPayload,
  CategoryProfile,
  ExistingRuleCandidate,
  MatchedCategoryProfile,
  PromptCommandOptions,
  PromptContextSegment,
  RunManifestEntry,
  SpecContextSummary,
  TargetedContextResult
} from '../types.js';
import type { SpecSegment } from '../specs/specRegistry.js';
import { countTokens } from '../utils/tokenCounter.js';
import {
  createCategoryProfile,
  matchCategoryProfile,
  scoreRuleCandidate,
} from './categoryProfile.js';

interface ResolvedRunContext {
  runId: string;
  runDir: string;
  aggregationDir: string;
  categorizedDir: string;
  charterDir: string;
  promptedDir: string;
  manifestEntry?: RunManifestEntry;
}

interface AggregationPayload {
  generatedAt?: string;
  stats?: unknown;
  clusters: AggregatedCluster[];
}

export const DEFAULT_MAX_SEGMENTS_PER_TYPE = 6;
const DEFAULT_MAX_SPEC_SEGMENTS = 8;

function tokenize(input: string): string[] {
  return input
    .toLowerCase()
    .split(/[^a-z0-9]+/)
    .map(token => token.trim())
    .filter(token => token.length >= 3);
}

function computeRelevanceScore(
  textParts: Array<string | undefined>,
  requestTokens: string[],
  boostTerms: string[] = [],
  weights?: { titleBoost?: number; descriptionBoost?: number; keywordBoost?: number }
): number {
  if (!requestTokens.length) {
    return 0;
  }

  const text = textParts
    .filter(Boolean)
    .join(' ')
    .toLowerCase();

  const matches = new Set<string>();
  requestTokens.forEach(token => {
    if (text.includes(token)) {
      matches.add(token);
    }
  });

  let score = matches.size / requestTokens.length;

  if (boostTerms.length) {
    const boostMatches = boostTerms
      .map(term => term.toLowerCase())
      .filter(term => requestTokens.includes(term));
    if (boostMatches.length) {
      const keywordMultiplier = weights?.keywordBoost ?? 1.5;
      score += (boostMatches.length / requestTokens.length) * keywordMultiplier;
    }
  }

  // Apply title/description weighting if specified
  if (weights?.titleBoost && textParts[0]) {
    const titleMatches = requestTokens.filter(token => textParts[0]?.toLowerCase().includes(token));
    if (titleMatches.length) {
      score += (titleMatches.length / requestTokens.length) * weights.titleBoost;
    }
  }

  if (weights?.descriptionBoost && textParts[1]) {
    const descMatches = requestTokens.filter(token => textParts[1]?.toLowerCase().includes(token));
    if (descMatches.length) {
      score += (descMatches.length / requestTokens.length) * weights.descriptionBoost;
    }
  }

  return Number.isFinite(score) ? score : 0;
}

export async function buildTargetedContext(options: PromptCommandOptions): Promise<TargetedContextResult> {
  const runsDir = path.resolve(process.cwd(), options.outputDir);
  const requestTokens = tokenize(options.request);
  const includeAggregated = options.includeAggregated !== false;
  const includeCategorized = options.includeCategorized !== false;
  const includeChunkSummaries = options.includeChunkSummaries !== false;

  const segments: PromptContextSegment[] = [];
  const missingArtifacts: string[] = [];
  const categorizedSegmentsForRanking: PromptContextSegment[] = [];
  let aggregationSummaryFound = false;
  let aggregationClustersFound = false;
  let resolvedRun: ResolvedRunContext | undefined;
  let existingRuleCandidate: ExistingRuleCandidate | undefined;
  let matchedProfiles: MatchedCategoryProfile[] = [];
  let specContext: SpecContextSummary | undefined;

  resolvedRun = await resolveRunContext(runsDir, options.runId).catch(error => {
    console.log(
      pc.yellow(`Warning: ${error instanceof Error ? error.message : String(error)}`)
    );
    return undefined;
  });

  if (resolvedRun) {
    if (includeAggregated) {
      const {
        segments: aggSegments,
        missing,
        summaryFound,
        clustersFound,
      } = await collectAggregatedSegments(
        resolvedRun,
        requestTokens,
        includeChunkSummaries
      );
      segments.push(...aggSegments);
      missingArtifacts.push(...missing);
      aggregationSummaryFound = summaryFound;
      aggregationClustersFound = clustersFound;
    }

    if (includeCategorized) {
      const {
        segments: categorySegments,
        missing,
        existingRule,
        matches,
      } = await collectCategorizedSegments(
        resolvedRun,
        requestTokens,
        options.includeExistingRuleContent ?? false
      );

      segments.push(...categorySegments);
      missingArtifacts.push(...missing);
      categorizedSegmentsForRanking.push(...categorySegments);
      if (!existingRuleCandidate || (existingRule && existingRule.score > existingRuleCandidate.score)) {
        existingRuleCandidate = existingRule;
      }
      if (matches?.length) {
        matchedProfiles = matches;
      }
    }
  } else {
    missingArtifacts.push(`Run ${options.runId} not found under ${runsDir}`);
  }

  if (options.specId) {
    const {
      segments: specSegments,
      missing: specMissing,
      specSummary,
    } = await collectSpecSegments(options.specId, options, requestTokens);
    if (specSegments.length) {
      segments.push(...specSegments);
    }
    if (specMissing.length) {
      missingArtifacts.push(...specMissing);
    }
    specContext = specSummary ?? specContext;
  }

  const dedupedMissing = Array.from(new Set(missingArtifacts));
  const primaryCategorySegment = categorizedSegmentsForRanking
    .slice()
    .sort((a, b) => b.score - a.score)[0];
  const primaryCategoryId =
    primaryCategorySegment?.categoryId ??
    (primaryCategorySegment?.metadata?.id as string | undefined);
  const primaryCategoryGroup =
    primaryCategorySegment?.categoryGroup ??
    (primaryCategorySegment?.metadata?.group as string | undefined);
  const primaryCategoryTitle =
    (primaryCategorySegment?.metadata?.title as string | undefined) ??
    primaryCategorySegment?.label;
  const specGuidanceContext = specContext
    ? {
        specId: specContext.id,
        manifest: specContext.manifest,
        explicitGuidance: specContext.guidance,
      }
    : undefined;

  const seedGuidance = resolveSeedGuidance(
    primaryCategorySegment && primaryCategoryId && primaryCategoryGroup
      ? {
        id: primaryCategoryId,
        group: primaryCategoryGroup,
      }
      : undefined,
    matchedProfiles,
    specGuidanceContext
  );

  if (specContext && seedGuidance?.id?.startsWith('spec/')) {
    specContext = {
      ...specContext,
      guidance: seedGuidance,
    };
  }

  const perTypeLimit =
    options.maxSegmentsPerType !== undefined
      ? Math.max(0, Math.floor(options.maxSegmentsPerType))
      : DEFAULT_MAX_SEGMENTS_PER_TYPE;

  const usableSegments = rankAndSelectSegments(
    segments,
    options.maxContextTokens,
    includeAggregated,
    includeCategorized,
    perTypeLimit
  );

  if (options.includeExistingRuleContent && existingRuleCandidate) {
    const existingRuleTokens = countTokens(existingRuleCandidate.content);
    const existingRuleSegment: PromptContextSegment = {
      id: `existing-rule-${hashIdentifier(existingRuleCandidate.path)}`,
      label: `Existing Rule: ${existingRuleCandidate.title ?? path.basename(existingRuleCandidate.path)}`,
      type: 'existing-rule',
      content: existingRuleCandidate.content,
      tokens: existingRuleTokens,
      score: existingRuleCandidate.score + 1,
      path: existingRuleCandidate.path,
      metadata: {
        title: existingRuleCandidate.title,
        description: existingRuleCandidate.description,
      },
    };

    // Attempt to insert the existing rule if space allows, otherwise mark as truncated
    const currentTokenTotal = usableSegments.selected.reduce((acc, segment) => acc + segment.tokens, 0);
    if (!options.maxContextTokens || currentTokenTotal + existingRuleTokens <= options.maxContextTokens) {
      usableSegments.selected.push(existingRuleSegment);
    } else {
      usableSegments.truncated = true;
    }
  }

  return {
    request: options.request,
    runId: resolvedRun?.runId,
    runsDir,
    manifestEntry: resolvedRun?.manifestEntry,
    segments: usableSegments.selected,
    totalTokens: usableSegments.selected.reduce((acc, segment) => acc + segment.tokens, 0),
    truncated: usableSegments.truncated,
    maxContextTokens: options.maxContextTokens,
    missingArtifacts: dedupedMissing,
    existingRule: existingRuleCandidate,
    includeAggregated,
    includeCategorized,
    includeChunkSummaries,
    aggregationAvailable: includeAggregated
      ? aggregationSummaryFound || aggregationClustersFound
      : true,
    matchedCategoryProfiles: matchedProfiles,
    primaryCategory:
      primaryCategorySegment && primaryCategoryId && primaryCategoryGroup
        ? {
          id: primaryCategoryId,
          title: primaryCategoryTitle ?? primaryCategoryId,
          group: primaryCategoryGroup,
          score: primaryCategorySegment.score,
        }
        : undefined,
    seedGuidanceId: seedGuidance?.id,
    specContext,
  };
}

async function resolveRunContext(baseRunsDir: string, runIdArg: string): Promise<ResolvedRunContext | undefined> {
  const manifestPath = path.join(baseRunsDir, 'manifests', 'runs.json');
  const manifest = await readManifest(manifestPath);

  let entry: RunManifestEntry | undefined;
  if (manifest.runs.length) {
    if (!runIdArg || runIdArg === 'latest') {
      entry = manifest.runs[manifest.runs.length - 1];
    } else {
      entry = manifest.runs.find(run => run.runId === runIdArg);
    }
  }

  let resolvedRunId = entry?.runId ?? (runIdArg && runIdArg !== 'latest' ? runIdArg : undefined);

  if (!resolvedRunId && runIdArg === 'latest') {
    // Attempt to resolve through latest symlink
    const latestPath = path.join(baseRunsDir, 'latest');
    try {
      const target = await fs.realpath(latestPath);
      resolvedRunId = path.basename(target);
    } catch {
      // ignore; no latest symlink
    }
  }

  if (!resolvedRunId) {
    return undefined;
  }

  const runDir = path.join(baseRunsDir, resolvedRunId);
  const aggregationDir = path.join(runDir, 'aggregation');
  const categorizedDir = path.join(runDir, 'categorized');
  const charterDir = path.join(runDir, 'charter');
  const promptedDir = path.join(runDir, 'prompted');

  await ensureDirectory(runDir);
  await ensureOptionalDirectory(aggregationDir);
  await ensureOptionalDirectory(categorizedDir);
  await ensureOptionalDirectory(charterDir);
  await fs.mkdir(promptedDir, { recursive: true });

  return {
    runId: resolvedRunId,
    runDir,
    aggregationDir,
    categorizedDir,
    charterDir,
    promptedDir,
    manifestEntry: entry,
  };
}

async function collectAggregatedSegments(
  run: ResolvedRunContext,
  requestTokens: string[],
  includeChunkSummaries: boolean
): Promise<{
  segments: PromptContextSegment[];
  missing: string[];
  summaryFound: boolean;
  clustersFound: boolean;
}> {
  const segments: PromptContextSegment[] = [];
  const missing: string[] = [];
  let summaryFound = false;
  let clustersFound = false;

  const summaryPath = path.join(run.aggregationDir, 'summary.md');
  const clustersPath = path.join(run.aggregationDir, 'clusters.json');

  const summary = await readTextFile(summaryPath);
  if (summary) {
    summaryFound = true;
    segments.push({
      id: 'aggregation-summary',
      label: 'Aggregated Summary',
      type: 'aggregated-summary',
      content: summary,
      tokens: countTokens(summary),
      score: computeRelevanceScore([summary], requestTokens),
      path: summaryPath,
    });
  } else {
    missing.push(path.relative(run.runDir, summaryPath));
  }

  const clusterPayload = await readJsonFile<AggregationPayload>(clustersPath);
  if (clusterPayload?.clusters?.length) {
    clustersFound = true;
    clusterPayload.clusters.forEach(cluster => {
      const highlightText = cluster.highlightedPoints?.length
        ? cluster.highlightedPoints.join('\n- ')
        : cluster.representativePoints?.join('\n- ');
      const synopsis = cluster.synopsis || '';
      const content = [
        `Cluster ${cluster.id}: ${cluster.label}`,
        '',
        synopsis ? `Synopsis: ${synopsis}` : '',
        cluster.keywords?.length ? `Keywords: ${cluster.keywords.join(', ')}` : '',
        highlightText ? `Highlights:\n- ${highlightText}` : '',
      ]
        .filter(Boolean)
        .join('\n');

      let clusterScore = computeRelevanceScore(
        [cluster.label, synopsis, cluster.keywords?.join(' '), highlightText],
        requestTokens,
        cluster.keywords ?? []
      );
      if (requestTokens.some(token => cluster.label.toLowerCase().includes(token))) {
        clusterScore = Math.min(clusterScore + 0.15, 1);
      }

      segments.push({
        id: `cluster-${cluster.id}`,
        label: `Cluster ${cluster.id}: ${cluster.label}`,
        type: 'cluster',
        content,
        tokens: countTokens(content),
        score: clusterScore,
        path: clustersPath,
        metadata: {
          clusterId: cluster.id,
          keywords: cluster.keywords,
        },
      });

      if (includeChunkSummaries && Array.isArray(cluster.sources)) {
        const sortedSources = [...cluster.sources].sort((a, b) => (b.importance ?? 0) - (a.importance ?? 0));
        const topSources = sortedSources.slice(0, 3);
        topSources.forEach(source => {
          const chunkContent = [
            `Chunk ${source.chunkId} (${source.sourceFile})`,
            source.summary ? `Summary: ${source.summary}` : '',
            source.bulletPoints?.length ? `Details:\n- ${source.bulletPoints.join('\n- ')}` : '',
            source.keywords?.length ? `Keywords: ${source.keywords.join(', ')}` : '',
          ]
            .filter(Boolean)
            .join('\n');

          let chunkScore = computeRelevanceScore(
            [source.summary, source.bulletPoints?.join(' '), source.keywords?.join(' ')],
            requestTokens,
            source.keywords ?? []
          );
          if (requestTokens.some(token => (source.sourceFile ?? '').toLowerCase().includes(token))) {
            chunkScore = Math.min(chunkScore + 0.05, 1);
          }

          segments.push({
            id: `chunk-${cluster.id}-${source.chunkId}`,
            label: `Chunk ${source.chunkId}: ${source.sourceFile}`,
            type: 'chunk-insight',
            content: chunkContent,
            tokens: countTokens(chunkContent),
            score: chunkScore,
            path: clustersPath,
            metadata: {
              clusterId: cluster.id,
              chunkId: source.chunkId,
              sourceFile: source.sourceFile,
            },
          });
        });
      }
    });
  } else if (includeChunkSummaries) {
    missing.push(path.relative(run.runDir, clustersPath));
  }

  return { segments, missing, summaryFound, clustersFound };
}

async function collectCategorizedSegments(
  run: ResolvedRunContext,
  requestTokens: string[],
  includeExistingRule: boolean
): Promise<{
  segments: PromptContextSegment[];
  missing: string[];
  existingRule?: ExistingRuleCandidate;
  matches: MatchedCategoryProfile[];
}> {
  const segments: PromptContextSegment[] = [];
  const missing: string[] = [];
  let bestRuleCandidate: ExistingRuleCandidate | undefined;
  const profileById = new Map<string, CategoryProfile>();
  const profileMatchById = new Map<string, ReturnType<typeof matchCategoryProfile>>();

  const manifestPath = path.join(run.categorizedDir, 'manifest.json');
  const manifest = await readJsonFile<CategoryManifestPayload>(manifestPath);

  if (!manifest?.categories?.length) {
    missing.push(path.relative(run.runDir, manifestPath));
    return { segments, missing, existingRule: undefined, matches: [] };
  }

  for (const category of manifest.categories) {
    const categoryContent = [
      `Category: ${category.title}`,
      `Description: ${category.description}`,
      category.keyConcepts?.length ? `Key Concepts: ${category.keyConcepts.join(', ')}` : '',
      category.relatedCategories?.length ? `Related: ${category.relatedCategories.join(', ')}` : '',
      category.recommendedGlobs?.length ? `Recommended Globs: ${category.recommendedGlobs.join(', ')}` : '',
    ]
      .filter(Boolean)
      .join('\n');

    const ruleAbsolutePath = resolveRulePath(category.rulePath);
    const ruleContent = await readTextFile(ruleAbsolutePath);
    const profile = createCategoryProfile(category, ruleContent);
    profileById.set(category.id, profile);

    const categoryMatch = matchCategoryProfile(profile, requestTokens);
    profileMatchById.set(category.id, categoryMatch);
    const categoryScore = categoryMatch.score;

    segments.push({
      id: `category-${category.id}`,
      label: `Category ${category.group}/${category.id}`,
      type: 'categorized-rule',
      content: categoryContent,
      tokens: countTokens(categoryContent),
      score: categoryScore,
      path: manifestPath,
      metadata: {
        id: category.id,
        title: category.title,
        group: category.group,
      },
      categoryId: category.id,
      categoryGroup: category.group,
    });

    if (ruleContent) {
      const ruleScore = scoreRuleCandidate(profile, ruleContent, requestTokens, categoryScore);
      if (!bestRuleCandidate || ruleScore > bestRuleCandidate.score) {
        bestRuleCandidate = {
          path: ruleAbsolutePath,
          title: category.title,
          description: category.description,
          content: ruleContent,
          score: ruleScore,
          categoryId: category.id,
          categoryGroup: category.group,
          categoryTitle: category.title,
        };
      }
    } else {
      missing.push(path.relative(run.runDir, ruleAbsolutePath));
    }
  }

  const matches = Array.from(profileMatchById.entries())
    .map(([id, detail]) => {
      const profile = profileById.get(id);
      if (!profile) {
        return undefined;
      }
      return {
        id: profile.id,
        title: profile.title,
        group: profile.group,
        score: detail.score,
        matchedTokens: detail.matchedTokens,
        rulePath: profile.rulePath,
      } satisfies MatchedCategoryProfile;
    })
    .filter((match): match is MatchedCategoryProfile => Boolean(match && match.score > 0))
    .sort((a, b) => b.score - a.score)
    .slice(0, 5);

  return {
    segments,
    missing,
    existingRule: includeExistingRule ? bestRuleCandidate : undefined,
    matches,
  };
}

async function collectSpecSegments(
  specId: string,
  options: PromptCommandOptions,
  requestTokens: string[]
): Promise<{
  segments: PromptContextSegment[];
  missing: string[];
  specSummary?: SpecContextSummary;
}> {
  const missing: string[] = [];

  const specRoot = options.specOutputDir
    ? path.resolve(process.cwd(), options.specOutputDir)
    : path.join(process.cwd(), DEFAULT_SPEC_ROOT);

  let manifest = await loadSpecManifest(specId, { outputRoot: specRoot });
  if (!manifest) {
    missing.push(`Spec "${specId}" not found under ${specRoot}`);
    return { segments: [], missing };
  }

  const specDir = path.join(specRoot, manifest.id);
  const segmentsDir = path.resolve(specDir, manifest.segmentsPath ?? '.');

  let specSegments: SpecSegment[] = [];
  try {
    specSegments = await loadSpecSegments(specId, { outputRoot: specRoot });
  } catch (error) {
    const message =
      error instanceof Error ? error.message : 'Unexpected error loading spec segments';
    missing.push(`Failed to load spec segments for "${specId}": ${message}`);
    return {
      segments: [],
      missing,
      specSummary: {
        id: manifest.id,
        title: manifest.title,
        manifest,
        registryDir: specDir,
        segmentsDir,
      },
    };
  }

  if (!specSegments.length) {
    missing.push(`Spec "${specId}" has no registered segments.`);
    return {
      segments: [],
      missing,
      specSummary: {
        id: manifest.id,
        title: manifest.title,
        manifest,
        registryDir: specDir,
        segmentsDir,
      },
    };
  }

  const maxSegments =
    options.specMaxSegments !== undefined
      ? Math.max(0, Math.floor(options.specMaxSegments))
      : DEFAULT_MAX_SPEC_SEGMENTS;

  const computed = specSegments
    .map(segment => {
      const content = (segment.content ?? '').trim();
      if (!content) return undefined;
      const score = scoreSpecSegment(segment, requestTokens);
      const tokens = segment.tokenEstimate ?? countTokens(content);
      const segmentPath = path.join(segmentsDir, `${segment.id}.md`);
      return {
        segment,
        content,
        score,
        tokens,
        segmentPath,
      };
    })
    .filter((entry): entry is {
      segment: SpecSegment;
      content: string;
      score: number;
      tokens: number;
      segmentPath: string;
    } => Boolean(entry && entry.content))
    .sort((a, b) => {
      if (b.score === a.score) {
        return a.tokens - b.tokens;
      }
      return b.score - a.score;
    });

  const limited = maxSegments > 0 ? computed.slice(0, maxSegments) : [];

  const contextSegments = limited.map(entry => ({
    id: `spec-${manifest.id}-${entry.segment.id}`,
    label: `Spec: ${entry.segment.title ?? humanizeSegmentId(entry.segment.id)}`,
    type: 'spec-segment' as const,
    content: entry.content,
    tokens: entry.tokens,
    score: entry.score,
    path: entry.segmentPath,
    metadata: {
      specId: manifest.id,
      segmentId: entry.segment.id,
      title: entry.segment.title,
      location: entry.segment.location,
      tags: entry.segment.tags,
    },
  }));

  const specSummary: SpecContextSummary = {
    id: manifest.id,
    title: manifest.title,
    manifest,
    registryDir: specDir,
    segmentsDir,
    segments: limited.map(entry => entry.segment),
  };

  return {
    segments: contextSegments,
    missing,
    specSummary,
  };
}

function rankAndSelectSegments(
  segments: PromptContextSegment[],
  maxTokens: number | undefined,
  includeAggregated: boolean,
  includeCategorized: boolean,
  maxSegmentsPerType?: number
): { selected: PromptContextSegment[]; truncated: boolean } {
  if (!segments.length) {
    return { selected: [], truncated: false };
  }

  const prioritized = [...segments].sort((a, b) => {
    if (b.score === a.score) {
      return a.tokens - b.tokens;
    }
    return b.score - a.score;
  });

  const selected: PromptContextSegment[] = [];
  let tokenTotal = 0;
  let truncated = false;
  const perTypeLimit =
    maxSegmentsPerType !== undefined ? maxSegmentsPerType : DEFAULT_MAX_SEGMENTS_PER_TYPE;
  const enforceLimit = perTypeLimit > 0;
  const typeCounts = new Map<string, number>();

  prioritized.forEach(segment => {
    const mustInclude =
      (includeAggregated && segment.type === 'aggregated-summary') ||
      (includeCategorized && segment.type === 'categorized-rule');

    if (
      enforceLimit &&
      !mustInclude &&
      (typeCounts.get(segment.type) ?? 0) >= perTypeLimit
    ) {
      return;
    }

    if (!mustInclude && segment.score <= 0 && selected.length > 0) {
      return;
    }

    if (maxTokens !== undefined && tokenTotal + segment.tokens > maxTokens) {
      truncated = true;
      return;
    }

    selected.push(segment);
    tokenTotal += segment.tokens;
    typeCounts.set(segment.type, (typeCounts.get(segment.type) ?? 0) + 1);
  });

  if (!selected.length && prioritized.length) {
    const first = prioritized[0];
    if (!maxTokens || first.tokens <= maxTokens) {
      selected.push(first);
    }
  }

  const deduped = dedupeSegments(selected);

  const dedupedTokens = deduped.reduce((acc, segment) => acc + segment.tokens, 0);
  if (maxTokens !== undefined && dedupedTokens > maxTokens) {
    truncated = true;
  }

  return { selected: deduped, truncated };
}

function dedupeSegments(segments: PromptContextSegment[]): PromptContextSegment[] {
  const seen = new Map<string, PromptContextSegment>();
  segments.forEach(segment => {
    const key = `${segment.type}:${segment.id}`;
    if (!seen.has(key)) {
      seen.set(key, segment);
    }
  });
  return Array.from(seen.values());
}

function scoreSpecSegment(segment: SpecSegment, requestTokens: string[]): number {
  if (!requestTokens.length) {
    return 0;
  }

  const boostTerms = segment.tags ?? [];
  const textPreview = segment.content?.slice(0, 1200);
  const baseScore = computeRelevanceScore(
    [segment.title, textPreview],
    requestTokens,
    boostTerms,
    {
      titleBoost: 1.2,
      descriptionBoost: 0.4,
      keywordBoost: 2.75,
    }
  );

  const locationScore = segment.location
    ? computeRelevanceScore([segment.location], requestTokens)
    : 0;

  const normalizedScore = baseScore + locationScore;
  return Number.isFinite(normalizedScore) ? Math.min(normalizedScore, 4) : 0;
}

function humanizeSegmentId(segmentId: string): string {
  return segmentId
    .split(/[-_/]/)
    .map(part => (part ? part[0].toUpperCase() + part.slice(1) : ''))
    .join(' ')
    .trim() || 'Spec Segment';
}

async function readTextFile(filePath: string): Promise<string | undefined> {
  try {
    const text = await fs.readFile(filePath, 'utf-8');
    return text.trim();
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      return undefined;
    }
    throw error;
  }
}

async function readJsonFile<T>(filePath: string): Promise<T | undefined> {
  try {
    const raw = await fs.readFile(filePath, 'utf-8');
    return JSON.parse(raw) as T;
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      return undefined;
    }
    throw error;
  }
}

async function ensureDirectory(dirPath: string): Promise<void> {
  try {
    const stats = await fs.stat(dirPath);
    if (!stats.isDirectory()) {
      throw new Error(`${dirPath} exists but is not a directory.`);
    }
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      throw new Error(`Directory not found: ${dirPath}`);
    }
    throw error;
  }
}

async function ensureOptionalDirectory(dirPath: string): Promise<void> {
  try {
    const stats = await fs.stat(dirPath);
    if (!stats.isDirectory()) {
      throw new Error(`${dirPath} exists but is not a directory.`);
    }
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      // best effort; create parent to allow later writes
      await fs.mkdir(dirPath, { recursive: true });
    } else {
      throw error;
    }
  }
}

function resolveRulePath(rulePath: string): string {
  if (!rulePath) {
    return rulePath;
  }

  if (path.isAbsolute(rulePath)) {
    return rulePath;
  }

  return path.resolve(process.cwd(), rulePath);
}

function hashIdentifier(value: string): string {
  const normalized = value ?? '';
  let hash = 0;
  for (let i = 0; i < normalized.length; i++) {
    const chr = normalized.charCodeAt(i);
    hash = (hash << 5) - hash + chr;
    hash |= 0; // Convert to 32bit integer
  }
  return Math.abs(hash).toString(36);
}


