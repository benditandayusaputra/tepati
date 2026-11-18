import { clockToMinutes } from '#lib/domain/zones.ts';
import { ALL_DAY } from '#lib/features/jadwal/hours.ts';
import type { DayHours, TimeRange } from '#lib/features/jadwal/types.ts';
import { text } from './forms';

const DAYS_PER_WEEK = 7;

function rangeOf(form: FormData, prefix: string): TimeRange[] {
  const start = clockToMinutes(text(form, `${prefix}_start`));
  const end = clockToMinutes(text(form, `${prefix}_end`));
  return start === null || end === null ? [] : [{ start, end }];
}

function dayOf(form: FormData, weekday: number): DayHours {
  const mode = text(form, `day${weekday}_mode`);
  if (mode !== 'HOURS' && mode !== 'ALL_DAY') return { weekday, open: [], receiving: [] };
  return {
    weekday,
    open: mode === 'ALL_DAY' ? [ALL_DAY] : rangeOf(form, `day${weekday}_open`),
    receiving: rangeOf(form, `day${weekday}_receiving`),
  };
}

export function weeklyHoursOf(form: FormData): DayHours[] {
  return Array.from({ length: DAYS_PER_WEEK }, (_, weekday) => dayOf(form, weekday));
}
