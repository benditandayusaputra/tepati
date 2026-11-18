import type { ChartPoint, DonutSlice } from '#lib/domain/grafik.ts';
import { formatRupiah, formatThousands } from '#lib/domain/rupiah.ts';
import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';
import { LABELS } from './labels';
import type { BusinessDashboard, Side, TopPartner } from './types';

export const QUICK_COUNT_SHOWN = 4;
const COUNTABLE_STATUSES = new Set(['ACTIVE', 'ENDING']);

interface SideCopy {
  partnersTitle: string;
  partnerHeader: string;
  shareHeader: string;
  productHref: (productID: string) => string | undefined;
}

export const SIDE_COPY: Record<Side, SideCopy> = {
  CONSIGNOR: {
    partnersTitle: 'Toko terlaris',
    partnerHeader: 'Toko',
    shareHeader: LABELS.consignorShare,
    productHref: (productID) => `/app/produk/${productID}`,
  },
  STORE: {
    partnersTitle: 'Penitip terlaris',
    partnerHeader: 'Penitip',
    shareHeader: LABELS.storeShare,
    productHref: () => undefined,
  },
};

export function quickCountOf(partnerships: PartnershipSummary[]): PartnershipSummary[] {
  return partnerships
    .filter((partnership) => COUNTABLE_STATUSES.has(partnership.status))
    .filter((partnership) => partnership.stock_units > 0)
    .toSorted((a, b) => b.stock_units - a.stock_units)
    .slice(0, QUICK_COUNT_SHOWN);
}

export function productPoints(dashboard: BusinessDashboard): ChartPoint[] {
  const copy = SIDE_COPY[dashboard.side];
  return dashboard.top_products.map((product) => ({
    key: product.product_id,
    label: product.product_name,
    tick: product.product_name,
    value: product.gross_amount,
    valueLabel: formatRupiah(product.gross_amount),
    detail: `${formatThousands(product.units_sold)} terjual`,
    href: copy.productHref(product.product_id),
  }));
}

export function shareSlices({ totals }: BusinessDashboard): DonutSlice[] {
  return [
    {
      key: 'toko',
      label: LABELS.storeShare,
      value: totals.store_share_amount,
      valueLabel: formatRupiah(totals.store_share_amount),
      tone: 'karbon',
    },
    {
      key: 'penitip',
      label: LABELS.consignorShare,
      value: totals.consignor_share_amount,
      valueLabel: formatRupiah(totals.consignor_share_amount),
      tone: 'magenta',
    },
  ];
}

export function partnerColumns(side: Side): TableColumn[] {
  const copy = SIDE_COPY[side];
  return [
    { key: 'mitra', label: copy.partnerHeader },
    { key: 'terjual', label: LABELS.soldHeader, isNumeric: true },
    { key: 'omzet', label: LABELS.grossHeader, isNumeric: true },
    { key: 'bagian', label: copy.shareHeader, isNumeric: true },
  ];
}

export function partnerRows(partners: TopPartner[]): TableRow[] {
  return partners.map((partner) => ({
    key: partner.partner_org_id,
    cells: {
      mitra: partner.partner_name,
      terjual: formatThousands(partner.units_sold),
      omzet: formatRupiah(partner.gross_amount),
      bagian: formatRupiah(partner.own_share_amount),
    },
    sortValues: {
      terjual: partner.units_sold,
      omzet: partner.gross_amount,
      bagian: partner.own_share_amount,
    },
  }));
}
