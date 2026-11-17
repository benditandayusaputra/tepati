import { loadData } from '#lib/server/load.ts';
import type { JastipOrder } from '#lib/features/jastip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  order: await loadData<JastipOrder>(
    event,
    `/jastip/orders/${encodeURIComponent(event.params.id)}`,
  ),
});
