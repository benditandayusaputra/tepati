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
        day1_is_open: 'on',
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

  it('hari tanpa centang dianggap tutup walau jamnya terisi', () => {
    const days = weeklyHoursOf(formOf({ day0_open_start: '08:00', day0_open_end: '12:00' }));
    expect(days[0]).toEqual({ weekday: 0, open: [], receiving: [] });
  });

  it('jam terima kosong berarti sama dengan jam buka', () => {
    const days = weeklyHoursOf(
      formOf({ day2_is_open: 'on', day2_open_start: '06:00', day2_open_end: '20:00' }),
    );
    expect(days[2]?.receiving).toEqual([]);
  });
});
