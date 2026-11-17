import { loadData, loadOptional } from '#lib/server/load.ts';
import type { DisputeSummary } from '#lib/features/sanggahan/types.ts';
import type { DropDetail } from '#lib/features/titip/records.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const id = encodeURIComponent(event.params.id);
  return {
    drop: await loadData<DropDetail>(event, `/drops/${id}`),
    disputes: await loadOptional<DisputeSummary[]>(event, `/disputes?subjek=${id}`, []),
  };
};
