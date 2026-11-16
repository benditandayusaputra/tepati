import { describe, expect, it } from 'vitest';
import golden from '../../../../api/testdata/golden/consignment.json';
import { addMoney, moneyOf, percentLabel, ZERO_MONEY, type Model } from './consignment';

type Vector = (typeof golden.cases)[number];

function moneyOfVector(vector: Vector) {
  return moneyOf(
    {
      model: vector.model as Model,
      retailPrice: vector.retail_price,
      depositPrice: vector.deposit_price,
      commissionBps: vector.commission_bps,
    },
    vector.qty,
  );
}

describe('BR-STL-17 pratinjau uang sama dengan pelaksana Go', () => {
  for (const vector of golden.cases) {
    it(vector.name, () => {
      expect(moneyOfVector(vector)).toEqual({
        gross: vector.gross,
        store: vector.store,
        consignor: vector.consignor,
      });
    });
  }

  it('total tabel 14.5', () => {
    const total = golden.cases
      .slice(0, 4)
      .reduce((sum, vector) => addMoney(sum, moneyOfVector(vector)), ZERO_MONEY);
    expect(total).toEqual(golden.total);
  });
});

describe('label persen komisi', () => {
  it('membulatkan desimal tanpa nol di belakang', () => {
    expect(percentLabel(2000)).toBe('20%');
    expect(percentLabel(1750)).toBe('17,5%');
    expect(percentLabel(1725)).toBe('17,25%');
  });
});
