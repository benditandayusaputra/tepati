import type { ReportKpi, ReportSheet } from '#lib/domain/laporan.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import { block, column, kpi, subtitleOf, totalRow } from './blok';
import type { JastipFigures, JastipReport } from './types';

function jastipValues(figures: JastipFigures): Record<string, number> {
  return {
    orders: figures.orders,
    running: figures.running_orders,
    completed: figures.completed_orders,
    cancelled: figures.cancelled_orders,
    expired: figures.expired_orders,
    defaulted: figures.defaulted_orders,
    compensation: figures.compensation_amount,
    goods: figures.goods_amount,
    fee: figures.fee_amount,
    shipping: figures.shipping_amount,
    refund: figures.refund_amount,
  };
}

const JASTIP_COLUMNS = [
  column('name', 'Sesi', 'text'),
  column('orders', 'Pesanan', 'count'),
  column('running', 'Berjalan', 'count'),
  column('completed', 'Selesai', 'count'),
  column('cancelled', 'Dibatalkan', 'count'),
  column('expired', 'Kedaluwarsa', 'count'),
  column('defaulted', 'Wanprestasi', 'count'),
  column('compensation', 'Kompensasi wanprestasi', 'rupiah'),
  column('goods', 'Nilai barang', 'rupiah'),
  column('fee', 'Upah', 'rupiah'),
  column('shipping', 'Ongkir', 'rupiah'),
  column('refund', 'Pengembalian dana', 'rupiah'),
];

function jastipKpis(totals: JastipFigures): ReportKpi[] {
  const fee = kpi('Upah jastip', totals.fee_amount, 'rupiah');
  fee.caption = 'Dari pesanan selesai pada rentang ini';
  return [
    kpi('Pesanan masuk', totals.orders, 'count'),
    kpi('Pesanan selesai', totals.completed_orders, 'count'),
    kpi('Nilai barang diteruskan', totals.goods_amount, 'rupiah'),
    fee,
    kpi('Ongkir', totals.shipping_amount, 'rupiah'),
    kpi('Pengembalian dana', totals.refund_amount, 'rupiah'),
    kpi('Pesanan wanprestasi', totals.defaulted_orders, 'count'),
    kpi('Kompensasi wanprestasi', totals.compensation_amount, 'rupiah'),
  ];
}

function jastipLead(report: JastipReport): string {
  const { totals } = report;
  if (report.sessions.length === 0) return 'Belum ada pesanan jastip pada rentang ini.';
  const counts = `${totals.orders} pesanan masuk dan ${totals.completed_orders} selesai.`;
  const fee = formatRupiah(totals.fee_amount);
  return `${counts} Upah jastip ${fee} dari barang senilai ${formatRupiah(totals.goods_amount)}.`;
}

export function jastipSheet(report: JastipReport, businessName: string): ReportSheet {
  return {
    name: 'Jastip per sesi',
    title: 'Laporan jastip per sesi',
    subtitle: subtitleOf(businessName, report),
    lead: jastipLead(report),
    kpis: jastipKpis(report.totals),
    blocks: [
      block({
        key: 'sesi',
        title: 'Pesanan per sesi',
        columns: JASTIP_COLUMNS,
        rows: report.sessions.map((session) => ({
          key: session.id,
          values: { name: `${session.title} (${session.code})`, ...jastipValues(session) },
        })),
        total: totalRow(jastipValues(report.totals)),
      }),
    ],
  };
}
