import { callApi } from '#lib/server/api.ts';
import type { DocumentSummary } from '#lib/features/dokumen/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const result = await callApi<DocumentSummary[]>(event, { method: 'GET', path: '/documents' });
  return { documents: result.envelope.data ?? [] };
};
