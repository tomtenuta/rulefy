import type { SpecManifest } from '../specs/specRegistry.js';
import type { CategorySeedGuidance, MatchedCategoryProfile } from '../types.js';

interface SeedDefinition extends CategorySeedGuidance {
  id: string;
}

type SeedDictionary = Record<string, SeedDefinition>;

const documentationSeed: SeedDefinition = {
  id: 'quality/documentation-standards',
  toneHints: [
    'Authoritative but approachable documentation coach tone.',
    'Highlight accessibility and maintainability benefits of each requirement.',
  ],
  styleNotes: [
    'Favor short, directive sentences with action verbs.',
    'Use bold callouts for key constraints (e.g., heading counts, required spacing).',
  ],
  requiredSections: [
    'Core Principles',
    'Required Practices',
    'Glossary Integration',
    'Examples',
    'Anti-patterns',
  ],
  crossReferences: ['mdc:cursor-rules-format', 'mdc:documentation-style-guide'],
  admonitions: [
    'Call out accessibility considerations for screen readers.',
    'Explain why duplicate headings break navigation anchors.',
  ],
};

const CATEGORY_SEEDS: SeedDictionary = {
  'quality/documentation-standards': documentationSeed,
  'documentation-standards': documentationSeed,
};

const GROUP_SEEDS: SeedDictionary = {
  quality: {
    id: 'quality',
    toneHints: ['Speak as a guardian of quality gates for production assets.'],
    styleNotes: ['Balance prescriptive rules with rationale for product teams.'],
    requiredSections: ['Core Principles', 'Quality Gates', 'Examples'],
    crossReferences: ['mdc:testing-infrastructure'],
  },
};

export interface SpecGuidanceContext {
  specId: string;
  manifest?: SpecManifest;
  explicitGuidance?: CategorySeedGuidance;
}

export function resolveSeedGuidance(
  primaryCategory: { id: string; group: string } | undefined,
  matchedProfiles: MatchedCategoryProfile[] | undefined,
  specContext?: SpecGuidanceContext
): CategorySeedGuidance | undefined {
  const categorySeed = resolveCategorySeed(primaryCategory, matchedProfiles);
  const specSeed = specContext ? buildSpecSeedGuidance(specContext) : undefined;

  if (categorySeed && specSeed) {
    return mergeSeedGuidance(categorySeed, specSeed);
  }

  return specSeed ?? categorySeed;
}

function resolveCategorySeed(
  primaryCategory: { id: string; group: string } | undefined,
  matchedProfiles: MatchedCategoryProfile[] | undefined
): CategorySeedGuidance | undefined {
  const categorySeed = primaryCategory ? CATEGORY_SEEDS[`${primaryCategory.group}/${primaryCategory.id}`] : undefined;
  if (categorySeed) {
    return categorySeed;
  }

  if (primaryCategory) {
    const directSeed = CATEGORY_SEEDS[primaryCategory.id];
    if (directSeed) {
      return directSeed;
    }
  }

  if (matchedProfiles) {
    for (const profile of matchedProfiles) {
      const candidate =
        CATEGORY_SEEDS[`${profile.group}/${profile.id}`] ??
        CATEGORY_SEEDS[profile.id];
      if (candidate) {
        return candidate;
      }
    }
  }

  if (primaryCategory) {
    const groupSeed = GROUP_SEEDS[primaryCategory.group];
    if (groupSeed) {
      return groupSeed;
    }
  }

  if (matchedProfiles) {
    for (const profile of matchedProfiles) {
      const groupSeed = GROUP_SEEDS[profile.group];
      if (groupSeed) {
        return groupSeed;
      }
    }
  }

  return undefined;
}

export function formatSeedGuidance(seed: CategorySeedGuidance): string[] {
  const lines: string[] = [];
  if (seed.toneHints?.length) {
    lines.push('### Tone & Voice');
    seed.toneHints.forEach(hint => lines.push(`- ${hint}`));
    lines.push('');
  }
  if (seed.styleNotes?.length) {
    lines.push('### Style Notes');
    seed.styleNotes.forEach(note => lines.push(`- ${note}`));
    lines.push('');
  }
  if (seed.requiredSections?.length) {
    lines.push('### Required Sections');
    seed.requiredSections.forEach(section => lines.push(`- ${section}`));
    lines.push('');
  }
  if (seed.crossReferences?.length) {
    lines.push('### Required Cross References');
    seed.crossReferences.forEach(ref => lines.push(`- ${ref}`));
    lines.push('');
  }
  if (seed.admonitions?.length) {
    lines.push('### Critical Admonitions');
    seed.admonitions.forEach(admonition => lines.push(`- ${admonition}`));
    lines.push('');
  }
  return lines;
}

function buildSpecSeedGuidance(context: SpecGuidanceContext): CategorySeedGuidance | undefined {
  if (context.explicitGuidance) {
    return ensureSeedHasId(context.explicitGuidance, context.specId);
  }

  if (!context.manifest) return undefined;

  const manifestSeed = extractSeedFromManifest(context.manifest, context.specId);
  if (manifestSeed) {
    return manifestSeed;
  }

  return deriveDefaultSpecSeed(context.manifest, context.specId);
}

function extractSeedFromManifest(
  manifest: SpecManifest,
  specId: string
): CategorySeedGuidance | undefined {
  const rawGuidance = manifest.metadata?.seedGuidance;
  if (!rawGuidance || typeof rawGuidance !== 'object') {
    return undefined;
  }
  const candidate = rawGuidance as Partial<CategorySeedGuidance>;
  const seed: CategorySeedGuidance = {
    id: seedId(specId, manifest),
    toneHints: toStringArray(candidate.toneHints),
    styleNotes: toStringArray(candidate.styleNotes),
    requiredSections: toStringArray(candidate.requiredSections),
    crossReferences: toStringArray(candidate.crossReferences),
    admonitions: toStringArray(candidate.admonitions),
  };
  return seed;
}

function deriveDefaultSpecSeed(manifest: SpecManifest, specId: string): CategorySeedGuidance {
  const title = manifest.title ?? specId;
  const defaultCrossRefs = ['mdc:cursor-rules-format', 'mdc:documentation-style-guide'];

  return {
    id: seedId(specId, manifest),
    toneHints: [
      `Speak as the canonical expert for the "${title}" specification.`,
      'Balance prescriptive guidance with operational rationale.',
    ],
    styleNotes: [
      'Lead with actionable directives, then reference supporting spec detail.',
      'Call out prerequisites and dependencies before deep dives.',
    ],
    requiredSections: [
      'Spec Overview',
      'Core Principles',
      'Required Practices',
      'Examples',
      'Anti-patterns',
    ],
    crossReferences: defaultCrossRefs,
    admonitions: [
      'Reference the governing specification when quoting directives or security requirements.',
      'Explain how spec requirements translate into daily operational workflows.',
    ],
  };
}

function ensureSeedHasId(
  seed: CategorySeedGuidance,
  specId: string
): CategorySeedGuidance {
  if (seed.id) return seed;
  return {
    ...seed,
    id: seedId(specId),
  };
}

function mergeSeedGuidance(
  base: CategorySeedGuidance,
  extension: CategorySeedGuidance
): CategorySeedGuidance {
  return {
    id: extension.id ?? base.id,
    toneHints: mergeStringArrays(base.toneHints, extension.toneHints),
    styleNotes: mergeStringArrays(base.styleNotes, extension.styleNotes),
    requiredSections: mergeStringArrays(base.requiredSections, extension.requiredSections),
    crossReferences: mergeStringArrays(base.crossReferences, extension.crossReferences),
    admonitions: mergeStringArrays(base.admonitions, extension.admonitions),
  };
}

function mergeStringArrays(
  base?: string[],
  extension?: string[]
): string[] | undefined {
  const merged = new Set<string>();
  (base ?? []).forEach(item => merged.add(item));
  (extension ?? []).forEach(item => merged.add(item));
  return merged.size ? Array.from(merged) : undefined;
}

function toStringArray(value: unknown): string[] | undefined {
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

function seedId(specId: string, manifest?: SpecManifest): string {
  if (manifest?.id) {
    return `spec/${manifest.id}`;
  }
  return `spec/${specId}`;
}


