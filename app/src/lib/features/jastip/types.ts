import type { JastiperSummary, RunningOrder } from '#lib/features/dasbor/types.ts';

export type { JastiperSummary, RunningOrder };

export interface JastipSession {
  id: string;
  code: string;
  title: string;
  description: string;
  jastiper_name: string;
  jastiper_slug: string;
  timezone: string;
  order_deadline: string;
  shop_start: string;
  shop_end: string;
  arrive_from: string;
  arrive_to: string;
  handover: string;
  schemes: string[];
  fee_model: string;
  fee_bps: number;
  shipping_model: string;
  shipping_flat: number;
  shipping_estimate: number;
  shipping_cap: number;
  deposit_bps: number;
  order_quota: number;
  unit_quota: number;
  status: string;
}

export interface Rating {
  average_tenths: number;
  count: number;
}

export type SessionCard = JastipSession & {
  tier: number;
  orders_left: number;
  trust_left: number;
  rating: Rating | null;
  city_name: string;
  location: { latitude: number; longitude: number };
  photo_file_ids: string[] | null;
  distance_km: number | null;
  distance_label: string;
};

export interface CatalogItem {
  id: string;
  name: string;
  place: string;
  estimate: number;
  per_buyer_limit: number;
}

export interface PublicSession {
  session: JastipSession;
  items: CatalogItem[];
  trust_limit: number;
  trust_held: number;
  is_frozen: boolean;
  is_open: boolean;
  orders_left: number;
  units_left: number;
}

export interface OrderSummary {
  id: string;
  number: string;
  status: string;
  estimate_total: number;
  bill_total: number | null;
  name: string;
}

export interface SessionActions {
  can_adjust: boolean;
  can_close: boolean;
  can_cancel: boolean;
}

export interface SessionDetail {
  detail: PublicSession;
  orders: OrderSummary[];
  actions: SessionActions;
}

export interface JastipDashboard {
  trust_limit: number;
  trust_held: number;
  is_frozen: boolean;
  sessions: JastipSession[];
}

export interface OrderLine {
  id: string;
  name: string;
  qty: number;
  estimate: number;
  cap: number;
  status: string;
  bought_qty: number;
  line_total: number;
  approval_total: number | null;
  approval_due_at: string | null;
  note: string;
}

export type PaymentKind = 'PAYMENT' | 'REFUND';

export interface OrderPayment {
  id: string;
  kind: PaymentKind;
  amount: number;
  method: string;
  status: string;
  proof_file_id: string | null;
  reject_reason: string;
  created_at: string;
  reviewed_at: string | null;
}

export type CancelCode = 'BUYER' | 'JASTIPER' | 'LATE';

export interface DefaultPreview {
  fee: number;
  compensation: number;
  withheld: number;
  refund: number;
}

export interface OrderActions {
  cancel_kind: CancelCode | null;
  late_from: string | null;
  can_default: boolean;
  default_opens_at: string | null;
  default_preview: DefaultPreview | null;
  can_review: boolean;
  review_until: string | null;
  can_reply: boolean;
}

export interface OrderReview {
  rating: number;
  comment: string;
  created_at: string;
  reply: string;
  replied_at: string | null;
  can_edit: boolean;
}

export interface JastipOrder {
  id: string;
  number: string;
  status: string;
  session: JastipSession;
  buyer_name: string;
  scheme: string;
  estimate_total: number;
  max_total: number;
  upfront: number;
  bill_number: string;
  bill: { goods: number; fee: number; shipping: number; total: number } | null;
  is_bill_approved: boolean;
  courier: string;
  tracking: string;
  is_shipped: boolean;
  is_received: boolean;
  refund_due_at: string | null;
  is_refund_overdue: boolean;
  lines: OrderLine[];
  payments: OrderPayment[];
  paid_net: number;
  obligation: number;
  refund_owed: number;
  review: OrderReview | null;
  is_buyer: boolean;
  agreed_at: string;
  upfront_due_at: string | null;
  bill_issued_at: string | null;
  bill_approved_at: string | null;
  shipped_at: string | null;
  received_at: string | null;
  ended_at: string | null;
  cancel_code: CancelCode | null;
  cancel_note: string;
  default_fee: number;
  default_compensation: number;
  actions: OrderActions;
}

export interface JastiperOrderRow {
  id: string;
  number: string;
  status: string;
  session_id: string;
  session_title: string;
  buyer_name: string;
  estimate_total: number;
  bill_total: number | null;
  agreed_at: string;
  refund_due_at: string | null;
  is_refund_overdue: boolean;
  pending_payments: number;
  held: number;
}

export interface RefundOwedRow {
  order_id: string;
  number: string;
  buyer_name: string;
  amount: number;
  due_at: string | null;
  is_overdue: boolean;
}

export type PaymentRow = OrderPayment & {
  order_id: string;
  order_number: string;
  buyer_name: string;
  session_title: string;
};

export interface JastipMoney {
  refunds_owed: RefundOwedRow[];
  payments: PaymentRow[];
  held_orders: JastiperOrderRow[];
}

export interface ShoppingLine {
  id: string;
  order_id: string;
  order_number: string;
  order_status: string;
  buyer_name: string;
  place: string;
  name: string;
  qty: number;
  cap: number;
  status: string;
  bought_qty: number;
  line_total: number;
  approval_total: number | null;
  approval_due_at: string | null;
  note: string;
}

export interface ShoppingView {
  session: JastipSession;
  is_recording_open: boolean;
  lines: ShoppingLine[];
}

export interface PublicReview {
  rating: number;
  comment: string;
  reply: string;
  created_at: string;
  replied_at: string | null;
}

export interface PublicJastiper {
  name: string;
  slug: string;
  city_name: string;
  bio: string;
  tier: number;
  trust_limit: number;
  trust_held: number;
  is_frozen: boolean;
  rating: Rating | null;
  reviews: PublicReview[];
  sessions: SessionCard[];
  whatsapp: string;
  logo_file_id: string | null;
  photo_file_ids: string[] | null;
  joined_at: string;
  location: { latitude: number; longitude: number };
}
