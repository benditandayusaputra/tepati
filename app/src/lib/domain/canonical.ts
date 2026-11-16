export type CanonicalValue = string | number | CanonicalValue[] | { [key: string]: CanonicalValue };

const SHORT_ESCAPES: Record<string, string> = {
  '"': '\\"',
  '\\': '\\\\',
  '\b': '\\b',
  '\f': '\\f',
  '\n': '\\n',
  '\r': '\\r',
  '\t': '\\t',
};

const CONTROL_LIMIT = 0x20;

export function canonicalize(value: unknown): string {
  if (typeof value === 'string') return encodeString(value);
  if (typeof value === 'number') return encodeInteger(value);
  if (Array.isArray(value)) return `[${value.map(canonicalize).join(',')}]`;
  if (value !== null && typeof value === 'object')
    return encodeObject(value as Record<string, unknown>);
  throw new TypeError('Kanonik hanya menerima objek, larik, string, dan bilangan bulat.');
}

function encodeInteger(value: number): string {
  if (!Number.isSafeInteger(value)) {
    throw new TypeError('Kanonik hanya menerima bilangan bulat.');
  }
  return String(value);
}

function encodeObject(object: Record<string, unknown>): string {
  const entries = Object.entries(object).map(
    ([key, item]) => [key.normalize('NFC'), item] as const,
  );
  entries.sort(([left], [right]) => compareCodePoints(left, right));
  return `{${entries.map(([key, item]) => `${encodeString(key)}:${canonicalize(item)}`).join(',')}}`;
}

export function compareCodePoints(left: string, right: string): number {
  const leftPoints = Array.from(left, (char) => char.codePointAt(0) ?? 0);
  const rightPoints = Array.from(right, (char) => char.codePointAt(0) ?? 0);
  const length = Math.min(leftPoints.length, rightPoints.length);
  for (let index = 0; index < length; index++) {
    const difference = leftPoints[index]! - rightPoints[index]!;
    if (difference !== 0) return difference;
  }
  return leftPoints.length - rightPoints.length;
}

function encodeString(text: string): string {
  return `"${Array.from(text.normalize('NFC'), escapeChar).join('')}"`;
}

function escapeChar(char: string): string {
  const short = SHORT_ESCAPES[char];
  if (short) return short;
  const code = char.codePointAt(0) ?? 0;
  if (code < CONTROL_LIMIT) return `\\u${code.toString(16).padStart(4, '0')}`;
  return char;
}

export async function sha256Hex(data: string | ArrayBuffer): Promise<string> {
  const bytes = typeof data === 'string' ? new TextEncoder().encode(data) : new Uint8Array(data);
  const digest = await crypto.subtle.digest('SHA-256', bytes);
  return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, '0')).join('');
}
