import { DUE_SOON_DAYS } from '#lib/features/dasbor/kpi.ts';

export const LIST_LABELS = {
  search: 'Cari',
  others: 'Saringan lain',
  apply: 'Terapkan saringan',
  applyInline: 'Terapkan',
  clear: 'Hapus saringan',
  showAll: 'Tampilkan semua',
  noMatch: 'Tidak ada yang cocok dengan saringan ini.',
  retry: 'Coba lagi',
  loading: 'Memuat daftar',
  first: 'Halaman pertama',
  next: 'Halaman berikutnya',
  from: 'Dari',
  to: 'Sampai',
  zoneHint: 'Tanggal menurut zona waktu toko.',
  partner: 'Mitra',
  partnerAll: 'Semua mitra',
  status: 'Status',
  statusAll: 'Semua status',
} as const;

export const SETTLEMENT_AGE: Record<string, string> = {
  OVERDUE: 'Lewat tempo',
  DUE_SOON: `Jatuh tempo dalam ${DUE_SOON_DAYS} hari`,
};

export const DISPUTE_GROUP: Record<string, string> = {
  ACTIVE: 'Masih berjalan',
  CLOSED: 'Selesai',
};

export const PROPOSAL_DIRECTION: Record<string, string> = {
  masuk: 'Ajuan masuk',
  keluar: 'Ajuan keluar',
};

export const PRODUCT_STATE: Record<string, string> = {
  aktif: 'Aktif',
  cari: 'Mencari toko',
  arsip: 'Diarsipkan',
};

export const MOVEMENT_TYPE: Record<string, string> = {
  RECEIVE: 'Masuk',
  SALE: 'Terjual',
  RETURN: 'Dikembalikan',
  DISPOSAL: 'Dimusnahkan',
  ADJUSTMENT: 'Penyesuaian',
};

export const STOCK_STATUS: Record<string, string> = {
  SAFE: 'Aman',
  NEAR_EXPIRY: 'Mendekati kedaluwarsa',
  EXPIRED: 'Kedaluwarsa',
};
