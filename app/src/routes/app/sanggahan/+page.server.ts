import { loadOptional } from '#lib/server/load.ts';
import type { DisputeSummary } from '#lib/features/sanggahan/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  disputes: await loadOptional<DisputeSummary[]>(event, '/disputes', []),
});
