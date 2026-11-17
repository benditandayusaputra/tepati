import { loadData, loadOptional } from '#lib/server/load.ts';
import type { FailedDelivery } from '#lib/features/antar/types.ts';
import type { DisputeSummary } from '#lib/features/sanggahan/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const id = encodeURIComponent(event.params.id);
  return {
    failed: await loadData<FailedDelivery>(event, `/failed-deliveries/${id}`),
    disputes: await loadOptional<DisputeSummary[]>(event, `/disputes?subjek=${id}`, []),
  };
};
