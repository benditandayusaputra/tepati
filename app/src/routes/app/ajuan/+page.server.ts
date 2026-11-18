import { filtersOf, mapList } from '#lib/domain/daftar.ts';
import { PROPOSAL_FILTERS } from '#lib/features/daftar/ajuan.ts';
import { filterProposals } from '#lib/features/daftar/saring.ts';
import type { ProposalSummary } from '#lib/features/titip/types.ts';
import { loadResult } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const filters = filtersOf(event.url, PROPOSAL_FILTERS);
  const proposals = loadResult<ProposalSummary[]>(event, '/proposals').then((list) =>
    mapList(list, (items) => filterProposals(items, filters)),
  );
  return { filters, proposals };
};
