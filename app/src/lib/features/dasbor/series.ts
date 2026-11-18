import type { ChartPoint } from '#lib/domain/grafik.ts';
import type { DayValues, Metric, Period } from './types';

export const WEEK_DAYS = 7;
export const MONTH_DAYS = 30;
export const MAX_TICKS = 8;
const YEAR_LENGTH = 4;
const LOCALE = 'id-ID';
const ZONE = 'UTC';

const DAY_LABEL = new Intl.DateTimeFormat(LOCALE, {
  weekday: 'short',
  day: 'numeric',
  month: 'short',
  timeZone: ZONE,
});
const DAY_MONTH = new Intl.DateTimeFormat(LOCALE, {
  day: 'numeric',
  month: 'short',
  timeZone: ZONE,
});
const DAY_MONTH_YEAR = new Intl.DateTimeFormat(LOCALE, {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  timeZone: ZONE,
});
const DAY_ONLY = new Intl.DateTimeFormat(LOCALE, { day: 'numeric', timeZone: ZONE });
const MONTH_ONLY = new Intl.DateTimeFormat(LOCALE, { month: 'short', timeZone: ZONE });

function dateOf(localDate: string): Date {
  return new Date(`${localDate}T00:00:00Z`);
}

export function localDateLabel(localDate: string): string {
  return DAY_LABEL.format(dateOf(localDate));
}

export function periodLabel(period: Period): string {
  const isSameYear = period.from.slice(0, YEAR_LENGTH) === period.to.slice(0, YEAR_LENGTH);
  const fromFormat = isSameYear ? DAY_MONTH : DAY_MONTH_YEAR;
  return `${fromFormat.format(dateOf(period.from))} sampai ${DAY_MONTH_YEAR.format(dateOf(period.to))}`;
}

function tickEvery(length: number): number {
  return length <= WEEK_DAYS ? 1 : Math.max(WEEK_DAYS, Math.ceil(length / MAX_TICKS));
}

export function dayTicks(dates: string[]): string[] {
  const every = tickEvery(dates.length);
  let previousMonth = '';
  return dates.map((localDate, index) => {
    if ((dates.length - 1 - index) % every !== 0) return '';
    const date = dateOf(localDate);
    const month = MONTH_ONLY.format(date);
    const label = month === previousMonth ? DAY_ONLY.format(date) : DAY_MONTH.format(date);
    previousMonth = month;
    return label;
  });
}

export function dailyPoints(days: DayValues[], metric: Metric): ChartPoint[] {
  const ticks = dayTicks(days.map((day) => day.date));
  return days.map((day, index) => {
    const value = day[metric.key] ?? 0;
    return {
      key: day.date,
      label: localDateLabel(day.date),
      tick: ticks[index] ?? '',
      value,
      valueLabel: metric.format(value),
    };
  });
}
