import type { JastipOrder, JastipSession, OrderActions, OrderPayment } from './types';

const SESSION: JastipSession = {
  id: 's1',
  code: 'AB12CD34',
  title: 'Jastip Malang ke Jakarta',
  description: '',
  jastiper_name: 'Jastip Mbak Laras',
  jastiper_slug: '',
  timezone: 'Asia/Jakarta',
  order_deadline: '2026-12-01T03:00:00Z',
  shop_start: '2026-12-02T03:00:00Z',
  shop_end: '2026-12-03T03:00:00Z',
  arrive_from: '2026-12-04',
  arrive_to: '2026-12-06',
  handover: 'EXPEDITION',
  schemes: ['DEPOSIT'],
  fee_model: 'PERCENT',
  fee_bps: 1000,
  shipping_model: 'ACTUAL_CAPPED',
  shipping_flat: 0,
  shipping_estimate: 45000,
  shipping_cap: 55000,
  deposit_bps: 5000,
  order_quota: 15,
  unit_quota: 100,
  status: 'OPEN',
};

const NO_ACTIONS: OrderActions = {
  cancel_kind: null,
  late_from: null,
  can_default: false,
  default_opens_at: null,
  default_preview: null,
  can_review: false,
  review_until: null,
  can_reply: false,
};

const NO_TIMES = {
  bill_issued_at: null,
  bill_approved_at: null,
  shipped_at: null,
  received_at: null,
  ended_at: null,
};

export function payment(overrides: Partial<OrderPayment> = {}): OrderPayment {
  return {
    id: 'p1',
    kind: 'PAYMENT',
    amount: 127000,
    method: 'BANK_TRANSFER',
    status: 'CONFIRMED',
    proof_file_id: null,
    reject_reason: '',
    created_at: '2026-12-01T04:00:00Z',
    reviewed_at: '2026-12-01T05:00:00Z',
    ...overrides,
  };
}

export function order(overrides: Partial<JastipOrder> = {}): JastipOrder {
  return {
    id: 'o1',
    number: 'JP-202612-0001',
    status: 'AGREED',
    session: SESSION,
    buyer_name: 'Dimas Saputra',
    scheme: 'DEPOSIT',
    estimate_total: 254000,
    max_total: 290400,
    upfront: 127000,
    bill_number: '',
    bill: null,
    is_bill_approved: false,
    courier: '',
    tracking: '',
    is_shipped: false,
    is_received: false,
    refund_due_at: null,
    is_refund_overdue: false,
    lines: [],
    payments: [],
    paid_net: 0,
    obligation: 127000,
    refund_owed: 0,
    review: null,
    is_buyer: true,
    agreed_at: '2026-12-01T03:00:00Z',
    upfront_due_at: '2026-12-01T15:00:00Z',
    ...NO_TIMES,
    cancel_code: null,
    cancel_note: '',
    default_fee: 0,
    default_compensation: 0,
    actions: NO_ACTIONS,
    ...overrides,
  };
}
