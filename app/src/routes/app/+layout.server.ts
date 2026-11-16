import { redirect } from '@sveltejs/kit';
import type { Role } from '#lib/features/navigasi/roles.ts';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = ({ locals, url }) => {
  if (!locals.user) redirect(303, `/masuk?ke=${encodeURIComponent(url.pathname + url.search)}`);
  const role: Role = 'pemesan';
  return { user: locals.user, role };
};
