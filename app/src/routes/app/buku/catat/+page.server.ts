import { loadData } from '#lib/server/load.ts';
import { activeBook } from '#lib/server/ledger.ts';
import type { Account } from '#lib/features/buku/types.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  activeBook((await event.parent()).book);
  return {
    accounts: await loadData<Account[]>(event, '/ledger/accounts'),
    partnerships: await loadData<PartnershipSummary[]>(event, '/partnerships'),
  };
};
