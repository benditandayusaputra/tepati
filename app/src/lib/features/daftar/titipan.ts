import type { CellTone } from '#lib/domain/tabel.ts';
import { formatDateTimeInZone } from '#lib/domain/zones.ts';
import type { Role } from '#lib/features/navigasi/roles.ts';
import { DROP_STATUS } from '#lib/features/titip/labels.ts';
import type { DropSummary } from '#lib/features/titip/records.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { toneOn } from '#lib/ui/cell-tone.ts';
import { DATE_FIELDS, partnerField, searchField, statusField } from './fields';
import { businessEmpty } from './kosong';
import type { FilterField, LinkAction, ListView } from './types';

export const DROP_FILTERS = ['q', 'mitra', 'status', 'dari', 'sampai', 'cursor'] as const;

const DROP_TONES: Record<string, CellTone> = {
  DISPUTED: 'bahaya',
  FAILED: 'bahaya',
  RECORDED: 'peringatan',
  IN_TRANSIT: 'peringatan',
  ARRIVED: 'peringatan',
  CONFIRMED: 'aman',
  RESOLVED: 'aman',
};

export const DROP_VIEW: ListView<DropSummary> = {
  caption: 'Daftar Titipan',
  noun: 'titipan',
  columns: [
    { key: 'nomor', label: 'Nomor' },
    { key: 'mitra', label: 'Mitra' },
    { key: 'tanggal', label: 'Tanggal' },
    { key: 'jumlah', label: 'Jumlah', isNumeric: true },
    { key: 'status', label: 'Status' },
  ],
  rowOf: (drop) => ({
    key: drop.id,
    href: `/app/titipan/${drop.id}`,
    cells: {
      nomor: drop.number,
      mitra: drop.partner_name,
      tanggal: formatDateTimeInZone(drop.occurred_at, drop.store_timezone),
      jumlah: `${drop.qty_declared} unit`,
      status: DROP_STATUS[drop.status] ?? drop.status,
    },
    tones: toneOn('status', DROP_TONES[drop.status]),
  }),
};

export function dropFields(partnerships: PartnershipSummary[]): FilterField[] {
  return [
    searchField('Cari nomor atau mitra'),
    partnerField(partnerships),
    statusField(DROP_STATUS),
    ...DATE_FIELDS,
  ];
}

const DELIVER: LinkAction = { label: 'Antar barang', href: '/app/antar' };
const RECORD_DROP: LinkAction = { label: 'Catat titipan masuk', href: '/app/catat' };

export const DROP_ACTIONS: Partial<Record<Role, LinkAction>> = {
  penitip: DELIVER,
  toko: RECORD_DROP,
};

export const DROP_EMPTY = businessEmpty({
  penitip: { message: 'Belum ada titipan.', illustration: 'IL-04', action: DELIVER },
  toko: { message: 'Belum ada titipan.', illustration: 'IL-04', action: RECORD_DROP },
});
