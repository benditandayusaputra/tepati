import { goto } from '$app/navigation';
import { isoDateAfterDays } from '#lib/domain/dates.ts';
import { ActionState, idempotencyKey } from './action.svelte';
import type { DropTerm } from './records';

export interface DropLine {
  productID: string;
  productName: string;
  retailPrice: number;
  qty: number;
  expiry: string;
}

export function linesFromTerms(terms: DropTerm[], today: number): DropLine[] {
  return terms.map((term) => ({
    productID: term.product_id,
    productName: term.product_name,
    retailPrice: term.retail_price,
    qty: 0,
    expiry: term.shelf_life_days === null ? '' : isoDateAfterDays(today, term.shelf_life_days),
  }));
}

export class DropDraft {
  lines = $state<DropLine[]>([]);
  photos = $state<string[]>([]);
  deliveryMethod = $state<'SELF' | 'COURIER'>('SELF');
  courier = $state({ name: '', service: '', ref: '' });
  warning = $state('');
  action = new ActionState();
  #key = idempotencyKey();

  constructor(seed: () => DropLine[]) {
    this.lines = seed();
  }

  get chosen(): DropLine[] {
    return this.lines.filter((line) => line.qty > 0);
  }

  get units(): number {
    return this.chosen.reduce((total, line) => total + line.qty, 0);
  }

  get value(): number {
    return this.chosen.reduce((total, line) => total + line.qty * line.retailPrice, 0);
  }

  #payloadLines() {
    return this.chosen.map((line) => ({
      product_id: line.productID,
      qty: line.qty,
      expiry_date: line.expiry,
    }));
  }

  recordAsStore(partnershipID: string) {
    return this.action.run<{ id: string }>({
      method: 'POST',
      path: '/drops',
      body: {
        partnership_id: partnershipID,
        lines: this.#payloadLines(),
        photo_file_ids: this.photos,
        idempotency_key: this.#key,
      },
      onDone: (created) => goto(`/app/titipan/${created.id}`),
    });
  }

  sendWaybill(partnershipID: string) {
    return this.action.run<{ id: string; is_outside_receiving: boolean }>({
      method: 'POST',
      path: '/drops/waybills',
      body: {
        partnership_id: partnershipID,
        lines: this.#payloadLines(),
        delivery_method: this.deliveryMethod,
        courier: this.courier,
        photo_file_ids: this.photos,
        idempotency_key: this.#key,
      },
      onDone: (created) => goto(`/app/titipan/${created.id}`),
    });
  }
}
