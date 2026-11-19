import type { StackBar } from '#lib/domain/grafik-bentuk.ts';
import type { ChartPoint, DonutSlice } from '#lib/domain/grafik.ts';
import { percentLabel } from '#lib/domain/consignment.ts';
import type { ReportBlock, ReportColumn, ReportKpi, ReportSheet } from '#lib/domain/laporan.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import { dailyPoints } from '#lib/features/dasbor/series.ts';
import type { Metric, Side } from '#lib/features/dasbor/types.ts';
import { block, column, kpi, subtitleOf, totalRow } from './blok';
import { COLUMNS, LABELS, SIDE_LABELS } from './labels';
import type { ProductSales, SalesFigures, SalesReport } from './types';

export type SalesGroup = 'mitra' | 'produk' | 'hari';

export const RETURN_BARS_LIMIT = 6;
export const SHARE_BARS_LIMIT = 6;
const NAME = 'name';
const GROSS_METRIC: Metric = {
  key: 'gross_amount',
  label: COLUMNS.gross,
  title: 'Omzet harian',
  format: formatRupiah,
};

export function groupOptions(side: Side): { key: SalesGroup; label: string }[] {
  return [
    { key: 'mitra', label: SIDE_LABELS[side].partner },
    { key: 'produk', label: LABELS.product },
    { key: 'hari', label: LABELS.dayGroup },
  ];
}

export function figureValues(figures: SalesFigures): Record<string, number> {
  return {
    received: figures.units_received,
    sold: figures.units_sold,
    returned: figures.units_returned,
    returnedBps: figures.returned_bps,
    gross: figures.gross_amount,
    store: figures.store_share_amount,
    consignor: figures.consignor_share_amount,
  };
}

function figureColumns(side: Side): ReportColumn[] {
  return [
    column('received', COLUMNS.received, 'count'),
    column('sold', COLUMNS.sold, 'count'),
    column('returned', COLUMNS.returned, 'count'),
    column('returnedBps', COLUMNS.returnedPercent, 'bps'),
    column('gross', COLUMNS.gross, 'rupiah'),
    column('store', COLUMNS.storeShare, 'rupiah'),
    column('consignor', SIDE_LABELS[side].consignorShare, 'rupiah'),
  ];
}

function productLabel(product: ProductSales, side: Side): string {
  if (product.product_id === null) return LABELS.valueAdjustment;
  const hasPartner = side === 'STORE' && product.partner_name !== '';
  return hasPartner ? `${product.product_name}, ${product.partner_name}` : product.product_name;
}

const GROUP_BLOCKS: Record<SalesGroup, (report: SalesReport) => ReportBlock> = {
  mitra: (report) =>
    block({
      key: 'mitra',
      title: SIDE_LABELS[report.side].salesBlock,
      columns: [
        column(NAME, SIDE_LABELS[report.side].partner, 'text'),
        ...figureColumns(report.side),
      ],
      rows: report.partners.map((partner) => ({
        key: partner.partner_org_id,
        values: { [NAME]: partner.partner_name, ...figureValues(partner) },
      })),
      total: totalRow(figureValues(report.totals)),
    }),
  produk: (report) =>
    block({
      key: 'produk',
      title: 'Penjualan per produk',
      columns: [column(NAME, LABELS.product, 'text'), ...figureColumns(report.side)],
      rows: report.products.map((product) => ({
        key: product.product_id ?? LABELS.valueAdjustment,
        values: { [NAME]: productLabel(product, report.side), ...figureValues(product) },
      })),
      total: totalRow(figureValues(report.totals)),
    }),
  hari: (report) =>
    block({
      key: 'hari',
      title: 'Penjualan per hari',
      columns: [column(NAME, COLUMNS.date, 'date'), ...figureColumns(report.side)],
      rows: report.days.map((day) => ({
        key: day.date,
        values: { [NAME]: day.date, ...figureValues(day) },
      })),
      total: totalRow(figureValues(report.totals)),
    }),
};

function salesKpis(report: SalesReport): ReportKpi[] {
  const { totals } = report;
  const sold = kpi('Unit terjual', totals.units_sold, 'count');
  if (totals.store_fault_units > 0) {
    sold.caption = `${totals.store_fault_units} unit kedaluwarsa saat toko tutup`;
    sold.tone = 'peringatan';
  }
  const returned = kpi('Unit dikembalikan', totals.units_returned, 'count');
  returned.caption = `dari ${totals.units_received} unit masuk`;
  return [
    sold,
    kpi(COLUMNS.gross, totals.gross_amount, 'rupiah'),
    kpi(COLUMNS.storeShare, totals.store_share_amount, 'rupiah'),
    kpi(SIDE_LABELS[report.side].consignorShare, totals.consignor_share_amount, 'rupiah'),
    returned,
    kpi('Persen dikembalikan', totals.returned_bps, 'bps'),
  ];
}

function salesLead(report: SalesReport): string {
  const { totals } = report;
  if (totals.units_sold === 0 && totals.units_received === 0 && totals.gross_amount === 0) {
    return 'Belum ada penjualan pada rentang ini.';
  }
  const opening = `Terjual ${totals.units_sold} unit dengan omzet ${formatRupiah(totals.gross_amount)}.`;
  const consignor = formatRupiah(totals.consignor_share_amount);
  return report.side === 'STORE'
    ? `${opening} Untung toko ${formatRupiah(totals.store_share_amount)}, harus setor ${consignor}.`
    : `${opening} Hak penitip ${consignor}, ${totals.units_returned} unit dikembalikan.`;
}

export function salesSheet(
  report: SalesReport,
  group: SalesGroup,
  businessName: string,
): ReportSheet {
  return {
    name: 'Penjualan',
    title: 'Laporan penjualan',
    subtitle: subtitleOf(businessName, report),
    lead: salesLead(report),
    kpis: salesKpis(report),
    blocks: [GROUP_BLOCKS[group](report)],
  };
}

export function salesPoints(report: SalesReport): ChartPoint[] {
  return dailyPoints(report.days, GROSS_METRIC);
}

export function shareSlices(report: SalesReport): DonutSlice[] {
  return shareSlicesOf(report.totals, report.side);
}

export function partnerShareBars(report: SalesReport): StackBar[] {
  return report.partners
    .toSorted((a, b) => b.gross_amount - a.gross_amount)
    .slice(0, SHARE_BARS_LIMIT)
    .map((partner) => ({
      key: partner.partner_org_id,
      label: partner.partner_name,
      valueLabel: formatRupiah(partner.gross_amount),
      slices: shareSlicesOf(partner, report.side),
    }));
}

function shareSlicesOf(figures: SalesFigures, side: Side): DonutSlice[] {
  const { consignor_share_amount: consignor, store_share_amount: store } = figures;
  return [
    {
      key: 'consignor',
      label: SIDE_LABELS[side].consignorShare,
      value: Math.max(0, consignor),
      valueLabel: formatRupiah(consignor),
      tone: 'karbon',
    },
    {
      key: 'store',
      label: COLUMNS.storeShare,
      value: Math.max(0, store),
      valueLabel: formatRupiah(store),
      tone: 'hijau',
    },
  ];
}

export function returnPoints(report: SalesReport): ChartPoint[] {
  return report.products
    .filter((product) => product.units_returned > 0)
    .toSorted((a, b) => b.units_returned - a.units_returned)
    .slice(0, RETURN_BARS_LIMIT)
    .map((product) => ({
      key: product.product_id ?? LABELS.valueAdjustment,
      label: productLabel(product, report.side),
      tick: '',
      value: product.units_returned,
      valueLabel: `${product.units_returned} unit`,
      detail: `${percentLabel(product.returned_bps)} dari unit masuk`,
    }));
}
