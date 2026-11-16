import { json, type RequestHandler } from '@sveltejs/kit';
import { callApi, type ApiRequest } from '#lib/server/api.ts';

const ALLOWED_PREFIXES = ['/health', '/auth/'];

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
  const result = await callApi(event, {
    method: event.request.method as ApiRequest['method'],
    path: path + event.url.search,
    body: event.request.method === 'GET' ? undefined : await event.request.text(),
  });
  return json(result.envelope, { status: result.status });
};

export const GET = proxy;
export const POST = proxy;
export const PATCH = proxy;
export const DELETE = proxy;
