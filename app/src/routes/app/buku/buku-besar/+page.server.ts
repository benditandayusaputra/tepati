import { loadData } from '#lib/server/load.ts';
import { activeBook, periodFor } from '#lib/server/ledger.ts';
import { periodQuery } from '#lib/features/buku/period.ts';
import type { Account } from '#lib/features/buku/types.ts';
import type { PageServerLoad } from './$types';

interface LedgerRow {
  entry_id: string;
  number: string;
  date: string;
  description: string;
  debit: number;
  credit: number;
  balance: number;
}

const DEFAULT_ACCOUNT = '1101';

export const load: PageServerLoad = async (event) => {
  const book = activeBook((await event.parent()).book);
  const period = periodFor(event, book);
  const account = event.url.searchParams.get('akun') ?? DEFAULT_ACCOUNT;
  const query = `${periodQuery(period)}&account=${encodeURIComponent(account)}`;
  return {
    period,
    account,
    accounts: await loadData<Account[]>(event, '/ledger/accounts'),
    ledger: await loadData<{ opening: number; rows: LedgerRow[] }>(
      event,
      `/ledger/account-ledger?${query}`,
    ),
  };
};
