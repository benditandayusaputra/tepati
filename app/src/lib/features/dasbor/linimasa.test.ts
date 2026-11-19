import { describe, expect, it } from 'vitest';
import { timelineOf } from './linimasa';
import { quickCountOf } from './usaha';
import type { PartnershipSummary } from '#lib/features/titip/types.ts';

describe('19.2 linimasa pesanan pemesan', () => {
  it('pesanan yang baru disepakati menyelesaikan 1 dari 4 langkah', () => {
    const steps = timelineOf({
      id: 'p-1',
      number: 'JP-202611-0003',
      status: 'ACTIVE',
      session_title: 'Titip oleh-oleh Surabaya',
      jastiper_name: 'Jastip Laras',
      estimate_total: 300000,
      bill_total: null,
      agreed_at: '2026-11-15T02:00:00Z',
      bill_issued_at: null,
      shipped_at: null,
      received_at: null,
    });
    expect(steps.map((step) => step.label)).toEqual([
      'Disepakati',
      'Tagihan akhir',
      'Dikirim',
      'Diterima',
    ]);
    expect(steps.filter((step) => step.isDone)).toHaveLength(1);
  });
});

function partnership(id: string, status: PartnershipSummary['status'], stock: number) {
  const value: PartnershipSummary = {
    id,
    status,
    partner_name: id,
    partner_org_id: id,
    partner_image_file_id: null,
    consignor_org_id: id,
    store_org_id: id,
    store_timezone: 'Asia/Jakarta',
    started_at: '2026-11-01T00:00:00Z',
    show_on_public: false,
    ending_effective_on: null,
    stock_units: stock,
    unpaid_amount: 0,
    credit_balance: 0,
    open_disputes: 0,
  };
  return value;
}

describe('19.2 Hitung cepat toko', () => {
  it('hanya kemitraan aktif atau berakhir yang punya stok, stok terbanyak dulu, paling banyak 4', () => {
    const shown = quickCountOf([
      partnership('a', 'ACTIVE', 3),
      partnership('b', 'ENDED', 9),
      partnership('c', 'ACTIVE', 0),
      partnership('d', 'ENDING', 7),
      partnership('e', 'ACTIVE', 5),
      partnership('f', 'ACTIVE', 1),
      partnership('g', 'ACTIVE', 2),
    ]);
    expect(shown.map((entry) => entry.id)).toEqual(['d', 'e', 'a', 'g']);
  });
});
