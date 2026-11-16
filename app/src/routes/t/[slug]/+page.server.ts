import { error } from '@sveltejs/kit';
import { callApi } from '#lib/server/api.ts';
import type { PageServerLoad } from './$types';

interface PublicStatus {
  name: string;
  timezone: string;
  status: 'OPEN' | 'CLOSED_TODAY' | 'CLOSED_UNTIL';
  reopen_on: string | null;
}

export const load: PageServerLoad = async (event) => {
  const result = await callApi<PublicStatus>(event, {
    method: 'GET',
    path: `/public/stores/${encodeURIComponent(event.params.slug)}/status`,
  });
  if (result.status !== 200 || !result.envelope.data) error(404, result.envelope.message);
  return { store: result.envelope.data };
};
