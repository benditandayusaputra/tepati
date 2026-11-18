import { loadData } from '#lib/server/load.ts';
import type { SessionCard } from '#lib/features/jastip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => ({
  sessions: await loadData<SessionCard[]>(event, `/public/jastip${event.url.search}`),
  filters: Object.fromEntries(event.url.searchParams),
});
