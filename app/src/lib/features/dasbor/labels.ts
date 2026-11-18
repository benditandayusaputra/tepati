import type { InsightLevel } from './types';

export const LABELS = {
  ringkasan: 'Ringkasan 30 hari',
  saran: 'Saran dan pengingat',
  unavailable: 'Ringkasan belum bisa dimuat. Muat ulang halaman untuk mencoba lagi.',
  loading: 'Memuat ringkasan',
  tasks: 'Kotak Tugas',
  seeAll: 'Lihat semua',
  showLess: 'Tampilkan lebih sedikit',
  show: 'Tampilkan',
  range: 'Rentang',
  dateHeader: 'Tanggal',
  quickCount: 'Hitung cepat',
  topProducts: 'Produk terlaris',
  productHeader: 'Produk',
  grossHeader: 'Omzet',
  soldHeader: 'Terjual',
  amountHeader: 'Jumlah',
  emptyProducts: 'Belum ada produk terjual 30 hari terakhir.',
  revenueSplit: 'Pembagian omzet 30 hari',
  revenueTotal: 'Omzet',
  partyHeader: 'Pihak',
  storeShare: 'Untung toko',
  consignorShare: 'Hak penitip',
  emptySplit: 'Belum ada omzet untuk dibagi 30 hari terakhir.',
  emptyPartners: 'Belum ada penjualan dengan mitra 30 hari terakhir.',
  emptyBusinessDaily: 'Belum ada penjualan 30 hari terakhir.',
  emptyJastiperDaily: 'Belum ada pesanan 30 hari terakhir.',
  emptyBusinessSaran:
    'Belum ada saran. Kami beri tahu bila ada stok atau Setoran yang perlu perhatian.',
  emptyJastiperSaran:
    'Belum ada saran. Kami beri tahu bila ada sesi atau pengembalian dana yang perlu perhatian.',
  trustTitle: 'Batas dana titipan',
  trustHeld: 'Dana titipan',
  trustLeft: 'Sisa batas',
  trustTotal: 'Batas',
  trustKind: 'Jenis',
  emptyTrust: 'Belum ada dana titipan.',
  frozen: 'Sesi dibekukan sampai pengembalian dana lunas.',
  runningSessions: 'Sesi berjalan',
  emptySessions: 'Belum ada sesi berjalan.',
  newSession: 'Buka sesi baru',
  runningOrders: 'Pesanan berjalan',
  emptyOrders: 'Belum ada pesanan berjalan.',
  findSession: 'Cari sesi jastip',
  heldTitle: 'Uang di jastiper',
  heldTotal: 'Total',
  jastiperHeader: 'Jastiper',
  moneyHeader: 'Uang',
  emptyHeld: 'Tidak ada uang Anda yang tertahan di jastiper.',
  openSessions: 'Sesi jastip yang buka',
  allSessions: 'sesi jastip',
  allTasks: 'tugas',
  orderNoun: 'pesanan',
  boughtNoun: 'barang terbeli',
  emptyOpenSessions: 'Belum ada sesi jastip yang buka.',
  done: 'sudah',
  notDone: 'belum',
};

export const RANGE_LABELS = { week: '7 hari', month: '30 hari' };

export const LEVEL_LABEL: Record<InsightLevel, string> = {
  HIGH: 'Penting',
  MEDIUM: 'Perlu dilihat',
  LOW: 'Info',
};

export const TIER_NAME: Record<number, string> = {
  1: 'Baru',
  2: 'Terpercaya',
  3: 'Andal',
  4: 'Terverifikasi',
};

export const TIER_NEXT: Record<number, string> = {
  1: 'Naik ke Terpercaya setelah minimal 5 pesanan selesai yang memenuhi syarat, tanpa pengembalian dana lewat tempo dan tanpa sanggahan tidak selesai sebagai tertanggap dalam 90 hari.',
  2: 'Naik ke Andal setelah minimal 20 pesanan selesai yang memenuhi syarat, rating minimal 4,5 dari minimal 10 ulasan, seluruh pengembalian dana 90 hari terakhir tepat waktu, dan akun berumur minimal 60 hari.',
  3: 'Anda di tingkat tertinggi yang tersedia saat ini.',
  4: 'Anda di tingkat tertinggi.',
};

export function moreSaranLabel(count: number): string {
  return `Lihat semua saran (${count})`;
}

export function quickCountLabel(partnerName: string): string {
  return `Hitung Sisa ${partnerName}`;
}

export function shelfLabel(units: string): string {
  return `${units} unit di rak`;
}

export function progressLabel(done: number, total: number, noun: string): string {
  return `${done} dari ${total} ${noun}`;
}

export function tierLabel(tier: number): string {
  return `Tingkat ${tier} ${TIER_NAME[tier] ?? ''}`.trim();
}

export function timelineLabel(orderNumber: string): string {
  return `Linimasa ${orderNumber}`;
}

export function deadlineLabel(deadline: string): string {
  return `Batas pesan ${deadline}`;
}
