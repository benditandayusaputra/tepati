import { pageHref } from '#lib/domain/dates.ts';
import type { AppNotification } from '#lib/features/titip/records.ts';

export type InboxFilter = 'semua' | 'belum-dibaca' | 'mendesak';

export interface InboxPage {
  items: AppNotification[];
  unread: number;
  filter: InboxFilter;
  next_cursor: string;
  has_more: boolean;
}

export const NOTIFICATIONS_DEPENDENCY = 'app:pemberitahuan';
export const INBOX_PATH = '/app/pemberitahuan';
const DEFAULT_FILTER: InboxFilter = 'semua';
const API_PATH = '/notifications';
const FORWARDED_PARAMS = ['saring', 'cursor'];
const URGENT_BANNER_LIFETIME_MS = 24 * 60 * 60_000;

const ALL_FILTER = {
  key: DEFAULT_FILTER,
  label: 'Semua',
  empty: 'Belum ada pemberitahuan. Kabar dari mitra dan pengingat tenggat muncul di sini.',
};

export const INBOX_FILTERS: { key: InboxFilter; label: string; empty: string }[] = [
  ALL_FILTER,
  { key: 'belum-dibaca', label: 'Belum dibaca', empty: 'Semua pemberitahuan sudah dibaca.' },
  { key: 'mendesak', label: 'Mendesak', empty: 'Tidak ada pemberitahuan mendesak.' },
];

function filterParam(filter: InboxFilter): string {
  return filter === DEFAULT_FILTER ? '' : filter;
}

export function inboxHref(filter: InboxFilter): string {
  const saring = filterParam(filter);
  return saring ? `${INBOX_PATH}?saring=${saring}` : INBOX_PATH;
}

export function olderHref(filter: InboxFilter, cursor: string): string {
  return pageHref({ saring: filterParam(filter) }, cursor);
}

export function inboxApiPath(params: URLSearchParams): string {
  const query = new URLSearchParams();
  for (const name of FORWARDED_PARAMS) {
    const value = params.get(name);
    if (value) query.set(name, value);
  }
  const search = query.toString();
  return search ? `${API_PATH}?${search}` : API_PATH;
}

export function emptyMessageOf(filter: InboxFilter): string {
  return INBOX_FILTERS.find((item) => item.key === filter)?.empty ?? ALL_FILTER.empty;
}

export function isUrgentBanner(notification: AppNotification, now: number): boolean {
  const age = now - Date.parse(notification.created_at);
  return (
    notification.urgency === 'URGENT' && !notification.read_at && age < URGENT_BANNER_LIFETIME_MS
  );
}

export function hasNewArrival(
  lastSeenID: string | null | undefined,
  latestID: string | null,
): boolean {
  if (lastSeenID === undefined) return false;
  return latestID !== null && latestID !== lastSeenID;
}
