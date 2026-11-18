import { describe, expect, it } from 'vitest';
import { weeklyHoursOf } from './schedule-form';

function formOf(entries: Record<string, string>): FormData {
  const form = new FormData();
  for (const [name, value] of Object.entries(entries)) form.set(name, value);
  return form;
}

describe('FR-JDW-01 formulir jam mingguan', () => {
  it('membaca hari buka dengan jam buka dan jam terima', () => {
    const days = weeklyHoursOf(
      formOf({
        day1_mode: 'HOURS',
        day1_open_start: '08:00',
        day1_open_end: '17:00',
        day1_receiving_start: '08:00',
        day1_receiving_end: '11:00',
      }),
    );
    expect(days).toHaveLength(7);
    expect(days[1]).toEqual({
      weekday: 1,
      open: [{ start: 480, end: 1020 }],
      receiving: [{ start: 480, end: 660 }],
    });
  });

  it('hari tutup diabaikan walau jamnya terisi', () => {
    const days = weeklyHoursOf(
      formOf({ day0_mode: 'CLOSED', day0_open_start: '08:00', day0_open_end: '12:00' }),
    );
    expect(days[0]).toEqual({ weekday: 0, open: [], receiving: [] });
  });

  it('jam terima kosong berarti sama dengan jam buka', () => {
    const days = weeklyHoursOf(
      formOf({ day2_mode: 'HOURS', day2_open_start: '06:00', day2_open_end: '20:00' }),
    );
    expect(days[2]?.receiving).toEqual([]);
  });
});

describe('FR-JDW-01 toko buka 24 jam', () => {
  it('buka 24 jam menyimpan pukul 00.00 sampai 24.00 tanpa membaca jam buka', () => {
    const days = weeklyHoursOf(
      formOf({
        day3_mode: 'ALL_DAY',
        day3_open_start: '08:00',
        day3_open_end: '12:00',
        day3_receiving_start: '06:00',
        day3_receiving_end: '10:00',
      }),
    );
    expect(days[3]).toEqual({
      weekday: 3,
      open: [{ start: 0, end: 1440 }],
      receiving: [{ start: 360, end: 600 }],
    });
  });
});
