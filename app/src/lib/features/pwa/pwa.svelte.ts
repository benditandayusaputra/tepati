import { getContext, setContext } from 'svelte';

const CONTEXT_KEY = Symbol('pwa');
export const ACTION_DONE_EVENT = 'tepati:aksi-selesai';
const IOS_DEVICE = /iphone|ipad|ipod/i;

interface InstallPromptEvent extends Event {
  prompt(): Promise<void>;
  userChoice: Promise<{ outcome: 'accepted' | 'dismissed' }>;
}

export class PwaState {
  installEvent: InstallPromptEvent | null = $state(null);
  isStandalone = $state(false);
  isIos = $state(false);
  isOffline = $state(false);
  hasActed = $state(false);
  waitingWorker: ServiceWorker | null = $state(null);
  canInstall = $derived(!this.isStandalone && (this.installEvent !== null || this.isIos));
  shouldInvite = $derived(this.canInstall && this.hasActed);

  connect(): () => void {
    this.isStandalone = matchMedia('(display-mode: standalone)').matches;
    this.isIos = IOS_DEVICE.test(navigator.userAgent);
    this.isOffline = !navigator.onLine;
    const listeners: [EventTarget, string, EventListener][] = [
      [window, 'beforeinstallprompt', (event) => this.keepInstallEvent(event)],
      [window, 'appinstalled', () => (this.isStandalone = true)],
      [window, 'online', () => (this.isOffline = false)],
      [window, 'offline', () => (this.isOffline = true)],
      [document, ACTION_DONE_EVENT, () => (this.hasActed = true)],
    ];
    for (const [target, name, listener] of listeners) target.addEventListener(name, listener);
    void this.watchUpdates();
    return () => {
      for (const [target, name, listener] of listeners) target.removeEventListener(name, listener);
    };
  }

  async install(): Promise<void> {
    const event = this.installEvent;
    if (!event) return;
    await event.prompt();
    const choice = await event.userChoice;
    this.installEvent = null;
    if (choice.outcome === 'accepted') this.isStandalone = true;
  }

  useNewVersion() {
    navigator.serviceWorker.addEventListener('controllerchange', () => location.reload(), {
      once: true,
    });
    this.waitingWorker?.postMessage('PAKAI_VERSI_BARU');
  }

  private keepInstallEvent(event: Event) {
    event.preventDefault();
    this.installEvent = event as InstallPromptEvent;
  }

  private async watchUpdates() {
    if (!('serviceWorker' in navigator)) return;
    const registration = await navigator.serviceWorker.getRegistration();
    if (!registration) return;
    const keepWaiting = () => {
      if (registration.waiting && navigator.serviceWorker.controller) {
        this.waitingWorker = registration.waiting;
      }
    };
    keepWaiting();
    registration.addEventListener('updatefound', () => {
      registration.installing?.addEventListener('statechange', keepWaiting);
    });
  }
}

export function providePwa(): PwaState {
  return setContext(CONTEXT_KEY, new PwaState());
}

export function usePwa(): PwaState {
  return getContext<PwaState>(CONTEXT_KEY);
}

export function announceActionDone() {
  document.dispatchEvent(new Event(ACTION_DONE_EVENT));
}

export async function forgetOfflineReads() {
  const registration = await navigator.serviceWorker?.getRegistration();
  registration?.active?.postMessage('LUPAKAN_DATA');
}
