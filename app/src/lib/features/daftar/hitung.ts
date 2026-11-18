import type { CellTone } from '#lib/domain/tabel.ts';
import { formatDateTimeInZone } from '#lib/domain/zones.ts';
import type { Role } from '#lib/features/navigasi/roles.ts';
import { COUNT_STATUS } from '#lib/features/titip/labels.ts';
import type { CountSummary } from '#lib/features/titip/records.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { toneOn } from '#lib/ui/cell-tone.ts';
import { DATE_FIELDS, partnerField, searchField, statusField } from './fields';
import { businessEmpty } from './kosong';
import type { FilterField, LinkAction, ListView } from './types';

export const COUNT_FILTERS = ['q', 'mitra', 'status', 'dari', 'sampai', 'cursor'] as const;

const COUNT_TONES: Record<string, CellTone> = {
  RECORDED: 'peringatan',
  DISPUTED: 'bahaya',
  CONFIRMED: 'aman',
  RESOLVED: 'aman',
};

export const COUNT_VIEW: ListView<CountSummary> = {
  caption: 'Daftar Hitung Sisa',
  noun: 'Hitung Sisa',
  columns: [
    { key: 'nomor', label: 'Nomor' },
    { key: 'mitra', label: 'Mitra' },
    { key: 'tanggal', label: 'Tanggal' },
    { key: 'terjual', label: 'Terjual', isNumeric: true },
    { key: 'status', label: 'Status' },
  ],
  rowOf: (count) => ({
    key: count.id,
    href: `/app/hitung/${count.id}`,
    cells: {
      nomor: count.number,
      mitra: count.partner_name,
      tanggal: formatDateTimeInZone(count.occurred_at, count.store_timezone),
      terjual: `${count.sold_qty} unit`,
      status: COUNT_STATUS[count.status] ?? count.status,
    },
    tones: toneOn('status', COUNT_TONES[count.status]),
  }),
};

export function countFields(partnerships: PartnershipSummary[]): FilterField[] {
  return [
    searchField('Cari nomor atau mitra'),
    partnerField(partnerships),
    statusField(COUNT_STATUS),
    ...DATE_FIELDS,
  ];
}

const RECORD_COUNT: LinkAction = { label: 'Catat Hitung Sisa', href: '/app/catat' };

export const COUNT_ACTIONS: Partial<Record<Role, LinkAction>> = { toko: RECORD_COUNT };

export const COUNT_EMPTY = businessEmpty({
  penitip: {
    message: 'Belum ada Hitung Sisa.',
    illustration: 'IL-06',
    action: { label: 'Buka daftar mitra', href: '/app/mitra' },
  },
  toko: { message: 'Belum ada Hitung Sisa.', illustration: 'IL-06', action: RECORD_COUNT },
});
