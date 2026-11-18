import { loadData } from '#lib/server/load.ts';
import { activeBook, periodFor } from '#lib/server/ledger.ts';
import { pageParam, periodQuery } from '#lib/features/buku/period.ts';
import type { EntriesPage } from '#lib/features/buku/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const book = activeBook((await event.parent()).book);
  const period = periodFor(event, book);
  const query = event.url.searchParams.get('q') ?? '';
  const page = pageParam(event.url);
  const path = `/ledger/entries?${periodQuery(period)}&q=${encodeURIComponent(query)}&page=${page}`;
  return { period, query, entries: await loadData<EntriesPage>(event, path) };
};
