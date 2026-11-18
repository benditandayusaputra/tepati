import type { Terms } from './types';

const DEFAULT_DAILY_CUTOFF_MINUTES = 7 * 60;

export function withSchedule(terms: Terms, schedule: string): Terms {
  const isDaily = schedule === 'DAILY';
  const cutoff = terms.settlement_cutoff_minute ?? DEFAULT_DAILY_CUTOFF_MINUTES;
  return {
    ...terms,
    settlement_schedule: schedule,
    settlement_cutoff_minute: isDaily ? cutoff : null,
  };
}
