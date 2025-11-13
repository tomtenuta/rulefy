export interface MarkdownValidationIssue {
  type: 'error' | 'warning';
  message: string;
  line?: number;
  suggestion?: string;
}

export interface MarkdownValidationResult {
  valid: boolean;
  issues: MarkdownValidationIssue[];
  stats: {
    h1Count: number;
    unlabeledCodeFences: number;
    duplicateHeadings: number;
    headingsWithoutSpacing: number;
  };
}

/**
 * Remove <example> and <example type="invalid"> blocks from content
 */
function removeExampleBlocks(content: string): string {
  return content.replace(/<example[^>]*>[\s\S]*?<\/example>/gi, '');
}

/**
 * Validates markdown content against governance rules
 */
export function validateMarkdownGovernance(content: string): MarkdownValidationResult {
  const issues: MarkdownValidationIssue[] = [];
  
  // Strip example blocks before validation to avoid false positives
  const contentWithoutExamples = removeExampleBlocks(content);
  const lines = contentWithoutExamples.split('\n');

  // Track headings
  const headings: Map<number, string> = new Map();
  let h1Count = 0;
  const seenHeadings = new Set<string>();

  // Track code fences
  let unlabeledCodeFences = 0;
  let inCodeBlock = false;

  // Track spacing violations
  let headingsWithoutSpacing = 0;

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const trimmedLine = line.trim();

    // Track code fence state
    if (trimmedLine.startsWith('```')) {
      if (!inCodeBlock) {
        // Opening fence
        if (trimmedLine.length === 3) {
          // Unlabeled opening fence
          unlabeledCodeFences++;
          issues.push({
            type: 'error',
            message: 'Code fence without language label detected.',
            line: i + 1,
            suggestion: 'Add language identifier (e.g., ```typescript, ```bash, ```markdown).',
          });
        }
        inCodeBlock = true;
      } else {
        // Closing fence
        inCodeBlock = false;
      }
      continue; // Skip further processing for fence lines
    }

    // Skip validation inside code blocks
    if (inCodeBlock) {
      continue;
    }

    // Check for headings
    const headingMatch = trimmedLine.match(/^(#{1,6})\s+(.+)$/);
    if (headingMatch) {
      const level = headingMatch[1].length;
      const text = headingMatch[2].trim();

      headings.set(i + 1, text);

      // H1 count validation
      if (level === 1) {
        h1Count++;
        if (h1Count > 1) {
          issues.push({
            type: 'error',
            message: `Multiple H1 headings detected. Only one H1 per document is allowed.`,
            line: i + 1,
            suggestion: `Consider using H2 (##) or lower for "${text}".`,
          });
        }
      }

      // Duplicate heading validation
      const normalizedText = text.toLowerCase();
      if (seenHeadings.has(normalizedText)) {
        issues.push({
          type: 'error',
          message: `Duplicate heading detected: "${text}"`,
          line: i + 1,
          suggestion: 'Use unique heading titles within the document.',
        });
      }
      seenHeadings.add(normalizedText);

      // Spacing validation (check if previous line is non-empty and not a heading)
      if (i > 0) {
        const prevLine = lines[i - 1].trim();
        const prevPrevLine = i > 1 ? lines[i - 2].trim() : '';
        const isPrevHeading = prevLine.match(/^#{1,6}\s+/);
        const isAfterFrontmatter = prevPrevLine === '---' && prevLine === '---';

        if (prevLine !== '' && !isPrevHeading && !isAfterFrontmatter) {
          headingsWithoutSpacing++;
          issues.push({
            type: 'warning',
            message: `Heading "${text}" should have a blank line before it.`,
            line: i + 1,
            suggestion: 'Add a blank line before the heading for visual separation.',
          });
        }
      }
    }

    // Check for TODO stubs
    if (trimmedLine.toLowerCase().includes('todo:') || trimmedLine.toLowerCase().includes('fixme:')) {
      issues.push({
        type: 'warning',
        message: 'TODO or FIXME stub found in documentation.',
        line: i + 1,
        suggestion: 'Complete or remove TODO/FIXME markers before finalizing documentation.',
      });
    }
  }

  // Check for missing H1
  if (h1Count === 0) {
    issues.push({
      type: 'warning',
      message: 'No H1 heading found. Documents should have exactly one top-level heading.',
      suggestion: 'Add an H1 heading at the beginning of the document.',
    });
  }

  return {
    valid: issues.filter(issue => issue.type === 'error').length === 0,
    issues,
    stats: {
      h1Count,
      unlabeledCodeFences,
      duplicateHeadings: issues.filter(issue => issue.message.includes('Duplicate heading')).length,
      headingsWithoutSpacing,
    },
  };
}

/**
 * Validates that frontmatter globs match the document's intended scope
 */
export function validateGlobAlignment(
  frontmatterGlobs: string[],
  expectedPatterns: string[]
): MarkdownValidationIssue[] {
  const issues: MarkdownValidationIssue[] = [];

  if (!frontmatterGlobs.length) {
    issues.push({
      type: 'warning',
      message: 'No glob patterns specified in frontmatter.',
      suggestion: 'Add glob patterns to indicate which files this rule applies to.',
    });
    return issues;
  }

  const hasExpectedPattern = expectedPatterns.some(expected =>
    frontmatterGlobs.some(glob => glob.includes(expected))
  );

  if (!hasExpectedPattern) {
    issues.push({
      type: 'warning',
      message: `Glob patterns may not align with request scope. Expected patterns like: ${expectedPatterns.join(', ')}`,
      suggestion: 'Review glob patterns to ensure they target the intended files.',
    });
  }

  return issues;
}

/**
 * Auto-fix common markdown issues
 */
export function autoFixMarkdown(content: string): { fixed: string; changes: string[] } {
  const changes: string[] = [];
  const lines = content.split('\n');
  const fixedLines: string[] = [];

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const trimmedLine = line.trim();

    // Add blank line before headings if missing (except after frontmatter or another heading)
    const isHeading = trimmedLine.match(/^#{1,6}\s+/);
    if (isHeading && i > 0) {
      const prevLine = lines[i - 1].trim();
      const prevPrevLine = i > 1 ? lines[i - 2].trim() : '';
      const isPrevHeading = prevLine.match(/^#{1,6}\s+/);
      const isAfterFrontmatter = prevPrevLine === '---' && prevLine === '---';

      if (prevLine !== '' && !isPrevHeading && !isAfterFrontmatter) {
        fixedLines.push('');
        changes.push(`Added blank line before heading at line ${i + 1}`);
      }
    }

    fixedLines.push(line);
  }

  return {
    fixed: fixedLines.join('\n'),
    changes,
  };
}

