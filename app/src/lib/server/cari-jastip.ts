import type { RequestEvent } from '@sveltejs/kit';
import { forwardedQuery, originOf } from '#lib/features/cari/search.ts';
import type { SessionListing } from '#lib/features/cari/types.ts';
import { loadData } from './load';

const FORWARDED = ['q', 'handover', 'min_tier', 'arrive_by', 'sort', 'deposit'];

export async function loadJastipSearch(event: RequestEvent) {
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
}
