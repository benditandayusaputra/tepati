const INDONESIA_PREFIX = '62';
const LOCAL_PREFIX = '0';

export function toLocalWhatsApp(stored: string): string {
  if (!stored.startsWith(INDONESIA_PREFIX)) return stored;
  return LOCAL_PREFIX + stored.slice(INDONESIA_PREFIX.length);
}
