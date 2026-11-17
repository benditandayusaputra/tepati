import { goto, invalidateAll } from '$app/navigation';
import { addMoney, moneyOf, ZERO_MONEY, type Money } from '#lib/domain/consignment.ts';
import { ActionState, idempotencyKey } from './action.svelte';
import type { CountSheetLine } from './records';

const STOCK_CHANGED = 'STOCK_CHANGED';
const PAID_RETURN_REASON = 'EXPIRED_STORE_FAULT';

export interface CountLine {
  productID: string;
  productName: string;
  unit: string;
  recorded: number;
  remaining: number;
  returned: number;
  reason: string;
  storeFaultClosure: string;
  terms: CountSheetLine['terms'];
}

export function linesFromSheet(lines: CountSheetLine[]): CountLine[] {
  return lines.map((line) => ({
    productID: line.product_id,
    productName: line.product_name,
    unit: line.unit,
    recorded: line.recorded_qty,
    remaining: line.recorded_qty,
    returned: 0,
    reason: line.store_fault_closure ? PAID_RETURN_REASON : 'UNSOLD',
    storeFaultClosure: line.store_fault_closure,
    terms: line.terms,
  }));
}

export function soldOf(line: CountLine): number {
  return line.recorded - line.remaining;
}

export function moneyOfLine(line: CountLine): Money {
  const terms = {
    model: line.terms.pricing_model,
    retailPrice: line.terms.retail_price,
    depositPrice: line.terms.deposit_price,
    commissionBps: line.terms.commission_bps,
  };
  const paidQty = soldOf(line) + (line.reason === PAID_RETURN_REASON ? line.returned : 0);
  return moneyOf(terms, paidQty);
}

export class CountDraft {
  lines = $state<CountLine[]>([]);
  action = new ActionState();
  #key = idempotencyKey();

  constructor(seed: () => CountLine[]) {
    this.lines = seed();
  }

  reseed(lines: CountLine[]) {
    this.lines = lines;
  }

  get total(): Money {
    return this.lines.reduce((sum, line) => addMoney(sum, moneyOfLine(line)), ZERO_MONEY);
  }

  sellAll() {
    for (const line of this.lines) {
      line.remaining = 0;
      line.returned = 0;
    }
  }

  returnAll() {
    for (const line of this.lines) line.returned = line.remaining;
  }

  async submit(partnershipID: string) {
    const isSaved = await this.action.run<{ id: string }>({
      method: 'POST',
      path: '/counts',
      body: {
        partnership_id: partnershipID,
        note_kind: 'STORE_CLOSING',
        idempotency_key: this.#key,
        lines: this.lines.map((line) => ({
          product_id: line.productID,
          expected_qty: line.recorded,
          remaining_qty: line.remaining,
          returned_qty: Math.min(line.returned, line.remaining),
          return_reason: line.returned > 0 ? line.reason : '',
          return_note: '',
        })),
      },
      onDone: (created) => goto(`/app/hitung/${created.id}`),
    });
    if (!isSaved && this.action.code === STOCK_CHANGED) await invalidateAll();
  }
}
