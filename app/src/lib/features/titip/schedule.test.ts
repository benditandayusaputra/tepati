import { describe, expect, it } from 'vitest';
import { scheduleLabel } from './labels';
import { withSchedule } from './schedule';
import type { Terms } from './types';

const onCount: Terms = {
  settlement_schedule: 'ON_COUNT',
  settlement_cutoff_minute: null,
  payment_term_days: 0,
  count_rhythm: 'EACH_VISIT',
  standing_weekdays: [],
  standing_window: null,
  notice_cutoff_days: 1,
  notice_cutoff_minutes: 1020,
  failed_delivery_fee: 10_000,
  note: '',
};

describe('BR-STL-14 setoran harian dengan jam tutup buku', () => {
  it('memilih harian mengisi jam tutup buku pukul 07.00', () => {
    expect(withSchedule(onCount, 'DAILY').settlement_cutoff_minute).toBe(420);
  });

  it('jam yang sudah dipilih tetap dipakai', () => {
    const daily = { ...onCount, settlement_schedule: 'DAILY', settlement_cutoff_minute: 1320 };
    expect(withSchedule(daily, 'DAILY').settlement_cutoff_minute).toBe(1320);
  });

  it('jadwal lain mengosongkan jam tutup buku', () => {
    const daily = { ...onCount, settlement_schedule: 'DAILY', settlement_cutoff_minute: 420 };
    expect(withSchedule(daily, 'WEEKLY').settlement_cutoff_minute).toBeNull();
  });

  it('label harian menyebut jamnya', () => {
    expect(scheduleLabel('DAILY', 0)).toBe('Harian, tutup buku pukul 00.00');
    expect(scheduleLabel('WEEKLY', null)).toBe('Mingguan');
  });
});
