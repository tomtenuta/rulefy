import path from 'node:path';

const RULE_EXTENSION = '.rules.mdc';

export function buildCharterTargetPath(cursorRulesDir: string, projectName: string): string {
  const sanitizedProject = sanitizeToken(projectName || 'project');
  const fileName = `00-${sanitizedProject}-charter${RULE_EXTENSION}`;
  return path.join(cursorRulesDir, fileName);
}

export function buildCategoryTargetPath(cursorRulesDir: string, group: string | undefined, id: string): string {
  const sanitizedId = sanitizeToken(id);
  const sanitizedGroup = normalizeGroup(group);
  const fileName = `${sanitizedId}${RULE_EXTENSION}`;
  if (!sanitizedGroup) {
    return path.join(cursorRulesDir, fileName);
  }
  const groupPath = sanitizedGroup.split('/').filter(Boolean);
  return path.join(cursorRulesDir, ...groupPath, fileName);
}

export function sanitizeToken(token: string): string {
  return token
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9-_]+/g, '-')
    .replace(/-+/g, '-')
    .replace(/^-+/, '')
    .replace(/-+$/, '') || 'rule';
}

export function normalizeGroup(group?: string): string | undefined {
  if (!group) {
    return undefined;
  }

  const segments = group
    .split(/[\\/]+/)
    .map(segment => sanitizeToken(segment))
    .filter(Boolean);

  return segments.length ? segments.join('/') : undefined;
}

