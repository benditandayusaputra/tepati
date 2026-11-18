import type { KpiTone } from '#lib/ui/types.ts';
import type {
  ActivityKind,
  CheckCode,
  MovementKind,
  PartyKind,
  ScheduleStatus,
  TaxStatus,
} from './types-laporan';

export const GROUP_ORDER = [
  'CURRENT_ASSET',
  'FIXED_ASSET',
  'CONTRA_ASSET',
  'LIABILITY',
  'EQUITY',
  'REVENUE',
  'COGS',
  'EXPENSE',
  'OTHER',
  'TAX',
] as const;

export const GROUP_LABELS: Record<string, string> = {
  CURRENT_ASSET: 'Aset lancar',
  FIXED_ASSET: 'Aset tetap',
  CONTRA_ASSET: 'Pengurang aset tetap',
  LIABILITY: 'Liabilitas',
  EQUITY: 'Ekuitas',
  REVENUE: 'Pendapatan usaha',
  COGS: 'Harga pokok penjualan',
  EXPENSE: 'Beban usaha',
  OTHER: 'Pendapatan dan beban lain',
  TAX: 'Pajak',
};

export const ACTIVITY_LABELS: Record<ActivityKind, string> = {
  OPERATING: 'Arus kas dari aktivitas operasi',
  INVESTING: 'Arus kas dari aktivitas investasi',
  FINANCING: 'Arus kas dari aktivitas pendanaan',
};

export const ACTIVITY_TOTALS: Record<ActivityKind, string> = {
  OPERATING: 'Kas bersih dari aktivitas operasi',
  INVESTING: 'Kas bersih dari aktivitas investasi',
  FINANCING: 'Kas bersih dari aktivitas pendanaan',
};

export const CHECK_LABELS: Record<CheckCode, { passed: string; failed: string }> = {
  MONTH_ENDED: { passed: 'Bulan sudah berakhir', failed: 'Bulan belum berakhir' },
  DEPRECIATION_POSTED: {
    passed: 'Penyusutan bulan ini sudah diposting',
    failed: 'Penyusutan bulan ini belum diposting',
  },
  NO_NEGATIVE_STOCK: { passed: 'Tidak ada stok barang jadi minus', failed: 'Stok minus: {names}' },
  TRIAL_BALANCED: { passed: 'Neraca saldo seimbang', failed: 'Neraca saldo tidak seimbang' },
  NO_GOODS_IN_TRANSIT: {
    passed: 'Tidak ada Surat Jalan dalam perjalanan',
    failed: '{n} Surat Jalan masih dalam perjalanan',
  },
  NO_OPEN_DISPUTES: {
    passed: 'Tidak ada sanggahan terbuka',
    failed: '{n} sanggahan masih terbuka',
  },
};

export type CheckChip = 'beres' | 'belum' | 'perhatian';

export const CHIP_LABEL: Record<CheckChip, string> = {
  beres: 'Beres',
  belum: 'Belum',
  perhatian: 'Perhatian',
};

export const CHIP_TONE: Record<CheckChip, KpiTone> = {
  beres: 'umum',
  belum: 'bahaya',
  perhatian: 'peringatan',
};

export const TAX_STATUS: Record<TaxStatus, string> = {
  NO_TAX: 'Tidak ada PPh',
  NOT_DUE: 'Bulan berjalan',
  UNRECORDED: 'Belum dicatat',
  RECORDED: 'Belum disetor',
  PAID: 'Disetor {date}, NTPN {ntpn}',
};

export const SCHEDULE_STATUS: Record<ScheduleStatus, string> = {
  POSTED: 'Diposting',
  UNPOSTED: 'Belum diposting',
  PLANNED: 'Rencana',
};

export const MOVEMENT_KINDS: Record<MovementKind, string> = {
  OPENING: 'Saldo awal',
  PURCHASE: 'Pembelian',
  PRODUCTION_USE: 'Dipakai produksi',
  STOCKTAKE: 'Opname',
};

export const RECEIVED_IN: Record<string, string> = {
  CASH: 'Kas',
  BANK: 'Bank dan dompet digital',
};

export const PARTY_LABELS: Record<PartyKind, string> = {
  PARTNER: 'Mitra',
  ORDER: 'Pesanan',
  NONE: 'Lainnya',
};

export const NO_PARTY_NAME = 'Tanpa mitra atau pesanan';

export const PROFIT_LABEL = 'Laba';
export const MARGIN_LABEL = 'Margin';

export const PROFIT_ROWS = [
  'Penjualan titip',
  'Komisi toko',
  'HPP',
  'Barang tak laku',
  'Selisih kiriman',
  'Kompensasi antar gagal',
  'Bensin antar',
  PROFIT_LABEL,
  MARGIN_LABEL,
] as const;

export const NOTES_HEADINGS = {
  general: '1. Umum',
  statement: '2. Pernyataan kepatuhan',
  basis: '3. Dasar penyusunan',
  policies: '4. Kebijakan akuntansi',
  details: '5. Rincian akun',
  consigned: '6. Barang titipan pihak lain',
  ratio: '7. Rasio terkonfirmasi',
  events: '8. Peristiwa setelah tanggal laporan',
};

export const NOTES_DETAILS = {
  cash: 'Kas dan bank',
  receivables: 'Piutang',
  inventory: 'Persediaan',
  fixedAssets: 'Aset tetap',
  payables: 'Utang',
  deposits: 'Titipan dana pemesan per sesi',
};

export const FIXED_ASSET_LABELS = {
  opening: 'Saldo awal',
  additions: 'Tambah',
  disposals: 'Kurang',
  closing: 'Saldo akhir',
  accumulated: 'Akumulasi penyusutan',
  bookValue: 'Nilai buku',
};

export const GENERAL_LABELS = {
  name: 'Nama usaha',
  form: 'Bentuk',
  address: 'Alamat',
  activity: 'Kegiatan',
  startedOn: 'Mulai pembukuan di Tepati',
};

export const CONSIGNED_COLUMNS = { consignor: 'Penitip', units: 'Unit', value: 'Nilai jual' };

export const EVENTS_PLACEHOLDER = 'Diisi saat menerbitkan Laporan Keuangan.';
