export const DEFAULT_HOME_PATH = '/app';

const FORBIDDEN_CHARACTERS = /[\\\r\n\t]/;

export function safeReturnPath(raw: string | null): string {
  if (!raw || !raw.startsWith('/') || raw.startsWith('//') || FORBIDDEN_CHARACTERS.test(raw)) {
    return DEFAULT_HOME_PATH;
  }
  return raw;
}
