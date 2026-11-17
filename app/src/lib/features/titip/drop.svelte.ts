import { goto } from '$app/navigation';
import { isoDateAfterDays, nowISO } from '#lib/domain/dates.ts';
import { dropPayload } from '#lib/domain/inperson.ts';
import type { Challenge } from '#lib/features/klg/challenge.ts';
import type { Outbox } from '#lib/offline/outbox.svelte.ts';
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

export interface StoreTarget {
  partnershipID: string;
  label: string;
  code?: string;
}

export class DropDraft {
  lines = $state<DropLine[]>([]);
  photos = $state<string[]>([]);
  pendingPhotos = $state<Blob[]>([]);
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

  isQueued = $state(false);

  challenge(partnershipID: string, recorder: string): Challenge {
    const chosen = this.chosen;
    return {
      payload: dropPayload(
        this.#key,
        partnershipID,
        chosen.map((line) => ({ product_id: line.productID, qty: line.qty })),
      ),
      names: chosen.map((line) => line.productName),
      recorder,
    };
  }

  async saveAsStore(outbox: Outbox, target: StoreTarget) {
    this.action.error = '';
    const recordedAt = nowISO();
    const entry = await outbox.add({
      id: this.#key,
      partnershipID: target.partnershipID,
      label: target.label,
      path: '/drops',
      linkPrefix: '/app/titipan/',
      recordedAt,
      photos: [...this.pendingPhotos],
      body: {
        partnership_id: target.partnershipID,
        occurred_at: recordedAt,
        lines: this.#payloadLines(),
        photo_file_ids: [...this.photos],
        idempotency_key: this.#key,
        in_person_code: target.code ?? '',
      },
    });
    if (entry.link) return goto(entry.link);
    if (entry.status === 'FAILED') {
      this.action.error = entry.error;
      return outbox.discard(entry.id);
    }
    this.isQueued = true;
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
