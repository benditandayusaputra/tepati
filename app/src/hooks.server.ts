import { redirect } from '@sveltejs/kit';
import type { Handle } from '@sveltejs/kit/hooks';
import { loadCurrentUser, refreshIfNeeded } from '#lib/server/session.ts';

const PROTECTED_PREFIX = '/app';
const PROXY_PREFIX = '/api/';

export const handle: Handle = async ({ event, resolve }) => {
  await refreshIfNeeded(event);
  const isProxy = event.url.pathname.startsWith(PROXY_PREFIX);
  event.locals.user = isProxy ? null : await loadCurrentUser(event);
  if (isProtected(event.url.pathname) && !event.locals.user) {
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
