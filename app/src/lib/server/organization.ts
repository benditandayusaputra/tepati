import type { RequestEvent } from '@sveltejs/kit';
import type { MyOrganization, OrganizationSummary } from '#lib/features/usaha/types.ts';
import { callApi } from './api';

export async function loadMyOrganization(event: RequestEvent): Promise<MyOrganization | null> {
  const result = await callApi<MyOrganization>(event, { method: 'GET', path: '/orgs/mine' });
  return result.status === 200 ? (result.envelope.data ?? null) : null;
}

export function summaryOf(mine: MyOrganization | null): OrganizationSummary | null {
  if (!mine) return null;
  const { id, type, slug, name, timezone } = mine.organization;
  return { id, type, slug, name, timezone };
}
