import { loadData } from '#lib/server/load.ts';
import type { SettlementDetail } from '#lib/features/titip/records.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  settlement: await loadData<SettlementDetail>(
    event,
    `/settlements/${encodeURIComponent(event.params.id)}`,
  ),
});
