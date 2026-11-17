import { moneyOf, type Money, type UnitTerms } from '#lib/domain/consignment.ts';

export type DemoPhase = 'draft' | 'sent' | 'agreed';

export const DEMO_STOCK = 20;
export const DEMO_TERMS: UnitTerms = {
  model: 'FIXED_DEPOSIT',
  retailPrice: 1750,
  depositPrice: 1500,
  commissionBps: 0,
};
const INITIAL_REMAINING = 2;

export class CountDemo {
  remaining = $state(INITIAL_REMAINING);
  phase: DemoPhase = $state('draft');
  sold = $derived(DEMO_STOCK - this.remaining);
  money: Money = $derived(moneyOf(DEMO_TERMS, this.sold));

  send() {
    if (this.phase === 'draft') this.phase = 'sent';
  }

  agree() {
    if (this.phase === 'sent') this.phase = 'agreed';
  }

  restart() {
    this.phase = 'draft';
    this.remaining = INITIAL_REMAINING;
  }
}
