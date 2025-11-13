import fs from 'node:fs/promises';
import path from 'node:path';
import pc from 'picocolors';
import { updateRunManifestEntry } from './runId.js';
import type {
  CategorySeedGuidance,
  PromptCommandOptions,
  PromptContextSource,
  PromptedRuleSummary,
  SpecContextSummary,
  TargetedRuleGenerationResult,
} from './types.js';
import { validateGlobAlignment, validateMarkdownGovernance } from './validators/markdownRuleValidator.js';

type ValidationStatus = 'passed' | 'failed';

interface RuleValidationResult {
  valid: boolean;
  issues: string[];
}

const REQUIRED_FRONTMATTER_KEYS = ['description', 'globs', 'alwaysApply'];

interface PersistedPromptArtifacts {
  promptDirectory: string;
  generatedRulePath: string;
  updatedExistingRulePath?: string;
}

export async function persistTargetedRuleArtifacts(
  result: TargetedRuleGenerationResult,
  options: PromptCommandOptions
): Promise<PersistedPromptArtifacts> {
  if (!result.ruleContent) {
    throw new Error('Cannot persist targeted rule: no rule content was generated.');
  }

  const runsDir = result.context.runsDir ?? path.resolve(process.cwd(), options.outputDir);
  const timestamp = new Date().toISOString().replace(/[:.]/g, '-');
  const slug = slugify(result.request).slice(0, 48);

  const promptBaseDir = result.context.runId
    ? path.join(runsDir, result.context.runId, 'prompted')
    : path.join(runsDir, 'prompted');

  const promptDirName = slug ? `prompt-${timestamp}-${slug}` : `prompt-${timestamp}`;
  const promptDirectory = path.join(promptBaseDir, promptDirName);
  await fs.mkdir(promptDirectory, { recursive: true });

  const metadataPath = path.join(promptDirectory, 'metadata.json');
  const requestPath = path.join(promptDirectory, 'request.txt');
  const contextPath = path.join(promptDirectory, 'context.md');
  const generatedRulePath = path.join(promptDirectory, 'rule.rules.mdc');

  await fs.writeFile(requestPath, `${result.request.trim()}\n`, 'utf-8');
  await fs.writeFile(contextPath, renderContextMarkdown(result), 'utf-8');

  const validation = validateRuleContent(result.ruleContent, {
    request: result.request,
    specContext: result.context.specContext,
    seedGuidance: result.seedGuidance ?? result.context.specContext?.guidance,
  });
  const validationRecord = {
    status: validation.valid ? ('passed' as ValidationStatus) : ('failed' as ValidationStatus),
    issues: validation.issues,
  };

  let existingAbsolute: string | undefined;
  let existingContent: string | undefined;
  let updatedExistingRulePath: string | undefined;
  let previousRuleCopyPath: string | undefined;
  let diffPath: string | undefined;

  if (result.mode === 'update' && result.existingRulePath) {
    existingAbsolute = path.resolve(process.cwd(), result.existingRulePath);
    existingContent = await readTextFile(existingAbsolute);
  }

  await fs.writeFile(generatedRulePath, ensureTrailingNewline(result.ruleContent), 'utf-8');

  if (result.mode === 'update' && existingContent !== undefined) {
    previousRuleCopyPath = path.join(promptDirectory, 'previous.rules.mdc');
    await fs.writeFile(previousRuleCopyPath, ensureTrailingNewline(existingContent), 'utf-8');
    diffPath = path.join(promptDirectory, 'diff.txt');
    const diffText = generateDiff(
      existingContent,
      result.ruleContent,
      result.existingRulePath ?? '(unknown)',
      path.relative(process.cwd(), generatedRulePath)
    );
    await fs.writeFile(diffPath, diffText, 'utf-8');
  } else if (result.mode === 'update' && existingAbsolute) {
    console.log(
      pc.yellow(`Warning: Existing rule ${existingAbsolute} could not be read for diff generation.`)
    );
  }

  await fs.writeFile(
    metadataPath,
    JSON.stringify(
      buildMetadata(
        result,
        {
          generatedRulePath,
          previousRuleCopyPath,
          diffPath,
          options,
        },
        validationRecord
      ),
      null,
      2
    ),
    'utf-8'
  );

  if (!validation.valid) {
    console.log(
      pc.red(
        `Generated rule failed validation:\n  - ${validation.issues.join('\n  - ')}`
      )
    );
    throw new Error('Generated rule failed validation; rule was not applied.');
  }

  if (existingAbsolute) {
    await fs.writeFile(existingAbsolute, ensureTrailingNewline(result.ruleContent), 'utf-8');
    updatedExistingRulePath = existingAbsolute;
  }

  if (result.context.runId && result.context.runsDir) {
  await appendPromptSummaryToManifest(
    result,
    {
      generatedRulePath,
      updatedExistingRulePath,
      promptDirectory,
    },
    validationRecord,
    options
  );
  } else {
    console.log(
      pc.yellow(
        'Warning: Prompt manifest not updated because no run context was resolved. Generated artifacts stored in prompted directory.'
      )
    );
  }

  return {
    promptDirectory,
    generatedRulePath,
    updatedExistingRulePath,
  };
}

async function appendPromptSummaryToManifest(
  result: TargetedRuleGenerationResult,
  paths: {
    generatedRulePath: string;
    updatedExistingRulePath?: string;
    promptDirectory: string;
  },
  validation: {
    status: ValidationStatus;
    issues: string[];
  },
  commandOptions?: PromptCommandOptions
): Promise<void> {
  const { context } = result;
  if (!context.runId || !context.runsDir) {
    return;
  }

  const manifestsDir = path.join(context.runsDir, 'manifests');
  const relativeTargetPath = path.relative(process.cwd(), paths.updatedExistingRulePath ?? paths.generatedRulePath);
  const relativeExistingPath = result.existingRulePath
    ? path.relative(process.cwd(), result.existingRulePath)
    : undefined;

  const summary: PromptedRuleSummary = {
    request: result.request,
    action: result.mode === 'update' ? 'updated' : 'created',
    targetRulePath: relativeTargetPath,
    provider: result.provider,
    createdAt: new Date().toISOString(),
    runId: context.runId,
    baseOutputDir: path.relative(process.cwd(), context.runsDir),
    existingRulePath: relativeExistingPath,
    inputTokens: result.inputTokens,
    outputTokens: result.outputTokens,
    costUsd: result.costUsd,
    contextSources: result.context.segments.map<PromptContextSource>(segment => ({
      type: segment.type,
      identifier: segment.id,
      score: segment.score,
      tokenCount: segment.tokens,
      excerptPath: segment.path,
      excerptSnippet: segment.content.slice(0, 280),
    })),
    validationStatus: validation.status,
    validationIssues: validation.issues.length ? validation.issues : undefined,
    seedGuidanceId: result.seedGuidance?.id ?? result.context.seedGuidanceId,
    critiqueOutcome: result.critique?.outcome,
    specId: result.context.specContext?.id ?? commandOptions?.specId,
    specSegments: result.context.specContext?.segments?.map(segment => segment.id),
    specGuidanceId: result.context.specContext?.guidance?.id ?? result.seedGuidance?.id,
  };

  await updateRunManifestEntry(manifestsDir, context.runId, entry => {
    const prompts = entry.promptedRules ? [...entry.promptedRules] : [];
    prompts.push(summary);
    entry.promptedRules = prompts;
    return entry;
  });
}

function buildMetadata(
  result: TargetedRuleGenerationResult,
  paths: {
    generatedRulePath: string;
    previousRuleCopyPath?: string;
    diffPath?: string;
    options: PromptCommandOptions;
  },
  validation: {
    status: ValidationStatus;
    issues: string[];
  }
) {
  return {
    request: result.request,
    mode: result.mode,
    provider: result.provider,
    createdAt: new Date().toISOString(),
    promptDirectory: path.relative(process.cwd(), path.dirname(paths.generatedRulePath)),
    generatedRulePath: path.relative(process.cwd(), paths.generatedRulePath),
    existingRulePath: result.existingRulePath ? path.relative(process.cwd(), result.existingRulePath) : undefined,
    previousRuleCopyPath: paths.previousRuleCopyPath
      ? path.relative(process.cwd(), paths.previousRuleCopyPath)
      : undefined,
    diffPath: paths.diffPath ? path.relative(process.cwd(), paths.diffPath) : undefined,
    tokens: {
      input: result.inputTokens,
      output: result.outputTokens,
      context: result.context.totalTokens,
      maxContext: result.context.maxContextTokens,
    },
    costUsd: result.costUsd,
    autoConfirmed: result.autoConfirmed,
    planRendered: result.planRendered ?? false,
    options: {
      runId: result.context.runId,
      outputDir: result.context.runsDir,
      includeAggregated: result.context.includeAggregated,
      includeCategorized: result.context.includeCategorized,
      includeChunkSummaries: result.context.includeChunkSummaries,
      forceNew: paths.options.forceNew ?? false,
      forceUpdate: paths.options.forceUpdate ?? false,
      forceCreate: paths.options.forceCreate ?? false,
      dryRun: paths.options.dryRun ?? false,
      planOnly: paths.options.planOnly ?? false,
      withPlan: paths.options.withPlan ?? false,
      enableCritique: paths.options.enableCritique ?? false,
      maxSegmentsPerType: paths.options.maxSegmentsPerType,
      specId: paths.options.specId,
      specOutputDir: paths.options.specOutputDir,
      specMaxSegments: paths.options.specMaxSegments,
    },
    contextSegments: result.context.segments.map(segment => ({
      id: segment.id,
      label: segment.label,
      type: segment.type,
      score: segment.score,
      tokens: segment.tokens,
      path: segment.path ? path.relative(process.cwd(), segment.path) : undefined,
      categoryId: segment.categoryId,
      categoryGroup: segment.categoryGroup,
    })),
    missingArtifacts: result.context.missingArtifacts,
    primaryCategory: result.context.primaryCategory,
    aggregationAvailable: result.context.aggregationAvailable,
    seedGuidance: result.seedGuidance,
    spec: result.context.specContext
      ? {
        id: result.context.specContext.id,
        title: result.context.specContext.title,
        guidanceId: result.context.specContext.guidance?.id ?? result.seedGuidance?.id,
        segmentIds: result.context.specContext.segments?.map(segment => segment.id),
      }
      : undefined,
    critique: result.critique,
    validation: {
      status: validation.status,
      issues: validation.issues,
    },
  };
}

function renderContextMarkdown(result: TargetedRuleGenerationResult): string {
  const lines: string[] = [];
  lines.push(`# Request`);
  lines.push(result.request.trim());
  lines.push('');
  lines.push(`# Mode`);
  lines.push(result.mode);
  lines.push('');

  if (result.context.specContext) {
    lines.push(`# Specification`);
    lines.push(`ID: ${result.context.specContext.id}`);
    if (result.context.specContext.title) {
      lines.push(`Title: ${result.context.specContext.title}`);
    }
    if (result.context.specContext.manifest?.tags?.length) {
      lines.push(`Tags: ${result.context.specContext.manifest.tags.join(', ')}`);
    }
    lines.push(`Selected segments: ${result.context.specContext.segments?.length ?? 0}`);
    lines.push('');
  } else if (result.context.missingArtifacts.some(artifact => artifact.toLowerCase().includes('spec'))) {
    lines.push('# Specification');
    lines.push('Spec requested but no registry data was resolved.');
    lines.push('');
  }
  lines.push(`# Selected Context`);

  if (!result.context.segments.length) {
    lines.push('No context segments were selected.');
  } else {
    result.context.segments.forEach(segment => {
      lines.push(`## ${segment.label}`);
      lines.push('');
      lines.push(segment.content.trim());
      lines.push('');
    });
  }

  if (result.context.missingArtifacts.length) {
    lines.push(`# Missing Artifacts`);
    result.context.missingArtifacts.forEach(artifact => lines.push(`- ${artifact}`));
    lines.push('');
  }

  return lines.join('\n');
}

function validateRuleContent(
  content: string,
  options: {
    request?: string;
    specContext?: SpecContextSummary;
    seedGuidance?: CategorySeedGuidance;
  } = {}
): RuleValidationResult {
  const { request, specContext, seedGuidance } = options;
  const blockingIssues: string[] = [];
  const warningIssues: string[] = [];
  const trimmed = content.trim();

  const frontmatterMatch = trimmed.match(/^---\s*\n([\s\S]*?)\n---\s*\n?/);
  if (!frontmatterMatch) {
    blockingIssues.push('Missing or malformed YAML frontmatter block.');
  }

  const frontmatter = frontmatterMatch ? frontmatterMatch[1] : '';
  const lowerFrontmatter = frontmatter.toLowerCase();

  REQUIRED_FRONTMATTER_KEYS.forEach(key => {
    const normalizedKey = key.toLowerCase();
    if (!new RegExp(`^\\s*${normalizedKey}\\s*:`, 'm').test(lowerFrontmatter)) {
      blockingIssues.push(`Frontmatter must include "${key}".`);
    }
  });

  if (frontmatter && !/^\s*globs\s*:\s*\n\s*-\s+/m.test(frontmatter)) {
    const message = 'Frontmatter "globs" should list at least one glob entry.';
    if (specContext) {
      warningIssues.push(message);
    } else {
      blockingIssues.push(message);
    }
  }

  const body = frontmatterMatch ? trimmed.slice(frontmatterMatch[0].length) : trimmed;
  if (!/#\s+/.test(body)) {
    blockingIssues.push('Rule body must include at least one Markdown heading.');
  }

  const truncationWarning = detectTruncation(body);
  if (truncationWarning) {
    warningIssues.push(truncationWarning);
  }

  const headingMatches = Array.from(body.matchAll(/^#{1,6}\s+(.*)$/gm));
  const normalizedHeadings = headingMatches.map(match => match[1].trim().toLowerCase());

  if (seedGuidance?.requiredSections?.length) {
    seedGuidance.requiredSections.forEach(section => {
      const target = section.toLowerCase();
      const matched = normalizedHeadings.some(heading => heading === target || heading.includes(target));
      if (!matched) {
        const issue = `Missing required section heading "${section}" from seed guidance.`;
        if (seedGuidance.id?.startsWith('spec/')) {
          warningIssues.push(issue);
        } else {
          blockingIssues.push(issue);
        }
      }
    });
  }

  if (seedGuidance?.crossReferences?.length) {
    seedGuidance.crossReferences.forEach(ref => {
      if (!trimmed.includes(ref)) {
        const issue = `Rule must include cross-reference "${ref}" from seed guidance.`;
        if (seedGuidance.id?.startsWith('spec/')) {
          warningIssues.push(issue);
        } else {
          blockingIssues.push(issue);
        }
      }
    });
  }

  if (specContext) {
    const skipSpecMention = Boolean(specContext.manifest?.metadata?.skipSpecMention);
    const bodyLower = body.toLowerCase();
    const specIdLower = specContext.id.toLowerCase();
    const specTitleLower = specContext.title?.toLowerCase();

    if (!skipSpecMention) {
      if (
        !bodyLower.includes(specIdLower) &&
        (!specTitleLower || !bodyLower.includes(specTitleLower))
      ) {
        warningIssues.push(
          `Rule should reference the source specification "${specContext.title ?? specContext.id}".`
        );
      }
    }

    const manifestSections = normalizeMetadataArray(specContext.manifest?.metadata?.requiredSections);
    manifestSections?.forEach(section => {
      const target = section.toLowerCase();
      const matched = normalizedHeadings.some(heading => heading === target || heading.includes(target));
      if (!matched) {
        warningIssues.push(`Specification requires section heading "${section}".`);
      }
    });

    const manifestCrossRefs = normalizeMetadataArray(
      specContext.manifest?.metadata?.requiredCrossReferences
    );
    manifestCrossRefs?.forEach(ref => {
      if (!trimmed.includes(ref)) {
        warningIssues.push(`Specification requires cross-reference "${ref}".`);
      }
    });

    const manifestKeywords = normalizeMetadataArray(specContext.manifest?.metadata?.requiredKeywords);
    manifestKeywords?.forEach(keyword => {
      if (!bodyLower.includes(keyword.toLowerCase())) {
        warningIssues.push(`Specification requires mentioning keyword "${keyword}".`);
      }
    });
  }

  // Enhanced markdown validation for doc-focused rules
  if (request && isMarkdownFocusedRequest(request)) {
    const mdValidation = validateMarkdownGovernance(body);
    if (!mdValidation.valid) {
      mdValidation.issues
        .filter(issue => issue.type === 'error')
        .forEach(issue => {
          const fullMessage = issue.message + (issue.suggestion ? ` (${issue.suggestion})` : '');
          blockingIssues.push(fullMessage);
        });
    }

    // Validate glob alignment for markdown rules
    const globsMatch = frontmatter.match(/globs:\s*\n((?:\s+-\s+.+\n?)*)/);
    if (globsMatch) {
      const globs = globsMatch[1]
        .split('\n')
        .map(line => line.trim().replace(/^-\s+/, '').replace(/['"]/g, ''))
        .filter(Boolean);

      const globIssues = validateGlobAlignment(globs, ['**/*.md', 'docs/', 'README']);
      globIssues
        .filter(issue => issue.type === 'error')
        .forEach(issue => {
          blockingIssues.push(issue.message + (issue.suggestion ? ` (${issue.suggestion})` : ''));
        });
    }
  }

  return {
    valid: blockingIssues.length === 0,
    issues: [
      ...blockingIssues,
      ...warningIssues.map(warning => `Warning: ${warning}`),
    ],
  };
}

function isMarkdownFocusedRequest(request: string): boolean {
  const lowerRequest = request.toLowerCase();
  return (
    lowerRequest.includes('markdown') ||
    lowerRequest.includes('documentation') ||
    lowerRequest.includes('heading') ||
    lowerRequest.includes('code fence') ||
    lowerRequest.includes('code block')
  );
}

function normalizeMetadataArray(value: unknown): string[] | undefined {
  if (!value) return undefined;
  if (Array.isArray(value)) {
    const normalized = value
      .map(item => (typeof item === 'string' ? item.trim() : ''))
      .filter(Boolean);
    return normalized.length ? normalized : undefined;
  }
  if (typeof value === 'string') {
    const normalized = value
      .split(',')
      .map(part => part.trim())
      .filter(Boolean);
    return normalized.length ? normalized : undefined;
  }
  return undefined;
}

export function detectTruncation(body: string): string | undefined {
  const lines = body.trimEnd().split('\n');
  if (!lines.length) return undefined;

  const lastLine = lines[lines.length - 1];
  if (!lastLine.trim()) {
    return undefined;
  }

  const unmatchedBackticks = (body.match(/```/g) ?? []).length % 2 !== 0;
  if (unmatchedBackticks) {
    return 'Rule output appears truncated (mismatched code fences). Consider increasing --max-output-tokens or reducing context.';
  }

  if (/<example[^>]*>[\s\S]*$/.test(body) && !body.includes('</example>')) {
    return 'Rule output appears truncated (unfinished <example> block). Consider increasing --max-output-tokens or reducing context.';
  }

  if (/```[a-zA-Z0-9]*\s*$/.test(lastLine)) {
    return 'Rule output ends inside a code block. Consider increasing --max-output-tokens or reducing context.';
  }

  const headingRegex = /^(#+)\s+(.*)$/;
  for (let i = lines.length - 1; i >= 0; i--) {
    const line = lines[i].trim();
    if (!line) continue;
    const match = headingRegex.exec(line);
    if (match) {
      const level = match[1].length;
      const subsequentContent = lines.slice(i + 1).some(nextLine => {
        const trimmed = nextLine.trim();
        return trimmed && !headingRegex.test(trimmed);
      });
      if (level <= 3 && !subsequentContent) {
        return `Rule output may be truncated after heading "${line}". Consider increasing --max-output-tokens or reducing context.`;
      }
      break;
    } else {
      break;
    }
  }

  return undefined;
}

function ensureTrailingNewline(text: string): string {
  return text.endsWith('\n') ? text : `${text}\n`;
}

function slugify(input: string): string {
  return input
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
}

async function readTextFile(filePath: string): Promise<string | undefined> {
  try {
    return await fs.readFile(filePath, 'utf-8');
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
      return undefined;
    }
    throw error;
  }
}

function generateDiff(
  previousContent: string,
  newContent: string,
  previousLabel: string,
  newLabel: string
): string {
  const oldLines = previousContent.split('\n');
  const newLines = newContent.split('\n');
  const lcsMatrix = buildLcsMatrix(oldLines, newLines);
  const operations = backtrackDiff(oldLines, newLines, lcsMatrix);

  const diffLines: string[] = [];
  diffLines.push(`--- ${previousLabel}`);
  diffLines.push(`+++ ${newLabel}`);
  diffLines.push('@@');

  operations.forEach(op => {
    if (op.type === 'equal') {
      diffLines.push(`  ${op.line}`);
    } else if (op.type === 'remove') {
      diffLines.push(`- ${op.line}`);
    } else {
      diffLines.push(`+ ${op.line}`);
    }
  });

  return diffLines.join('\n');
}

function buildLcsMatrix(a: string[], b: string[]): number[][] {
  const rows = a.length + 1;
  const cols = b.length + 1;
  const matrix: number[][] = Array.from({ length: rows }, () => Array(cols).fill(0));

  for (let i = a.length - 1; i >= 0; i--) {
    for (let j = b.length - 1; j >= 0; j--) {
      if (a[i] === b[j]) {
        matrix[i][j] = matrix[i + 1][j + 1] + 1;
      } else {
        matrix[i][j] = Math.max(matrix[i + 1][j], matrix[i][j + 1]);
      }
    }
  }

  return matrix;
}

type DiffOperation =
  | { type: 'equal'; line: string }
  | { type: 'remove'; line: string }
  | { type: 'add'; line: string };

function backtrackDiff(a: string[], b: string[], matrix: number[][]): DiffOperation[] {
  const operations: DiffOperation[] = [];
  let i = 0;
  let j = 0;

  while (i < a.length && j < b.length) {
    if (a[i] === b[j]) {
      operations.push({ type: 'equal', line: a[i] });
      i++;
      j++;
    } else if (matrix[i + 1][j] >= matrix[i][j + 1]) {
      operations.push({ type: 'remove', line: a[i] });
      i++;
    } else {
      operations.push({ type: 'add', line: b[j] });
      j++;
    }
  }

  while (i < a.length) {
    operations.push({ type: 'remove', line: a[i] });
    i++;
  }

  while (j < b.length) {
    operations.push({ type: 'add', line: b[j] });
    j++;
  }

  return operations;
}


