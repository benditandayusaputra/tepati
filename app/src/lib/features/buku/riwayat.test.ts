import { describe, expect, it } from 'vitest';
import { sortRows } from '#lib/domain/tabel.ts';
import { ledgerHref, movementRows, scheduleRows, trialRows } from './riwayat';
import type { MovementRow } from './types-laporan';

describe('FR-AKT-11 jadwal penyusutan', () => {
  it('status diposting, belum, dan rencana', () => {
    const rows = scheduleRows([
      {
        month: '2026-11',
        charge: 125000,
        accumulated: 125000,
        book_value: 5875000,
        status: 'POSTED',
      },
      {
        month: '2026-12',
        charge: 125000,
        accumulated: 250000,
        book_value: 5750000,
        status: 'UNPOSTED',
      },
      {
        month: '2027-01',
        charge: 125000,
        accumulated: 375000,
        book_value: 5625000,
        status: 'PLANNED',
      },
    ]);
    expect(rows.map((row) => row.cells.status)).toEqual([
      'Diposting',
      'Belum diposting',
      'Rencana',
    ]);
    expect(rows[0]?.cells).toMatchObject({ bulan: 'November 2026', nilai: 'Rp5.875.000' });
  });
});

const MOVEMENTS: MovementRow[] = [
  {
    id: 'm1',
    date: '2026-11-02',
    kind: 'PURCHASE',
    qty: 25000,
    value: 312500,
    packs: 1,
    pack_content: 25000,
    balance_qty: 25000,
    balance_value: 312500,
    entry_id: 'e1',
    production_id: null,
  },
  {
    id: 'm2',
    date: '2026-11-03',
    kind: 'PRODUCTION_USE',
    qty: -1000,
    value: -12500,
    packs: null,
    pack_content: null,
    balance_qty: 24000,
    balance_value: 300000,
    entry_id: 'e2',
    production_id: 'p1',
  },
];

describe('FR-AKT-10 riwayat bahan', () => {
  it('jumlah dan sisa memakai satuan, urut angka', () => {
    const rows = movementRows(MOVEMENTS, 'gram');
    expect(rows[0]?.cells).toMatchObject({
      jenis: 'Pembelian',
      jumlah: '25.000 gram',
      sisa: '25.000 gram',
    });
    expect(rows[1]?.cells.jumlah).toBe('-1.000 gram');
    const sorted = sortRows(rows, { key: 'nilai', direction: 'ascending' });
    expect(sorted[0]?.key).toBe('m2');
  });
});

describe('BR-AKT-32 neraca saldo', () => {
  it('baris menautkan buku besar akun pada periode yang sama', () => {
    const period = { from: '2026-11-01', to: '2026-11-30' };
    const rows = trialRows(
      {
        rows: [{ code: '1102.01', name: 'BCA usaha', debit: 500000, credit: 0 }],
        total_debit: 500000,
        total_credit: 0,
      },
      period,
    );
    expect(rows[0]?.cells.akun).toBe('1102.01 BCA usaha');
    expect(rows[0]?.href).toBe(ledgerHref('1102.01', period));
    expect(rows[0]?.href).toBe(
      '/app/buku/buku-besar?akun=1102.01&dari=2026-11-01&sampai=2026-11-30',
    );
  });
});
