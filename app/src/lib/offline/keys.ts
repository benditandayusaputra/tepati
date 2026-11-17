import { requestApi } from '#lib/features/akun/client.ts';
import { clearStore, getRecord, KEY_STORE, putRecord } from './idb';

const KEY_ID = 'konfirmasi-langsung';

export interface ConfirmationKey {
  id: string;
  user_id: string;
  key: string;
  version: number;
}

export async function confirmationKey(): Promise<ConfirmationKey | null> {
  const fresh = await requestApi<Omit<ConfirmationKey, 'id'>>('GET', '/in-person/key');
  if (fresh.ok) {
    const stored = { ...fresh.value, id: KEY_ID };
    await putRecord(KEY_STORE, stored);
    return stored;
  }
  return (await getRecord<ConfirmationKey>(KEY_STORE, KEY_ID)) ?? null;
}

export function keyBytes(key: ConfirmationKey): Uint8Array<ArrayBuffer> {
  return Uint8Array.from(atob(key.key), (character) => character.charCodeAt(0));
}

export function forgetConfirmationKey(): Promise<unknown> {
  return clearStore(KEY_STORE);
}
