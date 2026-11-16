import { redirect } from '@sveltejs/kit';
import { roleOf } from '#lib/features/navigasi/roles.ts';
import { loadMyOrganization, summaryOf } from '#lib/server/organization.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async (event) => {
  const { locals, url } = event;
  if (!locals.user) redirect(303, `/masuk?ke=${encodeURIComponent(url.pathname + url.search)}`);
  const organization = summaryOf(await loadMyOrganization(event));
  return { user: locals.user, organization, role: roleOf(organization?.type ?? null) };
};
