import fs from 'node:fs/promises';
import { createHash } from 'node:crypto';

export async function computeFileHash(filePath: string): Promise<string> {
  const buffer = await fs.readFile(filePath);
  return computeBufferHash(buffer);
}

export function computeBufferHash(buffer: Buffer | Uint8Array): string {
  const hash = createHash('sha256');
  hash.update(buffer);
  return hash.digest('hex');
}

export function computeStringHash(value: string): string {
  return computeBufferHash(Buffer.from(value, 'utf-8'));
}

