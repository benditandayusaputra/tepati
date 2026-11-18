import { filtersOf, mapList } from '#lib/domain/daftar.ts';
import { PARTNERSHIP_FILTERS } from '#lib/features/daftar/mitra.ts';
import { filterPartnerships } from '#lib/features/daftar/saring.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { loadResult } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const filters = filtersOf(event.url, PARTNERSHIP_FILTERS);
  const partnerships = loadResult<PartnershipSummary[]>(event, '/partnerships').then((list) =>
    mapList(list, (items) => filterPartnerships(items, filters)),
  );
  return { filters, partnerships };
};
