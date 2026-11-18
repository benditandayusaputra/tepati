import { formatDate } from '#lib/domain/dates.ts';
import type { AppNotification } from '#lib/features/titip/records.ts';
import type { IconName } from '#lib/ui/ikon.ts';
import type { InboxPage } from './inbox.ts';

export interface NotificationPreview {
  items: AppNotification[];
  unread: number;
}

export const PREVIEW_SIZE = 5;
const MINUTE_MS = 60_000;
const HOUR_MS = 60 * MINUTE_MS;
const DAY_MS = 24 * HOUR_MS;
const WEEK_MS = 7 * DAY_MS;
const DEFAULT_ICON: IconName = 'lonceng';

const ICON_BY_PREFIX: [string, IconName][] = [
  ['CLOSURE_', 'toko-tutup'],
  ['COUNT_', 'hitung-sisa'],
  ['DISPUTE_', 'masalah-sisa'],
  ['DOCUMENT_', 'perjanjian'],
  ['PROPOSAL_', 'perjanjian'],
  ['PARTNERSHIP_', 'mitra'],
  ['DROP_', 'kotak'],
  ['WAYBILL_', 'struk'],
  ['JASTIP_', 'tas'],
  ['PLAN_', 'antar'],
  ['SETTLEMENT_', 'dompet'],
];

export function previewOf(inbox: InboxPage | null): NotificationPreview {
  return { items: inbox?.items.slice(0, PREVIEW_SIZE) ?? [], unread: inbox?.unread ?? 0 };
}

export function notificationIconOf(type: string): IconName {
  return ICON_BY_PREFIX.find(([prefix]) => type.startsWith(prefix))?.[1] ?? DEFAULT_ICON;
}

export function relativeTimeOf(iso: string, nowMs: number): string {
  const elapsed = Math.max(0, nowMs - Date.parse(iso));
  if (elapsed < MINUTE_MS) return 'Baru saja';
  if (elapsed < HOUR_MS) return `${Math.floor(elapsed / MINUTE_MS)} menit lalu`;
  if (elapsed < DAY_MS) return `${Math.floor(elapsed / HOUR_MS)} jam lalu`;
  if (elapsed < WEEK_MS) return `${Math.floor(elapsed / DAY_MS)} hari lalu`;
  return formatDate(iso);
}
