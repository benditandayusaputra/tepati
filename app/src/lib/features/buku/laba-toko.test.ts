import { describe, expect, it } from 'vitest';
import { focusCause, lowestPartnerID, profitSentence, sheetRows } from './laba-toko';
import type { PartnerProfit, PartnerReport } from './types';

function partnerOf(overrides: Partial<PartnerProfit>): PartnerProfit {
  return {
    partnership_id: 'p1',
    name: 'Warung Bu Sri',
    sales: 36000,
    commission: 4500,
    cogs: 23238,
    unsold: 2582,
    shrinkage: 0,
    compensation: 0,
    delivery: 0,
    profit: 5680,
    margin_permil: 158,
    ...overrides,
  };
}

const SINGLE: PartnerReport = { partners: [partnerOf({})], total: partnerOf({}) };

const MANY: PartnerReport = {
  partners: [
    partnerOf({ partnership_id: 'a', name: 'Toko Ani', margin_permil: 200 }),
    partnerOf({
      partnership_id: 'b',
      name: 'Warung Bu Sri',
      margin_permil: 84,
      delivery: 90000,
      unsold: 77460,
    }),
    partnerOf({ partnership_id: 'c', name: 'Kantin Pak Darto', margin_permil: 138 }),
  ],
  total: partnerOf({}),
};

describe('FR-AKT-15 laba per toko', () => {
  it('satu toko memakai kalimat untung biasa', () => {
    expect(profitSentence(SINGLE)).toBe('Di Warung Bu Sri Anda untung 15,8% pada periode ini.');
    expect(lowestPartnerID(SINGLE)).toBeNull();
  });

  it('toko termurah disorot dan toko lain disebut', () => {
    expect(lowestPartnerID(MANY)).toBe('b');
    expect(profitSentence(MANY)).toBe(
      'Di Warung Bu Sri Anda cuma untung 8,4% pada periode ini. 2 toko lain memberi 13,8% dan 20,0%.',
    );
    expect(focusCause(MANY)).toBe(
      'Penyebab terbesarnya bensin antar Rp90.000 dan barang tak laku Rp77.460.',
    );
  });

  it('rugi ditulis sebagai rugi', () => {
    const loss = { partners: [partnerOf({ profit: -2500 })], total: partnerOf({}) };
    expect(profitSentence(loss)).toBe('Di Warung Bu Sri Anda rugi Rp2.500 pada periode ini.');
  });

  it('BR-AKT-45 sembilan baris dengan potongan dalam kurung', () => {
    const rows = sheetRows(SINGLE);
    expect(rows.map((row) => row.label)).toEqual([
      'Penjualan titip',
      'Komisi toko',
      'HPP',
      'Barang tak laku',
      'Selisih kiriman',
      'Kompensasi antar gagal',
      'Bensin antar',
      'Laba',
      'Margin',
    ]);
    expect(rows[1]?.values).toEqual(['(4.500)', '(4.500)']);
    expect(rows[7]?.values).toEqual(['5.680', '5.680']);
    expect(rows[8]?.values).toEqual(['15,8%', '15,8%']);
  });
});
