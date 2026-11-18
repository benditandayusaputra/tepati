import { filtersOf, mapList } from '#lib/domain/daftar.ts';
import { filterHoldings } from '#lib/features/daftar/saring.ts';
import { STOCK_FILTERS } from '#lib/features/daftar/stok.ts';
import type { Holding, PartnershipSummary } from '#lib/features/titip/types.ts';
import { loadOptional, loadResult } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const filters = filtersOf(event.url, STOCK_FILTERS);
  const holdings = loadResult<Holding[]>(event, '/stock').then((list) =>
    mapList(list, (items) => filterHoldings(items, filters)),
  );
  const partnerships = await loadOptional<PartnershipSummary[]>(event, '/partnerships', []);
  return { filters, partnerships, holdings };
};
