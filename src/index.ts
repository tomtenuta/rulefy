import { Command } from 'commander';
import path from 'node:path';
import process from 'node:process';
import pc from 'picocolors';
import { aggregateCommand } from './aggregate.js';
import { categorizeCommand, CategorizeCommandOptions } from './categorize.js';
import { charterCommand, CharterCommandOptions } from './charter.js';
import { installCommand, InternalInstallOptions } from './install.js';
import { promptCommand } from './prompt.js';
import { reviewCommand } from './review.js';
import { rulesGenerate } from './rulesGenerate.js';
import { handleSpecsCommand } from './specs/registerCommand.js';
import type { PromptCommandOptions } from './types.js';
import { createCliBridge } from './bridge/cli-bridge.js';

/**
 * Main TypeScript CLI entry point.
 *
 * This function is called by:
 * 1. bin/rulefy.cjs -> CliBridge -> FallbackHandler (when Go binary unavailable)
 * 2. Direct import for programmatic usage
 *
 * The CliBridge in bin/rulefy.cjs handles routing to Go binary first,
 * then falls back to this function if:
 * - Go binary not available
 * - RULEFY_USE_TYPESCRIPT=true
 * - RULEFY_USE_GO=false
 * - Go binary execution fails
 *
 * See: src/bridge/fallback-handler.ts lines 162-174 for fallback logic
 */
export const run = async (): Promise<void> => {
  try {
    const rawArgs = process.argv.slice(2);

    const primaryCommand = rawArgs[0];

    if (primaryCommand === 'categorize') {
      await handleCategorizeCommand(rawArgs);
      return;
    }

    if (primaryCommand === 'aggregate') {
      await handleAggregateCommand(rawArgs);
      return;
    }

    if (primaryCommand === 'charter') {
      await handleCharterCommand(rawArgs);
      return;
    }

    if (primaryCommand === 'install') {
      await handleInstallCommand(rawArgs);
      return;
    }

    if (primaryCommand === 'review') {
      await handleReviewCommand(rawArgs);
      return;
    }

  if (primaryCommand === 'specs') {
    await handleSpecsCommand(rawArgs.slice(1));
    return;
  }

    if (primaryCommand === 'prompt') {
      await handlePromptCommand(rawArgs);
      return;
    }

    const program = new Command();
    
    program
      .description('Rulefy - Transform GitHub repositories into cursor rules instructions')
      .argument('[repo-path]', 'Path to the repository', '.')
      .allowExcessArguments(true)
      .option('--provider <provider>', 'LLM model to use (default: "claude-opus-4-1-20250805")')
      .option('--description <text>', 'Description of what should be rulefied')
      .option('--rule-type <type>', 'Type of rule to generate (auto, manual, agent, always)')
      .option('--chunk-size <size>', 'Chunk size for the repository to be processed in one go (default: 100000)', '100000')
      .option('--chunk-delay <seconds>', 'Delay in seconds between processing chunks (default: 0, use 60 for rate-limited accounts)', '0')
      .allowUnknownOption(true);

    program.parse(process.argv);

    const options = program.opts();
    const args = program.args;

    // Find the repository path (first argument that doesn't start with --)
    const repoPathIndex = args.findIndex(arg => !arg.startsWith('--'));
    const repoPath = repoPathIndex >= 0 ? args[repoPathIndex] : '.';
    
    console.log(pc.bold(`\n🧩 Rulefy - Generating cursor rules for ${repoPath}\n`));
    
    if (options.description) {
      console.log(pc.cyan(`Rulefying with description: "${options.description}"\n`));
    }
    
    // Create a dictionary for additional options (supporting multiple values)
    const additionalOptions: Record<string, string | string[]> = {};
    
    // Known options already handled by Commander (these should NOT be passed to repomix)
    const knownOptions = ['provider', 'description', 'rule-type', 'chunk-size', 'chunk-delay'];
    const knownOptionFlags = knownOptions.map(opt => `--${opt}`);
    
    // Options that can have multiple values
    const multiValueOptions = ['include', 'ignore', 'exclude'];
    
    // Parse additional options from args array
    for (let i = 0; i < args.length; i++) {
      const arg = args[i];
      
      // Skip the repository path
      if (i === repoPathIndex) continue;
      
      // Check if it's an option (starts with --)
      if (arg.startsWith('--') && !knownOptionFlags.includes(arg)) {
        const optionName = arg.slice(2); // Remove '--'
        
        // Check if next argument exists and doesn't start with -- and isn't the repo path
        if (i + 1 < args.length && !args[i + 1].startsWith('--') && i + 1 !== repoPathIndex) {
          const value = args[i + 1];
          
          // Handle multi-value options
          if (multiValueOptions.includes(optionName)) {
            if (additionalOptions[optionName]) {
              // If already exists, convert to array or append to array
              if (Array.isArray(additionalOptions[optionName])) {
                (additionalOptions[optionName] as string[]).push(value);
              } else {
                additionalOptions[optionName] = [additionalOptions[optionName] as string, value];
              }
            } else {
              // First occurrence - keep as array to make handling consistent
              additionalOptions[optionName] = [value];
            }
          } else {
            additionalOptions[optionName] = value;
          }
          
          i++; // Skip the next argument since we've used it as a value
        } else {
          // Option without value (boolean flag)
          additionalOptions[optionName] = 'true';
        }
      }
    }
    
    await rulesGenerate(repoPath, {
      description: options.description,
      ruleType: options.ruleType,
      provider: options.provider,
      chunkSize: parseInt(options.chunkSize, 10),
      chunkDelay: parseInt(options.chunkDelay, 10),
      additionalOptions
    });

  } catch (error) {
    if (error instanceof Error) {
      console.error('Error:', error.message);
    } else {
      console.error('Unknown error occurred');
    }
    process.exit(1);
  }
};

async function handleInstallCommand(args: string[]): Promise<void> {
  const commandArgs = args.slice(1);
  const installProgram = new Command();

  installProgram
    .name('rulefy install')
    .description('Install approved rule artifacts into .cursor/rules')
    .argument('[runId]', 'Run identifier or "latest" (default)')
    .option('--cursor-dir <path>', 'Target .cursor/rules directory', '.cursor/rules')
    .option('--runs-dir <path>', 'Directory containing rulefy run outputs', 'rulefy_rules')
    .option('--include <ids...>', 'Rule IDs to include (comma separated or repeated)')
    .option('--groups <groups...>', 'Rule groups to include (comma separated or repeated)')
    .option('--charter-only', 'Install charter file only')
    .option('--categories-only', 'Install category rules only')
    .option('--dry-run', 'Preview install plan without writing files')
    .option('--backup', 'Back up existing files before modifying them')
    .option('--prune-stale', 'Remove rules missing from the selected run')
    .option('--force', 'Allow installing runs that are not approved')
    .option('--note <message>', 'Attach a custom note to the run manifest');

  installProgram.parse(commandArgs, { from: 'user' });

  const opts = installProgram.opts<InternalInstallOptions>();
  const [runId] = installProgram.processedArgs as [string | undefined];

  await installCommand(runId, {
    cursorDir: opts.cursorDir,
    runsDir: opts.runsDir,
    include: parseListOption(opts.include),
    groups: parseListOption(opts.groups),
    charterOnly: opts.charterOnly,
    categoriesOnly: opts.categoriesOnly,
    dryRun: opts.dryRun,
    backup: opts.backup,
    pruneStale: opts.pruneStale,
    force: opts.force,
    note: opts.note,
  });
}

async function handleCategorizeCommand(args: string[]): Promise<void> {
  const commandArgs = args.slice(1);
  const categorizeProgram = new Command();

  categorizeProgram
    .name('rulefy categorize')
    .description('Generate a suite of categorized Cursor rules from existing chunk summaries')
    .argument('<chunks-dir>', 'Directory containing cursorrules chunk files')
    .option('--provider <provider>', 'LLM model to use for categorization (default: "claude-opus-4-1-20250805")')
    .option('--synthesis-level <level>', 'Depth of cross-chunk synthesis (1-10)', '8')
    .option('--max-categories <num>', 'Maximum number of categories to generate')
    .option('--min-category-size <num>', 'Minimum number of insights per category', '5')
    .option('--output <directory>', 'Directory to write categorized rules into')
    .option('--aggregation-threshold <num>', 'Minimum chunks to trigger aggregation (default: 10)', '10')
    .option('--max-aggregation-tokens <num>', 'Maximum tokens for aggregated summary (default: 5000)', '5000')
    .option('--cluster-similarity <num>', 'Similarity threshold for clustering (0-1)', '0.3')
    .option('--no-preserve-examples', 'Do not preserve code examples when aggregating')
    .option('--no-detect-conflicts', 'Do not detect conflicting guidance during aggregation')
    .option('--summary-only', 'Categorize using aggregated summary only (skip raw excerpts)')
    .option('--no-industry-standards', 'Do not enforce industry standard category alignment')
    .option('--run-id <value>', 'Custom identifier for this run (default: timestamp)')
    .option('--keep-runs <num>', 'Keep only the N most recent runs')
    .option('--no-latest', 'Do not update the latest run symlink')
    .option('--no-charter', 'Skip generating an overarching charter after categorization');

  categorizeProgram.parse(commandArgs, { from: 'user' });

  const opts = categorizeProgram.opts<CategorizeCommandOptions>();
  const [chunksDir] = categorizeProgram.processedArgs as [string];

  await categorizeCommand(chunksDir, opts);
}

async function handleAggregateCommand(args: string[]): Promise<void> {
  const commandArgs = args.slice(1);
  const aggregateProgram = new Command();

  aggregateProgram
    .name('rulefy aggregate')
    .description('Aggregate chunk summaries into a master synthesis document')
    .argument('<chunks-dir>', 'Directory containing cursorrules chunk files')
    .option('--provider <provider>', 'LLM model to use for aggregation (default: "claude-opus-4-1-20250805")')
    .option('--aggregation-threshold <num>', 'Minimum chunks to trigger aggregation (default: 10)', '10')
    .option('--max-aggregation-tokens <num>', 'Maximum tokens for aggregated summary (default: 5000)', '5000')
    .option('--cluster-similarity <num>', 'Similarity threshold for clustering (0-1)', '0.3')
    .option('--run-id <value>', 'Custom identifier for this run (default: timestamp)')
    .option('--keep-runs <num>', 'Keep only the N most recent runs')
    .option('--no-latest', 'Do not update the latest run symlink')
    .option('--no-preserve-examples', 'Do not preserve code examples in aggregation artifacts')
    .option('--no-detect-conflicts', 'Do not flag conflicts in the aggregated summary')
    .option('--summary-only', 'Generate aggregation summary without raw excerpts')
    .option('--output <directory>', 'Directory to write aggregation artifacts into');

  aggregateProgram.parse(commandArgs, { from: 'user' });

  const opts = aggregateProgram.opts();
  const [chunksDir] = aggregateProgram.processedArgs as [string];

  await aggregateCommand(chunksDir, opts);
}

async function handleCharterCommand(args: string[]): Promise<void> {
  const commandArgs = args.slice(1);
  const charterProgram = new Command();

  charterProgram
    .name('rulefy charter')
    .description('Generate an overarching project charter rule for a recorded run')
    .argument('[runId]', 'Run identifier or "latest" (default)')
    .option('--output <directory>', 'Base output directory containing run data', process.cwd())
    .option('--provider <provider>', 'LLM model to use for charter generation (default: "claude-opus-4-1-20250805")')
    .option('--max-summary-chars <num>', 'Maximum characters from aggregation summary to include (default: 4000)')
    .option('--max-cluster-highlights <num>', 'Maximum highlights per cluster (default: 5)')
    .option('--no-aggregated', 'Exclude aggregated synthesis markdown from the prompt')
    .option('--no-clusters', 'Exclude cluster digest from the prompt')
    .option('--no-directory', 'Exclude the category directory listing');

  charterProgram.parse(commandArgs, { from: 'user' });

  const opts = charterProgram.opts<CharterCommandOptions>();
  const [runId] = charterProgram.processedArgs as [string | undefined];

  await charterCommand(runId, opts);
}

async function handleReviewCommand(args: string[]): Promise<void> {
  const commandArgs = args.slice(1);
  const reviewProgram = new Command();

  reviewProgram
    .name('rulefy review')
    .description('Inspect aggregation results for a given run')
    .argument('[runId]', 'Run identifier or "latest" (default)')
    .option('--output <directory>', 'Base output directory containing run data', process.cwd())
    .option('--list', 'List available runs')
    .option('--show', 'Print the aggregated summary to stdout')
    .option('--note <text>', 'Attach a review note to the run')
    .option('--status <status>', 'Set review status (pending|approved)');

  reviewProgram.parse(commandArgs, { from: 'user' });
  const opts = reviewProgram.opts();
  const [runId] = reviewProgram.processedArgs as [string | undefined];
  const statusSource = reviewProgram.getOptionValueSource('status');

  await reviewCommand(runId, {
    output: opts.output,
    list: opts.list ?? false,
    show: opts.show ?? false,
    note: opts.note,
    status: statusSource ? opts.status : undefined,
  });
}

async function handlePromptCommand(args: string[]): Promise<void> {
  const commandArgs = args.slice(1);
  const promptProgram = new Command();

  promptProgram
    .name('rulefy prompt')
    .description('Generate or update targeted Cursor rules from an interactive prompt')
    .argument('[request]', 'Prompt text describing the rule you need')
    .option('--request <text>', 'Prompt text describing the rule you need')
    .option('--run <id>', 'Target run identifier or "latest"', 'latest')
    .option('--output <directory>', 'Directory containing run outputs', 'rulefy_rules')
    .option('--provider <provider>', 'LLM provider to use', 'claude-opus-4-1-20250805')
    .option('--max-context-tokens <num>', 'Maximum tokens permitted for prompt context')
    .option('--max-output-tokens <num>', 'Maximum tokens permitted for model response')
    .option('--dry-run', 'Preview context selection without invoking the LLM')
    .option('--auto-confirm', 'Skip confirmation prompts and proceed automatically')
    .option('--force-new', 'Always create a new rule even if a similar one exists')
    .option('--force-create', 'Alias for --force-new; always create a new rule even if similar exists')
    .option('--force-update', 'Force updating the highest-confidence existing rule regardless of alignment checks')
    .option('--include <globs...>', 'Additional glob patterns to include while scanning repository context')
    .option('--exclude <globs...>', 'Glob patterns to exclude while scanning repository context')
    .option('--no-embeddings', 'Disable embedding-based relevance scoring')
    .option('--embedding-provider <provider>', 'Override embedding provider identifier')
    .option('--plan-only', 'Alias for --dry-run, prints plan without executing')
    .option('--with-plan', 'Render plan before generation and require confirmation unless --auto-confirm is set')
    .option('--enable-critique', 'Run a critique pass after generation')
    .option('--no-aggregated', 'Omit aggregated summaries from context selection')
    .option('--no-categorized', 'Omit categorized rules from context selection')
    .option('--no-chunk-summaries', 'Omit raw chunk summaries from context selection')
    .option('--repo <path>', 'Optional repository path override for scanning fresh context')
    .option('--include-existing-rule', 'Include the most relevant existing rule content in prompts')
    .option('--max-segments-per-type <num>', 'Limit the number of context segments per type', parseInt)
    .option('--spec <id>', 'Registered spec identifier to seed context and prompting')
    .option('--spec-dir <dir>', 'Directory containing registered spec data')
    .option(
      '--spec-max-segments <num>',
      'Maximum number of spec segments to include alongside run context',
      value => parseInt(value, 10)
    );

  promptProgram.parse(commandArgs, { from: 'user' });

  const opts = promptProgram.opts<{
    request?: string;
    run?: string;
    output?: string;
    provider?: string;
    maxContextTokens?: string;
    maxOutputTokens?: string;
    dryRun?: boolean;
    autoConfirm?: boolean;
    forceNew?: boolean;
    include?: string[];
    exclude?: string[];
    embeddings?: boolean;
    embeddingProvider?: string;
    planOnly?: boolean;
    withPlan?: boolean;
    enableCritique?: boolean;
    aggregated?: boolean;
    categorized?: boolean;
    chunkSummaries?: boolean;
    repo?: string;
    includeExistingRule?: boolean;
    forceCreate?: boolean;
    forceUpdate?: boolean;
    maxSegmentsPerType?: number;
    spec?: string;
    specDir?: string;
    specMaxSegments?: number;
  }>();

  const [requestArg] = promptProgram.processedArgs as [string | undefined];
  const request = opts.request ?? requestArg;

  if (!request) {
    throw new Error('Prompt request is required. Provide it as an argument or with --request.');
  }

  const forceCreate = (opts.forceNew ?? false) || (opts.forceCreate ?? false);
  const forceUpdate = opts.forceUpdate ?? false;
  if (forceCreate && forceUpdate) {
    throw new Error('Cannot use --force-update and --force-create/--force-new simultaneously.');
  }

  const parsedSegmentsLimit =
    opts.maxSegmentsPerType !== undefined
      ? Number(opts.maxSegmentsPerType)
      : undefined;
  if (parsedSegmentsLimit !== undefined && Number.isNaN(parsedSegmentsLimit)) {
    throw new Error('--max-segments-per-type must be a number.');
  }

  const parsedSpecMaxSegments =
    opts.specMaxSegments !== undefined
      ? Number(opts.specMaxSegments)
      : undefined;
  if (parsedSpecMaxSegments !== undefined && Number.isNaN(parsedSpecMaxSegments)) {
    throw new Error('--spec-max-segments must be a number.');
  }

  const resolvedOptions: PromptCommandOptions = {
    request,
    runId: opts.run ?? 'latest',
    outputDir: opts.output ?? 'rulefy_rules',
    provider: opts.provider ?? 'claude-opus-4-1-20250805',
    maxContextTokens: opts.maxContextTokens ? parseInt(opts.maxContextTokens, 10) : undefined,
    maxOutputTokens: opts.maxOutputTokens ? parseInt(opts.maxOutputTokens, 10) : undefined,
    dryRun: opts.dryRun ?? opts.planOnly ?? false,
    autoConfirm: opts.autoConfirm ?? false,
    forceNew: forceCreate,
    forceCreate,
    forceUpdate,
    includeGlobs: parseListOption(opts.include),
    excludeGlobs: parseListOption(opts.exclude),
    useEmbeddings: opts.embeddings !== false,
    embeddingProvider: opts.embeddingProvider,
    planOnly: opts.planOnly ?? false,
    withPlan: opts.withPlan ?? opts.planOnly ?? false,
    enableCritique: opts.enableCritique ?? false,
    includeAggregated: opts.aggregated !== false,
    includeCategorized: opts.categorized !== false,
    includeChunkSummaries: opts.chunkSummaries !== false,
    repoPathOverride: opts.repo,
    includeExistingRuleContent: opts.includeExistingRule ?? false,
    maxSegmentsPerType: parsedSegmentsLimit,
    specId: opts.spec,
    specOutputDir: opts.specDir ? path.resolve(opts.specDir) : undefined,
    specMaxSegments: parsedSpecMaxSegments,
  };

  await promptCommand(resolvedOptions);
}

function parseListOption(value?: string | string[]): string[] | undefined {
  if (!value) {
    return undefined;
  }
  const values = (Array.isArray(value) ? value : [value])
    .flatMap(item => item.split(','))
    .map(item => item.trim())
    .filter(Boolean);
  return values.length ? values : undefined;
}