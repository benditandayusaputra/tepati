const DATE_FORMAT = new Intl.DateTimeFormat('id-ID', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  timeZone: 'Asia/Jakarta',
});

export function formatDate(iso: string): string {
  return `${DATE_FORMAT.format(new Date(iso))} WIB`;
}

const MILLISECONDS_PER_DAY = 86_400_000;

export function isoDateAfterDays(from: number, days: number): string {
  return new Date(from + days * MILLISECONDS_PER_DAY).toISOString().slice(0, 10);
}

export function pageHref(filters: Record<string, string>, cursor: string): string {
  const query = new URLSearchParams(Object.entries(filters).filter(([, value]) => value !== ''));
  query.set('cursor', cursor);
  return `?${query.toString()}`;
}

const ISO_DATE_LENGTH = 10;
const ISO_MONTH_LENGTH = 7;
const FIRST_DAY = '-01';

const LOCAL_DATE_FORMAT = new Intl.DateTimeFormat('id-ID', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  timeZone: 'UTC',
});

const LOCAL_MONTH_FORMAT = new Intl.DateTimeFormat('id-ID', {
  month: 'long',
  year: 'numeric',
  timeZone: 'UTC',
});

function utcMidnight(isoDate: string): Date {
  return new Date(`${isoDate}T00:00:00Z`);
}

export function formatLocalDate(value: string): string {
  return LOCAL_DATE_FORMAT.format(utcMidnight(value.slice(0, ISO_DATE_LENGTH)));
}

export function formatLocalMonth(value: string): string {
  return LOCAL_MONTH_FORMAT.format(utcMidnight(value.slice(0, ISO_MONTH_LENGTH) + FIRST_DAY));
}

export function nowISO(): string {
  return new Date().toISOString();
}
