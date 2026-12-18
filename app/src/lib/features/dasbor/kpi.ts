import { sumOf, type ChartTone, type DonutSlice } from '#lib/domain/grafik.ts';
import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
import { formatDateTimeInZone } from '#lib/domain/zones.ts';
import type { IconName } from '#lib/ui/ikon.ts';
import type { KpiTone, TileTone } from '#lib/ui/types.ts';
import type {
  BusinessDashboard,
  BuyerSummary,
  CountAmount,
  JastiperSummary,
  Kpi,
  Side,
} from './types';

export const DUE_SOON_DAYS = 3;

type BusinessKpiBuilder = (dashboard: BusinessDashboard) => Kpi[];

const BUSINESS_KPIS: Record<Side, BusinessKpiBuilder> = {
  CONSIGNOR: consignorKpis,
  STORE: storeKpis,
};

export function businessKpis(dashboard: BusinessDashboard): Kpi[] {
  return BUSINESS_KPIS[dashboard.side](dashboard).map(withLook);
}

const ALERT_ACCENTS: Record<KpiTone, TileTone> = {
  umum: 'umum',
  peringatan: 'jastip',
  bahaya: 'masalah',
};

function kpi(key: string, label: string, value: string): Omit<Kpi, 'caption' | 'tone'> {
  return { key, label, value };
}

interface KpiLook {
  icon: IconName;
  accent?: TileTone;
}

const LOOKS: Record<string, KpiLook> = {
  stok: { icon: 'kotak', accent: 'umum' },
  hak: { icon: 'dompet', accent: 'untung' },
  setoran: { icon: 'tagihan' },
  laba: { icon: 'pembukuan', accent: 'untung' },
  omzet: { icon: 'struk', accent: 'untung' },
  untung: { icon: 'naik', accent: 'untung' },
  setor: { icon: 'tagihan' },
  pesanan: { icon: 'keranjang', accent: 'umum' },
  diterima: { icon: 'dompet', accent: 'untung' },
  upah: { icon: 'naik', accent: 'untung' },
  kembali: { icon: 'kembali' },
  berjalan: { icon: 'antar', accent: 'umum' },
  tertahan: { icon: 'dompet', accent: 'jastip' },
  belanja: { icon: 'tas', accent: 'untung' },
};

function withLook(item: Kpi): Kpi {
  const look = LOOKS[item.key];
  if (!look) return item;
  return { ...item, icon: look.icon, accent: look.accent ?? ALERT_ACCENTS[item.tone] };
}

function overdueText(overdue: CountAmount): string {
  return `${overdue.count} lewat tempo, ${formatRupiah(overdue.amount)}`;
}

function consignorKpis({ totals, settlements, net_profit }: BusinessDashboard): Kpi[] {
  const hasOverdue = settlements.overdue.count > 0;
  const hasBook = net_profit !== null;
  return [
    {
      ...kpi('stok', 'Unit di semua toko', formatThousands(totals.units_on_hand)),
      caption: `Di ${totals.active_partners} toko mitra`,
      tone: 'umum',
    },
    {
      ...kpi('hak', 'Hak penitip 30 hari', formatRupiah(totals.consignor_share_amount)),
      caption: `${formatThousands(totals.units_sold)} unit terjual`,
      tone: 'umum',
    },
    {
      ...kpi('setoran', 'Setoran belum lunas', formatRupiah(settlements.unpaid.amount)),
      caption: hasOverdue ? overdueText(settlements.overdue) : 'Tidak ada yang lewat tempo',
      tone: hasOverdue ? 'bahaya' : 'umum',
    },
    {
      ...kpi('laba', 'Laba 30 hari', hasBook ? formatRupiah(net_profit) : 'Belum aktif'),
      caption: hasBook ? 'Sesuai jurnal Buku' : 'Aktifkan pembukuan di menu Buku',
      tone: 'umum',
    },
  ];
}

function storeKpis({ totals, settlements }: BusinessDashboard): Kpi[] {
  return [
    {
      ...kpi('stok', 'Unit titipan', formatThousands(totals.units_on_hand)),
      caption: `Dari ${totals.active_partners} mitra aktif`,
      tone: 'umum',
    },
    {
      ...kpi('omzet', 'Omzet 30 hari', formatRupiah(totals.gross_amount)),
      caption: `${formatThousands(totals.units_sold)} unit terjual`,
      tone: 'umum',
    },
    {
      ...kpi('untung', 'Untung toko 30 hari', formatRupiah(totals.store_share_amount)),
      caption: 'Bagian toko dari omzet',
      tone: 'umum',
    },
    {
      ...kpi('setor', 'Harus setor', formatRupiah(settlements.unpaid.amount)),
      caption: storeDueCaption(settlements),
      tone: storeDueTone(settlements),
    },
  ];
}

function storeDueCaption(settlements: BusinessDashboard['settlements']): string {
  const { due_soon, overdue } = settlements;
  const parts: string[] = [];
  if (due_soon.count > 0) {
    parts.push(`${formatRupiah(due_soon.amount)} jatuh tempo dalam ${DUE_SOON_DAYS} hari`);
  }
  if (overdue.count > 0) parts.push(overdueText(overdue));
  return parts.join('. ') || `Tidak ada yang jatuh tempo dalam ${DUE_SOON_DAYS} hari`;
}

function storeDueTone(settlements: BusinessDashboard['settlements']): KpiTone {
  if (settlements.overdue.count > 0) return 'bahaya';
  return settlements.due_soon.count > 0 ? 'peringatan' : 'umum';
}

export function jastiperKpis(summary: JastiperSummary): Kpi[] {
  return jastiperBaseKpis(summary).map(withLook);
}

function jastiperBaseKpis(summary: JastiperSummary): Kpi[] {
  return [
    {
      ...kpi('pesanan', 'Pesanan 30 hari', formatThousands(summary.orders_count)),
      caption: `${summary.sessions.length} sesi berjalan`,
      tone: 'umum',
    },
    {
      ...kpi('diterima', 'Uang diterima 30 hari', formatRupiah(summary.money_received)),
      caption: 'Pembayaran terkonfirmasi dikurangi pengembalian',
      tone: 'umum',
    },
    {
      ...kpi('upah', 'Upah jastip 30 hari', formatRupiah(summary.fee_earned)),
      caption: 'Dari pesanan selesai',
      tone: 'umum',
    },
    {
      ...kpi('kembali', 'Wajib dikembalikan', formatRupiah(summary.refunds.amount)),
      caption: refundCaption(summary),
      tone: refundTone(summary.refunds),
    },
  ];
}

function refundCaption({ refunds, timezone }: JastiperSummary): string {
  if (refunds.count === 0) return 'Tidak ada pengembalian tertunda';
  if (refunds.next_due_at === null) return `${refunds.count} pesanan menunggu pengembalian`;
  return `Paling lambat ${formatDateTimeInZone(refunds.next_due_at, timezone)}`;
}

function refundTone(refunds: JastiperSummary['refunds']): KpiTone {
  if (refunds.count === 0) return 'umum';
  return refunds.overdue_count > 0 ? 'bahaya' : 'peringatan';
}

export function heldTotalOf(summary: BuyerSummary): number {
  return sumOf(summary.held.map((funds) => funds.amount));
}

const HELD_TONES: ChartTone[] = ['karbon', 'magenta', 'kuning', 'hijau'];

export function heldSlices(summary: BuyerSummary): DonutSlice[] {
  return summary.held.map((funds, index) => ({
    key: funds.jastiper_org_id,
    label: funds.jastiper_name,
    value: funds.amount,
    valueLabel: formatRupiah(funds.amount),
    tone: HELD_TONES[index % HELD_TONES.length] ?? 'karbon',
  }));
}

export function buyerKpis(summary: BuyerSummary): Kpi[] {
  return buyerBaseKpis(summary).map(withLook);
}

function buyerBaseKpis(summary: BuyerSummary): Kpi[] {
  return [
    {
      ...kpi('berjalan', 'Pesanan berjalan', formatThousands(summary.orders.length)),
      caption: 'Belum selesai',
      tone: 'umum',
    },
    {
      ...kpi('tertahan', 'Uang di jastiper', formatRupiah(heldTotalOf(summary))),
      caption:
        summary.held.length === 0
          ? 'Tidak ada yang tertahan'
          : `Di ${summary.held.length} jastiper`,
      tone: 'umum',
    },
    {
      ...kpi('belanja', 'Pengeluaran 30 hari', formatRupiah(summary.spent_amount)),
      caption: 'Pembayaran terkonfirmasi dikurangi pengembalian',
      tone: 'umum',
    },
  ];
}
