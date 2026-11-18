import { formatRupiah } from '#lib/domain/rupiah.ts';
import { percentLabel } from '#lib/domain/consignment.ts';
import type { JastipSession } from './types';

export const ORDER_STATUS: Record<string, string> = {
  AGREED: 'Menunggu pembayaran awal',
  ACTIVE: 'Siap dibelanjakan',
  BILLED: 'Tagihan Akhir terbit',
  FULFILLING: 'Pelunasan dan pengiriman',
  COMPLETED: 'Selesai',
  EXPIRED: 'Kedaluwarsa',
  CANCELLED: 'Dibatalkan',
  DEFAULTED: 'Wanprestasi pemesan',
};

export const LINE_STATUS: Record<string, string> = {
  PENDING: 'Belum dibeli',
  AWAITING_APPROVAL: 'Menunggu persetujuan',
  BOUGHT: 'Terbeli',
  UNAVAILABLE: 'Tidak tersedia',
  DECLINED_BY_BUYER: 'Ditolak pemesan',
  CANCELLED: 'Dibatalkan',
};

export const SESSION_STATUS: Record<string, string> = {
  DRAFT: 'Draf',
  OPEN: 'Menerima pesanan',
  CLOSED: 'Ditutup',
  SHOPPING: 'Sedang belanja',
  DELIVERING: 'Dalam pengiriman',
  COMPLETED: 'Selesai',
  CANCELLED: 'Dibatalkan',
};

export const SCHEMES: Record<string, string> = {
  DEPOSIT: 'DP',
  FULL_UPFRONT: 'Lunas di muka',
  PAY_ON_HANDOVER: 'Bayar saat terima',
};

export const HANDOVERS: Record<string, string> = {
  EXPEDITION: 'Ekspedisi',
  LOCAL_COURIER: 'Kurir dalam kota',
  MEETUP: 'Ketemuan',
};

export const PAYMENT_METHODS: Record<string, string> = {
  BANK_TRANSFER: 'Transfer bank',
  QRIS: 'QRIS',
  CASH: 'Tunai',
};

export const PAYMENT_STATUS: Record<string, string> = {
  PENDING_CONFIRMATION: 'Menunggu konfirmasi',
  CONFIRMED: 'Dikonfirmasi',
  REJECTED: 'Ditolak',
};

export function feeLabel(session: JastipSession): string {
  if (session.fee_model === 'PERCENT') return `${percentLabel(session.fee_bps)} dari harga barang`;
  return session.fee_model === 'PER_UNIT' ? 'per unit terbeli' : 'termasuk harga pas';
}

export function trustLabel(limit: number, held: number): string {
  return `Batas dana titipan ${formatRupiah(limit)}. Sedang dipakai ${formatRupiah(held)}.`;
}

export const CANCEL_BY: Record<string, string> = {
  BUYER: 'Dibatalkan pemesan',
  JASTIPER: 'Dibatalkan jastiper',
  LATE: 'Dibatalkan karena terlambat',
};

export const ORDER_GROUP_LABEL = { berjalan: 'Berjalan', selesai: 'Selesai', batal: 'Batal' };

export const SESSION_GROUP_LABEL = { berjalan: 'Berjalan', draf: 'Draf', riwayat: 'Riwayat' };

export const RATING_WORDS: Record<number, string> = {
  1: 'Buruk',
  2: 'Kurang',
  3: 'Cukup',
  4: 'Baik',
  5: 'Sangat baik',
};

export const SEARCH_SORTS: Record<string, string> = {
  deadline: 'Batas pesan terdekat',
  arrival: 'Tiba tercepat',
  tier: 'Tingkat tertinggi',
  distance: 'Jarak terdekat',
};

export const TIER_FILTERS: Record<string, string> = {
  '': 'Semua tingkat',
  '2': 'Tingkat 2 ke atas',
  '3': 'Tingkat 3',
};

export const HANDOVER_FILTERS: Record<string, string> = { '': 'Semua cara', ...HANDOVERS };

export const PAYMENT_KIND: Record<string, string> = {
  PAYMENT: 'Pembayaran',
  REFUND: 'Pengembalian',
};

export const PLACE_UNKNOWN = 'Tempat belum diisi';

export const RATING_SCALE = 5;
const TENTHS = 10;

export function ratingValue(averageTenths: number): string {
  return (averageTenths / TENTHS).toLocaleString('id-ID', {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1,
  });
}
