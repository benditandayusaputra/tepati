import { loadData } from '#lib/server/load.ts';
import { activeBook } from '#lib/server/ledger.ts';
import { monthParam } from '#lib/features/buku/period.ts';
import type { Periods } from '#lib/features/buku/types-laporan.ts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
  activeBook((await event.parent()).book);
  const month = monthParam(event.url, 'bulan');
  return { periods: await loadData<Periods>(event, `/ledger/periods?month=${month}`) };
};
