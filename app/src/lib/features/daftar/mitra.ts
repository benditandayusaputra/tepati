import { formatRupiah } from '#lib/domain/rupiah.ts';
import type { CellTone } from '#lib/domain/tabel.ts';
import { PARTNERSHIP_STATUS } from '#lib/features/titip/labels.ts';
import type { PartnershipSummary, Side } from '#lib/features/titip/types.ts';
import { searchField, statusField } from './fields';
import { businessEmpty } from './kosong';
import type { EmptyState, FilterField, LinkAction, ListView } from './types';

export const PARTNERSHIP_FILTERS = ['q', 'status'] as const;

const ENDED_UNRESOLVED = 'ENDED_UNRESOLVED';

function partnershipTones(partnership: PartnershipSummary): Record<string, CellTone> {
  const tones: Record<string, CellTone> = {};
  if (partnership.status === ENDED_UNRESOLVED) tones.status = 'bahaya';
  if (partnership.open_disputes > 0) tones.sanggahan = 'peringatan';
  return tones;
}

export const PARTNERSHIP_VIEW: ListView<PartnershipSummary> = {
  caption: 'Daftar Mitra',
  noun: 'mitra',
  thumbnailIcon: 'toko',
  columns: [
    { key: 'mitra', label: 'Mitra' },
    { key: 'status', label: 'Status' },
    { key: 'stok', label: 'Stok', isNumeric: true },
    { key: 'belum', label: 'Belum lunas', isNumeric: true },
    { key: 'kredit', label: 'Kredit', isNumeric: true },
    { key: 'sanggahan', label: 'Sanggahan aktif', isNumeric: true },
  ],
  rowOf: (partnership) => ({
    key: partnership.id,
    href: `/app/mitra/${partnership.id}`,
    imageFileID: partnership.partner_image_file_id,
    cells: {
      mitra: partnership.partner_name,
      status: PARTNERSHIP_STATUS[partnership.status] ?? partnership.status,
      stok: `${partnership.stock_units} unit`,
      belum: formatRupiah(partnership.unpaid_amount),
      kredit: formatRupiah(partnership.credit_balance),
      sanggahan: String(partnership.open_disputes),
    },
    sortValues: {
      stok: partnership.stock_units,
      belum: partnership.unpaid_amount,
      kredit: partnership.credit_balance,
      sanggahan: partnership.open_disputes,
    },
    tones: partnershipTones(partnership),
  }),
};

export const PARTNERSHIP_FIELDS: FilterField[] = [
  searchField('Cari nama mitra'),
  statusField(PARTNERSHIP_STATUS),
];

export const PARTNERSHIP_EMPTY = businessEmpty({
  penitip: {
    message: 'Belum ada mitra. Cari toko yang cocok lalu ajukan kerja sama.',
    illustration: 'IL-02',
    action: { label: 'Cari toko', href: '/cari/toko' },
  },
  toko: {
    message: 'Belum ada mitra. Penitip menemukan toko Anda lewat direktori.',
    illustration: 'IL-02',
    action: { label: 'Lengkapi profil toko', href: '/app/usaha' },
  },
});

export type RecordTab = 'stok' | 'titipan' | 'hitung' | 'setoran' | 'dokumen';

const DELIVER: LinkAction = { label: 'Antar barang', href: '/app/antar' };
const RECORD_DROP: LinkAction = { label: 'Catat titipan masuk', href: '/app/catat' };

function bySide(
  state: Omit<EmptyState, 'action'>,
  actions: Record<Side, LinkAction>,
): Record<Side, EmptyState> {
  return {
    CONSIGNOR: { ...state, action: actions.CONSIGNOR },
    STORE: { ...state, action: actions.STORE },
  };
}

function sameForBoth(action: LinkAction): Record<Side, LinkAction> {
  return { CONSIGNOR: action, STORE: action };
}

export const MITRA_TAB_EMPTY: Record<RecordTab, Record<Side, EmptyState>> = {
  stok: bySide(
    { message: 'Belum ada stok titipan di mitra ini.', icon: 'kotak' },
    { CONSIGNOR: DELIVER, STORE: RECORD_DROP },
  ),
  titipan: bySide(
    { message: 'Belum ada titipan.', icon: 'kotak' },
    { CONSIGNOR: DELIVER, STORE: RECORD_DROP },
  ),
  hitung: bySide(
    { message: 'Belum ada Hitung Sisa.', icon: 'hitung-sisa' },
    {
      CONSIGNOR: { label: 'Lihat stok', href: '?tab=stok' },
      STORE: { label: 'Catat Hitung Sisa', href: '/app/catat' },
    },
  ),
  setoran: bySide(
    { message: 'Belum ada Setoran.', icon: 'dompet' },
    sameForBoth({ label: 'Lihat Hitung Sisa', href: '?tab=hitung' }),
  ),
  dokumen: bySide(
    { message: 'Belum ada dokumen.', icon: 'perjanjian' },
    sameForBoth({ label: 'Lihat kesepakatan', href: '?tab=kesepakatan' }),
  ),
};

export const MITRA_FULL_LIST: Record<'titipan' | 'hitung' | 'setoran', LinkAction> = {
  titipan: { label: 'Buka daftar Titipan lengkap', href: '/app/titipan' },
  hitung: { label: 'Buka daftar Hitung Sisa lengkap', href: '/app/hitung' },
  setoran: { label: 'Buka daftar Setoran lengkap', href: '/app/setoran' },
};
