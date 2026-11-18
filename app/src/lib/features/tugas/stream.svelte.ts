import { invalidate } from '$app/navigation';
import { requestApi } from '#lib/features/akun/client.ts';
import { hasNewArrival, NOTIFICATIONS_DEPENDENCY } from '#lib/features/pemberitahuan/inbox.ts';
import type { AppNotification } from '#lib/features/titip/records.ts';

const STREAM_URL = '/api/notifications/stream';
const FALLBACK_URL = '/api/notifications';
const FALLBACK_INTERVAL_MS = 30_000;
const HIDDEN_LIMIT_MS = 5 * 60_000;

interface Snapshot {
  unread: number;
  latest: AppNotification | null;
}

export class NotificationStream {
  unread = $state(0);
  urgent = $state<AppNotification | null>(null);
  #source: EventSource | null = null;
  #fallback: ReturnType<typeof setInterval> | null = null;
  #hiddenTimer: ReturnType<typeof setTimeout> | null = null;

  start() {
    this.#connect();
    document.addEventListener('visibilitychange', this.#onVisibility);
    return () => {
      document.removeEventListener('visibilitychange', this.#onVisibility);
      this.#disconnect();
    };
  }

  dismiss() {
    this.urgent = null;
  }

  #acknowledged = '';
  #lastSeenID: string | null | undefined = undefined;

  #refreshInbox(latest: AppNotification | null) {
    const latestID = latest?.id ?? null;
    if (hasNewArrival(this.#lastSeenID, latestID)) void invalidate(NOTIFICATIONS_DEPENDENCY);
    this.#lastSeenID = latestID;
  }

  #acknowledge(latest: AppNotification | null) {
    if (!latest || this.#acknowledged === latest.id) return;
    this.#acknowledged = latest.id;
    void requestApi('POST', `/notifications/${latest.id}/delivered`);
  }

  #apply(snapshot: Snapshot) {
    this.unread = snapshot.unread;
    const latest = snapshot.latest;
    this.#refreshInbox(latest);
    this.#acknowledge(latest);
    this.urgent = latest && latest.urgency === 'URGENT' && !latest.read_at ? latest : this.urgent;
  }

  #connect() {
    if (this.#source) return;
    this.#source = new EventSource(STREAM_URL);
    this.#source.addEventListener('notification', (event) =>
      this.#apply(JSON.parse(event.data) as Snapshot),
    );
    this.#source.onerror = () => this.#startFallback();
  }

  #disconnect() {
    this.#source?.close();
    this.#source = null;
    if (this.#fallback) clearInterval(this.#fallback);
    this.#fallback = null;
  }

  #startFallback() {
    if (this.#fallback) return;
    this.#fallback = setInterval(() => void this.#poll(), FALLBACK_INTERVAL_MS);
  }

  async #poll() {
    if (document.visibilityState !== 'visible') return;
    try {
      const response = await fetch(FALLBACK_URL);
      const envelope = (await response.json()) as {
        data?: { unread: number; items: AppNotification[] };
      };
      if (envelope.data)
        this.#apply({ unread: envelope.data.unread, latest: envelope.data.items[0] ?? null });
    } catch {
      return;
    }
  }

  #onVisibility = () => {
    if (this.#hiddenTimer) clearTimeout(this.#hiddenTimer);
    if (document.visibilityState === 'visible') {
      this.#connect();
      return;
    }
    this.#hiddenTimer = setTimeout(() => this.#disconnect(), HIDDEN_LIMIT_MS);
  };
}
