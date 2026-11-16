import { loadData } from '#lib/server/load.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  partnerships: await loadData<PartnershipSummary[]>(event, '/partnerships'),
});
