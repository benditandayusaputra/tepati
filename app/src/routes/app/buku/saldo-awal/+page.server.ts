import { loadData } from '#lib/server/load.ts';
import { activeBook } from '#lib/server/ledger.ts';
import type { Account } from '#lib/features/buku/types.ts';
import type { PageServerLoad } from './$types';

const OPENING_PREFIXES = ['11', '12', '13', '14', '15', '21'];

export const load: PageServerLoad = async (event) => {
  activeBook((await event.parent()).book);
  const accounts = await loadData<Account[]>(event, '/ledger/accounts');
  return {
    accounts: accounts.filter(
      (account) =>
        account.is_active && OPENING_PREFIXES.some((prefix) => account.code.startsWith(prefix)),
    ),
  };
};
