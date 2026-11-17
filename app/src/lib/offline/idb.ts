const DATABASE = 'tepati';
const VERSION = 1;
export const OUTBOX_STORE = 'antrean';
export const KEY_STORE = 'kunci';

function open(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(DATABASE, VERSION);
    request.onupgradeneeded = () => {
      request.result.createObjectStore(OUTBOX_STORE, { keyPath: 'id' });
      request.result.createObjectStore(KEY_STORE, { keyPath: 'id' });
    };
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error ?? new Error('IndexedDB tidak tersedia'));
  });
}

async function run<T>(
  store: string,
  mode: IDBTransactionMode,
  action: (objects: IDBObjectStore) => IDBRequest,
): Promise<T> {
  const database = await open();
  return new Promise((resolve, reject) => {
    const request = action(database.transaction(store, mode).objectStore(store));
    request.onsuccess = () => resolve(request.result as T);
    request.onerror = () => reject(request.error ?? new Error('IndexedDB gagal'));
  });
}

export function putRecord<T extends { id: string }>(store: string, value: T): Promise<unknown> {
  return run(store, 'readwrite', (objects) => objects.put(value));
}

export function allRecords<T>(store: string): Promise<T[]> {
  return run<T[]>(store, 'readonly', (objects) => objects.getAll());
}

export function getRecord<T>(store: string, id: string): Promise<T | undefined> {
  return run<T | undefined>(store, 'readonly', (objects) => objects.get(id));
}

export function deleteRecord(store: string, id: string): Promise<unknown> {
  return run(store, 'readwrite', (objects) => objects.delete(id));
}

export function clearStore(store: string): Promise<unknown> {
  return run(store, 'readwrite', (objects) => objects.clear());
}
