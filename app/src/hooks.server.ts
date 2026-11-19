import { error, redirect } from '@sveltejs/kit';
import type { Handle } from '@sveltejs/kit/hooks';
import { loadSession, refreshIfNeeded } from '#lib/server/session.ts';

const PROTECTED_PREFIX = '/app';
const PROXY_PREFIX = '/api/';

export const handle: Handle = async ({ event, resolve }) => {
  await refreshIfNeeded(event);
  const isProxy = event.url.pathname.startsWith(PROXY_PREFIX);
  const session = isProxy ? null : await loadSession(event);
  event.locals.user = session?.user ?? null;
  if (isProtected(event.url.pathname) && !event.locals.user) {
    if (session?.isUnavailable) error(503, 'Layanan sedang sibuk. Coba lagi sebentar lagi.');
    const target = event.url.pathname + event.url.search;
    redirect(303, `/masuk?ke=${encodeURIComponent(target)}`);
  }
  const response = await resolve(event);
  response.headers.set('X-Content-Type-Options', 'nosniff');
  response.headers.set('Referrer-Policy', 'strict-origin-when-cross-origin');
  response.headers.set('Permissions-Policy', 'camera=(self), geolocation=(self)');
  return response;
};

function isProtected(pathname: string): boolean {
  return pathname === PROTECTED_PREFIX || pathname.startsWith(`${PROTECTED_PREFIX}/`);
}
