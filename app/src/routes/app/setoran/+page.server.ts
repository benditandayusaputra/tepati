import { loadData } from '#lib/server/load.ts';
import type { SettlementSummary } from '#lib/features/titip/records.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  settlements: await loadData<SettlementSummary[]>(event, '/settlements'),
});
