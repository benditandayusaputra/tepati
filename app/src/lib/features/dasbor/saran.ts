import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
import { formatDateTimeInZone } from '#lib/domain/zones.ts';
import type { Role } from '#lib/features/navigasi/roles.ts';
import { LEVEL_LABEL } from './labels';
import type { Advice, Insight, InsightCode } from './types';

type AdviceText = Pick<Advice, 'title' | 'body' | 'actionLabel' | 'href'>;

interface AdviceContext {
  role: Role;
  timezone: string;
}

type AdviceBuilder = (insight: Insight, context: AdviceContext) => AdviceText;

const COUNT_ACTION = 'Hitung Sisa';
const FORECAST_NOTE = ' Perkiraan tidak habis terjual sebelum tanggalnya.';
const CLOSURE_NOTE = ' Ambil barangnya atau Hitung Sisa sekarang.';

const BUILDERS: Record<InsightCode, AdviceBuilder> = {
  'INS-01': (insight) => ({
    title: `${insight.subject_name} sudah kedaluwarsa`,
    body: `${unitsAt(insight)} lewat ${insight.days} hari dari tanggal kedaluwarsa. Hitung Sisa dan isi pengembaliannya.`,
    actionLabel: COUNT_ACTION,
    href: countHref(insight),
  }),
  'INS-02': (insight) => ({
    title: `${insight.subject_name} hampir kedaluwarsa`,
    body: `${unitsAt(insight)} kedaluwarsa ${whenText(insight.days)}.${insight.level === 'HIGH' ? FORECAST_NOTE : ''}`,
    actionLabel: COUNT_ACTION,
    href: countHref(insight),
  }),
  'INS-03': (insight, { role }) => ({
    title: `Stok ${insight.subject_name} segera habis`,
    body: runwayText(insight),
    ...restockAction(insight, role),
  }),
  'INS-06': (insight, { role }) => ({
    title: `Setoran ${insight.number} lewat tempo`,
    body: `${unpaidText(insight, role)} Lewat ${insight.days} hari dari jatuh tempo.`,
    actionLabel: role === 'penitip' ? 'Lihat Setoran' : 'Catat bayar',
    href: `/app/setoran/${insight.subject_id}`,
  }),
  'INS-16': (insight) => ({
    title: `${insight.subject_name} kedaluwarsa saat toko tutup`,
    body: `${unitsAt(insight)} kedaluwarsa ${whenText(insight.days)}, sebelum toko buka lagi.${CLOSURE_NOTE}`,
    actionLabel: COUNT_ACTION,
    href: countHref(insight),
  }),
  'INS-11': (insight, { timezone }) => ({
    title: `Sesi ${insight.subject_name} hampir tutup`,
    body: `Batas pesan ${dueText(insight, timezone)}. Baru ${formatThousands(insight.units)} pesanan masuk. Bagikan tautan sesi supaya lebih banyak yang memesan.`,
    actionLabel: 'Buka sesi',
    href: `/app/jastip/sesi/${insight.subject_id}`,
  }),
  'INS-12': (insight, { timezone }) => ({
    title: `Kembalikan dana pesanan ${insight.number}`,
    body: `Kembalikan ${formatRupiah(insight.amount)} ke ${insight.partner_name} paling lambat ${dueText(insight, timezone)}.`,
    actionLabel: 'Catat pengembalian',
    href: `/app/jastip/pesanan/${insight.subject_id}`,
  }),
};

export function adviceOf(insight: Insight, role: Role, timezone: string): Advice {
  return {
    ...BUILDERS[insight.code](insight, { role, timezone }),
    level: insight.level,
    levelLabel: LEVEL_LABEL[insight.level],
  };
}

function unitsAt(insight: Insight): string {
  return `${formatThousands(insight.units)} unit di ${insight.partner_name}`;
}

function whenText(days: number): string {
  return days === 0 ? 'hari ini' : `dalam ${days} hari`;
}

function countHref(insight: Insight): string {
  return `/app/hitung/baru?mitra=${insight.partnership_id ?? ''}`;
}

function dueText(insight: Insight, timezone: string): string {
  return insight.due_at ? formatDateTimeInZone(insight.due_at, timezone) : '';
}

function runwayText(insight: Insight): string {
  if (insight.units === 0) return `Stok di ${insight.partner_name} sudah habis.`;
  if (insight.days === 0) return `Sisa ${unitsAt(insight)}, perkiraan habis hari ini.`;
  return `Sisa ${unitsAt(insight)}, cukup sekitar ${insight.days} hari lagi.`;
}

function restockAction(insight: Insight, role: Role): Pick<Advice, 'actionLabel' | 'href'> {
  const partnershipID = insight.partnership_id ?? '';
  if (role === 'penitip') {
    return {
      actionLabel: 'Kirim titipan',
      href: `/app/titipan/surat-jalan?mitra=${partnershipID}`,
    };
  }
  return { actionLabel: 'Lihat stok', href: `/app/mitra/${partnershipID}?tab=stok` };
}

function unpaidText(insight: Insight, role: Role): string {
  const amount = formatRupiah(insight.amount);
  if (role === 'penitip') return `${insight.partner_name} belum melunasi ${amount}.`;
  return `Anda belum melunasi ${amount} ke ${insight.partner_name}.`;
}
