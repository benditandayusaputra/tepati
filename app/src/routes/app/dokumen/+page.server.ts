import { filtersOf, withQuery } from '#lib/domain/daftar.ts';
import { DOCUMENT_FILTERS } from '#lib/features/daftar/dokumen.ts';
import type { DocumentSummary } from '#lib/features/dokumen/types.ts';
import { loadResult } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const filters = filtersOf(event.url, DOCUMENT_FILTERS);
  return {
    filters,
    documents: loadResult<DocumentSummary[]>(event, withQuery('/documents', filters)),
  };
};
