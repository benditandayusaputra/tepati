import { version } from '$app/env';
import { assets, immutable } from '$app/manifest';
import { self } from '$app/service-worker';

const SHELL_CACHE = `tepati-cangkang-${version}`;
const READ_CACHE = 'tepati-baca';
const OFFLINE_PAGE = '/luring';
const DATA_SUFFIX = '/__data.json';
const SKIPPED_PREFIXES = ['/api/', '/__test'];

const absolute = (path: string) => `/${path.replace(/^\//, '')}`;
const STATIC_PATHS = new Set([...immutable, ...assets].map((file) => absolute(file.path)));

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches.open(SHELL_CACHE).then((cache) => cache.addAll([...STATIC_PATHS, OFFLINE_PAGE])),
  );
});

self.addEventListener('activate', (event) => {
  event.waitUntil(removeOldShells().then(() => self.clients.claim()));
});

async function removeOldShells() {
  const names = await caches.keys();
  const stale = names.filter((name) => name.startsWith('tepati-cangkang-') && name !== SHELL_CACHE);
  await Promise.all(stale.map((name) => caches.delete(name)));
}

self.addEventListener('fetch', (event) => {
  const request = event.request;
  const url = new URL(request.url);
  if (request.method !== 'GET' || url.origin !== self.location.origin) return;
  if (SKIPPED_PREFIXES.some((prefix) => url.pathname.startsWith(prefix))) return;
  if (STATIC_PATHS.has(url.pathname)) {
    event.respondWith(cacheFirst(request));
  } else if (request.mode === 'navigate' || url.pathname.endsWith(DATA_SUFFIX)) {
    event.respondWith(networkFirst(request));
  }
});

async function cacheFirst(request: Request): Promise<Response> {
  const cached = await caches.match(request);
  return cached ?? fetch(request);
}

async function networkFirst(request: Request): Promise<Response> {
  try {
    const response = await fetch(request);
    if (response.ok && response.type === 'basic') {
      const cache = await caches.open(READ_CACHE);
      await cache.put(request, response.clone());
    }
    return response;
  } catch {
    return (await offlineFallback(request)) ?? Response.error();
  }
}

async function offlineFallback(request: Request): Promise<Response | undefined> {
  const cached = await caches.match(request);
  if (cached || request.mode !== 'navigate') return cached;
  return caches.match(OFFLINE_PAGE);
}

self.addEventListener('message', (event) => {
  if (event.data === 'PAKAI_VERSI_BARU') void self.skipWaiting();
  if (event.data === 'LUPAKAN_DATA') event.waitUntil(caches.delete(READ_CACHE));
});

self.addEventListener('push', (event) => {
  const data = event.data ? event.data.json() : {};
  const shown = self.registration.showNotification(data.title || 'Tepati', {
    data: { link: data.link || '/app', id: data.id || '' },
  });
  const acknowledged = data.id
    ? fetch(`/api/notifications/${data.id}/delivered`, { method: 'POST' }).catch(() => undefined)
    : Promise.resolve();
  event.waitUntil(Promise.all([shown, acknowledged]));
});

self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  event.waitUntil(self.clients.openWindow(event.notification.data.link));
});
