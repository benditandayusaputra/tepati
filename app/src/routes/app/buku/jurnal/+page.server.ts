import { loadData } from '#lib/server/load.ts';
import { activeBook, periodFor } from '#lib/server/ledger.ts';
import { periodQuery } from '#lib/features/buku/period.ts';
import type { JournalEntry } from '#lib/features/buku/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const book = activeBook((await event.parent()).book);
  const period = periodFor(event, book);
  return {
    period,
    entries: await loadData<JournalEntry[]>(event, `/ledger/entries?${periodQuery(period)}`),
  };
};
