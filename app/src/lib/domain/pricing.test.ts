import { describe, expect, it } from 'vitest';
import golden from '../../../../api/testdata/golden/pricing.json';
import type { Model } from './consignment';
import { checkPrice, marginLabel } from './pricing';

describe('BR-AKT-47 pratinjau peringatan harga sama dengan Go', () => {
  it.each(golden.warnings)('$name', (vector) => {
    expect(
      checkPrice({
        model: vector.model as Model,
        price: vector.price,
        commissionBps: vector.commission_bps,
        unitCost: vector.unit_cost,
        targetBps: vector.target_bps,
      }),
    ).toEqual({
      kind: vector.kind,
      lossPerUnit: vector.loss_per_unit,
      marginBps: vector.margin_bps,
    });
  });

  it('AK-11 margin 26,2% untuk harga setor Rp1.750', () => {
    expect(marginLabel(2623)).toBe('26,2%');
    expect(marginLabel(-758)).toBe('-7,6%');
  });
});
