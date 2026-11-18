import { redirect } from '@sveltejs/kit';
import type { OrganizationSummary } from '#lib/features/usaha/types.ts';

export const BUYER_ORDERS = '/app/jastip/pesanan';
export const BUYER_TIMEZONE = 'Asia/Jakarta';
const SEE_OTHER = 303;

export function isJastiper(organization: OrganizationSummary | null): boolean {
  return organization?.type === 'JASTIPER';
}

export function jastiperZone(organization: OrganizationSummary | null): string {
  if (!organization || !isJastiper(organization)) redirect(SEE_OTHER, BUYER_ORDERS);
  return organization.timezone;
}
