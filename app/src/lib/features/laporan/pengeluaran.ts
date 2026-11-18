import type { ReportKpi, ReportSheet } from '#lib/domain/laporan.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import { block, column, kpi, subtitleOf, totalRow } from './blok';
import type { SpendingFigures, SpendingReport } from './types';

const HELD = 'Masih di jastiper';

type SpendingTotals = SpendingReport['totals'];

function spendingValues(figures: SpendingFigures): Record<string, number> {
  return {
    paid: figures.paid_amount,
    refunded: figures.refunded_amount,
    spent: figures.spent_amount,
  };
}

const MONEY_COLUMNS = [
  column('paid', 'Dibayar', 'rupiah'),
  column('refunded', 'Dikembalikan', 'rupiah'),
  column('spent', 'Bersih', 'rupiah'),
];

function spendingKpis(totals: SpendingTotals): ReportKpi[] {
  const held = kpi(HELD, totals.held_amount, 'rupiah');
  held.caption = 'Belum diterima, per hari ini';
  return [
    kpi('Dibayar', totals.paid_amount, 'rupiah'),
    kpi('Dikembalikan', totals.refunded_amount, 'rupiah'),
    kpi('Pengeluaran bersih', totals.spent_amount, 'rupiah'),
    held,
  ];
}

function spendingLead(totals: SpendingTotals): string {
  if (totals.paid_amount === 0 && totals.held_amount === 0) {
    return 'Belum ada pembayaran ke jastiper pada rentang ini.';
  }
  const paid = `Anda membayar ${formatRupiah(totals.paid_amount)} ke jastiper`;
  const refunded = `menerima kembali ${formatRupiah(totals.refunded_amount)}`;
  return `${paid} dan ${refunded}. Uang Anda yang masih di jastiper ${formatRupiah(totals.held_amount)}.`;
}

export function spendingSheet(report: SpendingReport, fullName: string): ReportSheet {
  const { totals } = report;
  return {
    name: 'Pengeluaran',
    title: 'Laporan pengeluaran',
    subtitle: subtitleOf(fullName, report),
    lead: spendingLead(totals),
    kpis: spendingKpis(totals),
    blocks: [
      block({
        key: 'jastiper',
        title: 'Per jastiper',
        columns: [
          column('name', 'Jastiper', 'text'),
          ...MONEY_COLUMNS,
          column('held', HELD, 'rupiah'),
        ],
        rows: report.jastipers.map((jastiper) => ({
          key: jastiper.jastiper_org_id,
          values: {
            name: jastiper.jastiper_name,
            ...spendingValues(jastiper),
            held: jastiper.held_amount,
          },
        })),
        total: totalRow({ ...spendingValues(totals), held: totals.held_amount }),
      }),
      block({
        key: 'bulan',
        title: 'Per bulan',
        columns: [column('name', 'Bulan', 'month'), ...MONEY_COLUMNS],
        rows: report.months.map((month) => ({
          key: month.month,
          values: { name: month.month, ...spendingValues(month) },
        })),
        total: totalRow(spendingValues(totals)),
      }),
    ],
  };
}
