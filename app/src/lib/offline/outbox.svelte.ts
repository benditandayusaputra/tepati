import { getContext, setContext } from 'svelte';
import { requestApi } from '#lib/features/akun/client.ts';
import { nowISO } from '#lib/domain/dates.ts';
import { allRecords, deleteRecord, OUTBOX_STORE, putRecord } from './idb';
import { pendingByPartnership, type OutboxEntry } from './order';

const NETWORK_CODE = 'SERVICE_UNAVAILABLE';
const CONTEXT = Symbol('antrean');

export type { OutboxEntry, OutboxStatus } from './order';

export type NewEntry = Pick<
  OutboxEntry,
  'id' | 'partnershipID' | 'label' | 'path' | 'body' | 'linkPrefix' | 'recordedAt'
>;

export class Outbox {
  entries = $state<OutboxEntry[]>([]);
  isSending = $state(false);

  get waiting(): number {
    return this.entries.filter((entry) => entry.status !== 'SENT').length;
  }

  async load() {
    this.entries = await allRecords<OutboxEntry>(OUTBOX_STORE);
  }

  async add(entry: NewEntry): Promise<OutboxEntry> {
    const stored: OutboxEntry = {
      ...entry,
      status: 'WAITING',
      error: '',
      sentAt: null,
      link: null,
    };
    await putRecord(OUTBOX_STORE, stored);
    await this.load();
    await this.flush();
    return this.entries.find((item) => item.id === entry.id) ?? stored;
  }

  async flush() {
    if (this.isSending) return;
    this.isSending = true;
    try {
      await this.#sendReady();
    } finally {
      this.isSending = false;
      await this.load();
    }
  }

  async #sendReady() {
    for (const entry of pendingByPartnership(this.entries)) {
      if (!(await this.#send(entry))) return;
    }
  }

  async #send(entry: OutboxEntry): Promise<boolean> {
    const result = await requestApi<{ id: string }>('POST', entry.path, entry.body);
    if (!result.ok && result.error.code === NETWORK_CODE) return false;
    const sent: OutboxEntry = result.ok
      ? {
          ...entry,
          status: 'SENT',
          sentAt: nowISO(),
          link: entry.linkPrefix + result.value.id,
          error: '',
        }
      : { ...entry, status: 'FAILED', error: result.error.message };
    await putRecord(OUTBOX_STORE, $state.snapshot(sent));
    return true;
  }

  async retry(id: string) {
    const entry = this.entries.find((item) => item.id === id);
    if (!entry) return;
    await putRecord(OUTBOX_STORE, { ...$state.snapshot(entry), status: 'WAITING', error: '' });
    await this.load();
    await this.flush();
  }

  async discard(id: string) {
    await deleteRecord(OUTBOX_STORE, id);
    await this.load();
  }
}

export function provideOutbox(): Outbox {
  return setContext(CONTEXT, new Outbox());
}

export function useOutbox(): Outbox {
  return getContext<Outbox>(CONTEXT);
}
