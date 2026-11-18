import { describe, expect, it } from 'vitest';
import { sortRows } from '#lib/domain/tabel.ts';
import { payment } from './testing';
import type { JastipMoney, JastiperOrderRow, PaymentRow } from './types';
import { heldTable, paymentTable, pendingFigures, runningBalances } from './uang';

function row(overrides: Partial<PaymentRow>): PaymentRow {
  return {
    ...payment(overrides),
    order_id: 'o1',
    order_number: overrides.order_number ?? 'JP-202612-0001',
    buyer_name: 'Dimas Saputra',
    session_title: 'Jastip Malang',
  };
}

function money(payments: PaymentRow[]): JastipMoney {
  return { refunds_owed: [], payments, held_orders: [] };
}

describe('FR-JST-33 uang jastip', () => {
  it('FR-JST-33 menunggu konfirmasi hanya pembayaran', () => {
    const figures = pendingFigures(
      money([
        row({ id: 'a', status: 'PENDING_CONFIRMATION', amount: 127000 }),
        row({ id: 'b', status: 'PENDING_CONFIRMATION', kind: 'REFUND', amount: 64000 }),
        row({ id: 'c', status: 'CONFIRMED', amount: 86000 }),
      ]),
    );
    expect(figures).toEqual({ amount: 127000, count: 1 });
  });

  it('FR-JST-33 tabel riwayat diurutkan dengan nilai mentah', () => {
    const table = paymentTable(
      [
        row({ id: 'a', amount: 9000, created_at: '2026-12-02T03:00:00Z' }),
        row({ id: 'b', amount: 86000, created_at: '2026-12-01T03:00:00Z' }),
      ],
      'Asia/Jakarta',
    );
    const byAmount = sortRows(table.rows, { key: 'jumlah', direction: 'descending' });
    expect(byAmount.map((item) => item.key)).toEqual(['b', 'a']);
    const byDate = sortRows(table.rows, { key: 'tanggal', direction: 'ascending' });
    expect(byDate.map((item) => item.key)).toEqual(['b', 'a']);
    expect(table.rows[0]?.cells.jenis).toBe('Pembayaran');
  });
});

describe('FR-JST-33 saldo dan dana titipan', () => {
  it('FR-JST-33 saldo berjalan hanya menghitung yang dikonfirmasi', () => {
    const balances = runningBalances([
      payment({ amount: 127000 }),
      payment({ amount: 86000, status: 'REJECTED' }),
      payment({ amount: 86000, status: 'PENDING_CONFIRMATION' }),
      payment({ kind: 'REFUND', amount: 27000 }),
    ]);
    expect(balances).toEqual([127000, 127000, 127000, 100000]);
  });

  it('FR-JST-02 dana titipan per pesanan', () => {
    const held: JastiperOrderRow = {
      id: 'o1',
      number: 'JP-1',
      status: 'ACTIVE',
      session_id: 's1',
      session_title: 'Jastip A',
      buyer_name: 'Ayu',
      estimate_total: 105500,
      bill_total: null,
      agreed_at: '2026-12-01T03:00:00Z',
      refund_due_at: null,
      is_refund_overdue: false,
      pending_payments: 0,
      held: 64000,
    };
    const table = heldTable([held]);
    expect(table.columns.map((column) => column.label)).toEqual([
      'Pesanan',
      'Pemesan',
      'Sesi',
      'Dipakai',
    ]);
    expect(table.rows[0]?.cells.dipakai).toBe('Rp64.000');
    expect(table.rows[0]?.sortValues?.dipakai).toBe(64000);
  });
});
