import { canonicalize } from './canonical';

const LABEL = 'KLG1';
const STEP_SECONDS = 600;
const DIGITS = 8;
const MODULO = 100_000_000;
const OFFSET_MASK = 0x0f;
const SIGN_MASK = 0x7f;
const STEP_BYTES = 8;
const MILLISECONDS = 1000;

export interface DropLine {
  product_id: string;
  qty: number;
}

export interface DropPayload {
  v: 1;
  type: 'DROP';
  client_id: string;
  partnership_id: string;
  lines: DropLine[];
}

export function dropPayload(
  clientID: string,
  partnershipID: string,
  lines: DropLine[],
): DropPayload {
  const sorted = [...lines].sort((left, right) => (left.product_id < right.product_id ? -1 : 1));
  return { v: 1, type: 'DROP', client_id: clientID, partnership_id: partnershipID, lines: sorted };
}

export async function payloadHash(payload: DropPayload): Promise<Uint8Array<ArrayBuffer>> {
  const bytes = new TextEncoder().encode(canonicalize(payload));
  return new Uint8Array(await crypto.subtle.digest('SHA-256', bytes));
}

export function currentStep(): number {
  return stepOf(new Date());
}

export function stepOf(at: Date): number {
  return Math.floor(at.getTime() / MILLISECONDS / STEP_SECONDS);
}

export async function inPersonCode(
  key: Uint8Array<ArrayBuffer>,
  hash: Uint8Array<ArrayBuffer>,
  step: number,
): Promise<string> {
  const hmacKey = await crypto.subtle.importKey(
    'raw',
    key,
    { name: 'HMAC', hash: 'SHA-256' },
    false,
    ['sign'],
  );
  const label = new TextEncoder().encode(LABEL);
  const counter = new Uint8Array(STEP_BYTES);
  new DataView(counter.buffer).setBigUint64(0, BigInt(step));
  const message = new Uint8Array(label.length + hash.length + STEP_BYTES);
  message.set(label, 0);
  message.set(hash, label.length);
  message.set(counter, label.length + hash.length);
  const sum = new Uint8Array(await crypto.subtle.sign('HMAC', hmacKey, message));
  const offset = (sum[sum.length - 1] ?? 0) & OFFSET_MASK;
  const view = new DataView(sum.buffer, offset, 4);
  const value = (view.getUint32(0) & ((SIGN_MASK << 24) | 0xffffff)) >>> 0;
  return String(value % MODULO).padStart(DIGITS, '0');
}

export function hexToBytes(hex: string): Uint8Array<ArrayBuffer> {
  const bytes = new Uint8Array(hex.length / 2);
  for (let index = 0; index < bytes.length; index++) {
    bytes[index] = Number.parseInt(hex.slice(index * 2, index * 2 + 2), 16);
  }
  return bytes;
}

export function bytesToHex(bytes: Uint8Array): string {
  return [...bytes].map((byte) => byte.toString(16).padStart(2, '0')).join('');
}
