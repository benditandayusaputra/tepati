import type { CellTone } from '#lib/domain/tabel.ts';
import { formatDateTimeInZone } from '#lib/domain/zones.ts';
import { DISPUTE_STATUS, SUBJECT_LABELS } from '#lib/features/sanggahan/labels.ts';
import type { DisputeSummary } from '#lib/features/sanggahan/types.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { toneOn } from '#lib/ui/cell-tone.ts';
import { DATE_FIELDS, partnerField, searchField, statusField } from './fields';
import { businessEmpty } from './kosong';
import { DISPUTE_GROUP } from './labels';
import type { EmptyState, FilterField, ListView } from './types';

export const DISPUTE_FILTERS = ['q', 'mitra', 'status', 'dari', 'sampai', 'cursor'] as const;

const ESCALATED = 'ESCALATED';

function isMyTurn(dispute: DisputeSummary): boolean {
  return dispute.turn_side === dispute.my_side;
}

function disputeStatusText(dispute: DisputeSummary): string {
  const turn = isMyTurn(dispute) ? ', giliran Anda' : '';
  return `${DISPUTE_STATUS[dispute.status] ?? dispute.status}${turn}`;
}

function disputeTone(dispute: DisputeSummary): CellTone | undefined {
  if (dispute.status === ESCALATED) return 'bahaya';
  return isMyTurn(dispute) ? 'peringatan' : undefined;
}

export const DISPUTE_VIEW: ListView<DisputeSummary> = {
  caption: 'Daftar Sanggahan',
  noun: 'sanggahan',
  columns: [
    { key: 'nomor', label: 'Nomor' },
    { key: 'catatan', label: 'Catatan' },
    { key: 'mitra', label: 'Mitra' },
    { key: 'status', label: 'Status' },
    { key: 'dibuka', label: 'Dibuka' },
  ],
  rowOf: (dispute) => ({
    key: dispute.id,
    href: `/app/sanggahan/${dispute.id}`,
    cells: {
      nomor: dispute.number,
      catatan: `${SUBJECT_LABELS[dispute.subject_type] ?? dispute.subject_type} ${dispute.subject_number}`,
      mitra: dispute.partner_name,
      status: disputeStatusText(dispute),
      dibuka: formatDateTimeInZone(dispute.created_at, dispute.store_timezone),
    },
    tones: toneOn('status', disputeTone(dispute)),
  }),
};

export function disputeFields(partnerships: PartnershipSummary[]): FilterField[] {
  return [
    searchField('Cari nomor sanggahan, nomor catatan, atau mitra'),
    partnerField(partnerships),
    statusField(DISPUTE_GROUP),
    ...DATE_FIELDS,
  ];
}

const NO_DISPUTE: EmptyState = {
  message: 'Belum ada sanggahan.',
  icon: 'masalah-sisa',
  action: { label: 'Lihat Setoran', href: '/app/setoran' },
};

export const DISPUTE_EMPTY = businessEmpty({ penitip: NO_DISPUTE, toko: NO_DISPUTE });
