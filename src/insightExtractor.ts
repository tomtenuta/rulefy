import fs from 'node:fs/promises';
import path from 'node:path';
import pc from 'picocolors';
import { ChunkInsight } from './types.js';

const CHUNK_FILE_PATTERN = /^cursorrules_chunk_(\d+)_of_/i;
const STOP_WORDS = new Set([
  'the', 'and', 'for', 'with', 'that', 'from', 'this', 'into', 'when', 'using', 'used', 'into',
  'each', 'such', 'must', 'should', 'could', 'would', 'while', 'where', 'into', 'through', 'also',
  'very', 'more', 'than', 'have', 'their', 'about', 'your', 'those', 'these', 'which', 'being',
  'ensure', 'ensures', 'make', 'provides', 'providing', 'support', 'supports', 'across'
]);

export async function extractInsights(chunksDir: string): Promise<ChunkInsight[]> {
  const directory = path.resolve(process.cwd(), chunksDir);
  const files = await fs.readdir(directory);
  const chunkFiles = files.filter(file => CHUNK_FILE_PATTERN.test(file));

  if (chunkFiles.length === 0) {
    throw new Error(`No chunk files found in directory: ${directory}`);
  }

  const insights: ChunkInsight[] = [];

  for (const file of chunkFiles.sort()) {
    const match = file.match(CHUNK_FILE_PATTERN);
    if (!match) continue;

    const chunkId = Number.parseInt(match[1] ?? '0', 10);
    const filePath = path.join(directory, file);
    const stats = await fs.stat(filePath);
    const content = await fs.readFile(filePath, 'utf-8');

    const newInsightsSection = extractSection(content, 'new_insights') ?? '';
    const cleanedInsights = cleanMarkdown(newInsightsSection || content);
    const bulletPoints = extractBulletPoints(newInsightsSection);
    const summary = createSummary(cleanedInsights, bulletPoints);
    const keywords = extractKeywords(`${summary}\n${bulletPoints.join(' ')}`);

    insights.push({
      chunkId,
      sourceFile: file,
       sourcePath: filePath,
      summary,
      bulletPoints,
      keywords,
      rawContent: cleanedInsights.trim(),
      modifiedAt: stats.mtime.toISOString(),
      importanceScore: calculateImportanceScore(summary, bulletPoints)
    });
  }

  console.log(pc.green(`✓ Extracted insights from ${insights.length} chunks`));
  return insights;
}

function extractSection(content: string, tagName: string): string | null {
  const regex = new RegExp(`<${tagName}>([\\s\\S]*?)<\\/${tagName}>`, 'i');
  const match = content.match(regex);
  return match ? match[1] : null;
}

function cleanMarkdown(markdown: string): string {
  return markdown
    .replace(/```[\s\S]*?```/g, '') // remove code blocks (handled later in synthesis)
    .replace(/<[^>]*>/g, '') // strip remaining HTML tags
    .replace(/\*\*/g, '') // remove bold markers
    .replace(/`/g, '') // remove inline code markers
    .replace(/\r?\n\s*\r?\n/g, '\n') // collapse multiple blank lines
    .trim();
}

function extractBulletPoints(section: string | null): string[] {
  if (!section) return [];
  const lines = section.split(/\r?\n/);
  const points: string[] = [];

  for (const line of lines) {
    const trimmed = line.trim();
    if (/^[-*]\s+/.test(trimmed)) {
      points.push(trimmed.replace(/^[-*]\s+/, '').trim());
    } else if (/^\d+\.\s+/.test(trimmed)) {
      points.push(trimmed.replace(/^\d+\.\s+/, '').trim());
    }
  }

  return points;
}

function createSummary(text: string, bulletPoints: string[]): string {
  if (bulletPoints.length > 0) {
    return bulletPoints.slice(0, 3).join(' | ');
  }

  const sentences = text.split(/[\.\n]/).map(sentence => sentence.trim()).filter(Boolean);
  return sentences.slice(0, 2).join(' ').slice(0, 280);
}

function extractKeywords(text: string, limit = 15): string[] {
  const tokens = text
    .toLowerCase()
    .match(/[a-z][\w-]{3,}/g) ?? [];

  const frequencies = new Map<string, number>();

  for (const token of tokens) {
    if (STOP_WORDS.has(token)) continue;
    frequencies.set(token, (frequencies.get(token) ?? 0) + 1);
  }

  return Array.from(frequencies.entries())
    .sort((a, b) => b[1] - a[1])
    .slice(0, limit)
    .map(([word]) => word);
}

function calculateImportanceScore(summary: string, bulletPoints: string[]): number {
  const baseScore = summary.length / 120;
  const bulletScore = bulletPoints.length * 0.5;
  return Math.min(5, Math.max(1, baseScore + bulletScore));
}

