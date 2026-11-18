import { formatRupiah } from '#lib/domain/rupiah.ts';
import type { TableRow } from '#lib/domain/tabel.ts';
import { formatDateInZone } from '#lib/domain/zones.ts';
import type { KpiTone } from '#lib/ui/types.ts';
import { ORDER_STATUS } from './labels';
import type { JastiperOrderRow, OrderSummary, RunningOrder } from './types';

export type OrderGroup = 'berjalan' | 'selesai' | 'batal';

export const ORDER_GROUPS: OrderGroup[] = ['berjalan', 'selesai', 'batal'];

export const ORDER_GROUP: Record<string, OrderGroup> = {
  AGREED: 'berjalan',
  ACTIVE: 'berjalan',
  BILLED: 'berjalan',
  FULFILLING: 'berjalan',
  COMPLETED: 'selesai',
  CANCELLED: 'batal',
  EXPIRED: 'batal',
  DEFAULTED: 'batal',
};

export interface ChipModel {
  label: string;
  tone: KpiTone;
}

export interface OrderRow {
  id: string;
  number: string;
  status: string;
  group: OrderGroup;
  title: string;
  detail: string;
  amount: string;
  date: string;
  sessionID: string;
  chips: ChipModel[];
}

export const ORDER_CHIPS = {
  pending: 'Uang menunggu konfirmasi',
  overdue: 'Pengembalian lewat tempo',
  refundBefore: (date: string) => `Kembalikan dana sebelum ${date}`,
};

function statusChip(status: string): ChipModel {
  return { label: ORDER_STATUS[status] ?? status, tone: 'umum' };
}

function moneyChips(order: JastiperOrderRow, timezone: string): ChipModel[] {
  const chips: ChipModel[] = [];
  if (order.pending_payments > 0) chips.push({ label: ORDER_CHIPS.pending, tone: 'peringatan' });
  if (order.is_refund_overdue) chips.push({ label: ORDER_CHIPS.overdue, tone: 'bahaya' });
  else if (order.refund_due_at) {
    const date = formatDateInZone(order.refund_due_at, timezone);
    chips.push({ label: ORDER_CHIPS.refundBefore(date), tone: 'peringatan' });
  }
  return chips;
}

export function incomingRows(orders: JastiperOrderRow[], timezone: string): OrderRow[] {
  return orders.map((order) => ({
    id: order.id,
    number: order.number,
    status: order.status,
    group: ORDER_GROUP[order.status] ?? 'berjalan',
    title: order.session_title,
    detail: order.buyer_name,
    amount: formatRupiah(order.bill_total ?? order.estimate_total),
    date: formatDateInZone(order.agreed_at, timezone),
    sessionID: order.session_id,
    chips: [statusChip(order.status), ...moneyChips(order, timezone)],
  }));
}

export function buyerRows(orders: RunningOrder[], timezone: string): OrderRow[] {
  return orders.map((order) => ({
    id: order.id,
    number: order.number,
    status: order.status,
    group: ORDER_GROUP[order.status] ?? 'berjalan',
    title: order.jastiper_name,
    detail: order.session_title,
    amount: formatRupiah(order.bill_total ?? order.estimate_total),
    date: formatDateInZone(order.agreed_at, timezone),
    sessionID: '',
    chips: [statusChip(order.status)],
  }));
}

export function sessionOrderRows(orders: OrderSummary[]): OrderRow[] {
  return orders.map((order) => ({
    id: order.id,
    number: order.number,
    status: order.status,
    group: ORDER_GROUP[order.status] ?? 'berjalan',
    title: order.name,
    detail: '',
    amount: formatRupiah(order.bill_total ?? order.estimate_total),
    date: '',
    sessionID: '',
    chips: [statusChip(order.status)],
  }));
}

export function groupCounts(rows: OrderRow[]): Record<OrderGroup, number> {
  const counts: Record<OrderGroup, number> = { berjalan: 0, selesai: 0, batal: 0 };
  for (const row of rows) counts[row.group] += 1;
  return counts;
}

export function toTableRow(row: OrderRow): TableRow {
  return { key: row.id, cells: { number: row.number, title: row.title, detail: row.detail } };
}
