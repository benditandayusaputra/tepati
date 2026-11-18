import { formatRupiah } from '#lib/domain/rupiah.ts';
import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
import { formatDateTimeInZone } from '#lib/domain/zones.ts';
import { PAYMENT_KIND, PAYMENT_METHODS, PAYMENT_STATUS } from './labels';
import type { JastipMoney, JastiperOrderRow, OrderPayment, PaymentRow } from './types';

export interface MoneyTable {
  columns: TableColumn[];
  rows: TableRow[];
}

const PENDING = 'PENDING_CONFIRMATION';
const CONFIRMED = 'CONFIRMED';

export function pendingPayments(money: JastipMoney): PaymentRow[] {
  return money.payments.filter((item) => item.kind === 'PAYMENT' && item.status === PENDING);
}

export function pendingFigures(money: JastipMoney): { amount: number; count: number } {
  const pending = pendingPayments(money);
  return { amount: pending.reduce((sum, item) => sum + item.amount, 0), count: pending.length };
}

const PAYMENT_COLUMNS: TableColumn[] = [
  { key: 'tanggal', label: 'Tanggal' },
  { key: 'pesanan', label: 'Pesanan' },
  { key: 'pemesan', label: 'Pemesan' },
  { key: 'jenis', label: 'Jenis' },
  { key: 'cara', label: 'Cara' },
  { key: 'status', label: 'Status' },
  { key: 'jumlah', label: 'Jumlah', isNumeric: true },
];

export function paymentTable(payments: PaymentRow[], timezone: string): MoneyTable {
  const rows = payments.map((item) => ({
    key: item.id,
    cells: {
      tanggal: formatDateTimeInZone(item.created_at, timezone),
      pesanan: item.order_number,
      pemesan: item.buyer_name,
      jenis: PAYMENT_KIND[item.kind] ?? item.kind,
      cara: PAYMENT_METHODS[item.method] ?? item.method,
      status: PAYMENT_STATUS[item.status] ?? item.status,
      jumlah: formatRupiah(item.amount),
    },
    sortValues: { tanggal: Date.parse(item.created_at), jumlah: item.amount },
  }));
  return { columns: PAYMENT_COLUMNS, rows };
}

const HELD_COLUMNS: TableColumn[] = [
  { key: 'pesanan', label: 'Pesanan' },
  { key: 'pemesan', label: 'Pemesan' },
  { key: 'sesi', label: 'Sesi' },
  { key: 'dipakai', label: 'Dipakai', isNumeric: true },
];

export function heldTable(orders: JastiperOrderRow[]): MoneyTable {
  const rows = orders.map((order) => ({
    key: order.id,
    cells: {
      pesanan: order.number,
      pemesan: order.buyer_name,
      sesi: order.session_title,
      dipakai: formatRupiah(order.held),
    },
    sortValues: { dipakai: order.held },
  }));
  return { columns: HELD_COLUMNS, rows };
}

const SIGN: Record<string, number> = { PAYMENT: 1, REFUND: -1 };

export function runningBalances(payments: OrderPayment[]): number[] {
  let balance = 0;
  return payments.map((item) => {
    if (item.status === CONFIRMED) balance += (SIGN[item.kind] ?? 0) * item.amount;
    return balance;
  });
}
