import type { Cookies } from '@sveltejs/kit';

export const ACCESS_COOKIE = 'tp_akses';
export const REFRESH_COOKIE = 'tp_segar';
export const DEVICE_COOKIE = 'tp_perangkat';

const FORWARDED_COOKIES = [ACCESS_COOKIE, REFRESH_COOKIE, DEVICE_COOKIE];

export interface ParsedCookie {
  name: string;
  value: string;
  maxAge: number | null;
  isExpired: boolean;
}

export function parseSetCookie(header: string): ParsedCookie | null {
  const [pair, ...attributes] = header.split(';').map((part) => part.trim());
  const separator = pair?.indexOf('=') ?? -1;
  if (!pair || separator <= 0) return null;
  const name = pair.slice(0, separator);
  const value = pair.slice(separator + 1);
  const maxAge = numberAttribute(attributes, 'max-age');
  const expires = textAttribute(attributes, 'expires');
  const isPastExpiry = expires !== null && Date.parse(expires) <= Date.now();
  return { name, value, maxAge, isExpired: value === '' || (maxAge ?? 1) <= 0 || isPastExpiry };
}

function textAttribute(attributes: string[], key: string): string | null {
  const match = attributes.find((attribute) => attribute.toLowerCase().startsWith(`${key}=`));
  return match ? match.slice(key.length + 1) : null;
}

function numberAttribute(attributes: string[], key: string): number | null {
  const text = textAttribute(attributes, key);
  return text === null ? null : Number.parseInt(text, 10);
}

export function applySetCookies(cookies: Cookies, headers: Headers, isSecure: boolean): void {
  for (const header of headers.getSetCookie()) {
    const parsed = parseSetCookie(header);
    if (!parsed || !FORWARDED_COOKIES.includes(parsed.name)) continue;
    if (parsed.isExpired) {
      cookies.delete(parsed.name, { path: '/' });
      continue;
    }
    cookies.set(parsed.name, parsed.value, {
      path: '/',
      httpOnly: true,
      sameSite: 'lax',
      secure: isSecure,
      maxAge: parsed.maxAge ?? undefined,
    });
  }
}

export function forwardedCookieHeader(cookies: Cookies): string {
  return FORWARDED_COOKIES.flatMap((name) => {
    const value = cookies.get(name);
    return value ? [`${name}=${value}`] : [];
  }).join('; ');
}
