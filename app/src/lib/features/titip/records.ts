import type { PricingModel, Side } from './types';

export type DropStatus =
  | 'RECORDED'
  | 'IN_TRANSIT'
  | 'ARRIVED'
  | 'CONFIRMED'
  | 'DISPUTED'
  | 'RESOLVED'
  | 'CANCELLED'
  | 'FAILED';

export interface DropSummary {
  id: string;
  number: string;
  status: DropStatus;
  recorder_side: Side;
  occurred_at: string;
  partnership_id: string;
  partner_name: string;
  delivery_method: string;
  qty_declared: number;
  store_timezone: string;
}

export interface DropItem {
  product_id: string;
  product_name: string;
  unit: string;
  expiry_date: string | null;
  qty_declared: number;
  qty_received: number | null;
  condition: string;
  retail_price: number;
}

export interface DropEvent {
  kind: string;
  at: string;
  payload: Record<string, unknown>;
  seal_code: string;
}

export interface DropEvidence {
  stage: string;
  file_id: string;
  at: string;
  distance_bucket: string;
}

export interface DropDetail extends DropSummary {
  my_side: Side;
  consignor_name: string;
  store_name: string;
  courier: { name: string; service: string; ref: string };
  dispatched_at: string | null;
  arrived_at: string | null;
  arrival_method: string;
  distance_bucket: string;
  confirm_method: string;
  confirmed_at: string | null;
  confirmed_by_name: string;
  received_at: string;
  items: DropItem[];
  events: DropEvent[];
  evidence: DropEvidence[];
  can_confirm: boolean;
  can_cancel: boolean;
  can_receive: boolean;
  can_mark_arrived: boolean;
  deemed_at: string | null;
  transit_task_at: string | null;
}

export interface DropTerm {
  product_id: string;
  product_name: string;
  shelf_life_days: number | null;
  pricing_model: PricingModel;
  retail_price: number;
  deposit_price: number | null;
  commission_bps: number | null;
}

export interface DropForm {
  partnership_id: string;
  status: string;
  consignor_name: string;
  store_name: string;
  store_timezone: string;
  terms: DropTerm[];
}

export interface CountSheetLine {
  product_id: string;
  product_name: string;
  unit: string;
  recorded_qty: number;
  terms: {
    pricing_model: PricingModel;
    retail_price: number;
    deposit_price: number;
    commission_bps: number;
  };
  store_fault_closure: string;
}

export interface CountSheet {
  partnership_id: string;
  partner_name: string;
  my_side: Side;
  settlement_schedule: string;
  pending_waybills: number;
  lines: CountSheetLine[];
}

export interface CountSummary {
  id: string;
  number: string;
  status: 'RECORDED' | 'CONFIRMED' | 'DISPUTED' | 'RESOLVED';
  recorder_side: Side;
  occurred_at: string;
  partnership_id: string;
  partner_name: string;
  sold_qty: number;
  store_timezone: string;
}

export interface CountDetail extends CountSummary {
  my_side: Side;
  consignor_name: string;
  store_name: string;
  confirm_method: string;
  lines: {
    product_id: string;
    product_name: string;
    unit: string;
    recorded_qty: number;
    remaining_qty: number;
    returned_qty: number;
    sold_qty: number;
    return_reason: string;
    gross_amount: number;
    store_amount: number;
    consignor_amount: number;
  }[];
  gross_amount: number;
  store_amount: number;
  consignor_amount: number;
  settlement_id: string | null;
  settlement_number: string;
  can_decide: boolean;
  deemed_at: string | null;
}

export interface SettlementSummary {
  id: string;
  number: string;
  status: 'ISSUED' | 'PARTIALLY_PAID' | 'PAID' | 'DISPUTED' | 'REPLACED' | 'VOID';
  partnership_id: string;
  partner_name: string;
  my_side: Side;
  amount_due: number;
  paid_total: number;
  remaining: number;
  due_date: string;
  issued_at: string;
  is_overdue: boolean;
  store_timezone: string;
}

export interface Payment {
  id: string;
  amount: number;
  method: 'CASH' | 'BANK_TRANSFER' | 'QRIS';
  paid_on: string;
  proof_file_id: string | null;
  status: 'PENDING_CONFIRMATION' | 'CONFIRMED' | 'REJECTED';
  confirm_method: string;
  rejection_reason: string;
  recorder_side: Side;
  created_at: string;
  deemed_at: string;
}

export interface SettlementDetail extends SettlementSummary {
  consignor_name: string;
  store_name: string;
  schedule: string;
  gross_amount: number;
  store_amount: number;
  consignor_amount: number;
  charges_total: number;
  credit_applied: number;
  pending_total: number;
  lines: {
    product_name: string;
    pricing_model: PricingModel;
    retail_price: number;
    qty: number;
    gross_amount: number;
    store_amount: number;
    consignor_amount: number;
  }[];
  kind: string;
  counts: {
    id: string;
    number: string;
    occurred_at: string;
    status: string;
    recorder_side: Side;
    deemed_at: string;
    can_reject: boolean;
  }[];
  adjustments: { dispute_number: string; amount: number }[];
  charges: { kind: string; source_id: string; amount: number; at: string }[];
  related: {
    id: string;
    number: string;
    kind: string;
    status: string;
    amount_due: number;
    is_parent: boolean;
  }[];
  can_dispute: boolean;
  payments: Payment[];
  payment_methods: {
    method: string;
    bank_name: string;
    account_holder: string;
    cooling_until: string | null;
  }[];
  can_record_payment: boolean;
  can_receive_cash: boolean;
  can_write_off: boolean;
}

export interface Task {
  kind: string;
  group: string;
  title: string;
  partner_name: string;
  amount: number;
  due_at: string;
  consequence: string;
  link: string;
  is_waiting: boolean;
}

export interface TaskInbox {
  tasks: Task[];
  open_count: number;
  server_time: string;
}

export interface AppNotification {
  id: string;
  type: string;
  urgency: 'NORMAL' | 'URGENT';
  title: string;
  body: string;
  link: string;
  read_at: string | null;
  created_at: string;
}

export interface ListEntry {
  id: string;
  href: string;
  title: string;
  number: string;
  detail: string;
  at: string;
}
