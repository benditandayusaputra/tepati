import { randomUUID } from 'node:crypto';
import { API_URL, PROXY_SECRET } from '$app/env/private';
import type { RequestEvent } from '@sveltejs/kit';
import { signProxyRequest, signedPathOf } from './proxy-signature';
import { applySetCookies, forwardedCookieHeader } from './cookies';

export interface ApiFieldError {
  field: string;
  code: string;
  message: string;
}

export interface ApiEnvelope<T> {
  code: string;
  message: string;
  data?: T;
  errors?: ApiFieldError[];
  meta?: { request_id: string; server_time: string; next_cursor?: string; has_more?: boolean };
}

export interface ApiResult<T> {
  status: number;
  envelope: ApiEnvelope<T>;
}

export interface ApiRequest {
  method: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  path: string;
  body?: string;
}

export interface RawApiRequest {
  method: ApiRequest['method'];
  path: string;
  body: Uint8Array<ArrayBuffer>;
  contentType: string;
}

const UNAVAILABLE: ApiEnvelope<never> = {
  code: 'SERVICE_UNAVAILABLE',
  message: 'Layanan sedang sibuk. Coba lagi sebentar lagi.',
};

export function jsonBody(value: unknown): string {
  return JSON.stringify(value);
}

export async function callApi<T>(event: RequestEvent, request: ApiRequest): Promise<ApiResult<T>> {
  const body = request.body ?? '';
  const headers = signedHeaders(event, { ...request, body, contentType: 'application/json' });
  const response = await sendToApi(request, headers, body);
  if (!response) {
    return { status: 503, envelope: UNAVAILABLE };
  }
  applySetCookies(event.cookies, response.headers, event.url.protocol === 'https:');
  return { status: response.status, envelope: await readEnvelope<T>(response) };
}

export async function callApiRaw(event: RequestEvent, request: RawApiRequest): Promise<Response> {
  const headers = signedHeaders(event, request);
  const response = await sendToApi(request, headers, request.body);
  if (!response) {
    return Response.json(UNAVAILABLE, { status: 503 });
  }
  applySetCookies(event.cookies, response.headers, event.url.protocol === 'https:');
  return response;
}

interface SignedPayload {
  method: string;
  path: string;
  body: string | Uint8Array<ArrayBuffer>;
  contentType: string;
}

function signedHeaders(event: RequestEvent, request: SignedPayload): Headers {
  const timestamp = Math.floor(Date.now() / 1000).toString();
  const nonce = randomUUID();
  const clientIp = event.getClientAddress();
  const signature = signProxyRequest(PROXY_SECRET, {
    method: request.method,
    pathWithQuery: signedPathOf(request.path),
    timestamp,
    nonce,
    clientIp,
    body: request.body,
  });
  return new Headers({
    'content-type': request.contentType,
    'user-agent': event.request.headers.get('user-agent') ?? '',
    cookie: forwardedCookieHeader(event.cookies),
    'x-proxy-timestamp': timestamp,
    'x-proxy-nonce': nonce,
    'x-proxy-client-ip': clientIp,
    'x-proxy-signature': signature,
  });
}

async function sendToApi(
  request: { method: string; path: string },
  headers: Headers,
  body: string | Uint8Array<ArrayBuffer>,
) {
  try {
    return await fetch(`${API_URL}${signedPathOf(request.path)}`, {
      method: request.method,
      headers,
      body: request.method === 'GET' ? undefined : body,
    });
  } catch {
    return null;
  }
}

async function readEnvelope<T>(response: Response): Promise<ApiEnvelope<T>> {
  try {
    return (await response.json()) as ApiEnvelope<T>;
  } catch {
    return UNAVAILABLE;
  }
}

export function fieldErrorsOf(envelope: ApiEnvelope<unknown>): Record<string, string> {
  return Object.fromEntries((envelope.errors ?? []).map((error) => [error.field, error.message]));
}
