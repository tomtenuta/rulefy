import Anthropic from '@anthropic-ai/sdk';
import { stdin as input, stdout as output } from 'node:process';
import readline from 'node:readline/promises';
import pc from 'picocolors';
import { buildTargetedContext, DEFAULT_MAX_SEGMENTS_PER_TYPE } from './context/targetedContext.js';
import { resolveSeedGuidance } from './prompts/categorySeeds.js';
import { buildTargetedRuleSystemPrompt, buildTargetedRuleUserPrompt } from './prompts/targetedRulePrompt.js';
import type {
  CategorySeedGuidance,
  PromptCommandOptions,
  RuleCritiqueSummary,
  SpecContextSummary,
  TargetedContextResult,
  TargetedRuleGenerationResult,
  TargetedRuleMode,
} from './types.js';
import { countTokens, countTokensForSegments } from './utils/tokenCounter.js';

const COST_PER_TOKEN_USD = 3e-6;
const DEFAULT_MAX_OUTPUT_TOKENS = 2400;
const MIN_SCORE_FOR_UPDATE = 0.45;
const HIGH_CONFIDENCE_THRESHOLD = 0.7;

export interface TargetedRuleWorkflowOptions extends PromptCommandOptions {
  stdout?: typeof output;
  stdin?: typeof input;
}

export async function runTargetedRuleWorkflow(
  options: TargetedRuleWorkflowOptions
): Promise<TargetedRuleGenerationResult> {
  const context = await buildTargetedContext(options);
  if (options.specId && !options.maxOutputTokens) {
    options.maxOutputTokens = 9600;
  }
  const mode = resolveMode(context, options);
  const seedGuidance = resolveSeedGuidance(
    context.primaryCategory,
    context.matchedCategoryProfiles,
    context.specContext
      ? {
        specId: context.specContext.id,
        manifest: context.specContext.manifest,
        explicitGuidance: context.specContext.guidance,
      }
      : undefined
  );
  if (seedGuidance) {
    context.seedGuidanceId = seedGuidance.id;
    if (context.specContext && seedGuidance.id.startsWith('spec/')) {
      context.specContext = {
        ...context.specContext,
        guidance: seedGuidance,
      };
    }
  }

  const planRendered = Boolean(options.planOnly || options.dryRun || options.withPlan);
  if (planRendered) {
    renderPlan(context, mode, options, seedGuidance);
  }

  if ((options.dryRun || options.planOnly)) {
    return {
      mode,
      request: options.request,
      provider: options.provider,
      context,
      dryRun: true,
      autoConfirmed: options.autoConfirm ?? false,
      planRendered: true,
      seedGuidance,
    };
  }

  if (options.withPlan && !options.autoConfirm) {
    await confirmPlanProceed(options, seedGuidance);
  }

  logContextWarnings(context, mode, options);
  ensureApiKey();

  const selectedSegments = context.segments;
  const userPrompt = buildTargetedRuleUserPrompt({
    request: options.request,
    mode,
    context,
    selectedSegments,
    existingRuleContent: mode === 'update' ? context.existingRule?.content : undefined,
    existingRulePath: mode === 'update' ? context.existingRule?.path : undefined,
    specContext: context.specContext,
  }, seedGuidance);

  const systemPrompt = buildTargetedRuleSystemPrompt(mode, seedGuidance, context.specContext);

  const inputTokens =
    countTokens(systemPrompt) +
    countTokens(userPrompt) +
    countTokensForSegments(selectedSegments.map(segment => segment.content));
  const maxOutputTokens = options.maxOutputTokens ?? DEFAULT_MAX_OUTPUT_TOKENS;

  const estimatedCost = (inputTokens + maxOutputTokens) * COST_PER_TOKEN_USD;

  const autoConfirmed = options.autoConfirm ?? false;
  const isMockProvider = process.env.ANTHROPIC_API_KEY === 'dummy-key' || options.provider === 'mock';

  if (isMockProvider) {
    console.log(pc.yellow('Using mock targeted rule generator (no API call).'));
    const mockRule = buildMockRule({
      request: options.request,
      mode,
      context,
    });

    const mockResult: TargetedRuleGenerationResult = {
      mode,
      request: options.request,
      provider: options.provider,
      context,
      ruleContent: mockRule,
      existingRulePath: context.existingRule?.path,
      dryRun: false,
      inputTokens,
      outputTokens: Math.min(maxOutputTokens, 900),
      costUsd: 0,
      autoConfirmed: true,
      planRendered,
      seedGuidance,
    };
    if (options.enableCritique) {
      mockResult.critique = buildMockCritique(mockRule, seedGuidance, context.specContext);
    }
    return mockResult;
  }

  if (!autoConfirmed) {
    await confirmCost(estimatedCost, options);
  }

  const client = new Anthropic({
    apiKey: process.env.ANTHROPIC_API_KEY ?? '',
  });

  console.log(pc.cyan('\n🧠 Generating targeted rule with Claude...\n'));

  const response = await client.messages.create({
    model: options.provider,
    max_tokens: maxOutputTokens,
    temperature: 0.4,
    system: systemPrompt,
    messages: [
      {
        role: 'user',
        content: userPrompt,
      },
    ],
  });

  const ruleContent = response.content
    .map(part => ('text' in part ? part.text : ''))
    .join('')
    .trim();

  const outputTokens = response.usage?.output_tokens;
  const totalCost = response.usage
    ? response.usage.input_tokens * COST_PER_TOKEN_USD + response.usage.output_tokens * COST_PER_TOKEN_USD
    : estimatedCost;

  const result: TargetedRuleGenerationResult = {
    mode,
    request: options.request,
    provider: options.provider,
    context,
    ruleContent,
    existingRulePath: context.existingRule?.path,
    dryRun: false,
    inputTokens: response.usage?.input_tokens ?? inputTokens,
    outputTokens,
    costUsd: totalCost,
    autoConfirmed,
    planRendered,
    seedGuidance,
  };
  if (options.enableCritique) {
    result.critique = await performCritique({
      ruleContent,
      provider: options.provider,
      seedGuidance,
      specContext: context.specContext,
      client,
    });
  }
  return result;
}

function resolveMode(context: TargetedContextResult, options: PromptCommandOptions): TargetedRuleMode {
  if (options.forceCreate || options.forceNew) {
    console.log(pc.yellow('Forcing rule creation due to --force-create/--force-new.'));
    return 'create';
  }

  const candidate = context.existingRule;

  if (options.forceUpdate) {
    if (!candidate) {
      console.log(pc.yellow('No existing rule candidate found; cannot apply --force-update. Falling back to rule creation.'));
      return 'create';
    }
    console.log(pc.yellow('Forcing update of the highest-confidence existing rule due to --force-update.'));
    return 'update';
  }

  if (!candidate) {
    console.log(pc.yellow('No existing rule candidate found; generating a new targeted rule.'));
    return 'create';
  }

  const categoryAligned = (() => {
    if (context.primaryCategory && candidate.categoryId) {
      return context.primaryCategory.id === candidate.categoryId;
    }
    return true;
  })();

  if (!categoryAligned) {
    console.log(
      pc.yellow(
        `Existing rule candidate (${candidate.path}) does not match the highest-confidence category (${context.primaryCategory?.id ?? 'unknown'}). Generating a new rule instead.`
      )
    );
    return 'create';
  }

  const aggregationAvailable = context.aggregationAvailable;
  if (!aggregationAvailable && candidate.score < HIGH_CONFIDENCE_THRESHOLD) {
    console.log(
      pc.yellow(
        'Aggregation artifacts are unavailable and the top candidate score is below the high-confidence threshold. Defaulting to rule creation.'
      )
    );
    return 'create';
  }

  if (candidate.score < MIN_SCORE_FOR_UPDATE) {
    console.log(
      pc.yellow(
        `Existing rule candidate score ${candidate.score.toFixed(2)} is below the minimum alignment threshold (${MIN_SCORE_FOR_UPDATE}). Generating a new rule.`
      )
    );
    return 'create';
  }

  return 'update';
}

function renderPlan(
  context: TargetedContextResult,
  mode: TargetedRuleMode,
  options: PromptCommandOptions,
  seedGuidance?: CategorySeedGuidance
): void {
  console.log(pc.bold('\n📝 Targeted Rule Plan\n'));
  console.log(`Request: ${pc.cyan(options.request)}`);
  if (context.runId) {
    console.log(`Run ID: ${pc.cyan(context.runId)}`);
  }
  console.log(`Mode: ${pc.cyan(mode)}`);
  console.log(
    `Aggregation artifacts: ${context.aggregationAvailable ? pc.green('available') : pc.yellow('missing')}`
  );
  const segmentLimitLabel =
    options.maxSegmentsPerType !== undefined
      ? options.maxSegmentsPerType <= 0
        ? 'unlimited'
        : String(options.maxSegmentsPerType)
      : `${DEFAULT_MAX_SEGMENTS_PER_TYPE} (default)`;
  console.log(`Segment limit per type: ${segmentLimitLabel}`);

  if (options.specId) {
    if (context.specContext) {
      const specTitle = context.specContext.title ?? context.specContext.id;
      console.log(`Spec: ${pc.cyan(specTitle)} (${context.specContext.id})`);
      const specSegmentsCount = context.specContext.segments?.length ?? 0;
      const specLimitLabel =
        options.specMaxSegments !== undefined
          ? options.specMaxSegments <= 0
            ? 'unlimited'
            : String(options.specMaxSegments)
          : 'auto';
      console.log(
        `Spec segments selected: ${specSegmentsCount}${
          specLimitLabel === 'auto' ? '' : ` / ${specLimitLabel}`
        }`
      );
      if (context.specContext.manifest?.tags?.length) {
        console.log(`Spec tags: ${context.specContext.manifest.tags.join(', ')}`);
      }
    } else {
      console.log(
        pc.yellow(
          `Spec "${options.specId}" was requested but no registry entry was resolved.`
        )
      );
    }
  }

  if (context.primaryCategory) {
    console.log(
      `Primary Category: ${context.primaryCategory.title} [${context.primaryCategory.group}] (score ${context.primaryCategory.score.toFixed(2)})`
    );
  }

  if (context.existingRule) {
    console.log(
      `Target Rule Candidate: ${pc.cyan(context.existingRule.path)} (score ${context.existingRule.score.toFixed(2)})`
    );
  } else {
    console.log('Target Rule Candidate: (none) — a new rule will be created.');
  }

  logContextWarnings(context, mode, options);
  console.log(`Selected Segments: ${context.segments.length}`);
  context.segments.forEach(segment => {
    console.log(`  • [${segment.type}] ${segment.label} — score ${segment.score.toFixed(2)} (${segment.tokens} tokens)`);
  });
  if (context.missingArtifacts.length) {
    console.log(pc.yellow(`Missing artifacts:\n  - ${context.missingArtifacts.join('\n  - ')}`));
  }
  if (seedGuidance) {
    console.log(pc.gray(`Seed guidance applied: ${seedGuidance.id}`));
    if (seedGuidance.requiredSections?.length) {
      console.log(pc.gray(`  Required sections: ${seedGuidance.requiredSections.join(', ')}`));
    }
  }
  const totalTokens = context.segments.reduce((acc, segment) => acc + segment.tokens, 0);
  console.log(`Total context tokens: ${totalTokens}${context.maxContextTokens ? ` / ${context.maxContextTokens}` : ''}`);
  console.log('');
}

function ensureApiKey(): void {
  if (!process.env.ANTHROPIC_API_KEY) {
    throw new Error('ANTHROPIC_API_KEY environment variable is not set. Please configure it to generate targeted rules.');
  }
}

async function confirmPlanProceed(
  options: TargetedRuleWorkflowOptions,
  seedGuidance?: CategorySeedGuidance
): Promise<void> {
  const rl = readline.createInterface({
    input: options.stdin ?? input,
    output: options.stdout ?? output,
  });

  try {
    const messageSegments = [
      'Plan preview rendered.',
      seedGuidance ? `Seed guidance "${seedGuidance.id}" will be applied.` : undefined,
      'Proceed with generation? (y/n): ',
    ].filter(Boolean);
    const answer = await rl.question(pc.yellow(messageSegments.join(' ')));
    const normalized = answer.trim().toLowerCase();
    if (normalized !== 'y' && normalized !== 'yes') {
      throw new Error('Operation cancelled by user.');
    }
  } finally {
    await rl.close();
  }
}

async function confirmCost(estimatedCost: number, options: TargetedRuleWorkflowOptions): Promise<void> {
  if (estimatedCost <= 0.0001) {
    return;
  }

  const rl = readline.createInterface({
    input: options.stdin ?? input,
    output: options.stdout ?? output,
  });

  try {
    const answer = await rl.question(
      pc.yellow(`Estimated cost is $${estimatedCost.toFixed(4)}. Proceed? (y/n): `)
    );
    const normalized = answer.trim().toLowerCase();
    if (normalized !== 'y' && normalized !== 'yes') {
      throw new Error('Operation cancelled by user.');
    }
  } finally {
    await rl.close();
  }
}

function logContextWarnings(
  context: TargetedContextResult,
  mode: TargetedRuleMode,
  options: PromptCommandOptions
): void {
  if (options.includeAggregated !== false && !context.aggregationAvailable) {
    console.log(
      pc.yellow(
        '⚠️  Aggregation artifacts were not found. Context relies on categorized data only; consider running aggregation for richer prompts.'
      )
    );
  }

  if (mode === 'update' && context.existingRule) {
    if (context.existingRule.score < HIGH_CONFIDENCE_THRESHOLD) {
      console.log(
        pc.yellow(
          `⚠️  Update confidence is limited (score ${context.existingRule.score.toFixed(
            2
          )}). Review the diff or rerun with --force-create if this seems incorrect.`
        )
      );
    }
  }

  if (options.specId) {
    if (!context.specContext) {
      console.log(
        pc.yellow(
          `⚠️  Spec "${options.specId}" was requested but no registry metadata was loaded.`
        )
      );
    } else if ((context.specContext.segments?.length ?? 0) === 0) {
      console.log(
        pc.yellow(
          `⚠️  Spec "${options.specId}" resolved but no segments were selected. Consider increasing --spec-max-segments or updating the spec registry.`
        )
      );
    }
  }
}

function buildMockRule(payload: {
  request: string;
  mode: TargetedRuleMode;
  context: TargetedContextResult;
}): string {
  const titleSlug = slugifyTitle(payload.request);
  const existingTitle = payload.context.existingRule?.title ?? 'Markdown Governance';
  const headerTitle = payload.mode === 'update' ? existingTitle : `${titleSlug}`;

  // Extract requirements from request for richer mock
  const isMarkdownRule = payload.request.toLowerCase().includes('markdown');
  const requiresExamples = payload.request.toLowerCase().includes('example');
  const specTitle = payload.context.specContext?.title ?? payload.context.specContext?.id;
  const specDescriptor = specTitle
    ? `  Rooted in the ${specTitle} specification to ensure runbook guidance stays authoritative and traceable.`
    : undefined;
  const guidance = payload.context.specContext?.guidance;
  const requiredSections = guidance?.requiredSections ?? [
    'Spec Overview',
    'Core Practices',
    'Operational Workflows',
    'Core Principles',
    'Required Practices',
    'Glossary Integration',
    'Examples',
    'Anti-patterns',
    'Spec References',
  ];
  const sectionNames = Array.from(new Set(requiredSections));
  const requiredCrossRefs = guidance?.crossReferences ?? [
    'mdc:cursor-rules-format',
    'mdc:documentation-style-guide',
    ...(payload.context.specContext?.manifest?.tags?.map(tag => `spec:${tag}`) ?? []),
  ];
  const mockSections = buildMockSections(sectionNames, {
    specTitle,
    isMarkdownRule,
    requiresExamples,
    crossReferences: requiredCrossRefs,
  });

  return [
    '---',
    `description: |`,
    `  Comprehensive markdown governance enforcing heading hierarchy, code fence`,
    `  labeling, spacing conventions, and duplicate prevention. Ensures production-ready`,
    `  documentation meets accessibility and maintainability standards.`,
    '',
    `  Applies to all markdown files including README, CONTRIBUTING, and documentation`,
    `  directories. Validates single H1 per document, blank line spacing, labeled code`,
    `  blocks, and TODO/FIXME stub detection.`,
    ...(specDescriptor ? [specDescriptor] : []),
    'globs:',
    '  - "**/*.md"',
    '  - "**/docs/**/*.md"',
    '  - "README*"',
    '  - "CONTRIBUTING*"',
    'alwaysApply: false',
    '---',
    '',
    `# ${headerTitle}`,
    '',
    ...mockSections,
  ].join('\n');
}

function buildMockCritique(
  ruleContent: string,
  seedGuidance?: CategorySeedGuidance,
  specContext?: SpecContextSummary
): RuleCritiqueSummary {
  const issues: string[] = [];
  if (!ruleContent.includes('alwaysApply')) {
    issues.push('Frontmatter missing `alwaysApply` key.');
  }
  const notes = [
    'Mock critique generated without external LLM call.',
    seedGuidance ? `Validated against seed guidance "${seedGuidance.id}".` : 'No seed guidance applied.',
    specContext ? `Specification context: ${specContext.title ?? specContext.id}.` : 'No specification context applied.',
  ];
  return {
    outcome: issues.length ? 'review' : 'pass',
    notes,
    issues: issues.map(issue => ({
      severity: 'warning',
      message: issue,
    })),
    model: 'mock-critic',
  };
}

async function performCritique(params: {
  ruleContent: string;
  provider: string;
  seedGuidance?: CategorySeedGuidance;
  specContext?: SpecContextSummary;
  client: Anthropic;
}): Promise<RuleCritiqueSummary> {
  const { ruleContent, provider, seedGuidance, specContext, client } = params;
  const isMock = provider === 'mock' || process.env.ANTHROPIC_API_KEY === 'dummy-key';

  if (isMock) {
    return buildMockCritique(ruleContent, seedGuidance, specContext);
  }

  const systemPrompt = [
    'You are a principal reviewer auditing a generated Cursor `.rules.mdc` document for quality and completeness.',
    'Return a concise critique highlighting high-severity risks, missing sections relative to the request, and structural issues.',
    specContext
      ? `Ensure the rule reflects the "${specContext.title ?? specContext.id}" specification. Flag missing spec references, required sections, or keyword usage.`
      : undefined,
  ]
    .filter(Boolean)
    .join(' ');

  const promptSections: string[] = [
    '# Generated Rule',
    ruleContent,
    '',
    seedGuidance
      ? `Seed guidance target: ${seedGuidance.id}. Required sections: ${seedGuidance.requiredSections?.join(', ') ?? 'N/A'}.`
      : 'No seed guidance applied.',
  ];

  if (specContext) {
    promptSections.push('');
    promptSections.push('# Specification Context');
    promptSections.push(`Spec ID: ${specContext.id}`);
    if (specContext.title) {
      promptSections.push(`Title: ${specContext.title}`);
    }
    if (specContext.segments?.length) {
      promptSections.push(
        `Segments supplied: ${specContext.segments
          .slice(0, 6)
          .map(segment => segment.title ?? segment.id)
          .join(', ')}`
      );
    }
  }

  promptSections.push('');
  promptSections.push(
    'Respond with a JSON object: {"outcome": "pass|review|fail", "notes": [...], "issues": [{"severity": "...", "message": "...", "suggestion": "..."}]}'
  );

  const userPrompt = promptSections.join('\n');

  try {
    const response = await client.messages.create({
      model: provider,
      max_tokens: 400,
      temperature: 0,
      system: systemPrompt,
      messages: [{ role: 'user', content: userPrompt }],
    });

    const content = response.content
      .map(part => ('text' in part ? part.text : ''))
      .join('')
      .trim();

    const parsed = JSON.parse(content) as {
      outcome?: string;
      notes?: string[];
      issues?: Array<{ severity?: string; message?: string; suggestion?: string }>;
    };

    return {
      outcome: (parsed.outcome as 'pass' | 'review' | 'fail') ?? 'review',
      notes: parsed.notes ?? ['Model critique did not provide notes.'],
      issues:
        parsed.issues?.map(issue => ({
          severity: (issue.severity as 'info' | 'warning' | 'error') ?? 'info',
          message: issue.message ?? 'Unspecified issue.',
          suggestion: issue.suggestion,
        })) ?? [],
      model: provider,
    };
  } catch (error) {
    console.log(pc.yellow('Critique request failed; defaulting to heuristic review.'));
    return buildMockCritique(ruleContent, seedGuidance);
  }
}

function slugifyTitle(input: string): string {
  return input
    .trim()
    .replace(/\s+/g, ' ')
    .split(' ')
    .slice(0, 6)
    .join(' ');
}

function buildMockSections(
  sections: string[],
  context: {
    specTitle?: string;
    isMarkdownRule: boolean;
    requiresExamples: boolean;
    crossReferences: string[];
  }
): string[] {
  const lines: string[] = [];

  const addSection = (title: string, content: string[]): void => {
    lines.push(`## ${title}`);
    lines.push('');
    content.forEach(line => lines.push(line));
    if (content.length === 0 || content[content.length - 1] !== '') {
      lines.push('');
    }
  };

  sections.forEach(section => {
    switch (section) {
      case 'Spec Overview':
        addSection(section, [
          context.specTitle
            ? `Summarize how "${context.specTitle}" frames this rule and why it exists.`
            : 'Summarize how the governing specification frames this rule and why it exists.',
          'State the audiences, scope, and desired outcomes at a high level.',
        ]);
        break;
      case 'Core Practices':
        addSection(section, [
          '- List mandatory habits or checkpoints the specification requires.',
          '- Note any documentation, approvals, or evidence that must accompany execution.',
          '- Replace these bullets with real guidance pulled from the specification.',
        ]);
        break;
      case 'Operational Workflows':
        addSection(section, [
          '- Outline the canonical sequence (inputs, automation, verification, rollback).',
          '- Mention where human approvals or branching occur.',
          '- Placeholder: replace with workflow-specific details that satisfy the spec.',
        ]);
        break;
      case 'Core Principles':
        addSection(section, [
          'Summarize the non-negotiable principles that justify every requirement in this rule.',
          'Explain why consistency, auditing, and collaboration matter for operators.',
          context.specTitle
            ? `Reference "${context.specTitle}" wherever you restate a policy-level directive.`
            : 'Reference the governing specification wherever you restate a policy-level directive.',
        ]);
        break;
      case 'Required Practices':
        addSection(section, [
          '- Replace this placeholder with the concrete steps or controls mandated by the spec.',
          '- Mention any tooling, evidence collection, or approvals that must accompany execution.',
          context.specTitle
            ? `- Reference the relevant sections of "${context.specTitle}" for each requirement.`
            : '- Reference the relevant sections of the governing specification for each requirement.',
        ]);
        break;
      case 'Glossary Integration':
        addSection(section, [
          '- Remind authors to use the shared glossary instead of inventing new terms.',
          '- Document how to introduce new vocabulary and capture approvals.',
          '- Placeholder: link to the glossary once the real rule is generated.',
        ]);
        break;
      case 'Examples':
        addSection(section, [
          '### Valid Example',
          '',
          '<example>',
          context.isMarkdownRule
            ? '```markdown\n# Placeholder Runbook Title\n\n## Placeholder Step\nDescribe the ideal workflow here.\n```\n'
            : '```markdown\n# Placeholder Workflow Title\n\nDescribe the ideal workflow here.\n```\n',
          '</example>',
          '',
          ...(context.requiresExamples
            ? [
                '### Invalid Example',
                '',
                '<example type="invalid">',
                '```markdown\n# Missing Required Steps\nExplain why this violates the specification.\n```\n',
                '</example>',
              ]
            : []),
        ]);
        break;
      case 'Anti-patterns':
        addSection(section, [
          '- List behaviors that violate the specification or create operational risk.',
          '- Provide short rationale so reviewers can spot violations quickly.',
          '- Placeholder: replace with actual anti-patterns once the rule is finalized.',
        ]);
        break;
      case 'Spec References':
        addSection(section, [
          'Use this section to link directly to governing materials:',
          ...context.crossReferences.map(ref => `- ${ref}`),
          '- TODO: add any additional citations required by the spec.',
        ]);
        break;
      case 'Integration':
        addSection(section, [
          'Explain how this rule interacts with neighboring rules, templates, or automation.',
          'Mention shared tooling, review workflows, or escalation paths connected to this rule.',
        ]);
        break;
      default:
        addSection(section, [
          'Provide authoritative guidance for this required section, tying actions back to the governing specification.',
          'Use this placeholder text as a reminder to replace with real content.',
        ]);
        break;
    }
  });

  return lines;
}


