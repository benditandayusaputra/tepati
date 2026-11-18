import { loadData } from '#lib/server/load.ts';
import { activeBook } from '#lib/server/ledger.ts';
import { yearParam } from '#lib/features/buku/period.ts';
import type { Account } from '#lib/features/buku/types.ts';
import type { TaxYear } from '#lib/features/buku/types-laporan.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const book = activeBook((await event.parent()).book);
  const year = yearParam(event.url, book.today);
  const [tax, accounts] = await Promise.all([
    loadData<TaxYear>(event, `/ledger/tax?year=${year}`),
    loadData<Account[]>(event, '/ledger/accounts'),
  ]);
  return { tax, accounts };
};
