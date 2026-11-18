import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
import type { Metric, MetricList, Side } from './types';

const GROSS: Metric = {
  key: 'gross_amount',
  label: 'Omzet',
  title: 'Omzet harian',
  format: formatRupiah,
};
const STORE_SHARE: Metric = {
  key: 'own_share_amount',
  label: 'Untung toko',
  title: 'Untung toko harian',
  format: formatRupiah,
};
const CONSIGNOR_SHARE: Metric = {
  key: 'own_share_amount',
  label: 'Hak penitip',
  title: 'Hak penitip harian',
  format: formatRupiah,
};
const UNITS: Metric = {
  key: 'units_sold',
  label: 'Unit',
  title: 'Unit terjual harian',
  format: formatThousands,
};
const ORDERS: Metric = {
  key: 'orders',
  label: 'Pesanan',
  title: 'Pesanan harian',
  format: formatThousands,
};
const ORDER_AMOUNT: Metric = {
  key: 'amount',
  label: 'Nilai pesanan',
  title: 'Nilai pesanan harian',
  format: formatRupiah,
};

export const BUSINESS_METRICS: Record<Side, MetricList> = {
  STORE: [GROSS, STORE_SHARE, UNITS],
  CONSIGNOR: [CONSIGNOR_SHARE, GROSS, UNITS],
};

export const JASTIPER_METRICS: MetricList = [ORDERS, ORDER_AMOUNT];
