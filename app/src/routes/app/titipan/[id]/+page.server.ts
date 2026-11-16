import { loadData } from '#lib/server/load.ts';
import type { DropDetail } from '#lib/features/titip/records.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  drop: await loadData<DropDetail>(event, `/drops/${encodeURIComponent(event.params.id)}`),
});
