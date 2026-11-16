import { loadData } from '#lib/server/load.ts';
import type { Holding } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  holdings: await loadData<Holding[]>(event, '/stock'),
});
