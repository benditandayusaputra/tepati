import { formatDate } from '#lib/domain/dates.ts';
import type { CellTone } from '#lib/domain/tabel.ts';
import { STATUS_LABELS, type DocumentSummary } from '#lib/features/dokumen/types.ts';
import { toneOn } from '#lib/ui/cell-tone.ts';
import { searchField, statusField } from './fields';
import type { FilterField, ListView, RoleEmpty } from './types';

export const DOCUMENT_FILTERS = ['q', 'status', 'cursor'] as const;

const DOCUMENT_TONES: Record<string, CellTone> = { OFFERED: 'peringatan', EFFECTIVE: 'aman' };
const PERSON = 'Perorangan';

export const DOCUMENT_VIEW: ListView<DocumentSummary> = {
  caption: 'Daftar Dokumen',
  noun: 'dokumen',
  columns: [
    { key: 'nomor', label: 'Nomor' },
    { key: 'jenis', label: 'Jenis' },
    { key: 'pihak', label: 'Pihak lain' },
    { key: 'status', label: 'Status' },
    { key: 'dibuat', label: 'Dibuat' },
  ],
  rowOf: (document) => ({
    key: document.id,
    href: `/app/dokumen/${document.id}`,
    cells: {
      nomor: document.number,
      jenis: document.kind_label,
      pihak: document.other_name || PERSON,
      status: STATUS_LABELS[document.status] ?? document.status,
      dibuat: formatDate(document.created_at),
    },
    tones: toneOn('status', DOCUMENT_TONES[document.status]),
  }),
};

export const DOCUMENT_FIELDS: FilterField[] = [
  searchField('Cari nomor atau pihak'),
  statusField(STATUS_LABELS),
];

const NO_DOCUMENT = 'Belum ada dokumen.';

export const DOCUMENT_EMPTY: RoleEmpty = {
  penitip: {
    message: NO_DOCUMENT,
    illustration: 'IL-02',
    action: { label: 'Cari toko', href: '/cari/toko' },
  },
  toko: {
    message: NO_DOCUMENT,
    illustration: 'IL-02',
    action: { label: 'Lihat ajuan', href: '/app/ajuan' },
  },
  jastiper: {
    message: NO_DOCUMENT,
    illustration: 'IL-02',
    action: { label: 'Buka sesi', href: '/app/jastip/sesi/baru' },
  },
  pemesan: {
    message: NO_DOCUMENT,
    illustration: 'IL-02',
    action: { label: 'Cari jastip', href: '/cari/jastip' },
  },
};
