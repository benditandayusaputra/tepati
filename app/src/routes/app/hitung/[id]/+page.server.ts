import { loadData, loadOptional } from '#lib/server/load.ts';
import type { DisputeSummary } from '#lib/features/sanggahan/types.ts';
import type { CountDetail } from '#lib/features/titip/records.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const id = encodeURIComponent(event.params.id);
  return {
    count: await loadData<CountDetail>(event, `/counts/${id}`),
    disputes: await loadOptional<DisputeSummary[]>(event, `/disputes?subjek=${id}`, []),
    startRejecting: event.url.searchParams.has('tolak'),
  };
};
