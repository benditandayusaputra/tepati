import { error } from '@sveltejs/kit';
import { callApi } from '#lib/server/api.ts';
import type { PublicSession } from '#lib/features/jastip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const result = await callApi<PublicSession>(event, {
    method: 'GET',
    path: `/public/jastip/${encodeURIComponent(event.params.kode)}`,
  });
  if (result.status !== 200 || !result.envelope.data) error(404, result.envelope.message);
  return { view: result.envelope.data, isSignedIn: Boolean(event.locals.user) };
};
