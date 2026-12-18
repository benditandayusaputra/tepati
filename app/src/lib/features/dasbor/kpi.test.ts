import { describe, expect, it } from 'vitest';
import { businessKpis, buyerKpis, jastiperKpis } from './kpi';
import type { BusinessDashboard, CountAmount, JastiperSummary, Kpi, Side } from './types';

const NONE: CountAmount = { count: 0, amount: 0 };
const PERIOD = { from: '2026-10-19', to: '2026-11-17' };

function dashboard(side: Side, settlements: Partial<BusinessDashboard['settlements']> = {}) {
  const value: BusinessDashboard = {
    side,
    timezone: 'Asia/Jakarta',
    period: PERIOD,
    totals: {
      active_partners: 3,
      units_on_hand: 120,
      units_sold: 340,
      gross_amount: 680000,
      store_share_amount: 85000,
      consignor_share_amount: 595000,
    },
    settlements: { unpaid: NONE, overdue: NONE, due_soon: NONE, ...settlements },
    net_profit: 123000,
    daily: [],
    top_products: [],
    top_partners: [],
    insights: [],
  };
  return value;
}

function byLabel(items: Kpi[], label: string): Kpi {
  const item = items.find((entry) => entry.label === label);
  if (!item) throw new Error(`kpi ${label} missing`);
  return item;
}

const jastiper: JastiperSummary = {
  timezone: 'Asia/Jakarta',
  period: PERIOD,
  tier: 1,
  trust_limit: 1000000,
  trust_held: 250000,
  is_frozen: false,
  orders_count: 14,
  money_received: 1250000,
  fee_earned: 120000,
  refunds: { count: 0, amount: 0, overdue_count: 0, next_due_at: null },
  daily: [],
  sessions: [],
  insights: [],
};

describe('19.2 angka kunci beranda per peran: usaha', () => {
  it('penitip dengan Setoran lewat tempo melihat jumlah dan nilainya dalam nada bahaya', () => {
    const overdue = { count: 1, amount: 150000 };
    const item = byLabel(businessKpis(dashboard('CONSIGNOR', { overdue })), 'Setoran belum lunas');
    expect(item.caption).toBe('1 lewat tempo, Rp150.000');
    expect(item.tone).toBe('bahaya');
  });

  it('penitip tanpa pembukuan melihat laba belum aktif', () => {
    const items = businessKpis({ ...dashboard('CONSIGNOR'), net_profit: null });
    expect(byLabel(items, 'Laba 30 hari').value).toBe('Belum aktif');
  });

  it('toko dengan Setoran jatuh tempo 3 hari melihat nada peringatan', () => {
    const dueSoon = { count: 1, amount: 262500 };
    const item = byLabel(businessKpis(dashboard('STORE', { due_soon: dueSoon })), 'Harus setor');
    expect(item.caption).toBe('Rp262.500 jatuh tempo dalam 3 hari');
    expect(item.tone).toBe('peringatan');
  });

  it('toko yang semua Setorannya lewat tempo hanya melihat yang lewat tempo', () => {
    const overdue = { count: 8, amount: 234375 };
    const item = byLabel(businessKpis(dashboard('STORE', { overdue })), 'Harus setor');
    expect(item.caption).toBe('8 lewat tempo, Rp234.375');
  });

  it('toko tanpa Setoran terbuka melihat tidak ada yang jatuh tempo', () => {
    const item = byLabel(businessKpis(dashboard('STORE')), 'Harus setor');
    expect(item.caption).toBe('Tidak ada yang jatuh tempo dalam 3 hari');
  });

  it('toko dengan Setoran jatuh tempo dan lewat tempo melihat keduanya dalam nada bahaya', () => {
    const settlements = {
      due_soon: { count: 1, amount: 262500 },
      overdue: { count: 1, amount: 150000 },
    };
    const item = byLabel(businessKpis(dashboard('STORE', settlements)), 'Harus setor');
    expect(item.caption).toBe('Rp262.500 jatuh tempo dalam 3 hari. 1 lewat tempo, Rp150.000');
    expect(item.tone).toBe('bahaya');
  });
});

describe('19.2 angka kunci beranda per peran: jastiper dan pemesan', () => {
  it('jastiper tanpa pengembalian dana melihat tidak ada yang tertunda', () => {
    const item = byLabel(jastiperKpis(jastiper), 'Wajib dikembalikan');
    expect(item.caption).toBe('Tidak ada pengembalian tertunda');
    expect(item.tone).toBe('umum');
  });

  it('jastiper dengan pengembalian lewat tempo melihat batas waktunya dalam nada bahaya', () => {
    const refunds = {
      count: 1,
      amount: 50000,
      overdue_count: 1,
      next_due_at: '2026-11-18T03:00:00Z',
    };
    const item = byLabel(jastiperKpis({ ...jastiper, refunds }), 'Wajib dikembalikan');
    expect(item.caption).toBe('Paling lambat 18 Nov 2026 10.00 WIB');
    expect(item.tone).toBe('bahaya');
  });

  it('pemesan melihat tiga angka kunci', () => {
    const held = [{ jastiper_org_id: 'a', jastiper_name: 'Jastip Laras', amount: 250000 }];
    const items = buyerKpis({
      period: PERIOD,
      spent_amount: 0,
      held,
      orders: [],
    });
    expect(items).toHaveLength(3);
    expect(byLabel(items, 'Uang di jastiper').value).toBe('Rp250.000');
    expect(byLabel(items, 'Uang di jastiper').caption).toBe('Di 1 jastiper');
  });
});

describe('19.2 angka kunci beranda pemesan tanpa uang tertahan', () => {
  it('pemesan tanpa uang tertahan tidak melihat di 0 jastiper', () => {
    const items = buyerKpis({
      period: PERIOD,
      spent_amount: 0,
      held: [],
      orders: [],
    });
    expect(byLabel(items, 'Uang di jastiper').caption).toBe('Tidak ada yang tertahan');
  });
});

describe('19.2 angka kunci beranda: ikon dan warna', () => {
  it('setiap angka kunci semua peran punya ikon', () => {
    const buyer = { period: PERIOD, orders: [], held: [], spent_amount: 0 };
    const items = [
      ...businessKpis(dashboard('CONSIGNOR')),
      ...businessKpis(dashboard('STORE')),
      ...jastiperKpis(jastiper),
      ...buyerKpis(buyer),
    ];
    expect(items.filter((item) => !item.icon)).toEqual([]);
  });

  it('Setoran lewat tempo memakai warna masalah, yang mendekati tempo memakai warna kuning', () => {
    const overdue = businessKpis(dashboard('STORE', { overdue: { count: 1, amount: 150000 } }));
    const dueSoon = businessKpis(dashboard('STORE', { due_soon: { count: 1, amount: 90000 } }));
    expect(byLabel(overdue, 'Harus setor').accent).toBe('masalah');
    expect(byLabel(dueSoon, 'Harus setor').accent).toBe('jastip');
  });
});
