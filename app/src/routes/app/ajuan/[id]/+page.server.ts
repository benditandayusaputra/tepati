import { loadData } from '#lib/server/load.ts';
import type { ProposalDetail } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  proposal: await loadData<ProposalDetail>(
    event,
    `/proposals/${encodeURIComponent(event.params.id)}`,
  ),
});
