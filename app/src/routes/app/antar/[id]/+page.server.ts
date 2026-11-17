import { loadData } from '#lib/server/load.ts';
import type { DeliveryPlan } from '#lib/features/antar/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  plan: await loadData<DeliveryPlan>(
    event,
    `/delivery-plans/${encodeURIComponent(event.params.id)}`,
  ),
});
