import { describe, expect, it } from 'vitest';
import { detectTruncation } from '../../promptPersistence.js';

describe('detectTruncation', () => {
  it('returns undefined for well-formed content', () => {
    const body = String.raw`
## Spec Overview
Intro text.

## Core Practices
- Step A

<example>
\`\`\`markdown
# Example
\`\`\`
</example>
`.trim();

    expect(detectTruncation(body)).toBeUndefined();
  });

  it('warns for unmatched code fences', () => {
    const body = `
## Spec Overview
\`\`\`markdown
# Example
`.trim();

    expect(detectTruncation(body)).toMatch(/code fences/i);
  });

  it('warns for unfinished example block', () => {
    const body = `
## Spec Overview
<example>
`.trim();

    expect(detectTruncation(body)).toMatch(/<example>/i);
  });

  it('warns when output ends after heading', () => {
    const body = `
## Spec Overview
Details here.

## Core Practices
`.trim();

    expect(detectTruncation(body)).toMatch(/Core Practices/);
  });
});

