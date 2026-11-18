import { error, type RequestEvent } from '@sveltejs/kit';
import type { ListResult } from '#lib/domain/daftar.ts';
import { callApi } from './api';

export async function loadData<T>(event: RequestEvent, path: string): Promise<T> {
  const result = await callApi<T>(event, { method: 'GET', path });
  if (result.status !== 200 || result.envelope.data === undefined) {
    error(result.status === 404 ? 404 : result.status, result.envelope.message);
  }
  return result.envelope.data;
}

export async function loadOptional<T>(event: RequestEvent, path: string, fallback: T): Promise<T> {
  const result = await callApi<T>(event, { method: 'GET', path });
  return result.status === 200 && result.envelope.data !== undefined
    ? result.envelope.data
    : fallback;
}

export async function loadResult<T>(event: RequestEvent, path: string): Promise<ListResult<T>> {
  const { status, envelope } = await callApi<T>(event, { method: 'GET', path });
  if (status === 200 && envelope.data !== undefined) {
    return { ok: true, data: envelope.data, nextCursor: envelope.meta?.next_cursor ?? null };
  }
  const fieldError = envelope.errors?.[0];
  return {
    ok: false,
    message: fieldError?.message ?? envelope.message,
    field: fieldError?.field ?? null,
  };
}
