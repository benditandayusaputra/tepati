import { describe, expect, it } from 'vitest';
import { filterRows } from '#lib/domain/tabel.ts';
import { buyerRows, groupCounts, incomingRows, toTableRow } from './pesanan';
import type { JastiperOrderRow, RunningOrder } from './types';

const ZONE = 'Asia/Jakarta';

function incoming(overrides: Partial<JastiperOrderRow>): JastiperOrderRow {
  return {
    id: 'o1',
    number: 'JP-202612-0001',
    status: 'ACTIVE',
    session_id: 's1',
    session_title: 'Jastip Malang ke Jakarta',
    buyer_name: 'Dimas Saputra',
    estimate_total: 254000,
    bill_total: null,
    agreed_at: '2026-12-01T03:00:00Z',
    refund_due_at: null,
    is_refund_overdue: false,
    pending_payments: 0,
    held: 0,
    ...overrides,
  };
}

function running(status: string): RunningOrder {
  return {
    id: status,
    number: `JP-${status}`,
    status,
    session_title: 'Jastip Bandung',
    jastiper_name: 'Jastip Bima',
    estimate_total: 100000,
    bill_total: null,
    agreed_at: '2026-12-01T03:00:00Z',
    bill_issued_at: null,
    shipped_at: null,
    received_at: null,
  };
}

describe('FR-JST-23 daftar pesanan', () => {
  it('FR-JST-23 pesanan dikelompokkan berjalan, selesai, batal', () => {
    const statuses = ['AGREED', 'FULFILLING', 'COMPLETED', 'CANCELLED', 'DEFAULTED', 'EXPIRED'];
    const rows = buyerRows(statuses.map(running), ZONE);
    expect(groupCounts(rows)).toEqual({ berjalan: 2, selesai: 1, batal: 3 });
    expect(rows[0]).toMatchObject({ title: 'Jastip Bima', detail: 'Jastip Bandung' });
  });

  it('FR-JST-23 chip uang menunggu dan pengembalian lewat tempo', () => {
    const [waiting, overdue, due] = incomingRows(
      [
        incoming({ pending_payments: 1 }),
        incoming({ id: 'o2', is_refund_overdue: true, refund_due_at: '2026-12-02T03:00:00Z' }),
        incoming({ id: 'o3', refund_due_at: '2026-12-14T03:00:00Z' }),
      ],
      ZONE,
    );
    expect(waiting?.chips.map((chip) => chip.label)).toContain('Uang menunggu konfirmasi');
    expect(overdue?.chips.at(-1)).toEqual({ label: 'Pengembalian lewat tempo', tone: 'bahaya' });
    expect(due?.chips.at(-1)?.label).toMatch(/^Kembalikan dana sebelum .*14 Des/);
  });

  it('FR-JST-23 baris tabel memuat nomor, pemesan, dan sesi untuk pencarian', () => {
    const rows = incomingRows([incoming({}), incoming({ id: 'o2', buyer_name: 'Ayu' })], ZONE);
    const table = rows.map(toTableRow);
    expect(filterRows(table, 'dimas').map((row) => row.key)).toEqual(['o1']);
    expect(filterRows(table, 'malang')).toHaveLength(2);
    expect(filterRows(table, '0001')).toHaveLength(2);
  });
});
