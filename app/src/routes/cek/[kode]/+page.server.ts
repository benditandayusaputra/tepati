import { callApi } from '#lib/server/api.ts';
import type { DocumentCheck } from '#lib/features/dokumen/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const result = await callApi<DocumentCheck>(event, {
    method: 'GET',
    path: `/public/documents/${encodeURIComponent(event.params.kode)}`,
  });
  return {
    code: event.params.kode,
    document: result.status === 200 ? (result.envelope.data ?? null) : null,
  };
};
