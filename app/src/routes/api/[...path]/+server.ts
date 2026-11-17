import { json, type RequestHandler } from '@sveltejs/kit';
import { callApiRaw, type ApiRequest } from '#lib/server/api.ts';

const ALLOWED_PREFIXES = [
  '/health',
  '/auth/',
  '/orgs',
  '/regions/',
  '/categories',
  '/files',
  '/schedule/',
  '/documents',
  '/public/',
  '/products',
  '/proposals',
  '/partnerships',
  '/drops',
  '/counts',
  '/settlements',
  '/payments',
  '/stock',
  '/notifications',
  '/tasks',
  '/disputes',
  '/delivery-plans',
  '/failed-deliveries',
  '/push',
  '/in-person',
  '/ledger',
  '/jastip',
];
const PASSED_HEADERS = [
  'content-type',
  'content-disposition',
  'cache-control',
  'x-accel-buffering',
];

const proxy: RequestHandler = async (event) => {
  const path = `/${event.params.path ?? ''}`;
  if (!ALLOWED_PREFIXES.some((prefix) => path === prefix || path.startsWith(prefix))) {
    return json(
      { code: 'NOT_FOUND', message: 'Data tidak ditemukan atau Anda tidak punya akses.' },
      { status: 404 },
    );
  }
  if (event.request.method !== 'GET' && event.request.headers.get('origin') !== event.url.origin) {
    return json(
      { code: 'FORBIDDEN', message: 'Peran Anda tidak diizinkan melakukan ini.' },
      { status: 403 },
    );
  }
  const response = await callApiRaw(event, {
    method: event.request.method as ApiRequest['method'],
    path: path + event.url.search,
    body: new Uint8Array(await event.request.arrayBuffer()),
    contentType: event.request.headers.get('content-type') ?? 'application/json',
  });
  return new Response(response.body, { status: response.status, headers: passedHeaders(response) });
};

function passedHeaders(response: Response): Headers {
  const headers = new Headers();
  for (const name of PASSED_HEADERS) {
    const value = response.headers.get(name);
    if (value) headers.set(name, value);
  }
  return headers;
}

export const GET = proxy;
export const POST = proxy;
export const PUT = proxy;
export const PATCH = proxy;
export const DELETE = proxy;
