import { filtersOf, toApiQuery, withQuery } from '#lib/domain/daftar.ts';
import { COUNT_FILTERS } from '#lib/features/daftar/hitung.ts';
import type { CountSummary } from '#lib/features/titip/records.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { loadOptional, loadResult } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const filters = filtersOf(event.url, COUNT_FILTERS);
  const counts = loadResult<CountSummary[]>(event, withQuery('/counts', toApiQuery(filters)));
  const partnerships = await loadOptional<PartnershipSummary[]>(event, '/partnerships', []);
  return { filters, partnerships, counts };
};
