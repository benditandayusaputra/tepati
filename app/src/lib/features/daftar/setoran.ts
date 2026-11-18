import { formatLocalDate } from '#lib/domain/dates.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import type { CellTone } from '#lib/domain/tabel.ts';
import { formatDateTimeInZone } from '#lib/domain/zones.ts';
import { SETTLEMENT_STATUS } from '#lib/features/titip/labels.ts';
import type { SettlementSummary } from '#lib/features/titip/records.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { toneOn } from '#lib/ui/cell-tone.ts';
import { choiceField, DATE_FIELDS, partnerField, searchField, statusField } from './fields';
import { businessEmpty } from './kosong';
import { SETTLEMENT_AGE } from './labels';
import type { FilterField, ListView } from './types';

export const SETTLEMENT_FILTERS = [
  'q',
  'mitra',
  'status',
  'umur',
  'dari',
  'sampai',
  'cursor',
] as const;

const UNPAID_STATUSES = new Set(['ISSUED', 'PARTIALLY_PAID']);
const STATUS_TONES: Record<string, CellTone> = { DISPUTED: 'peringatan', PAID: 'aman' };

export function isUnpaidOverdue(settlement: SettlementSummary): boolean {
  return settlement.is_overdue && UNPAID_STATUSES.has(settlement.status);
}

export function settlementStatusText(settlement: SettlementSummary): string {
  const overdue = isUnpaidOverdue(settlement) ? ', lewat tempo' : '';
  return `${SETTLEMENT_STATUS[settlement.status]}${overdue}`;
}

function settlementTone(settlement: SettlementSummary): CellTone | undefined {
  return isUnpaidOverdue(settlement) ? 'bahaya' : STATUS_TONES[settlement.status];
}

export const SETTLEMENT_VIEW: ListView<SettlementSummary> = {
  caption: 'Daftar Setoran',
  noun: 'Setoran',
  columns: [
    { key: 'nomor', label: 'Nomor' },
    { key: 'mitra', label: 'Mitra' },
    { key: 'jumlah', label: 'Jumlah', isNumeric: true },
    { key: 'sisa', label: 'Sisa', isNumeric: true },
    { key: 'status', label: 'Status' },
    { key: 'tempo', label: 'Jatuh tempo' },
    { key: 'terbit', label: 'Terbit' },
  ],
  rowOf: (settlement) => ({
    key: settlement.id,
    href: `/app/setoran/${settlement.id}`,
    cells: {
      nomor: settlement.number,
      mitra: settlement.partner_name,
      jumlah: formatRupiah(settlement.amount_due),
      sisa: formatRupiah(settlement.remaining),
      status: settlementStatusText(settlement),
      tempo: formatLocalDate(settlement.due_date),
      terbit: formatDateTimeInZone(settlement.issued_at, settlement.store_timezone),
    },
    tones: toneOn('status', settlementTone(settlement)),
  }),
};

export function settlementFields(partnerships: PartnershipSummary[]): FilterField[] {
  return [
    searchField('Cari nomor atau mitra'),
    partnerField(partnerships),
    statusField(SETTLEMENT_STATUS),
    choiceField({ name: 'umur', label: 'Umur', placeholder: 'Semua umur', labels: SETTLEMENT_AGE }),
    ...DATE_FIELDS,
  ];
}

export const SETTLEMENT_EMPTY = businessEmpty({
  penitip: {
    message: 'Belum ada Setoran.',
    illustration: 'IL-07',
    action: { label: 'Lihat Hitung Sisa', href: '/app/hitung' },
  },
  toko: {
    message: 'Belum ada Setoran.',
    illustration: 'IL-07',
    action: { label: 'Catat Hitung Sisa', href: '/app/catat' },
  },
});
