import type { ListResult } from '#lib/domain/daftar.ts';
import type { Book } from '#lib/features/buku/types.ts';
import type { Side } from '#lib/features/dasbor/types.ts';

export interface Period {
  from: string;
  to: string;
}

export interface SalesFigures {
  units_received: number;
  units_sold: number;
  units_returned: number;
  returned_bps: number;
  gross_amount: number;
  store_share_amount: number;
  consignor_share_amount: number;
  store_fault_units: number;
  store_fault_amount: number;
}

export type PartnerSales = SalesFigures & {
  partner_org_id: string;
  partner_name: string;
  paid_amount: number;
};

export type ProductSales = SalesFigures & {
  product_id: string | null;
  product_name: string;
  partner_name: string;
};

export interface SalesReport {
  side: Side;
  timezone: string;
  period: Period;
  totals: SalesFigures & { paid_amount: number };
  partners: PartnerSales[];
  products: ProductSales[];
  days: (SalesFigures & { date: string })[];
}

export interface SettlementFigures {
  count: number;
  amount_due: number;
  paid_amount: number;
  unpaid_amount: number;
  compensation_amount: number;
}

export type AgingBucket = 'NOT_DUE' | 'DAYS_1_7' | 'DAYS_8_30' | 'OVER_30' | 'DISPUTED';

export interface SettlementReport {
  timezone: string;
  period: Period;
  as_of: string;
  totals: SettlementFigures;
  statuses: (SettlementFigures & { status: string })[];
  overdue: SettlementFigures;
  partners: (SettlementFigures & {
    partner_org_id: string;
    partner_name: string;
    overdue_amount: number;
  })[];
  aging: { bucket: AgingBucket; count: number; amount: number }[];
}

export interface DisputeReport {
  timezone: string;
  period: Period;
  opened: number;
  resolved: number;
  running: number;
  average_resolution_hours: number | null;
  outcomes: { status: string; count: number }[];
}

export interface JastipFigures {
  orders: number;
  running_orders: number;
  completed_orders: number;
  cancelled_orders: number;
  expired_orders: number;
  defaulted_orders: number;
  compensation_amount: number;
  goods_amount: number;
  fee_amount: number;
  shipping_amount: number;
  refund_amount: number;
}

export interface JastipReport {
  timezone: string;
  period: Period;
  totals: JastipFigures;
  sessions: (JastipFigures & { id: string; code: string; title: string; status: string })[];
}

export interface SpendingFigures {
  paid_amount: number;
  refunded_amount: number;
  spent_amount: number;
}

export interface SpendingReport {
  timezone: string;
  period: Period;
  totals: SpendingFigures & { held_amount: number };
  jastipers: (SpendingFigures & {
    jastiper_org_id: string;
    jastiper_name: string;
    held_amount: number;
  })[];
  months: (SpendingFigures & { month: string })[];
}

export type RangeField = 'from' | 'to' | 'preset';
export type RangeErrors = Partial<Record<RangeField, string>>;

export interface RangeState {
  errors: RangeErrors;
  period: Period | null;
}

export type TabKey =
  'penjualan' | 'harian' | 'setoran' | 'sanggahan' | 'jastip' | 'pengeluaran' | 'pembukuan';

export type Loading<T> = Promise<ListResult<T>>;

export type ReportLoads = Partial<{
  penjualan: Loading<SalesReport>;
  harian: Loading<SalesReport>;
  setoran: Loading<SettlementReport>;
  sanggahan: Loading<DisputeReport>;
  jastip: Loading<JastipReport>;
  pengeluaran: Loading<SpendingReport>;
  pembukuan: Promise<Book | null>;
}>;
