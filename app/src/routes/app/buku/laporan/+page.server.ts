import { loadData } from '#lib/server/load.ts';
import { activeBook, periodFor } from '#lib/server/ledger.ts';
import { periodQuery } from '#lib/features/buku/period.ts';
import type { Statements } from '#lib/features/buku/types.ts';
import type { CashFlow, Notes } from '#lib/features/buku/types-laporan.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const book = activeBook((await event.parent()).book);
  const period = periodFor(event, book);
  const query = periodQuery(period);
  const [statements, cashFlow, notes] = await Promise.all([
    loadData<Statements>(event, `/ledger/statements?${query}`),
    loadData<CashFlow>(event, `/ledger/cash-flow?${query}`),
    loadData<Notes>(event, `/ledger/notes?${query}`),
  ]);
  return { period, statements, cashFlow, notes };
};
