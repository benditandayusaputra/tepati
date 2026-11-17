import { requestApi } from '#lib/features/akun/client.ts';

const WORKER_URL = '/sw.js';

export type PushState = 'UNSUPPORTED' | 'DENIED' | 'READY' | 'FAILED';

function keyBytes(base64: string): Uint8Array<ArrayBuffer> {
  const padded = (base64 + '='.repeat((4 - (base64.length % 4)) % 4))
    .replace(/-/g, '+')
    .replace(/_/g, '/');
  return Uint8Array.from(atob(padded), (character) => character.charCodeAt(0));
}

export function isPushSupported(): boolean {
  return 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;
}

export async function enablePush(): Promise<PushState> {
  if (!isPushSupported()) return 'UNSUPPORTED';
  const permission = await Notification.requestPermission();
  if (permission !== 'granted') return 'DENIED';
  const registration = await navigator.serviceWorker.register(WORKER_URL);
  await navigator.serviceWorker.ready;
  const key = await requestApi<{ public_key: string }>('GET', '/push/key');
  if (!key.ok) return 'FAILED';
  try {
    const subscription = await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: keyBytes(key.value.public_key),
    });
    const json = subscription.toJSON();
    const saved = await requestApi('POST', '/push/subscriptions', {
      endpoint: json.endpoint,
      keys: json.keys,
    });
    return saved.ok ? 'READY' : 'FAILED';
  } catch {
    return 'FAILED';
  }
}

export async function sendTestPush(): Promise<boolean> {
  const result = await requestApi('POST', '/push/test');
  return result.ok;
}
