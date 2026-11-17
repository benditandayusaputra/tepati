import { describe, expect, it } from 'vitest';
import { moneyOfLine, soldOf, type CountLine } from './count.svelte';

function roti(remaining: number, returned = 0, reason = 'UNSOLD'): CountLine {
  return {
    productID: 'roti',
    productName: 'Roti Manis',
    unit: 'bungkus',
    recorded: 20,
    remaining,
    returned,
    reason,
    storeFaultClosure: '',
    terms: {
      pricing_model: 'FIXED_DEPOSIT',
      retail_price: 2000,
      deposit_price: 1750,
      commission_bps: 0,
    },
  };
}

describe('FR-CNT-04 pratinjau Hitung Sisa', () => {
  it('contoh bagian 13: sisa 2 dikembalikan 2', () => {
    expect(soldOf(roti(2, 2))).toBe(18);
    expect(moneyOfLine(roti(2, 2))).toEqual({ gross: 36000, store: 4500, consignor: 31500 });
  });

  it('sisa 12 dari stok 20 menampilkan terjual 8', () => {
    expect(soldOf(roti(12))).toBe(8);
  });

  it('BR-CNT-15 kedaluwarsa karena toko tetap dibayar', () => {
    expect(moneyOfLine(roti(20, 6, 'EXPIRED_STORE_FAULT')).consignor).toBe(10500);
  });
});
