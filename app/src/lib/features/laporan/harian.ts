import { formatLocalDate } from '#lib/domain/dates.ts';
import type { ReportKpi, ReportSheet } from '#lib/domain/laporan.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import { block, column, kpi, subtitleOf, totalRow } from './blok';
import { COLUMNS, SIDE_LABELS } from './labels';
import { figureValues } from './penjualan';
import type { SalesReport } from './types';

const STORE = SIDE_LABELS.STORE;
const PAID_CAPTION = 'Pembayaran bertanggal hari itu';

type PaidFigures = SalesReport['totals'];

function paidValues(figures: PaidFigures): Record<string, number> {
  return { ...figureValues(figures), paid: figures.paid_amount };
}

function dailyKpis(report: SalesReport): ReportKpi[] {
  const { totals } = report;
  const sold = kpi(COLUMNS.sold, totals.units_sold, 'count');
  sold.caption = `${totals.units_received} masuk, ${totals.units_returned} dikembalikan`;
  const gross = kpi(COLUMNS.gross, totals.gross_amount, 'rupiah');
  gross.caption = `${COLUMNS.storeShare} ${formatRupiah(totals.store_share_amount)}`;
  const paid = kpi(STORE.paidOn, totals.paid_amount, 'rupiah');
  paid.caption = PAID_CAPTION;
  const consignor = kpi(STORE.consignorShare, totals.consignor_share_amount, 'rupiah');
  return [sold, gross, consignor, paid];
}

function dailyLead(report: SalesReport): string {
  const { totals } = report;
  const units = `masuk ${totals.units_received} unit, terjual ${totals.units_sold} unit, dikembalikan ${totals.units_returned} unit`;
  const consignor = formatRupiah(totals.consignor_share_amount);
  const money = `Harus setor ${consignor}, sudah dibayar ${formatRupiah(totals.paid_amount)}`;
  return `${formatLocalDate(report.period.from)}: ${units}. ${money}.`;
}

const DAILY_COLUMNS = [
  column('name', STORE.partner, 'text'),
  column('received', COLUMNS.received, 'count'),
  column('sold', COLUMNS.sold, 'count'),
  column('returned', COLUMNS.returned, 'count'),
  column('gross', COLUMNS.gross, 'rupiah'),
  column('store', COLUMNS.storeShare, 'rupiah'),
  column('consignor', STORE.consignorShare, 'rupiah'),
  column('paid', STORE.paidOn, 'rupiah'),
];

export function dailySheet(report: SalesReport, businessName: string): ReportSheet {
  return {
    name: 'Rekap harian',
    title: 'Rekap harian',
    subtitle: subtitleOf(businessName, report),
    lead: dailyLead(report),
    kpis: dailyKpis(report),
    blocks: [
      block({
        key: 'harian',
        title: 'Rekap per penitip',
        columns: DAILY_COLUMNS,
        rows: report.partners.map((partner) => ({
          key: partner.partner_org_id,
          values: { name: partner.partner_name, ...paidValues(partner) },
        })),
        total: totalRow(paidValues(report.totals)),
      }),
    ],
  };
}
