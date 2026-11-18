import { describe, expect, it } from 'vitest';
import { sessionCards, shoppingFirst } from './sesi';
import type { JastipSession, JastiperSummary } from './types';

function session(id: string, status: string): JastipSession {
  return {
    id,
    code: id.toUpperCase(),
    title: `Sesi ${id}`,
    description: '',
    jastiper_name: 'Jastip Laras',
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
    shipping_model: 'FLAT',
    shipping_flat: 10000,
    shipping_estimate: 0,
    shipping_cap: 0,
    deposit_bps: 5000,
    order_quota: 10,
    unit_quota: 100,
    status,
  };
}

const PROGRESS: JastiperSummary['sessions'] = [
  {
    id: 'a',
    title: 'Sesi a',
    status: 'OPEN',
    order_deadline: '2026-12-01T03:00:00Z',
    order_quota: 10,
    orders: 3,
    units_ordered: 8,
    units_bought: 2,
  },
];

describe('17.2 daftar sesi jastiper', () => {
  it('17.2 sesi berjalan memakai kemajuan dari ringkasan', () => {
    const groups = sessionCards(
      [session('a', 'OPEN'), session('b', 'SHOPPING'), session('c', 'DRAFT')],
      PROGRESS,
    );
    expect(groups.berjalan.map((model) => model.progress?.orders ?? null)).toEqual([3, null]);
    expect(groups.draf.map((model) => model.session.id)).toEqual(['c']);
    expect(shoppingFirst(groups.berjalan).map((model) => model.session.id)).toEqual(['b', 'a']);
  });

  it('17.2 selesai dan dibatalkan masuk riwayat', () => {
    const groups = sessionCards([session('d', 'COMPLETED'), session('e', 'CANCELLED')], []);
    expect(groups.riwayat).toHaveLength(2);
    expect(groups.riwayat.every((model) => !model.hasShopping)).toBe(true);
  });
});
