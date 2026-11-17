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

export function nowISO(): string {
  return new Date().toISOString();
}
