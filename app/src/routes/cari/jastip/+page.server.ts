import { loadData } from '#lib/server/load.ts';
import { forwardedQuery, originOf } from '#lib/features/cari/search.ts';
import type { SessionListing } from '#lib/features/cari/types.ts';
import type { PageServerLoad } from './$types';

const FORWARDED = ['q', 'handover', 'min_tier', 'arrive_by', 'sort', 'deposit'];

export const load: PageServerLoad = async (event) => {
  const query = new URLSearchParams(forwardedQuery(event.url, FORWARDED));
  const origin = originOf(event.url);
  if (origin) {
    query.set('lat', String(origin.latitude));
    query.set('lng', String(origin.longitude));
  }
  return {
    sessions: await loadData<SessionListing[]>(event, `/public/jastip?${query.toString()}`),
    filters: Object.fromEntries(event.url.searchParams),
  };
};
