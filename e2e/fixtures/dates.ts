const DAY_MS = 24 * 60 * 60 * 1000;
const WIB_OFFSET_HOURS = 7;

export const SUNDAY = 0;
export const MONDAY = 1;
export const SATURDAY = 6;

export function nextWibWeekdayAt(now: Date, weekday: number, hourWib: number): Date {
  const at = new Date(now);
  at.setUTCHours(hourWib - WIB_OFFSET_HOURS, 0, 0, 0);
  while (wibWeekday(at) !== weekday || at <= now) at.setTime(at.getTime() + DAY_MS);
  return at;
}

function wibWeekday(at: Date): number {
  return new Date(at.getTime() + WIB_OFFSET_HOURS * 60 * 60 * 1000).getUTCDay();
}

export function wibLocal(at: Date): string {
  return new Date(at.getTime() + WIB_OFFSET_HOURS * 60 * 60 * 1000).toISOString().slice(0, 16);
}

export function hoursLater(at: Date, hours: number): Date {
  return new Date(at.getTime() + hours * 60 * 60 * 1000);
}

export function wibMonthStart(at: Date, monthsAhead: number, minuteOfDay: number): Date {
  const local = new Date(at.getTime() + WIB_OFFSET_HOURS * 60 * 60 * 1000);
  return new Date(
    Date.UTC(
      local.getUTCFullYear(),
      local.getUTCMonth() + monthsAhead,
      1,
      -WIB_OFFSET_HOURS,
      minuteOfDay,
    ),
  );
}
