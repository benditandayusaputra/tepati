import { describe, expect, it } from 'vitest';
import type { MovementLine } from '#lib/domain/stok.ts';
import type { DropSummary, SettlementSummary } from '#lib/features/titip/records.ts';
import type { Batch, Holding } from '#lib/features/titip/types.ts';
import { PROPOSAL_EMPTY, PROPOSAL_FIND } from './ajuan';
import { DOCUMENT_EMPTY } from './dokumen';
import { COUNT_EMPTY } from './hitung';
import { MITRA_TAB_EMPTY, PARTNERSHIP_EMPTY } from './mitra';
import { PRODUCT_EMPTY } from './produk';
import { DISPUTE_EMPTY } from './sanggahan';
import { SETTLEMENT_EMPTY, SETTLEMENT_VIEW } from './setoran';
import { batchView, PARTNER_STOCK_VIEW, sourceHref, STOCK_EMPTY } from './stok';
import { DROP_EMPTY, DROP_VIEW } from './titipan';
import { TASKS_EMPTY } from './tugas';
import type { EmptyState } from './types';

function settlement(status: SettlementSummary['status']): SettlementSummary {
  return {
    id: 'st-1',
    number: 'ST-0001',
    status,
    partner_name: 'Warung Bu Sri',
    amount_due: 31500,
    remaining: 31500,
    due_date: '2026-11-20T00:00:00Z',
    issued_at: '2026-11-17T03:00:00Z',
    is_overdue: true,
    store_timezone: 'Asia/Jakarta',
  } as SettlementSummary;
}

function line(sourceType: string): MovementLine {
  return {
    type: 'SALE',
    qty: -1,
    occurred_at: '2026-11-17T03:00:00Z',
    source_type: sourceType,
    source_id: 'id-1',
    source_number: 'X-1',
    balance: 9,
  };
}

describe('FR-STL-13 baris Setoran lewat tempo', () => {
  it('Setoran belum dibayar yang lewat tempo ditandai bahaya', () => {
    const row = SETTLEMENT_VIEW.rowOf(settlement('ISSUED'));
    expect(row.cells.status).toBe('Belum dibayar, lewat tempo');
    expect(row.tones).toEqual({ status: 'bahaya' });
    expect(row.href).toBe('/app/setoran/st-1');
  });

  it('Setoran yang diganti hanya bertuliskan Diganti tanpa tanda', () => {
    const row = SETTLEMENT_VIEW.rowOf(settlement('REPLACED'));
    expect(row.cells.status).toBe('Diganti');
    expect(row.tones).toBeUndefined();
  });
});

describe('FR-DRP-10 baris Titipan', () => {
  it('menaut ke titipan dan menulis jam dengan zona toko', () => {
    const drop = {
      id: 'tm-1',
      number: 'TM-0001',
      status: 'CONFIRMED',
      partner_name: 'Warung Bu Sri',
      occurred_at: '2026-11-17T03:00:00Z',
      qty_declared: 5,
      store_timezone: 'Asia/Makassar',
    } as DropSummary;
    const row = DROP_VIEW.rowOf(drop);
    expect(row.href).toBe('/app/titipan/tm-1');
    expect(row.cells.tanggal).toMatch(/WITA$/);
    expect(row.tones).toEqual({ status: 'aman' });
  });
});

describe('FR-STK-04 sumber mutasi menaut ke catatannya', () => {
  it.each([
    ['DROP', '/app/titipan/id-1'],
    ['COUNT', '/app/hitung/id-1'],
    ['CORRECTION', '/app/sanggahan/id-1'],
    ['ADJUSTMENT', undefined],
  ])('%s', (sourceType, href) => {
    expect(sourceHref(line(sourceType))).toBe(href);
  });
});

describe('FR-STK-05 tanda kedaluwarsa pada batch dan stok', () => {
  it('batch kedaluwarsa bahaya dan menaut ke kartu stok produk', () => {
    const batch = {
      id: 'b1',
      product_id: 'roti',
      product_name: 'Roti Manis',
      unit: 'bungkus',
      expiry_date: null,
      drop_number: 'TM-0001',
      remaining: 3,
      status: 'EXPIRED',
      age_days: 4,
    } as Batch;
    const row = batchView('p1').rowOf(batch);
    expect(row.tones).toEqual({ tanda: 'bahaya' });
    expect(row.href).toBe('/app/stok/p1/roti');
    expect(row.cells).toMatchObject({ kedaluwarsa: 'Tanpa tanggal', umur: '4 hari' });
  });

  it('stok mitra mendekati kedaluwarsa bertanda peringatan', () => {
    const holding = {
      product_id: 'roti',
      product_name: 'Roti Manis',
      unit: 'bungkus',
      partnership_id: 'p1',
      partner_name: 'Warung Bu Sri',
      units: 4,
      nearest_expiry: '2026-11-20T00:00:00Z',
      status: 'NEAR_EXPIRY',
    } as Holding;
    const row = PARTNER_STOCK_VIEW.rowOf(holding);
    expect(row.tones).toEqual({ tanda: 'peringatan' });
    expect(row.cells.kedaluwarsa).toBe('20 Nov 2026');
  });
});

const ROLE_EMPTIES = {
  SETTLEMENT_EMPTY,
  DROP_EMPTY,
  COUNT_EMPTY,
  DISPUTE_EMPTY,
  DOCUMENT_EMPTY,
  PARTNERSHIP_EMPTY,
  STOCK_EMPTY,
  PROPOSAL_EMPTY,
};

const ALL_EMPTIES: [string, EmptyState][] = [
  ...Object.entries(ROLE_EMPTIES).flatMap(([name, byRole]) =>
    Object.entries(byRole).map(([role, state]): [string, EmptyState] => [`${name} ${role}`, state]),
  ),
  ...Object.entries(MITRA_TAB_EMPTY).flatMap(([tab, bySide]) =>
    Object.entries(bySide).map(([side, state]): [string, EmptyState] => [`${tab} ${side}`, state]),
  ),
  ['PRODUCT_EMPTY', PRODUCT_EMPTY],
  ['TASKS_EMPTY', TASKS_EMPTY],
];

describe('29.9 setiap keadaan kosong punya pesan dan satu ajakan', () => {
  it.each(ALL_EMPTIES)('%s', (_, state) => {
    expect(state.message.trim()).not.toBe('');
    expect(state.action.label.trim()).not.toBe('');
    expect(state.action.href).toMatch(/^[/?#]/);
  });
});

describe('29.7 tombol cari di Ajuan mengikuti peran', () => {
  it('penitip mencari toko, toko mencari penitip', () => {
    expect(PROPOSAL_FIND.penitip).toEqual({ label: 'Cari toko', href: '/cari/toko' });
    expect(PROPOSAL_FIND.toko).toEqual({ label: 'Cari penitip', href: '/cari/penitip' });
  });
});
