import { describe, expect, it } from 'vitest';
import { autoFixMarkdown, validateGlobAlignment, validateMarkdownGovernance } from '../../validators/markdownRuleValidator.js';

describe('validateMarkdownGovernance', () => {
  it('detects multiple H1 headings', () => {
    const content = `
# First Title

Content here.

# Second Title

More content.
`;

    const result = validateMarkdownGovernance(content);
    expect(result.valid).toBe(false);
    expect(result.stats.h1Count).toBe(2);
    const h1Issue = result.issues.find(issue => issue.message.includes('Multiple H1'));
    expect(h1Issue).toBeDefined();
  });

  it('detects unlabeled code fences', () => {
    const content = [
      '# Title',
      '',
      'Some text.',
      '',
      '```',
      'console.log("no label");',
      '```',
      '',
      'Another paragraph.',
      '',
      '```typescript',
      'console.log("labeled");',
      '```',
    ].join('\n');

    const result = validateMarkdownGovernance(content);
    expect(result.stats.unlabeledCodeFences).toBe(1);
    const fenceIssue = result.issues.find(issue => issue.message.includes('Code fence without language'));
    expect(fenceIssue).toBeDefined();
  });

  it('detects duplicate headings', () => {
    const content = `
# Main Title

## Setup

Some instructions.

## Setup

Duplicate heading here.
`;

    const result = validateMarkdownGovernance(content);
    expect(result.stats.duplicateHeadings).toBe(1);
    const dupIssue = result.issues.find(issue => issue.message.includes('Duplicate heading'));
    expect(dupIssue).toBeDefined();
  });

  it('detects headings without spacing', () => {
    const content = `
# Title

First paragraph.
## Subsection Without Spacing

Another paragraph.

## Subsection With Spacing

Final paragraph.
`;

    const result = validateMarkdownGovernance(content);
    expect(result.stats.headingsWithoutSpacing).toBe(1);
    const spacingIssue = result.issues.find(issue => issue.message.includes('blank line before'));
    expect(spacingIssue).toBeDefined();
  });

  it('ignores content inside example blocks', () => {
    const content = `
# Valid Rule Title

<example>
\`\`\`markdown
# Example H1
# Another Example H1
\`\`\`
unlabeled();
\`\`\`
\`\`\`
</example>

<example type="invalid">
\`\`\`
# Bad H1
# Bad H1 Again
\`\`\`
\`\`\`
</example>
`;

    const result = validateMarkdownGovernance(content);
    // Should only count the outer H1, not the ones inside examples
    expect(result.stats.h1Count).toBe(1);
    expect(result.valid).toBe(true);
  });

  it('detects TODO stubs', () => {
    const content = `
# Title

TODO: Complete this section

Some content.

FIXME: Update this code block
`;

    const result = validateMarkdownGovernance(content);
    const todoIssues = result.issues.filter(issue => issue.message.includes('TODO') || issue.message.includes('FIXME'));
    expect(todoIssues.length).toBe(2);
  });

  it('passes valid markdown with proper structure', () => {
    const content = [
      '# Main Title',
      '',
      'Introduction paragraph.',
      '',
      '## Subsection',
      '',
      'Content here.',
      '',
      '```typescript',
      'const example = "labeled code";',
      '```',
      '',
      '## Another Section',
      '',
      'Final thoughts.',
    ].join('\n');

    const result = validateMarkdownGovernance(content);
    expect(result.valid).toBe(true);
    expect(result.stats.h1Count).toBe(1);
    expect(result.stats.unlabeledCodeFences).toBe(0);
    expect(result.stats.duplicateHeadings).toBe(0);
  });
});

describe('validateGlobAlignment', () => {
  it('warns when globs do not match expected patterns', () => {
    const globs = ['src/**/*.ts', 'lib/**/*.js'];
    const expected = ['**/*.md', 'docs/'];

    const issues = validateGlobAlignment(globs, expected);
    expect(issues.length).toBeGreaterThan(0);
    const warning = issues.find(issue => issue.type === 'warning');
    expect(warning?.message).toContain('may not align');
  });

  it('passes when globs match expected patterns', () => {
    const globs = ['**/*.md', 'docs/**/*.md', 'README.md'];
    const expected = ['**/*.md', 'docs/', 'README'];

    const issues = validateGlobAlignment(globs, expected);
    const errors = issues.filter(issue => issue.type === 'error');
    expect(errors.length).toBe(0);
  });

  it('warns when no globs are specified', () => {
    const globs: string[] = [];
    const expected = ['**/*.md'];

    const issues = validateGlobAlignment(globs, expected);
    expect(issues.length).toBeGreaterThan(0);
    expect(issues[0].message).toContain('No glob patterns');
  });
});

describe('autoFixMarkdown', () => {
  it('adds blank lines before headings', () => {
    const content = `
# Title
Some content.
## Subsection Without Spacing
More content.

## Subsection With Spacing
Final content.
`;

    const { fixed, changes } = autoFixMarkdown(content);
    expect(changes.length).toBeGreaterThan(0);
    expect(fixed).toContain('\n\n## Subsection Without Spacing');
  });

  it('preserves content that already has proper spacing', () => {
    const content = `
# Title

Paragraph.

## Subsection

Another paragraph.
`;

    const { fixed, changes } = autoFixMarkdown(content);
    expect(changes.length).toBe(0);
    expect(fixed).toBe(content);
  });
});

