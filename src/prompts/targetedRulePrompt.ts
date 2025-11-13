import type {
  CategorySeedGuidance,
  PromptContextSegment,
  SpecContextSummary,
  TargetedContextResult,
  TargetedRuleMode,
} from '../types.js';
import { formatSeedGuidance } from './categorySeeds.js';

const OUTPUT_REQUIREMENTS = [
  'Return a single `.rules.mdc` document in complete, production-ready form.',
  'Always include YAML frontmatter with `description`, `globs`, and `alwaysApply` keys (in that exact order).',
  'Write with the confidence and precision of a senior staff engineer crafting authoritative guidance.',
  'Use structured headings (e.g., Core Principles, Examples, Anti-patterns, Integration) to organize content logically.',
  'For formatting or style rules, include concrete valid/invalid example pairs using `<example>` and `<example type="invalid">` tags.',
  'Label all code fences with explicit language identifiers (typescript, bash, markdown, json, etc.).',
  'Call out anti-patterns, edge cases, and common pitfalls with clear explanations.',
  'Cross-reference related rules using `mdc:rule-id` syntax where beneficial for context.',
  'Ensure heading hierarchy is proper (no skipped levels) and include blank lines before headings for readability.',
  'Do NOT wrap the response in triple backticks or any outer container; emit raw `.mdc` content only.',
];

export function buildTargetedRuleSystemPrompt(
  mode: TargetedRuleMode,
  seedGuidance?: CategorySeedGuidance,
  specContext?: SpecContextSummary
): string {
  const baseRole =
    mode === 'update'
      ? 'You are a principal engineer refining an existing Cursor rule with enhanced constraints.'
      : 'You are a principal engineer authoring a comprehensive Cursor rule from first principles.';

  const seedTone =
    seedGuidance && seedGuidance.toneHints?.length
      ? `Calibrate tone with these guardrails: ${seedGuidance.toneHints.join('; ')}.`
      : undefined;
  const seedStyle =
    seedGuidance && seedGuidance.styleNotes?.length
      ? `Respect the following style notes: ${seedGuidance.styleNotes.join('; ')}.`
      : undefined;
  const specPrimer =
    specContext
      ? `Treat the "${specContext.title ?? specContext.id}" specification as the authoritative source—align terminology, cite sections by title when enforcing requirements, and reconcile any conflicts in favor of the spec.`
      : undefined;
  const specHighlights =
    specContext?.segments && specContext.segments.length
      ? `Key spec segments include ${specContext.segments
        .slice(0, 3)
        .map(segment => `"${segment.title ?? segment.id}"`)
        .join(', ')}. Use them to ground concrete guidance.`
      : undefined;

  return [
    baseRole,
    'You excel at translating requirements into production-grade `.rules.mdc` files that balance clarity, depth, and actionability.',
    'You understand YAML frontmatter structures, markdown best practices, and the importance of concrete examples.',
    'When updating, preserve valuable existing content while folding in new requirements seamlessly.',
    'When creating, structure the rule with logical sections (principles, examples, anti-patterns, integration) that guide both humans and AI.',
    'Respond with the complete `.rules.mdc` content only—no commentary, no wrapper blocks.',
    seedTone,
    seedStyle,
    specPrimer,
    specHighlights,
  ]
    .filter(Boolean)
    .join(' ');
}

interface TargetedPromptParams {
  request: string;
  mode: TargetedRuleMode;
  context: TargetedContextResult;
  selectedSegments: PromptContextSegment[];
  existingRuleContent?: string;
  existingRulePath?: string;
  specContext?: SpecContextSummary;
}

export function buildTargetedRuleUserPrompt(
  params: TargetedPromptParams,
  seedGuidance?: CategorySeedGuidance
): string {
  const {
    request,
    mode,
    context,
    selectedSegments,
    existingRuleContent,
    existingRulePath,
    specContext: specOverride,
  } = params;

  const specContext = specOverride ?? context.specContext;

  const lines: string[] = [];

  lines.push('# Targeted Rule Request');
  lines.push(request.trim());
  lines.push('');

  lines.push('# Operation Mode');
  if (mode === 'update') {
    lines.push('Update the existing rule with the new requirements. Keep relevant guidance intact while incorporating the requested changes.');
    if (existingRulePath) {
      lines.push(`Existing Rule Path: ${existingRulePath}`);
    }
  } else {
    lines.push('Author a new dedicated Cursor rule that satisfies the request and fits into the project\'s rule hierarchy.');
  }
  lines.push('');

  lines.push('# Output Requirements');
  OUTPUT_REQUIREMENTS.forEach(requirement => {
    lines.push(`- ${requirement}`);
  });
  lines.push('');

  if (seedGuidance) {
    lines.push('# Seed Guidance');
    formatSeedGuidance(seedGuidance).forEach(line => {
      if (line.trim().length === 0) {
        lines.push('');
      } else {
        lines.push(line);
      }
    });
    lines.push('');
  }

  if (mode === 'update' && existingRuleContent) {
    lines.push('# Current Rule Content');
    lines.push(existingRuleContent.trim());
    lines.push('');
  }

  if (specContext) {
    lines.push('# Specification Context');
    lines.push(`- Spec ID: ${specContext.id}`);
    if (specContext.title) {
      lines.push(`- Title: ${specContext.title}`);
    }
    if (specContext.manifest?.description) {
      lines.push(`- Summary: ${truncateLine(specContext.manifest.description, 280)}`);
    }
    if (specContext.manifest?.tags?.length) {
      lines.push(`- Tags: ${specContext.manifest.tags.join(', ')}`);
    }
    if (specContext.manifest?.source?.path) {
      lines.push(`- Source: ${specContext.manifest.source.path}`);
    }
    const selectedCount = specContext.segments?.length ?? 0;
    lines.push(`- Spec segments selected: ${selectedCount}`);
    if (specContext.segments?.length) {
      lines.push('');
      lines.push('## Prioritized Spec Segments');
      specContext.segments.slice(0, 6).forEach(segment => {
        const anchor = segment.location ? ` (${segment.location})` : '';
        lines.push(`- ${segment.title ?? segment.id}${anchor}`);
      });
    }
    lines.push('');
  } else if (context.missingArtifacts.some(m => m.toLowerCase().includes('spec'))) {
    lines.push('# Specification Context');
    lines.push('- Spec requested but not resolved; proceed with run-derived context only.');
    lines.push('');
  }

  lines.push('# Available Context');
  if (!selectedSegments.length) {
    lines.push('No additional context segments were selected.');
  } else {
    selectedSegments.forEach(segment => {
      lines.push(`## ${segment.label}`);
      lines.push(segment.content.trim());
      lines.push('');
    });
  }

  if (context.missingArtifacts.length) {
    lines.push('# Missing Artifacts');
    context.missingArtifacts.forEach(artifact => {
      lines.push(`- ${artifact}`);
    });
    lines.push('');
  }

  lines.push('# Instructions');
  if (mode === 'update') {
    lines.push('- Merge the new requirements into the existing rule structure without discarding valuable guidance.');
    lines.push('- Highlight the enhancements or stricter requirements introduced by this update.');
    lines.push('- Maintain internal consistency; update cross-references if related rules changed.');
    lines.push('- Preserve the rule\'s original category alignment and glob patterns unless the request explicitly alters scope.');
  } else {
    lines.push('- Infer appropriate glob patterns from the request and context (e.g., `**/*.md` for markdown rules, `src/**/*.ts` for code rules).');
    lines.push('- Include comprehensive examples demonstrating both valid and invalid patterns.');
    lines.push('- Structure the rule with logical sections: Core Principles, Required Practices, Anti-patterns, Examples, Integration.');
    lines.push('- Cross-reference related categories when context suggests dependencies.');
  }
  lines.push('- Write each heading with a blank line before it for visual separation.');
  lines.push('- Use numbered or bulleted lists for clarity; avoid walls of prose.');
  lines.push('- Label all code fences with language identifiers.');
  lines.push('- Keep descriptions comprehensive yet focused—aim for thoroughness without redundancy.');

  if (seedGuidance?.requiredSections?.length) {
    const requiredSectionList = seedGuidance.requiredSections.join(', ');
    lines.push(
      `- The rule MUST include a top-level heading for each required section: ${requiredSectionList}. Use the names exactly as provided.`
    );
    lines.push('- Follow this heading skeleton exactly:');
    lines.push('  ```markdown');
    seedGuidance.requiredSections.forEach(section => {
      lines.push(`  # ${section}`);
      lines.push('  ...');
      lines.push('');
    });
    lines.push('  ```');
  }

  if (seedGuidance?.crossReferences?.length) {
    const crossReferenceList = seedGuidance.crossReferences.join(', ');
    lines.push(
      `- Ensure the body contains each required cross reference: ${crossReferenceList}.`
    );
  }

  if (specContext) {
    const specTitle = specContext.title ?? specContext.id;
    lines.push(
      `- Explicitly reference the source specification "${specTitle}" in the rule introduction or rationale.`
    );
    lines.push(
      '- Use the "Spec References" section to cite all required `spec:` cross references as bullet points.'
    );
  }

  return lines.join('\n');
}

function truncateLine(value: string, maxLength: number): string {
  if (value.length <= maxLength) {
    return value;
  }
  return `${value.slice(0, maxLength - 1).trimEnd()}…`;
}



