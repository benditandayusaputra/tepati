import { requestApi } from '#lib/features/akun/client.ts';

export type PushState = 'UNSUPPORTED' | 'DENIED' | 'READY' | 'OFF' | 'FAILED';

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
  const registration = await navigator.serviceWorker.ready;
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

export async function currentPushState(): Promise<PushState> {
  if (!isPushSupported()) return 'UNSUPPORTED';
  if (Notification.permission === 'denied') return 'DENIED';
  const subscription = await currentSubscription();
  return subscription ? 'READY' : 'OFF';
}

export async function disablePush(): Promise<PushState> {
  if (!isPushSupported()) return 'UNSUPPORTED';
  const subscription = await currentSubscription();
  if (!subscription) return 'OFF';
  const removed = await requestApi('POST', '/push/subscriptions/remove', {
    endpoint: subscription.endpoint,
  });
  if (!removed.ok) return 'FAILED';
  return (await unsubscribe(subscription)) ? 'OFF' : 'FAILED';
}

async function currentSubscription(): Promise<PushSubscription | null> {
  const registration = await navigator.serviceWorker.ready;
  return registration.pushManager.getSubscription();
}

async function unsubscribe(subscription: PushSubscription): Promise<boolean> {
  try {
    return await subscription.unsubscribe();
  } catch {
    return false;
  }
}

export async function sendTestPush(): Promise<boolean> {
  const result = await requestApi('POST', '/push/test');
  return result.ok;
}
