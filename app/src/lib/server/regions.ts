import type { RequestEvent } from '@sveltejs/kit';
import type { Category, Region } from '#lib/features/usaha/types.ts';
import { callApi } from './api';

export async function loadProvinces(event: RequestEvent): Promise<Region[]> {
  const result = await callApi<Region[]>(event, { method: 'GET', path: '/regions/provinces' });
  return result.envelope.data ?? [];
}

export async function loadCategories(event: RequestEvent): Promise<Category[]> {
  const result = await callApi<Category[]>(event, { method: 'GET', path: '/categories' });
  return result.envelope.data ?? [];
}
