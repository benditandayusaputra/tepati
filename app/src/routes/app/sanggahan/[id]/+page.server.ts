import { loadData } from '#lib/server/load.ts';
import type { DisputeDetail } from '#lib/features/sanggahan/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  dispute: await loadData<DisputeDetail>(event, `/disputes/${encodeURIComponent(event.params.id)}`),
  now: Date.now(),
});
