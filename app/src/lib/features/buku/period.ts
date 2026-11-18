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
