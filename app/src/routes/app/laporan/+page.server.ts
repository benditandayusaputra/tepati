import type { RequestEvent } from '@sveltejs/kit';
import type { Book } from '#lib/features/buku/types.ts';
import { apiRangeQuery, dayQuery, rangeChoiceOf } from '#lib/features/laporan/range.ts';
import { TABS_BY_ROLE, tabOf } from '#lib/features/laporan/tabs.ts';
import type {
  DisputeReport,
  JastipReport,
  ReportLoads,
  SalesReport,
  SettlementReport,
  SpendingReport,
} from '#lib/features/laporan/types.ts';
import type { Role } from '#lib/features/navigasi/roles.ts';
import { loadOptional, loadResult } from '#lib/server/load.ts';
import type { PageServerLoad } from './$types';

type Loader = (event: RequestEvent, range: string) => ReportLoads;

const book = (event: RequestEvent) => loadOptional<Book | null>(event, '/ledger/book', null);

const business: Loader = (event, range) => ({
  penjualan: loadResult<SalesReport>(event, `/reports/sales?${range}`),
  setoran: loadResult<SettlementReport>(event, `/reports/settlements?${range}`),
  sanggahan: loadResult<DisputeReport>(event, `/reports/disputes?${range}`),
  pembukuan: book(event),
});

const LOADERS: Record<Role, Loader> = {
  penitip: business,
  toko: (event, range) => ({
    ...business(event, range),
    harian: loadResult<SalesReport>(event, `/reports/sales?${dayQuery(event.url)}`),
  }),
  jastiper: (event, range) => ({
    jastip: loadResult<JastipReport>(event, `/jastip/report?${range}`),
    pembukuan: book(event),
  }),
  pemesan: (event, range) => ({
    pengeluaran: loadResult<SpendingReport>(event, `/jastip/buyer-report?${range}`),
  }),
};

export const load: PageServerLoad = async (event) => {
  const { role } = await event.parent();
  const range = apiRangeQuery(rangeChoiceOf(event.url));
  return {
    tab: tabOf(event.url, role),
    tabs: TABS_BY_ROLE[role],
    ...LOADERS[role](event, range),
  };
};
