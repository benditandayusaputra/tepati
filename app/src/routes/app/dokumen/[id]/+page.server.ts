import { error } from '@sveltejs/kit';
import { callApi } from '#lib/server/api.ts';
import type { DocumentDetail } from '#lib/features/dokumen/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const result = await callApi<DocumentDetail>(event, {
    method: 'GET',
    path: `/documents/${encodeURIComponent(event.params.id)}`,
  });
  if (result.status !== 200 || !result.envelope.data) error(404, result.envelope.message);
  return { document: result.envelope.data };
};
