import { getEncoding, type Tiktoken } from 'js-tiktoken';

const TOKEN_MODEL = 'cl100k_base';

let encoder: Tiktoken | undefined;

export function getTokenEncoder(): Tiktoken {
  if (!encoder) {
    encoder = getEncoding(TOKEN_MODEL);
  }
  return encoder;
}

export function countTokens(text: string): number {
  if (!text) {
    return 0;
  }
  return getTokenEncoder().encode(text).length;
}

export function countTokensForSegments(segments: string[]): number {
  if (!segments.length) {
    return 0;
  }
  const encoderInstance = getTokenEncoder();
  let total = 0;
  for (const segment of segments) {
    if (!segment) continue;
    total += encoderInstance.encode(segment).length;
  }
  return total;
}



