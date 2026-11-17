import { describe, expect, it } from 'vitest';
import { moneyOf } from '#lib/domain/consignment.ts';
import { DEMO_STOCK, DEMO_TERMS } from './demo.svelte';

describe('FR-PUB-01 demo nota rangkap', () => {
  it('uses the shared count rule: 18 sold of 20 gives Rp31.500 to the consignor', () => {
    const money = moneyOf(DEMO_TERMS, DEMO_STOCK - 2);
    expect(money).toEqual({ gross: 31_500, store: 4_500, consignor: 27_000 });
  });
});
