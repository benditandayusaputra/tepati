import { error, type RequestEvent } from '@sveltejs/kit';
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
