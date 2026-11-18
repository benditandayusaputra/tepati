import { describe, expect, it } from 'vitest';
import { orderSteps } from './linimasa';
import { order, payment } from './testing';

describe('FR-JST-22 linimasa pesanan', () => {
  it('FR-JST-22 pesanan baru: satu langkah selesai, bayar sekarang', () => {
    const steps = orderSteps(order());
    expect(steps.map((step) => step.state)).toEqual([
      'selesai',
      'sekarang',
      'nanti',
      'nanti',
      'nanti',
      'nanti',
    ]);
    expect(steps[0]).toMatchObject({ label: 'Disepakati', at: '2026-12-01T03:00:00Z' });
  });
});

describe('FR-JST-22 linimasa pesanan yang berakhir', () => {
  it('FR-JST-22 dibatalkan memotong langkah dan menambah langkah akhir', () => {
    const cancelled = order({
      status: 'CANCELLED',
      cancel_code: 'BUYER',
      ended_at: '2026-12-01T08:00:00Z',
      payments: [payment()],
    });
    expect(orderSteps(cancelled).map((step) => [step.label, step.state])).toEqual([
      ['Disepakati', 'selesai'],
      ['Pembayaran awal', 'selesai'],
      ['Dibatalkan pemesan', 'selesai'],
    ]);
  });

  it('FR-JST-22 wanprestasi menutup linimasa setelah tagihan', () => {
    const defaulted = order({
      status: 'DEFAULTED',
      payments: [payment()],
      bill_issued_at: '2026-12-03T03:00:00Z',
      ended_at: '2026-12-11T03:00:00Z',
    });
    expect(orderSteps(defaulted).map((step) => step.label)).toEqual([
      'Disepakati',
      'Pembayaran awal',
      'Belanja',
      'Tagihan akhir',
      'Wanprestasi pemesan',
    ]);
  });
});
