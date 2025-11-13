import type { SpecManifest, SpecSegment } from './specs/specRegistry.js';

export interface ChunkInsight {
  chunkId: number;
  sourceFile: string;
  sourcePath?: string;
  summary: string;
  bulletPoints: string[];
  keywords: string[];
  rawContent: string;
  modifiedAt?: string;
  importanceScore?: number;
}

export interface CategorizeOptions {
  synthesisLevel: number;
  industryStandards: boolean;
  maxCategories?: number;
  minCategorySize: number;
  provider: string;
  outputDir: string;
  aggregationThreshold?: number;
  aggregationOptions?: Partial<AggregationOptions>;
  clusterSimilarity?: number;
  runId: string;
  runPaths: RunPaths;
  manifestEntry: RunManifestEntry;
  includeRawSources: boolean;
  generateCharter?: boolean;
}

export interface CategoryDefinition {
  id: string;
  title: string;
  description: string;
  group: string;
  keyConcepts: string[];
  insightIds: number[];
  relatedCategories: string[];
  recommendedGlobs: string[];
}

export interface CategoryManifestEntry {
  id: string;
  title: string;
  description: string;
  group: string;
  keyConcepts: string[];
  relatedCategories: string[];
  recommendedGlobs: string[];
  rulePath: string;
}

export interface CategoryManifestPayload {
  generatedAt?: string;
  categories: CategoryManifestEntry[];
}

export interface CategorizedRule extends CategoryDefinition {
  ruleContent: string;
  rulePath: string;
}

export interface AggregationOptions {
  chunkThreshold: number;
  maxOutputTokens: number;
  preserveExamples: boolean;
  conflictDetection: boolean;
  provider: string;
  clusterSimilarity: number;
  includeRawSources: boolean;
}

export interface HighlightedPoint {
  text: string;
  importance: number;
  flags: string[];
}

export interface SourceExcerpt {
  chunkId: number;
  sourceFile: string;
  sourcePath?: string;
  summary: string;
  bulletPoints: string[];
  keywords: string[];
  importance: number;
  tags: string[];
  modifiedAt?: string;
}

export interface ClusterOptions {
  similarityThreshold: number;
  maxClusterSize?: number;
}

export interface AggregatedCluster {
  id: string;
  label: string;
  keywords: string[];
  chunkIds: number[];
  synopsis: string;
  representativePoints: string[];
  highlightedPoints: HighlightedPoint[];
  sources: SourceExcerpt[];
  crossReferences?: string[];
  criticalCount?: number;
  conflictCount?: number;
}

export interface ConflictInsight {
  description: string;
  chunkIds: number[];
}

export interface PreservedExample {
  chunkId: number;
  context: string;
  example: string;
}

export interface AggregatedSummary {
  summaryMarkdown: string;
  clusters: AggregatedCluster[];
  conflicts: ConflictInsight[];
  examples: PreservedExample[];
  stats: {
    totalChunks: number;
    totalClusters: number;
    rawSourceCount: number;
    criticalCount: number;
    conflictCount: number;
  };
}

export interface RunPaths {
  runId: string;
  baseRunDir: string;
  aggregationDir: string;
  categorizedDir: string;
  manifestsDir: string;
  charterDir: string;
  promptedDir: string;
}

export interface RunManifestEntry {
  runId: string;
  createdAt: string;
  chunkCount: number;
  categoriesCount: number;
  rawSourceCount?: number;
  criticalCount?: number;
  conflictCount?: number;
  reviewStatus?: 'pending' | 'approved';
  notes?: string[];
  outputDir: string;
  aggregationEnabled: boolean;
  options: Record<string, unknown>;
  charterGenerated?: boolean;
  charterPath?: string;
  charterProvider?: string;
  charterUpdatedAt?: string;
  lastInstalledAt?: string;
  promptedRules?: PromptedRuleSummary[];
}

export interface RunManifest {
  runs: RunManifestEntry[];
}

export interface CharterCategorySummary {
  id: string;
  title: string;
  description: string;
  group: string;
  keyConcepts: string[];
  rulePath: string;
}

export interface CharterPromptContext {
  runId: string;
  createdAt: string;
  reviewStatus?: 'pending' | 'approved';
  notes?: string[];
  stats?: {
    totalChunks: number;
    totalClusters: number;
    rawSourceCount: number;
    criticalCount: number;
    conflictCount: number;
  };
  aggregatedSummaryMarkdown?: string;
  clusters?: AggregatedCluster[];
  categories: CharterCategorySummary[];
  options: Record<string, unknown>;
}

export interface CharterGenerationOptions {
  provider: string;
  includeAggregatedSummary: boolean;
  includeClusters: boolean;
  includeCategoryDirectory: boolean;
  maxSummaryCharacters?: number;
  maxClusterHighlights?: number;
}

export type InstallAction = 'add' | 'update' | 'remove' | 'noop';

export interface InstallCommandOptions {
  cursorDir?: string;
  include?: string[];
  groups?: string[];
  charterOnly?: boolean;
  categoriesOnly?: boolean;
  dryRun?: boolean;
  backup?: boolean;
  pruneStale?: boolean;
  force?: boolean;
  note?: string;
}

export interface RunSelection {
  id: string;
  status?: 'pending' | 'approved';
  manifestPath: string;
  manifestsDir: string;
  runDir: string;
  charterDir: string;
  categorizedDir: string;
  entry: RunManifestEntry;
}

export interface RuleArtifact {
  id: string;
  type: 'charter' | 'category';
  group?: string;
  sourcePath: string;
  targetPath: string;
  hash: string;
}

export interface InstallPlanAction {
  artifact: RuleArtifact;
  action: InstallAction;
  reason?: string;
  previousHash?: string;
}

export interface InstallPlan {
  actions: InstallPlanAction[];
  backupDir?: string;
  summary: {
    added: number;
    updated: number;
    removed: number;
    unchanged: number;
  };
  note?: string;
}

export interface PromptCommandOptions {
  request: string;
  runId: string;
  outputDir: string;
  provider: string;
  autoConfirm?: boolean;
  dryRun?: boolean;
  forceNew?: boolean;
  forceUpdate?: boolean;
  forceCreate?: boolean;
  maxContextTokens?: number;
  maxOutputTokens?: number;
  includeGlobs?: string[];
  excludeGlobs?: string[];
  useEmbeddings?: boolean;
  embeddingProvider?: string;
  planOnly?: boolean;
  withPlan?: boolean;
  enableCritique?: boolean;
  includeAggregated?: boolean;
  includeCategorized?: boolean;
  includeChunkSummaries?: boolean;
  repoPathOverride?: string;
  includeExistingRuleContent?: boolean;
  maxSegmentsPerType?: number;
  specId?: string;
  specOutputDir?: string;
  specMaxSegments?: number;
}

export type PromptContextSourceType =
  | 'aggregated-summary'
  | 'cluster'
  | 'chunk-insight'
  | 'categorized-rule'
  | 'existing-rule'
  | 'spec-segment'
  | 'repo-scan'
  | 'user-specified';

export interface PromptContextSource {
  type: PromptContextSourceType;
  identifier: string;
  score?: number;
  tokenCount: number;
  excerptPath?: string;
  excerptSnippet?: string;
}

export interface PromptedRuleSummary {
  request: string;
  action: 'created' | 'updated';
  targetRulePath: string;
  provider: string;
  createdAt: string;
  runId: string;
  baseOutputDir: string;
  existingRulePath?: string;
  inputTokens?: number;
  outputTokens?: number;
  costUsd?: number;
  contextSources: PromptContextSource[];
  notes?: string[];
  validationStatus: 'passed' | 'failed';
  validationIssues?: string[];
  seedGuidanceId?: string;
  critiqueOutcome?: RuleCritiqueSummary['outcome'];
  specId?: string;
  specSegments?: string[];
  specGuidanceId?: string;
}

export interface PromptContextSegment {
  id: string;
  label: string;
  type: PromptContextSourceType;
  content: string;
  tokens: number;
  score: number;
  path?: string;
  metadata?: Record<string, unknown>;
  categoryId?: string;
  categoryGroup?: string;
}

export interface CategoryProfile {
  id: string;
  title: string;
  description: string;
  group: string;
  keyConcepts: string[];
  relatedCategories: string[];
  recommendedGlobs: string[];
  rulePath: string;
  headingPhrases: string[];
  emphasizedPhrases: string[];
  primaryKeywords: string[];
  globTokens: string[];
  vocabulary: string[];
}

export interface MatchedCategoryProfile {
  id: string;
  title: string;
  group: string;
  score: number;
  matchedTokens: string[];
  rulePath: string;
}

export interface CategorySeedGuidance {
  id: string;
  toneHints?: string[];
  styleNotes?: string[];
  requiredSections?: string[];
  crossReferences?: string[];
  admonitions?: string[];
}

export interface RuleCritiqueIssue {
  severity: 'info' | 'warning' | 'error';
  message: string;
  suggestion?: string;
}

export interface RuleCritiqueSummary {
  outcome: 'pass' | 'review' | 'fail';
  notes: string[];
  issues: RuleCritiqueIssue[];
  model?: string;
}

export interface TargetedEmbeddingSummary {
  enabled: boolean;
  provider?: string;
  matchedItems?: number;
  notes?: string[];
}

export interface SpecContextSummary {
  id: string;
  title?: string;
  manifest?: SpecManifest;
  segments?: SpecSegment[];
  registryDir?: string;
  segmentsDir?: string;
  guidance?: CategorySeedGuidance;
}

export interface ExistingRuleCandidate {
  path: string;
  title?: string;
  description?: string;
  score: number;
  content: string;
  categoryId?: string;
  categoryGroup?: string;
  categoryTitle?: string;
}

export interface TargetedContextResult {
  request: string;
  runId?: string;
  runsDir?: string;
  manifestEntry?: RunManifestEntry;
  segments: PromptContextSegment[];
  totalTokens: number;
  truncated: boolean;
  maxContextTokens?: number;
  missingArtifacts: string[];
  existingRule?: ExistingRuleCandidate;
  includeAggregated: boolean;
  includeCategorized: boolean;
  includeChunkSummaries: boolean;
  aggregationAvailable: boolean;
  primaryCategory?: {
    id: string;
    title: string;
    group: string;
    score: number;
  };
  matchedCategoryProfiles?: MatchedCategoryProfile[];
  embeddingSummary?: TargetedEmbeddingSummary;
  seedGuidanceId?: string;
  specContext?: SpecContextSummary;
}

export type TargetedRuleMode = 'create' | 'update';

export interface TargetedRuleGenerationResult {
  mode: TargetedRuleMode;
  request: string;
  provider: string;
  context: TargetedContextResult;
  ruleContent?: string;
  existingRulePath?: string;
  targetFilePath?: string;
  dryRun: boolean;
  inputTokens?: number;
  outputTokens?: number;
  costUsd?: number;
  autoConfirmed: boolean;
  planRendered?: boolean;
  seedGuidance?: CategorySeedGuidance;
  critique?: RuleCritiqueSummary;
}

