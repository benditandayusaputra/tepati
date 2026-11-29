import { describe, expect, it } from 'vitest';
import { shoppingPlaces, shoppingTotals } from './belanja';
import type { ShoppingLine } from './types';

function line(id: string, overrides: Partial<ShoppingLine>): ShoppingLine {
  return {
    id,
    order_id: 'o1',
    order_number: 'JP-202612-0001',
    order_status: 'ACTIVE',
    buyer_name: 'Dimas',
    place: 'Pasar Batu',
    name: 'Apel',
    qty: 2,
    cap: 35000,
    status: 'PENDING',
    bought_qty: 0,
    line_total: 0,
    approval_total: null,
    approval_due_at: null,
    note: '',
    ...overrides,
  };
}

const LINES = [
  line('a', {}),
  line('b', { name: 'Keripik', status: 'BOUGHT', bought_qty: 3, qty: 3 }),
  line('c', { order_number: 'JP-2', status: 'DECLINED_BY_BUYER', bought_qty: 2 }),
  line('d', { place: '', name: 'Strudel', status: 'CANCELLED', qty: 1 }),
  line('e', { order_number: 'JP-3', status: 'AWAITING_APPROVAL', bought_qty: 2 }),
];

describe('FR-JST-24 daftar belanja per sesi', () => {
  it('FR-JST-24 baris dikelompokkan per tempat dan barang', () => {
    const places = shoppingPlaces(LINES);
    expect(places.map((place) => place.place)).toEqual(['Pasar Batu', 'Tempat belum diisi']);
    expect(places[0]?.items.map((item) => [item.name, item.lines.length])).toEqual([
      ['Apel', 3],
      ['Keripik', 1],
    ]);
  });

  it('FR-JST-24 jumlah dipesan tanpa baris batal atau ditolak', () => {
    expect(shoppingTotals(LINES).ordered).toBe(7);
    expect(shoppingPlaces(LINES)[0]?.items[0]?.qty).toBe(4);
  });

  it('FR-JST-24 terbeli hanya dari baris BOUGHT', () => {
    expect(shoppingTotals(LINES)).toEqual({ ordered: 7, bought: 3, open: 2 });
  });
});
