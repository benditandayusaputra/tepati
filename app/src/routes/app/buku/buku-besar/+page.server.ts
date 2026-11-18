import { loadData } from '#lib/server/load.ts';
import { activeBook, periodFor } from '#lib/server/ledger.ts';
import { periodQuery } from '#lib/features/buku/period.ts';
import type { Account } from '#lib/features/buku/types.ts';
import type { AccountLedger } from '#lib/features/buku/types-laporan.ts';
import type { PageServerLoad } from './$types';

const DEFAULT_ACCOUNT = '1101';

export const load: PageServerLoad = async (event) => {
  const book = activeBook((await event.parent()).book);
  const period = periodFor(event, book);
  const account = event.url.searchParams.get('akun') ?? DEFAULT_ACCOUNT;
  const query = `${periodQuery(period)}&account=${encodeURIComponent(account)}`;
  const [accounts, ledger] = await Promise.all([
    loadData<Account[]>(event, '/ledger/accounts'),
    loadData<AccountLedger>(event, `/ledger/account-ledger?${query}`),
  ]);
  return {
    period,
    account,
    accounts: accounts.filter((item) => item.is_active || item.balance !== 0),
    ledger,
  };
};
