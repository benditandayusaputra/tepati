import { loadData } from '#lib/server/load.ts';
import { activeBook } from '#lib/server/ledger.ts';
import { dateParam } from '#lib/features/buku/period.ts';
import type { Aging } from '#lib/features/buku/types-laporan.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  const book = activeBook((await event.parent()).book);
  const asOf = dateParam(event.url, 'per', book.today);
  return {
    aging: await loadData<Aging>(event, `/ledger/aging?as_of=${encodeURIComponent(asOf)}`),
  };
};
