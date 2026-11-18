import { filtersOf, toApiQuery, withQuery } from '#lib/domain/daftar.ts';
import { SETTLEMENT_FILTERS } from '#lib/features/daftar/setoran.ts';
import type { SettlementSummary } from '#lib/features/titip/records.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { loadOptional, loadResult } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const filters = filtersOf(event.url, SETTLEMENT_FILTERS);
  const settlements = loadResult<SettlementSummary[]>(
    event,
    withQuery('/settlements', toApiQuery(filters)),
  );
  const partnerships = await loadOptional<PartnershipSummary[]>(event, '/partnerships', []);
  return { filters, partnerships, settlements };
};
