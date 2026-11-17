import { loadData } from '#lib/server/load.ts';
import type { JastipSession } from '#lib/features/jastip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  sessions: await loadData<JastipSession[]>(event, '/public/jastip'),
});
