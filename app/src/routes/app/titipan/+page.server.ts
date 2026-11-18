import { filtersOf, toApiQuery, withQuery } from '#lib/domain/daftar.ts';
import { DROP_FILTERS } from '#lib/features/daftar/titipan.ts';
import type { DropSummary } from '#lib/features/titip/records.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { loadOptional, loadResult } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const filters = filtersOf(event.url, DROP_FILTERS);
  const drops = loadResult<DropSummary[]>(event, withQuery('/drops', toApiQuery(filters)));
  const partnerships = await loadOptional<PartnershipSummary[]>(event, '/partnerships', []);
  return { filters, partnerships, drops };
};
