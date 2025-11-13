import yaml from 'js-yaml';
import path from 'node:path';
import type {
    CategoryManifestEntry,
    CategoryProfile,
    MatchedCategoryProfile,
} from '../types.js';

const STOP_WORDS = new Set([
  'the',
  'and',
  'for',
  'are',
  'with',
  'that',
  'this',
  'from',
  'into',
  'onto',
  'each',
  'per',
  'within',
  'without',
  'through',
  'there',
  'their',
  'have',
  'has',
  'should',
  'being',
  'about',
  'using',
  'ensure',
  'must',
  'all',
  'any',
  'also',
  'more',
  'than',
  'such',
  'when',
  'where',
  'will',
  'only',
  'your',
  'into',
  'across',
  'between',
  'makes',
  'level',
  'levels',
  'files',
  'file',
  'rule',
  'rules',
  'document',
  'documents',
  'content',
  'standard',
  'standards',
  'guideline',
  'guidelines',
  'practice',
  'practices',
  'requirement',
  'requirements',
  'always',
  'never',
  'should',
  'before',
  'after',
  'blank',
  'line',
  'lines',
  'code',
  'block',
  'blocks',
]);

const MAX_PRIMARY_KEYWORDS = 60;
const MAX_VOCABULARY = 120;

export interface CategoryMatchDetail {
  score: number;
  matchedTokens: string[];
}

export function createCategoryProfile(
  category: CategoryManifestEntry,
  ruleContent?: string
): CategoryProfile {
  const absoluteRulePath = resolveRulePath(category.rulePath);
  const normalizedContent = ruleContent ?? '';
  const { frontmatter, body } = splitFrontmatter(normalizedContent);
  const frontmatterData = parseFrontmatter(frontmatter);
  const mergedGlobs = mergeGlobs(category.recommendedGlobs, frontmatterData.globs ?? []);
  const headingPhrases = extractHeadingPhrases(body);
  const emphasizedPhrases = extractEmphasisPhrases(body);

  const frontmatterDescriptionTokens = tokenizeText(frontmatterData.description ?? '');
  const headingTokens = tokenizePhrases(headingPhrases);
  const emphasizedTokens = tokenizePhrases(emphasizedPhrases);
  const descriptionTokens = tokenizeText(category.description ?? '');
  const titleTokens = tokenizeText(category.title ?? '');
  const relatedTokens = tokenizePhrases(category.relatedCategories ?? []);
  const globTokens = extractGlobTokens(mergedGlobs);
  const bodyKeywords = extractTopKeywords(body);

  const primaryKeywords = uniq([
    ...normalizeConcepts(category.keyConcepts),
    ...headingTokens,
    ...emphasizedTokens,
    ...globTokens,
    ...relatedTokens,
    ...frontmatterDescriptionTokens,
    ...titleTokens,
  ]).slice(0, MAX_PRIMARY_KEYWORDS);

  const vocabulary = uniq([
    ...primaryKeywords,
    ...descriptionTokens,
    ...bodyKeywords,
    ...frontmatterDescriptionTokens,
  ]).slice(0, MAX_VOCABULARY);

  return {
    id: category.id,
    title: category.title,
    description: category.description,
    group: category.group,
    keyConcepts: category.keyConcepts ?? [],
    relatedCategories: category.relatedCategories ?? [],
    recommendedGlobs: mergedGlobs,
    rulePath: absoluteRulePath,
    headingPhrases,
    emphasizedPhrases,
    primaryKeywords,
    globTokens,
    vocabulary,
  };
}

export function matchCategoryProfile(
  profile: CategoryProfile,
  requestTokens: string[]
): CategoryMatchDetail {
  if (!requestTokens.length) {
    return { score: 0, matchedTokens: [] };
  }

  const primarySet = new Set(profile.primaryKeywords);
  const vocabSet = new Set(profile.vocabulary);
  const globSet = new Set(profile.globTokens);
  const headingText = profile.headingPhrases.join(' ').toLowerCase();
  const emphasisText = profile.emphasizedPhrases.join(' ').toLowerCase();
  const descriptionText = [
    profile.title,
    profile.description,
    profile.relatedCategories.join(' '),
  ]
    .filter(Boolean)
    .join(' ')
    .toLowerCase();

  const matchedTokens = new Set<string>();
  let weightedTotal = 0;

  requestTokens.forEach(token => {
    let weight = 0;
    if (primarySet.has(token)) {
      matchedTokens.add(token);
      weight += 1.6;
    }
    if (globSet.has(token)) {
      matchedTokens.add(token);
      weight += 0.8;
    }
    if (headingText.includes(token) || emphasisText.includes(token)) {
      matchedTokens.add(token);
      weight += 1.2;
    }
    if (descriptionText.includes(token) || vocabSet.has(token)) {
      matchedTokens.add(token);
      weight += 0.6;
    }
    weightedTotal += weight;
  });

  const maxWeightPerToken = 4.2;
  const normalizedScore = Math.min(weightedTotal / (requestTokens.length * maxWeightPerToken), 1);

  return {
    score: Number.isFinite(normalizedScore) ? normalizedScore : 0,
    matchedTokens: Array.from(matchedTokens),
  };
}

export function scoreRuleCandidate(
  profile: CategoryProfile,
  ruleContent: string | undefined,
  requestTokens: string[],
  baseScore: number
): number {
  if (!ruleContent || !requestTokens.length) {
    return baseScore;
  }

  const sanitizedContent = stripCodeBlocks(ruleContent).toLowerCase();
  const emphasisText = profile.emphasizedPhrases.join(' ').toLowerCase();
  const primarySet = new Set(profile.primaryKeywords);

  let weightedTotal = 0;
  requestTokens.forEach(token => {
    if (sanitizedContent.includes(token)) {
      weightedTotal += 1.25;
    } else if (primarySet.has(token) || emphasisText.includes(token)) {
      weightedTotal += 0.6;
    }
  });

  const contentScore = Math.min(weightedTotal / (requestTokens.length * 1.5), 1);
  const combined = Math.max(baseScore * 0.6 + contentScore * 0.65, baseScore * 0.7);
  return Number.isFinite(combined) ? Math.min(combined, 1) : baseScore;
}

export function selectTopProfileMatches(
  profiles: CategoryProfile[],
  requestTokens: string[],
  limit = 5
): MatchedCategoryProfile[] {
  if (!profiles.length) {
    return [];
  }

  const matches = profiles.map(profile => {
    const result = matchCategoryProfile(profile, requestTokens);
    return {
      id: profile.id,
      title: profile.title,
      group: profile.group,
      rulePath: profile.rulePath,
      score: result.score,
      matchedTokens: result.matchedTokens,
    };
  });

  return matches
    .filter(match => match.score > 0)
    .sort((a, b) => b.score - a.score)
    .slice(0, limit);
}

function splitFrontmatter(content: string): { frontmatter?: string; body: string } {
  const frontmatterMatch = content.match(/^---\s*\n([\s\S]*?)\n---\s*\n?/);
  if (!frontmatterMatch) {
    return { body: content };
  }
  const [, frontmatter] = frontmatterMatch;
  const body = content.slice(frontmatterMatch[0].length);
  return { frontmatter, body };
}

function parseFrontmatter(frontmatter?: string): { globs?: string[]; description?: string } {
  if (!frontmatter?.trim()) {
    return {};
  }
  try {
    const data = yaml.load(frontmatter) as { globs?: unknown; description?: unknown };
    const globs = Array.isArray(data?.globs)
      ? data.globs.map(item => String(item)).filter(Boolean)
      : undefined;
    const description =
      typeof data?.description === 'string'
        ? data.description
        : Array.isArray(data?.description)
          ? data.description.join('\n')
          : undefined;
    return { globs, description };
  } catch {
    return {};
  }
}

function mergeGlobs(existing: string[] | undefined, frontmatterGlobs: string[]): string[] {
  return uniq([...(existing ?? []), ...frontmatterGlobs]);
}

function extractHeadingPhrases(body: string): string[] {
  const headings = body.match(/^(#{1,6})\s+(.+)$/gm);
  if (!headings) {
    return [];
  }
  return headings
    .map(heading => heading.replace(/^#{1,6}\s+/, '').trim())
    .filter(Boolean);
}

function extractEmphasisPhrases(body: string): string[] {
  const matches = body.match(/(\*\*|__)(.+?)\1/g);
  if (!matches) {
    return [];
  }
  return matches
    .map(match => match.replace(/^\*\*|^\_\_|\*\*$|\_\_$|(\*\*|__)/g, '').trim())
    .filter(Boolean);
}

function extractTopKeywords(body: string): string[] {
  if (!body.trim()) {
    return [];
  }
  const withoutCode = stripCodeBlocks(body);
  const tokens = tokenizeText(withoutCode);
  if (!tokens.length) {
    return [];
  }

  const frequency = new Map<string, number>();
  tokens.forEach(token => {
    frequency.set(token, (frequency.get(token) ?? 0) + 1);
  });

  return Array.from(frequency.entries())
    .sort((a, b) => b[1] - a[1])
    .slice(0, MAX_PRIMARY_KEYWORDS)
    .map(([token]) => token);
}

function tokenizePhrases(phrases: string[]): string[] {
  return phrases.flatMap(phrase => tokenizeText(phrase));
}

function tokenizeText(value: string): string[] {
  return value
    .toLowerCase()
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/<[^>]+>/g, ' ')
    .split(/[^a-z0-9]+/)
    .map(token => token.trim())
    .filter(token => token.length >= 3 && !STOP_WORDS.has(token));
}

function normalizeConcepts(concepts: string[] | undefined): string[] {
  if (!concepts?.length) {
    return [];
  }
  return concepts
    .map(concept => concept?.toLowerCase?.() ?? '')
    .filter(Boolean)
    .flatMap(concept => tokenizeText(concept));
}

function extractGlobTokens(globs: string[]): string[] {
  const tokens: string[] = [];
  globs.forEach(glob => {
    const cleaned = glob.replace(/\*\*/g, ' ').replace(/\*/g, ' ');
    cleaned
      .split(/[\/\\.\-_]/)
      .map(part => part.trim().toLowerCase())
      .filter(part => part.length >= 2 && !STOP_WORDS.has(part))
      .forEach(part => tokens.push(part));
  });
  return uniq(tokens);
}

function stripCodeBlocks(content: string): string {
  return content.replace(/```[\s\S]*?```/g, ' ');
}

function uniq(tokens: string[]): string[] {
  return Array.from(new Set(tokens));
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

