import { clockToMinutes } from '#lib/domain/zones.ts';
import type { DayHours, TimeRange } from '#lib/features/jadwal/types.ts';
import { text } from './forms';

const DAYS_PER_WEEK = 7;

function rangeOf(form: FormData, prefix: string): TimeRange[] {
  const start = clockToMinutes(text(form, `${prefix}_start`));
  const end = clockToMinutes(text(form, `${prefix}_end`));
  return start === null || end === null ? [] : [{ start, end }];
}

export function weeklyHoursOf(form: FormData): DayHours[] {
  return Array.from({ length: DAYS_PER_WEEK }, (_, weekday) => {
    const isOpen = form.get(`day${weekday}_is_open`) === 'on';
    return {
      weekday,
      open: isOpen ? rangeOf(form, `day${weekday}_open`) : [],
      receiving: isOpen ? rangeOf(form, `day${weekday}_receiving`) : [],
    };
  });
}
