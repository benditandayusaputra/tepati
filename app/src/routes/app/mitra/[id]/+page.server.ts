import { loadData, loadOptional } from '#lib/server/load.ts';
import type { CountSummary, DropSummary, SettlementSummary } from '#lib/features/titip/records.ts';
import type { Batch, PartnershipDetail } from '#lib/features/titip/types.ts';
import type { PageServerLoad } from './$types';

const TABS = [
  'ringkasan',
  'dokumen',
  'kesepakatan',
  'stok',
  'titipan',
  'hitung',
  'setoran',
] as const;
export type PartnerTab = (typeof TABS)[number];

export const load: PageServerLoad = async (event) => {
  const id = encodeURIComponent(event.params.id);
  const requested = event.url.searchParams.get('tab') ?? 'ringkasan';
  const tab: PartnerTab = (TABS as readonly string[]).includes(requested)
    ? (requested as PartnerTab)
    : 'ringkasan';
  const partnership = await loadData<PartnershipDetail>(event, `/partnerships/${id}`);
  const [stock, drops, counts, settlements] = await Promise.all([
    tab === 'stok' || tab === 'ringkasan'
      ? loadOptional<Batch[]>(event, `/stock/partnerships/${id}`, [])
      : [],
    tab === 'titipan' ? loadOptional<DropSummary[]>(event, `/drops?mitra=${id}`, []) : [],
    tab === 'hitung' ? loadOptional<CountSummary[]>(event, `/counts?mitra=${id}`, []) : [],
    tab === 'setoran'
      ? loadOptional<SettlementSummary[]>(event, `/settlements?mitra=${id}`, [])
      : [],
  ]);
  return { partnership, tab, stock, drops, counts, settlements };
};
