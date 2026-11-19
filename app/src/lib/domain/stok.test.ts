import { describe, expect, it } from 'vitest';
import {
  currentBalance,
  movementLines,
  stockByProduct,
  type StockHolding,
  type StockMovement,
} from './stok';

function movement(type: StockMovement['type'], qty: number, sourceID: string): StockMovement {
  return {
    type,
    qty,
    occurred_at: '2026-11-17T03:00:00Z',
    source_type: type === 'RECEIVE' ? 'DROP' : 'COUNT',
    source_id: sourceID,
    source_number: sourceID.toUpperCase(),
  };
}

function holding(units: number, overrides: Partial<StockHolding>): StockHolding {
  return {
    product_id: 'roti',
    product_name: 'Roti Manis',
    photo_file_id: 'foto-roti',
    unit: 'bungkus',
    units,
    nearest_expiry: null,
    status: 'SAFE',
    ...overrides,
  };
}

describe('FR-STK-04 kartu stok dengan saldo berjalan', () => {
  it('saldo berjalan dihitung dari yang tertua lalu ditampilkan terbaru dulu', () => {
    const lines = movementLines([
      movement('RECEIVE', 10, 'tm-1'),
      movement('SALE', -4, 'hs-1'),
      movement('RECEIVE', 3, 'tm-2'),
    ]);
    expect(lines.map((line) => line.balance)).toEqual([9, 6, 10]);
    expect(currentBalance(lines)).toBe(9);
  });

  it('mutasi satu sumber dan satu jenis menjadi satu baris', () => {
    const lines = movementLines([
      movement('RECEIVE', 10, 'tm-1'),
      movement('SALE', -1, 'hs-1'),
      movement('SALE', -1, 'hs-1'),
    ]);
    expect(lines).toHaveLength(2);
    expect(lines[0]).toMatchObject({ type: 'SALE', qty: -2, balance: 8 });
  });

  it('tanpa mutasi tidak ada baris dan saldo 0', () => {
    expect(movementLines([])).toEqual([]);
    expect(currentBalance([])).toBe(0);
  });
});

describe('FR-STK-02 stok gabungan per produk', () => {
  it('dua mitra digabung dengan kedaluwarsa terdekat dan tanda terburuk', () => {
    const products = stockByProduct([
      holding(4, { nearest_expiry: '2026-11-20T00:00:00Z', status: 'NEAR_EXPIRY' }),
      holding(6, { nearest_expiry: '2026-11-25T00:00:00Z', status: 'SAFE' }),
    ]);
    expect(products).toEqual([
      {
        product_id: 'roti',
        product_name: 'Roti Manis',
        photo_file_id: 'foto-roti',
        unit: 'bungkus',
        partners: 2,
        units: 10,
        nearest_expiry: '2026-11-20T00:00:00Z',
        status: 'NEAR_EXPIRY',
      },
    ]);
  });

  it('produk diurutkan menurut nama dan tanggal kosong tidak menggeser yang terdekat', () => {
    const products = stockByProduct([
      holding(1, { product_id: 'roti', nearest_expiry: null }),
      holding(2, { product_id: 'roti', nearest_expiry: '2026-11-21T00:00:00Z' }),
      holding(3, { product_id: 'keripik', product_name: 'Keripik Pedas' }),
    ]);
    expect(products.map((product) => product.product_name)).toEqual([
      'Keripik Pedas',
      'Roti Manis',
    ]);
    expect(products[1]?.nearest_expiry).toBe('2026-11-21T00:00:00Z');
  });
});
