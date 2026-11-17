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
