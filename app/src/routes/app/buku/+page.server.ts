import { loadData } from '#lib/server/load.ts';
import { periodFor } from '#lib/server/ledger.ts';
import { periodQuery } from '#lib/features/buku/period.ts';
import type { Statements } from '#lib/features/buku/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const { book } = await event.parent();
  if (!book.is_active) return { statements: null };
  const period = periodFor(event, book);
  return {
    statements: await loadData<Statements>(event, `/ledger/statements?${periodQuery(period)}`),
  };
};
