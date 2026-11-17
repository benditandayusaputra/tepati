import { getContext, setContext } from 'svelte';
import { requestApi, type ApiError } from '#lib/features/akun/client.ts';
import { nowISO } from '#lib/domain/dates.ts';
import { uploadImage } from '#lib/features/berkas/upload.ts';
import { announceActionDone } from '#lib/features/pwa/pwa.svelte.ts';
import { allRecords, deleteRecord, OUTBOX_STORE, putRecord } from './idb';
import { pendingByPartnership, withUploadedPhotos, type OutboxEntry } from './order';

const NETWORK_CODE = 'SERVICE_UNAVAILABLE';
const CONTEXT = Symbol('antrean');

export type { OutboxEntry, OutboxStatus } from './order';

export type NewEntry = Pick<
  OutboxEntry,
  'id' | 'partnershipID' | 'label' | 'path' | 'body' | 'linkPrefix' | 'recordedAt' | 'photos'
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
    const uploaded = await this.#uploadPhotos(entry);
    if (uploaded === null) return false;
    if ('code' in uploaded) return this.#fail(entry, uploaded);
    const result = await requestApi<{ id: string }>('POST', uploaded.path, uploaded.body);
    if (!result.ok && result.error.code === NETWORK_CODE) return false;
    if (!result.ok) return this.#fail(uploaded, result.error);
    await putRecord(OUTBOX_STORE, {
      ...$state.snapshot(uploaded),
      status: 'SENT',
      sentAt: nowISO(),
      link: uploaded.linkPrefix + result.value.id,
      error: '',
    });
    announceActionDone();
    return true;
  }

  async #uploadPhotos(entry: OutboxEntry): Promise<OutboxEntry | ApiError | null> {
    const photos = entry.photos ?? [];
    if (photos.length === 0) return entry;
    const fileIDs: string[] = [];
    for (const photo of photos) {
      const result = await uploadImage(photo, 'EVIDENCE', 'CAMERA');
      if (!result.ok) return result.error.code === NETWORK_CODE ? null : result.error;
      fileIDs.push(result.value.id);
    }
    const uploaded = { ...entry, photos: [], body: withUploadedPhotos(entry.body, fileIDs) };
    await putRecord(OUTBOX_STORE, $state.snapshot(uploaded));
    return uploaded;
  }

  async #fail(entry: OutboxEntry, error: ApiError): Promise<boolean> {
    const failed: OutboxEntry = {
      ...entry,
      status: 'FAILED',
      error: error.message,
      errorCode: error.code,
    };
    await putRecord(OUTBOX_STORE, $state.snapshot(failed));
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
