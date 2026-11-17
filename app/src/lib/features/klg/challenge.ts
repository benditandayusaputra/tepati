import type { DropLine, DropPayload } from '#lib/domain/inperson.ts';

const TAG = 'KLG1';

export interface Challenge {
  payload: DropPayload;
  names: string[];
  recorder: string;
}

export function challengeText(challenge: Challenge): string {
  return JSON.stringify({
    t: TAG,
    p: challenge.payload,
    n: challenge.names,
    r: challenge.recorder,
  });
}

function isLine(value: unknown): value is DropLine {
  if (typeof value !== 'object' || value === null) return false;
  const line = value as Record<string, unknown>;
  return typeof line.product_id === 'string' && Number.isInteger(line.qty);
}

function isPayload(value: unknown): value is DropPayload {
  if (typeof value !== 'object' || value === null) return false;
  const payload = value as Record<string, unknown>;
  return (
    payload.v === 1 &&
    payload.type === 'DROP' &&
    typeof payload.client_id === 'string' &&
    typeof payload.partnership_id === 'string' &&
    Array.isArray(payload.lines) &&
    payload.lines.every(isLine)
  );
}

export function parseChallenge(text: string): Challenge | null {
  let parsed: unknown;
  try {
    parsed = JSON.parse(text);
  } catch {
    return null;
  }
  if (typeof parsed !== 'object' || parsed === null) return null;
  const raw = parsed as Record<string, unknown>;
  if (raw.t !== TAG || !isPayload(raw.p) || !Array.isArray(raw.n) || typeof raw.r !== 'string') {
    return null;
  }
  return { payload: raw.p, names: raw.n.map(String), recorder: raw.r };
}
