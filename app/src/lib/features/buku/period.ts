export interface PeriodRange {
  from: string;
  to: string;
}

export function periodOf(url: URL, today: string): PeriodRange {
  const from = url.searchParams.get('dari') ?? `${today.slice(0, 7)}-01`;
  const to = url.searchParams.get('sampai') ?? today;
  return { from, to };
}

export function periodQuery(period: PeriodRange): string {
  return `from=${encodeURIComponent(period.from)}&to=${encodeURIComponent(period.to)}`;
}

const DAY_MS = 86_400_000;
const ISO_DATE_LENGTH = 10;
const FIRST_DAY = '01';
const MONTHS_PER_YEAR = 12;

export function previousPeriod(period: PeriodRange): PeriodRange {
  const to = shiftDays(period.from, -1);
  if (period.from.endsWith(`-${FIRST_DAY}`)) {
    return { from: monthStartBefore(period.from, monthSpan(period) + 1), to };
  }
  const length = Math.round((dateOf(period.to) - dateOf(period.from)) / DAY_MS);
  return { from: shiftDays(to, -length), to };
}

function monthSpan(period: PeriodRange): number {
  const [fromYear = 0, fromMonth = 0] = period.from.split('-').map(Number);
  const [toYear = 0, toMonth = 0] = period.to.split('-').map(Number);
  return Math.max(0, (toYear - fromYear) * MONTHS_PER_YEAR + toMonth - fromMonth);
}

function monthStartBefore(date: string, months: number): string {
  const [year = 0, month = 0] = date.split('-').map(Number);
  const start = new Date(Date.UTC(year, month - 1 - months, 1));
  return start.toISOString().slice(0, ISO_DATE_LENGTH);
}

function shiftDays(date: string, days: number): string {
  return new Date(dateOf(date) + days * DAY_MS).toISOString().slice(0, ISO_DATE_LENGTH);
}

function dateOf(date: string): number {
  return Date.parse(`${date}T00:00:00Z`);
}

const PERMIL_PER_PERCENT = 10;

export function permilLabel(permil: number): string {
  const sign = permil < 0 ? '-' : '';
  const absolute = Math.abs(permil);
  return `${sign}${Math.floor(absolute / PERMIL_PER_PERCENT)},${absolute % PERMIL_PER_PERCENT}%`;
}

const MONTH_PATTERN = /^\d{4}-(0[1-9]|1[0-2])$/;
const DATE_PATTERN = /^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$/;
const YEAR_PATTERN = /^\d{4}$/;
const FIRST_PAGE = 1;
const YEAR_LENGTH = 4;

export function monthParam(url: URL, name: string): string {
  const value = url.searchParams.get(name) ?? '';
  return MONTH_PATTERN.test(value) ? value : '';
}

export function pageParam(url: URL): number {
  const page = Number(url.searchParams.get('halaman'));
  return Number.isInteger(page) && page >= FIRST_PAGE ? page : FIRST_PAGE;
}

export function yearParam(url: URL, today: string): number {
  const value = url.searchParams.get('tahun') ?? '';
  return Number(YEAR_PATTERN.test(value) ? value : today.slice(0, YEAR_LENGTH));
}

export function dateParam(url: URL, name: string, today: string): string {
  const value = url.searchParams.get(name) ?? '';
  return DATE_PATTERN.test(value) ? value : today;
}
