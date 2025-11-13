import { describe, expect, it } from 'vitest';
import {
    createCategoryProfile,
    matchCategoryProfile,
    scoreRuleCandidate,
} from '../../context/categoryProfile.js';
import type { CategoryManifestEntry } from '../../types.js';

const CATEGORY: CategoryManifestEntry = {
  id: 'documentation-standards',
  title: 'Documentation Standards & Markdown',
  description: 'Defines structural and formatting guidance for markdown documentation.',
  group: 'quality',
  keyConcepts: ['markdown', 'headings', 'spacing', 'examples'],
  relatedCategories: ['cursor-rules-format'],
  recommendedGlobs: ['**/*.md'],
  rulePath: 'categorized/quality/documentation-standards.rules.mdc',
};

const RULE_CONTENT = `---
description: |
  Markdown documentation governance including headings, code blocks, and glossary usage.
globs:
  - "docs/**/*.md"
alwaysApply: false
---

# Documentation Standards & Markdown

## Heading Structure
- Use one H1 per document and unique headings.
- Provide blank lines before each heading.

## Code Blocks
- Label fenced code blocks with explicit language identifiers.

## Quality Gates
- Flag TODO/FIXME stubs before release.
`;

describe('categoryProfile', () => {
  it('builds category profiles with merged vocabulary', () => {
    const profile = createCategoryProfile(CATEGORY, RULE_CONTENT);

    expect(profile.headingPhrases).toContain('Documentation Standards & Markdown');
    expect(profile.headingPhrases).toContain('Heading Structure');
    expect(profile.primaryKeywords).toContain('markdown');
    expect(profile.globTokens).toContain('md');
    expect(profile.vocabulary).toContain('glossary');
    expect(profile.rulePath).toContain('categorized/quality/documentation-standards.rules.mdc');
  });

  it('scores profile relevance and boosts rule candidate matches', () => {
    const profile = createCategoryProfile(CATEGORY, RULE_CONTENT);
    const requestTokens = ['markdown', 'headings', 'spacing', 'glossary'];
    const match = matchCategoryProfile(profile, requestTokens);

    expect(match.score).toBeGreaterThan(0.25);
    expect(match.matchedTokens).toEqual(expect.arrayContaining(['markdown', 'headings']));

    const candidateScore = scoreRuleCandidate(profile, RULE_CONTENT, requestTokens, match.score);
    expect(candidateScore).toBeGreaterThan(match.score);
    expect(candidateScore).toBeLessThanOrEqual(1);
  });
});

