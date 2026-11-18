const ZONE_LABELS: Record<string, string> = {
  'Asia/Jakarta': 'WIB',
  'Asia/Makassar': 'WITA',
  'Asia/Jayapura': 'WIT',
};

const ZONE_OFFSETS: Record<string, string> = {
  'Asia/Jakarta': '+07:00',
  'Asia/Makassar': '+08:00',
  'Asia/Jayapura': '+09:00',
};

const DEFAULT_ZONE = 'Asia/Jakarta';
const DEFAULT_LABEL = 'WIB';

export function zoneLabel(timezone: string): string {
  return ZONE_LABELS[timezone] ?? DEFAULT_LABEL;
}

function zoneOf(timezone: string): string {
  return timezone in ZONE_LABELS ? timezone : DEFAULT_ZONE;
}

export function formatDateTimeInZone(iso: string, timezone: string): string {
  const format = new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
    timeZone: zoneOf(timezone),
  });
  return `${format.format(new Date(iso)).replace(',', '')} ${zoneLabel(timezone)}`;
}

export function formatDateInZone(iso: string, timezone: string): string {
  const format = new Intl.DateTimeFormat('id-ID', {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    timeZone: zoneOf(timezone),
  });
  return format.format(new Date(iso));
}

export function minutesToClock(minutes: number): string {
  const hours = Math.floor(minutes / 60);
  return `${String(hours).padStart(2, '0')}.${String(minutes % 60).padStart(2, '0')}`;
}

export function clockToMinutes(clock: string): number | null {
  const match = /^(\d{2})[.:](\d{2})$/.exec(clock);
  if (!match) return null;
  const minutes = Number(match[1]) * 60 + Number(match[2]);
  return minutes <= 24 * 60 ? minutes : null;
}

export function localToISO(local: string, timezone: string): string {
  return `${local}:00${ZONE_OFFSETS[zoneOf(timezone)] ?? ZONE_OFFSETS[DEFAULT_ZONE]}`;
}

export function formatTimeInZone(iso: string, timezone: string): string {
  const format = new Intl.DateTimeFormat('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
    timeZone: zoneOf(timezone),
  });
  return `${format.format(new Date(iso))} ${zoneLabel(timezone)}`;
}

export function isoToLocalInput(iso: string, timezone: string): string {
  const parts = new Intl.DateTimeFormat('en-GB', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
    timeZone: zoneOf(timezone),
  }).formatToParts(new Date(iso));
  const part = (type: Intl.DateTimeFormatPartTypes) =>
    parts.find((item) => item.type === type)?.value ?? '';
  return `${part('year')}-${part('month')}-${part('day')}T${part('hour')}:${part('minute')}`;
}
