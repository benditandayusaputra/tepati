import type { DayHours, TimeRange } from './types';

const MINUTES_PER_DAY = 24 * 60;
const DAYS_PER_WEEK = 7;

export type DayMode = 'CLOSED' | 'HOURS' | 'ALL_DAY';

export const ALL_DAY: TimeRange = { start: 0, end: MINUTES_PER_DAY };

export const DAY_MODE_LABELS: Record<DayMode, string> = {
  CLOSED: 'Tutup',
  HOURS: 'Jam tertentu',
  ALL_DAY: '24 jam',
};

export function dayModeOf(day: DayHours | undefined): DayMode {
  const [first, ...rest] = day?.open ?? [];
  if (!first) return 'CLOSED';
  const isAllDay = rest.length === 0 && first.start === ALL_DAY.start && first.end === ALL_DAY.end;
  return isAllDay ? 'ALL_DAY' : 'HOURS';
}

export function hoursSummary(modes: DayMode[]): string {
  const openDays = modes.filter((mode) => mode !== 'CLOSED').length;
  if (openDays === 0) return 'Jam buka belum diisi';
  const isAlwaysOpen = modes.length === DAYS_PER_WEEK && modes.every((mode) => mode === 'ALL_DAY');
  if (isAlwaysOpen) return 'Buka 24 jam setiap hari';
  return openDays === DAYS_PER_WEEK ? 'Buka setiap hari' : `Buka ${openDays} hari seminggu`;
}
