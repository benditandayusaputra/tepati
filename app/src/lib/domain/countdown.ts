const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;
const URGENT_BELOW = HOUR;
const LIVE_BELOW = 10 * MINUTE;
const DAYS_FROM_HOURS = 48;

export interface Countdown {
  text: string;
  isUrgent: boolean;
  isLive: boolean;
  isPast: boolean;
}

export function countdown(consequence: string, dueAt: string, now: number): Countdown {
  const left = new Date(dueAt).getTime() - now;
  if (left <= 0) {
    return { text: `${consequence} sudah lewat`, isUrgent: true, isLive: false, isPast: true };
  }
  return {
    text: `${consequence} dalam ${durationLabel(left)}`,
    isUrgent: left < URGENT_BELOW,
    isLive: left < LIVE_BELOW,
    isPast: false,
  };
}

function durationLabel(milliseconds: number): string {
  if (milliseconds < HOUR) {
    const minutes = Math.ceil(milliseconds / MINUTE);
    return `${minutes} menit`;
  }
  const hours = Math.floor(milliseconds / HOUR);
  if (hours < DAYS_FROM_HOURS) return `${hours} jam`;
  return `${Math.floor(milliseconds / DAY)} hari`;
}
