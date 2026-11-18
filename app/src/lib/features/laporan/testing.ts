import type { Side } from '#lib/features/dasbor/types.ts';
import type {
  DisputeReport,
  JastipFigures,
  JastipReport,
  SalesFigures,
  SalesReport,
  SettlementFigures,
  SettlementReport,
  SpendingReport,
} from './types';

export const PERIOD = { from: '2026-11-15', to: '2026-11-17' };

export function figures(overrides: Partial<SalesFigures> = {}): SalesFigures {
  return {
    units_received: 10,
    units_sold: 4,
    units_returned: 1,
    returned_bps: 1000,
    gross_amount: 8000,
    store_share_amount: 1000,
    consignor_share_amount: 7000,
    store_fault_units: 0,
    store_fault_amount: 0,
    ...overrides,
  };
}

const ZERO = figures({
  units_received: 0,
  units_sold: 0,
  units_returned: 0,
  returned_bps: 0,
  gross_amount: 0,
  store_share_amount: 0,
  consignor_share_amount: 0,
});

export function salesReport(side: Side = 'STORE'): SalesReport {
  return {
    side,
    timezone: 'Asia/Makassar',
    period: PERIOD,
    totals: { ...figures(), paid_amount: 5000 },
    partners: [
      { ...figures(), partner_org_id: 'p1', partner_name: 'Roti Mas Anton', paid_amount: 5000 },
    ],
    products: [
      {
        ...figures(),
        product_id: 'x1',
        product_name: 'Roti Manis',
        partner_name: 'Roti Mas Anton',
      },
      {
        ...ZERO,
        store_share_amount: 1750,
        consignor_share_amount: -1750,
        product_id: null,
        product_name: '',
        partner_name: 'Roti Mas Anton',
      },
    ],
    days: [
      { ...ZERO, date: '2026-11-15' },
      { ...ZERO, date: '2026-11-16' },
      { ...figures(), date: '2026-11-17' },
    ],
  };
}

export function emptySalesReport(side: Side = 'STORE'): SalesReport {
  return {
    ...salesReport(side),
    totals: { ...ZERO, paid_amount: 0 },
    partners: [],
    products: [],
    days: [],
  };
}

function settlementFigures(overrides: Partial<SettlementFigures> = {}): SettlementFigures {
  return {
    count: 0,
    amount_due: 0,
    paid_amount: 0,
    unpaid_amount: 0,
    compensation_amount: 0,
    ...overrides,
  };
}

export function settlementReport(overdueCount = 0): SettlementReport {
  const issued = settlementFigures({ count: 1, amount_due: 7000, unpaid_amount: 7000 });
  return {
    timezone: 'Asia/Makassar',
    period: PERIOD,
    as_of: '2026-11-17',
    totals: { ...issued, compensation_amount: 5000 },
    statuses: [
      { ...issued, status: 'ISSUED' },
      { ...settlementFigures(), status: 'PARTIALLY_PAID' },
      { ...settlementFigures(), status: 'PAID' },
      { ...settlementFigures(), status: 'DISPUTED' },
    ],
    overdue: overdueCount > 0 ? { ...issued, count: overdueCount } : settlementFigures(),
    partners: [
      {
        ...issued,
        compensation_amount: 5000,
        partner_org_id: 'p1',
        partner_name: 'Roti Mas Anton',
        overdue_amount: 0,
      },
    ],
    aging: [
      { bucket: 'NOT_DUE', count: 1, amount: 7000 },
      { bucket: 'DAYS_1_7', count: 0, amount: 0 },
      { bucket: 'DAYS_8_30', count: 0, amount: 0 },
      { bucket: 'OVER_30', count: 0, amount: 0 },
      { bucket: 'DISPUTED', count: 0, amount: 0 },
    ],
  };
}

export function disputeReport(average: number | null = null): DisputeReport {
  return {
    timezone: 'Asia/Makassar',
    period: PERIOD,
    opened: 3,
    resolved: 1,
    running: 2,
    average_resolution_hours: average,
    outcomes: [
      { status: 'WITHDRAWN', count: 1 },
      { status: 'OPEN', count: 2 },
    ],
  };
}

function jastipFigures(overrides: Partial<JastipFigures> = {}): JastipFigures {
  return {
    orders: 2,
    running_orders: 1,
    completed_orders: 1,
    cancelled_orders: 0,
    expired_orders: 0,
    defaulted_orders: 0,
    compensation_amount: 0,
    goods_amount: 150000,
    fee_amount: 15000,
    shipping_amount: 48000,
    refund_amount: 0,
    ...overrides,
  };
}

export function jastipReport(): JastipReport {
  const session = jastipFigures({ defaulted_orders: 1, compensation_amount: 15000, orders: 3 });
  return {
    timezone: 'Asia/Jakarta',
    period: PERIOD,
    totals: session,
    sessions: [
      {
        ...session,
        id: 's1',
        code: 'SBY-1124',
        title: 'Titip oleh-oleh Surabaya',
        status: 'COMPLETED',
      },
    ],
  };
}

export function spendingReport(): SpendingReport {
  const money = { paid_amount: 500000, refunded_amount: 50000, spent_amount: 450000 };
  return {
    timezone: 'Asia/Jakarta',
    period: PERIOD,
    totals: { ...money, held_amount: 250000 },
    jastipers: [
      { ...money, jastiper_org_id: 'j1', jastiper_name: 'Jastip Laras', held_amount: 250000 },
    ],
    months: [{ ...money, month: '2026-11' }],
  };
}
