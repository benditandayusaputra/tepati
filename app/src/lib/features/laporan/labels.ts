import type { Side } from '#lib/features/dasbor/types.ts';
import type { AgingBucket } from './types';

export const LABELS = {
  tablist: 'Jenis laporan',
  unavailable: 'Laporan belum bisa dimuat. Periksa koneksi lalu coba lagi.',
  retry: 'Coba lagi',
  loading: 'Memuat laporan',
  blockEmpty: 'Tidak ada baris untuk ditampilkan.',
  rangeNav: 'Rentang laporan',
  from: 'Dari',
  to: 'Sampai',
  show: 'Tampilkan',
  day: 'Tanggal',
  dayHint: 'Kosong berarti hari ini.',
  print: 'Cetak atau simpan PDF',
  groupBy: 'Kelompokkan per',
  total: 'Total',
  valueAdjustment: 'Penyesuaian nilai',
  product: 'Produk',
  dayGroup: 'Hari',
  dailyChartEmpty: 'Belum ada omzet harian untuk digambarkan.',
  shareChartEmpty: 'Belum ada omzet untuk dibagi.',
  returnChartEmpty: 'Tidak ada produk yang dikembalikan.',
  disputeChartEmpty: 'Tidak ada sanggahan untuk digambarkan.',
  partnerShareTitle: 'Bagi hasil per mitra',
  partnerShareEmpty: 'Belum ada omzet mitra untuk dibagi.',
  paymentTitle: 'Tagihan terbayar dan sisa',
  paymentEmpty: 'Belum ada Setoran untuk digambarkan.',
  bookTitle: 'Pembukuan',
  bookActive:
    'Laba rugi, posisi keuangan, dan catatan atas laporan keuangan disusun dari jurnal Buku.',
  bookOpen: 'Buka laporan keuangan',
  bookInactive: 'Pembukuan belum aktif. Aktifkan untuk melihat laba rugi dan posisi keuangan.',
  bookEnable: 'Aktifkan pembukuan',
  bookUnavailable: 'Status pembukuan belum bisa dimuat. Muat ulang halaman untuk mencoba lagi.',
} as const;

export const COLUMNS = {
  received: 'Masuk',
  sold: 'Terjual',
  returned: 'Dikembalikan',
  returnedPercent: '% dikembalikan',
  gross: 'Omzet',
  storeShare: 'Untung toko',
  date: 'Tanggal',
  count: 'Setoran',
  due: 'Tagihan',
  paid: 'Terbayar',
  unpaid: 'Sisa',
  overdue: 'Lewat tempo',
  compensation: 'Kompensasi',
} as const;

export interface SideLabels {
  partner: string;
  consignorShare: string;
  paidOn: string;
  salesBlock: string;
  settlementBlock: string;
}

export const SIDE_LABELS: Record<Side, SideLabels> = {
  STORE: {
    partner: 'Penitip',
    consignorShare: 'Harus setor',
    paidOn: 'Sudah dibayar',
    salesBlock: 'Penjualan per penitip',
    settlementBlock: 'Setoran per penitip',
  },
  CONSIGNOR: {
    partner: 'Toko',
    consignorShare: 'Hak penitip',
    paidOn: 'Sudah diterima',
    salesBlock: 'Penjualan per toko',
    settlementBlock: 'Setoran per toko',
  },
};

export const AGING_LABELS: Record<AgingBucket, string> = {
  NOT_DUE: 'Belum jatuh tempo',
  DAYS_1_7: 'Lewat 1 sampai 7 hari',
  DAYS_8_30: 'Lewat 8 sampai 30 hari',
  OVER_30: 'Lewat lebih dari 30 hari',
  DISPUTED: 'Disanggah',
};
