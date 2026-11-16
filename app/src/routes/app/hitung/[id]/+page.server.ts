import { loadData } from '#lib/server/load.ts';
import type { CountDetail } from '#lib/features/titip/records.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  count: await loadData<CountDetail>(event, `/counts/${encodeURIComponent(event.params.id)}`),
});
