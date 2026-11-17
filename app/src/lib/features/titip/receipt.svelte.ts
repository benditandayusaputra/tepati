import { goto } from '$app/navigation';
import { nowISO } from '#lib/domain/dates.ts';
import type { Outbox } from '#lib/offline/outbox.svelte.ts';
import { idempotencyKey } from './action.svelte';
import type { DropDetail } from './records';

export interface ReceiptLine {
  productID: string;
  name: string;
  declared: number;
  received: number;
  condition: string;
}

export class ReceiptDraft {
  lines = $state<ReceiptLine[]>([]);
  photos = $state<string[]>([]);
  pendingPhotos = $state<Blob[]>([]);
  error = $state('');
  isQueued = $state(false);
  shortfall = $derived(
    this.lines.reduce((total, line) => total + line.declared - line.received, 0),
  );
  hasPhoto = $derived(this.photos.length + this.pendingPhotos.length > 0);
  #key = idempotencyKey();

  constructor(seed: () => DropDetail) {
    this.lines = seed().items.map((item) => ({
      productID: item.product_id,
      name: item.product_name,
      declared: item.qty_declared,
      received: item.qty_declared,
      condition: 'GOOD',
    }));
  }

  async save(outbox: Outbox, drop: DropDetail) {
    this.error = '';
    const entry = await outbox.add({
      id: this.#key,
      partnershipID: drop.partnership_id,
      label: `Bukti terima ${drop.number}`,
      path: `/drops/${drop.id}/receipt`,
      linkPrefix: '/app/titipan/',
      recordedAt: nowISO(),
      photos: [...this.pendingPhotos],
      body: {
        lines: this.lines.map((line) => ({
          product_id: line.productID,
          qty_received: line.received,
          condition: line.condition,
        })),
        photo_file_ids: [...this.photos],
        in_person: false,
      },
    });
    if (entry.status === 'SENT') return goto(`/app/titipan/${drop.id}`);
    if (entry.status === 'FAILED') {
      this.error = entry.error;
      return outbox.discard(entry.id);
    }
    this.isQueued = true;
  }
}
