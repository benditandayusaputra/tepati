import type { DisputeSide } from './types';

export const DISPUTE_STATUS: Record<string, string> = {
  OPEN: 'Menunggu tanggapan tertanggap',
  COUNTERED: 'Menunggu tanggapan penyanggah',
  ESCALATED: 'Butuh penyelesaian',
  RESOLVED_ACCEPTED: 'Selesai, disepakati',
  RESOLVED_DEEMED: 'Selesai, berlaku karena diam',
  RESOLVED_SUPERSEDED: 'Selesai, digantikan Hitung Sisa baru',
  RESOLVED_JOINT_COUNT: 'Selesai lewat Hitung Bersama',
  CLOSED_UNRESOLVED: 'Ditutup tanpa kesepakatan',
  WITHDRAWN: 'Ditarik',
};

export const ROUND_ACTIONS: Record<string, string> = {
  PROPOSE: 'Mengajukan usulan',
  ACCEPT: 'Menerima usulan',
  MAINTAIN: 'Mempertahankan catatan',
  WITHDRAW: 'Menarik sanggahan',
  SILENCE: 'Tenggat 72 jam lewat',
  ESCALATION_EXPIRED: 'Tenggat 14 hari lewat',
  SUPERSEDE: 'Digantikan Hitung Sisa baru',
  JOINT_COUNT: 'Hitung Bersama selesai',
};

export const SUBJECT_LABELS: Record<string, string> = {
  DROP: 'Titipan Masuk',
  COUNT: 'Hitung Sisa',
  SETTLEMENT: 'Setoran',
  PAYMENT: 'Pembayaran',
};

export const DISPUTE_REASONS: Record<string, string> = {
  QTY_MISMATCH: 'Jumlah tidak sesuai',
  DAMAGED_ON_ARRIVAL: 'Rusak saat tiba',
  NOT_DELIVERED: 'Barang tidak diantar',
  WRONG_PRODUCT: 'Produk salah',
  EXPIRY_WRONG: 'Tanggal kedaluwarsa salah',
  RETURNED_QTY_WRONG: 'Jumlah dikembalikan tidak sesuai',
  RETURN_REASON_WRONG: 'Alasan pengembalian tidak sesuai',
  REMAINING_QTY_WRONG: 'Sisa tidak sesuai',
  TERMS_WRONG: 'Harga atau syarat tidak sesuai Kesepakatan',
  AMOUNT_TOO_HIGH: 'Nilai Setoran terlalu besar',
  OTHER: 'Lainnya',
};

export const COUNT_PROPOSAL_MEASURES: Record<string, string> = {
  RETURNED_QTY_WRONG: 'Jumlah dikembalikan yang benar',
  RETURN_REASON_WRONG: 'Jumlah yang seharusnya dibayar',
  REMAINING_QTY_WRONG: 'Sisa fisik yang benar',
};

export const CONSIGNOR_SETTLEMENT_REASONS: Record<string, string> = {
  TERMS_WRONG: 'Harga atau syarat tidak sesuai Kesepakatan',
  OTHER: 'Lainnya',
};

export function sideName(side: DisputeSide | '', store: string, consignor: string): string {
  if (side === '') return 'Sistem';
  return side === 'STORE' ? store : consignor;
}

export const DROP_PROPOSAL_MEASURES: Record<string, string> = {
  QTY_MISMATCH: 'Jumlah diterima yang benar',
  NOT_DELIVERED: 'Jumlah diterima yang benar',
  DAMAGED_ON_ARRIVAL: 'Jumlah diterima yang benar',
};
