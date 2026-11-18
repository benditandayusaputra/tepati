import { filtersOf, toApiQuery, withQuery } from '#lib/domain/daftar.ts';
import { DISPUTE_FILTERS } from '#lib/features/daftar/sanggahan.ts';
import type { DisputeSummary } from '#lib/features/sanggahan/types.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { loadOptional, loadResult } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const filters = filtersOf(event.url, DISPUTE_FILTERS);
  const disputes = loadResult<DisputeSummary[]>(event, withQuery('/disputes', toApiQuery(filters)));
  const partnerships = await loadOptional<PartnershipSummary[]>(event, '/partnerships', []);
  return { filters, partnerships, disputes };
};
