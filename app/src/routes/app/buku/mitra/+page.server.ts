import { loadData } from '#lib/server/load.ts';
import { activeBook, periodFor } from '#lib/server/ledger.ts';
import { periodQuery } from '#lib/features/buku/period.ts';
import type { PartnerReport, Statements } from '#lib/features/buku/types.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const book = activeBook((await event.parent()).book);
  const period = periodFor(event, book);
  const query = periodQuery(period);
  const [report, statements] = await Promise.all([
    loadData<PartnerReport>(event, `/ledger/partners?${query}`),
    loadData<Statements>(event, `/ledger/statements?${query}`),
  ]);
  return { period, report, statements };
};
