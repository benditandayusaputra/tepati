import { formatLocalDate } from '#lib/domain/dates.ts';
import type { StackBar } from '#lib/domain/grafik-bentuk.ts';
import type { ReportBlock, ReportKpi, ReportSheet } from '#lib/domain/laporan.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import type { Side } from '#lib/features/dasbor/types.ts';
import { SETTLEMENT_STATUS } from '#lib/features/titip/labels.ts';
import { block, column, kpi, subtitleOf, totalRow } from './blok';
import { AGING_LABELS, COLUMNS, SIDE_LABELS } from './labels';
import type { SettlementFigures, SettlementReport } from './types';

function moneyValues(figures: SettlementFigures): Record<string, number> {
  return {
    count: figures.count,
    due: figures.amount_due,
    paid: figures.paid_amount,
    unpaid: figures.unpaid_amount,
  };
}

const MONEY_COLUMNS = [
  column('count', COLUMNS.count, 'count'),
  column('due', COLUMNS.due, 'rupiah'),
  column('paid', COLUMNS.paid, 'rupiah'),
  column('unpaid', COLUMNS.unpaid, 'rupiah'),
];

function unpaidKpi(report: SettlementReport): ReportKpi {
  const { totals, overdue } = report;
  const unpaid = kpi('Sisa tagihan', totals.unpaid_amount, 'rupiah');
  if (overdue.count === 0) {
    unpaid.caption = 'Tidak ada yang lewat tempo';
    return unpaid;
  }
  unpaid.caption = `${overdue.count} lewat tempo, ${formatRupiah(overdue.unpaid_amount)}`;
  unpaid.tone = 'bahaya';
  return unpaid;
}

function settlementKpis(report: SettlementReport): ReportKpi[] {
  const { totals } = report;
  const issued = kpi('Setoran terbit', totals.amount_due, 'rupiah');
  issued.caption = `${totals.count} Setoran`;
  const paid = kpi(COLUMNS.paid, totals.paid_amount, 'rupiah');
  paid.caption = 'Dari Setoran yang terbit pada rentang ini';
  const compensation = kpi(COLUMNS.compensation, totals.compensation_amount, 'rupiah');
  compensation.caption = 'Biaya antar gagal, di luar omzet';
  return [issued, paid, unpaidKpi(report), compensation];
}

function settlementLead(report: SettlementReport): string {
  const { totals, overdue } = report;
  if (totals.count === 0) return 'Belum ada Setoran terbit pada rentang ini.';
  const issued = `${totals.count} Setoran terbit senilai ${formatRupiah(totals.amount_due)}.`;
  const lead = `${issued} Terbayar ${formatRupiah(totals.paid_amount)}, sisa ${formatRupiah(totals.unpaid_amount)}.`;
  return overdue.count > 0 ? `${lead} ${overdue.count} lewat tempo.` : lead;
}

function statusBlock(report: SettlementReport): ReportBlock {
  return block({
    key: 'status',
    title: 'Setoran per status',
    span: 'half',
    columns: [column('name', 'Status', 'text'), ...MONEY_COLUMNS],
    rows: report.statuses.map((status) => ({
      key: status.status,
      values: { name: SETTLEMENT_STATUS[status.status] ?? status.status, ...moneyValues(status) },
    })),
    total: totalRow(moneyValues(report.totals)),
  });
}

export function paymentBars(report: SettlementReport): StackBar[] {
  return report.statuses.map((status) => ({
    key: status.status,
    label: SETTLEMENT_STATUS[status.status] ?? status.status,
    valueLabel: formatRupiah(status.amount_due),
    slices: [
      {
        key: 'paid',
        label: COLUMNS.paid,
        value: status.paid_amount,
        valueLabel: formatRupiah(status.paid_amount),
        tone: 'hijau',
      },
      {
        key: 'unpaid',
        label: COLUMNS.unpaid,
        value: status.unpaid_amount,
        valueLabel: formatRupiah(status.unpaid_amount),
        tone: 'kuning',
      },
    ],
  }));
}

function agingBlock(report: SettlementReport): ReportBlock {
  return block({
    key: 'umur',
    title: 'Umur Setoran belum lunas',
    note: `Dihitung per ${formatLocalDate(report.as_of)}, untuk semua Setoran yang belum lunas.`,
    span: 'half',
    columns: [
      column('name', 'Umur', 'text'),
      column('count', COLUMNS.count, 'count'),
      column('unpaid', COLUMNS.unpaid, 'rupiah'),
    ],
    rows: report.aging.map((bucket) => ({
      key: bucket.bucket,
      values: { name: AGING_LABELS[bucket.bucket], count: bucket.count, unpaid: bucket.amount },
    })),
  });
}

function partnerBlock(report: SettlementReport, side: Side): ReportBlock {
  const labels = SIDE_LABELS[side];
  return block({
    key: 'mitra',
    title: labels.settlementBlock,
    columns: [
      column('name', labels.partner, 'text'),
      ...MONEY_COLUMNS,
      column('overdue', COLUMNS.overdue, 'rupiah'),
      column('compensation', COLUMNS.compensation, 'rupiah'),
    ],
    rows: report.partners.map((partner) => ({
      key: partner.partner_org_id,
      values: {
        name: partner.partner_name,
        ...moneyValues(partner),
        overdue: partner.overdue_amount,
        compensation: partner.compensation_amount,
      },
    })),
    total: totalRow({
      ...moneyValues(report.totals),
      overdue: report.overdue.unpaid_amount,
      compensation: report.totals.compensation_amount,
    }),
  });
}

export function settlementSheet(
  report: SettlementReport,
  side: Side,
  businessName: string,
): ReportSheet {
  return {
    name: 'Setoran',
    title: 'Laporan Setoran',
    subtitle: subtitleOf(businessName, report),
    lead: settlementLead(report),
    kpis: settlementKpis(report),
    blocks: [statusBlock(report), agingBlock(report), partnerBlock(report, side)],
  };
}
