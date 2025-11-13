import fs from 'node:fs/promises';
import path from 'node:path';
import Anthropic from '@anthropic-ai/sdk';
import pc from 'picocolors';
import { CategorizeOptions, CategoryDefinition, CategorizedRule, ChunkInsight, RunPaths } from './types.js';
import { gatherCategoryInsights } from './utils.js';

const RULES_SUBDIRECTORY = 'categorized-rules';

export async function synthesizeRules(
  categories: CategoryDefinition[],
  insights: ChunkInsight[],
  options: CategorizeOptions,
  categorizedDirOverride?: string
): Promise<CategorizedRule[]> {
  if (!process.env.ANTHROPIC_API_KEY) {
    throw new Error('ANTHROPIC_API_KEY environment variable is not set. Unable to synthesize rules.');
  }

  const provider = options.provider;
  const client = new Anthropic({ apiKey: process.env.ANTHROPIC_API_KEY });

  const categorizedDir = categorizedDirOverride
    ? path.resolve(categorizedDirOverride)
    : path.resolve(process.cwd(), options.outputDir, RULES_SUBDIRECTORY);
  await fs.mkdir(categorizedDir, { recursive: true });

  const insightMap = new Map<number, ChunkInsight>();
  for (const insight of insights) {
    insightMap.set(insight.chunkId, insight);
  }

  const generatedRules: CategorizedRule[] = [];

  console.log(pc.cyan(`\n🛠️  Generating ${categories.length} categorical rule files...\n`));

  for (const category of categories) {
    const categoryInsights = gatherCategoryInsights(category, insightMap);
    const prompt = buildRulePrompt(category, categoryInsights, categories, options);

    const response = await client.messages.create({
      model: provider,
      max_tokens: 6000,
      temperature: 0.6,
      system: [
        'You are a senior Staff Engineer crafting expert-level Cursor rules.',
        'Respond ONLY with the .rules.mdc content. Do not add commentary outside the rule file.'
      ].join(' '),
      messages: [
        {
          role: 'user',
          content: prompt
        }
      ]
    });

    const ruleContent = response.content.map(part => ('text' in part ? part.text : '')).join('').trim();
    const sanitizedGroup = category.group.replace(/[^a-z0-9/_-]/gi, '-').replace(/-+/g, '-').toLowerCase();
    const groupDir = path.join(categorizedDir, sanitizedGroup);
    await fs.mkdir(groupDir, { recursive: true });

    const fileName = `${category.id || slugify(category.title)}.rules.mdc`;
    const filePath = path.join(groupDir, fileName);
    await fs.writeFile(filePath, ensureTrailingNewline(ruleContent), 'utf-8');

    console.log(pc.green(`✓ ${category.title} → ${path.relative(process.cwd(), filePath)}`));

    generatedRules.push({
      ...category,
      ruleContent,
      rulePath: path.relative(process.cwd(), filePath)
    });
  }

  const manifestPath = path.join(categorizedDir, 'manifest.json');
  await fs.writeFile(
    manifestPath,
    JSON.stringify(
      {
        generatedAt: new Date().toISOString(),
        categories: generatedRules.map(rule => ({
          id: rule.id,
          title: rule.title,
          description: rule.description,
          group: rule.group,
          keyConcepts: rule.keyConcepts,
          relatedCategories: rule.relatedCategories,
          recommendedGlobs: rule.recommendedGlobs,
          rulePath: rule.rulePath
        }))
      },
      null,
      2
    ),
    'utf-8'
  );

  console.log(pc.green(`\n📦 Created manifest at ${path.relative(process.cwd(), manifestPath)}\n`));

  return generatedRules;
}

function buildRulePrompt(
  category: CategoryDefinition,
  categoryInsights: ChunkInsight[],
  allCategories: CategoryDefinition[],
  options: CategorizeOptions
): string {
  const related = category.relatedCategories
    .map(id => {
      const match = allCategories.find(cat => cat.id === id);
      return match ? `${match.title} (${match.id})` : id;
    })
    .join('; ');

  const insightDigest = categoryInsights
    .map(insight => {
      const bullets = insight.bulletPoints.map(point => `  - ${point}`).join('\n');
      return [
        `CHUNK ${insight.chunkId} (${insight.sourceFile})`,
        `SUMMARY: ${insight.summary}`,
        bullets ? `DETAILS:\n${bullets}` : '',
        insight.keywords.length ? `KEYWORDS: ${insight.keywords.join(', ')}` : ''
      ].filter(Boolean).join('\n');
    })
    .join('\n\n');

  return `
Generate a production-ready Cursor rule file (.rules.mdc) for the category "${category.title}".

Category Details:
- ID: ${category.id}
- Group: ${category.group}
- Description: ${category.description}
- Key Concepts: ${category.keyConcepts.join(', ')}
- Recommended Globs: ${category.recommendedGlobs.join(', ') || 'Infer appropriate patterns'}
- Related Categories: ${related || 'None'}
- Desired synthesis depth: ${options.synthesisLevel}/10

Relevant Insights:
${insightDigest}

Requirements:
1. Use the .rules.mdc format with YAML frontmatter (description, globs, alwaysApply).
2. Provide a compelling description explaining when the rule applies.
3. Include glob patterns tailored to this category (infer if not provided).
4. Synthesize insights into cohesive principles, not isolated bullets.
5. Highlight architectural rationale, best practices, and anti-patterns to avoid.
6. Include cross-references to related categories where useful.
7. Provide concrete examples (code snippets or workflows) if the insights suggest them.
8. Maintain a confident, expert tone suitable for senior engineers.
9. Ensure the rule can stand on its own for Cursor AI consumption.
10. Do NOT wrap the result in <cursorrules> tags; output only the .rules.mdc content.
`;
}

function slugify(input: string): string {
  return input
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
}

function ensureTrailingNewline(text: string): string {
  return text.endsWith('\n') ? text : `${text}\n`;
}

