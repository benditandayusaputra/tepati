export interface JastipSession {
  id: string;
  code: string;
  title: string;
  description: string;
  jastiper_name: string;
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
  shipping_estimate: number;
  shipping_cap: number;
  deposit_bps: number;
  order_quota: number;
  status: string;
}

export interface CatalogItem {
  id: string;
  name: string;
  place: string;
  estimate: number;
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

export interface OrderPayment {
  id: string;
  kind: 'PAYMENT' | 'REFUND';
  amount: number;
  method: string;
  status: string;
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
  review: { rating: number; comment: string } | null;
  is_buyer: boolean;
}
