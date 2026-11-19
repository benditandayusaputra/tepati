import { minutesToClock } from '#lib/domain/zones.ts';
import type { StampColor } from '#lib/ui/types.ts';

export const SCHEDULE_LABELS: Record<string, string> = {
  ON_COUNT: 'Setiap Hitung Sisa',
  DAILY: 'Harian',
  WEEKLY: 'Mingguan',
  MONTHLY: 'Bulanan',
};

export function scheduleLabel(schedule: string, cutoffMinute: number | null): string {
  const label = SCHEDULE_LABELS[schedule] ?? schedule;
  if (schedule !== 'DAILY' || cutoffMinute === null) return label;
  return `${label}, tutup buku pukul ${minutesToClock(cutoffMinute)}`;
}

export const RHYTHM_LABELS: Record<string, string> = {
  DAILY: 'Setiap hari',
  EACH_VISIT: 'Setiap kunjungan',
  WEEKLY: 'Setiap minggu',
};

export const MODEL_LABELS: Record<string, string> = {
  FIXED_DEPOSIT: 'Harga Setor',
  COMMISSION: 'Komisi',
};

export const PROPOSAL_STATUS: Record<string, string> = {
  OPEN: 'Terbuka',
  ACCEPTED: 'Diterima',
  DECLINED: 'Ditolak',
  WITHDRAWN: 'Ditarik',
  EXPIRED: 'Kedaluwarsa',
};

export const PARTNERSHIP_STATUS: Record<string, string> = {
  ACTIVE: 'Aktif',
  ENDING: 'Sedang diakhiri',
  ENDED: 'Berakhir',
  ENDED_UNRESOLVED: 'Berakhir tanpa penyelesaian',
};

export const DROP_STATUS: Record<string, string> = {
  RECORDED: 'Menunggu persetujuan',
  IN_TRANSIT: 'Dalam perjalanan',
  ARRIVED: 'Sudah tiba',
  CONFIRMED: 'Sesuai',
  DISPUTED: 'Disanggah',
  RESOLVED: 'Selesai',
  CANCELLED: 'Dibatalkan',
  FAILED: 'Gagal antar',
};

export const COUNT_STATUS: Record<string, string> = {
  RECORDED: 'Menunggu persetujuan',
  CONFIRMED: 'Sesuai',
  DISPUTED: 'Disanggah',
  RESOLVED: 'Selesai',
};

export const SETTLEMENT_STATUS: Record<string, string> = {
  ISSUED: 'Belum dibayar',
  PARTIALLY_PAID: 'Dibayar sebagian',
  PAID: 'Lunas',
  DISPUTED: 'Disanggah',
  REPLACED: 'Diganti',
  VOID: 'Batal',
};

export const PAYMENT_STATUS: Record<string, string> = {
  PENDING_CONFIRMATION: 'Menunggu konfirmasi',
  CONFIRMED: 'Diterima',
  REJECTED: 'Ditolak',
};

export const PAYMENT_METHODS: Record<string, string> = {
  CASH: 'Tunai',
  BANK_TRANSFER: 'Transfer bank',
  QRIS: 'QRIS',
};

export const CONDITION_LABELS: Record<string, string> = {
  GOOD: 'Baik',
  PACKAGING_DAMAGED: 'Kemasan rusak',
  WET: 'Basah',
  CRUSHED: 'Hancur',
  OTHER: 'Lainnya',
};

export const RETURN_REASONS: Record<string, string> = {
  UNSOLD: 'Tidak laku',
  EXPIRED: 'Kedaluwarsa',
  NEAR_EXPIRY: 'Mendekati kedaluwarsa',
  DAMAGED_PRODUCT: 'Cacat produksi atau kemasan',
  RECALL: 'Ditarik penitip',
  EXPIRED_STORE_FAULT: 'Kedaluwarsa saat toko tutup, ditanggung toko',
  OTHER: 'Lainnya',
};

export const DROP_REJECTION_REASONS: Record<string, string> = {
  QTY_MISMATCH: 'Jumlah tidak sesuai',
  WRONG_PRODUCT: 'Produk salah',
  EXPIRY_WRONG: 'Tanggal kedaluwarsa salah',
  NOT_DELIVERED: 'Barang tidak diantar',
  DAMAGED_ON_ARRIVAL: 'Rusak saat tiba',
  OTHER: 'Lainnya',
};

export const COUNT_REJECTION_REASONS: Record<string, string> = {
  RETURNED_QTY_WRONG: 'Jumlah dikembalikan tidak sesuai',
  RETURN_REASON_WRONG: 'Alasan pengembalian tidak sesuai',
  REMAINING_QTY_WRONG: 'Sisa tidak sesuai',
  OTHER: 'Lainnya',
};

export const PAYMENT_REJECTION_REASONS: Record<string, string> = {
  AMOUNT_WRONG: 'Jumlah tidak sesuai',
  NOT_RECEIVED: 'Uang belum diterima',
  WRONG_ACCOUNT: 'Rekening tujuan salah',
  PROOF_UNREADABLE: 'Bukti tidak terbaca',
  OTHER: 'Lainnya',
};

export const EVENT_LABELS: Record<string, string> = {
  CREATED: 'Dicatat',
  DISPATCH_PHOTO: 'Foto kirim diambil',
  COURIER_HANDOVER: 'Diserahkan ke kurir',
  ARRIVED: 'Tiba di toko',
  RECEIPT: 'Diterima toko',
  RETURNED_BY_CONSIGNOR: 'Selisih dibawa kembali penitip',
  DISPUTED: 'Disanggah',
  CONFIRMED: 'Selesai, sesuai',
  CANCELLED: 'Dibatalkan',
  FAILED: 'Gagal antar',
  CORRECTED: 'Dikoreksi lewat sanggahan',
  RESOLVED: 'Sanggahan selesai',
};

export const STAGE_LABELS: Record<string, string> = {
  DISPATCH: 'Foto kirim',
  COURIER_HANDOVER: 'Foto dari kurir',
  ARRIVAL: 'Foto tiba',
  RECEIPT: 'Foto terima',
  FAILED: 'Foto antar gagal',
};

const EVIDENCE_PLACES: Record<string, (storeName: string) => string> = {
  NEAR: (storeName) => `Di lokasi ${storeName}, kurang dari 150 m`,
  MID: (storeName) => `Sekitar 150 sampai 500 m dari ${storeName}`,
  FAR: (storeName) => `Lebih dari 500 m dari ${storeName}`,
};

export function evidencePlaceOf(distanceBucket: string, storeName: string): string {
  return EVIDENCE_PLACES[distanceBucket]?.(storeName) ?? 'Lokasi tidak dibagikan';
}

const STAMPS: Record<string, { text: string; color: StampColor }> = {
  CONFIRMED: { text: 'SESUAI', color: 'hijau' },
  PAID: { text: 'LUNAS', color: 'hijau' },
  DISPUTED: { text: 'DISANGGAH', color: 'merah' },
  CANCELLED: { text: 'BATAL', color: 'merah' },
  RECORDED: { text: 'MENUNGGU', color: 'kuning' },
  IN_TRANSIT: { text: 'DIKIRIM', color: 'kuning' },
  ARRIVED: { text: 'TIBA', color: 'kuning' },
  ISSUED: { text: 'TERBIT', color: 'kuning' },
  PARTIALLY_PAID: { text: 'SEBAGIAN', color: 'kuning' },
};

export function stampOf(status: string): { text: string; color: StampColor } | null {
  return STAMPS[status] ?? null;
}

export function optionsOf(labels: Record<string, string>): { value: string; label: string }[] {
  return Object.entries(labels).map(([value, label]) => ({ value, label }));
}
