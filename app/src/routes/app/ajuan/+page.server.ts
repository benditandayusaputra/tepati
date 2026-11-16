import { loadData } from '#lib/server/load.ts';
import type { ProposalSummary } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  proposals: await loadData<ProposalSummary[]>(event, '/proposals'),
});
