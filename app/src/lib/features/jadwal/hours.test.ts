import { describe, expect, it } from 'vitest';
import { dayModeOf, hoursSummary, type DayMode } from './hours';

describe('FR-JDW-01 jam buka 24 jam', () => {
  it('pukul 00.00 sampai 24.00 dibaca sebagai buka 24 jam', () => {
    expect(dayModeOf({ weekday: 1, open: [{ start: 0, end: 1440 }], receiving: [] })).toBe(
      'ALL_DAY',
    );
  });

  it('dua rentang yang menyambung tetap jam tertentu', () => {
    const open = [
      { start: 0, end: 720 },
      { start: 780, end: 1440 },
    ];
    expect(dayModeOf({ weekday: 1, open, receiving: [] })).toBe('HOURS');
  });

  it('hari tanpa jam buka dibaca tutup', () => {
    expect(dayModeOf(undefined)).toBe('CLOSED');
  });

  it('ringkasan jam mingguan', () => {
    const allDay: DayMode[] = Array.from({ length: 7 }, () => 'ALL_DAY');
    expect(hoursSummary(allDay)).toBe('Buka 24 jam setiap hari');
    expect(hoursSummary(['HOURS', ...allDay.slice(1)])).toBe('Buka setiap hari');
    expect(hoursSummary(['CLOSED', ...allDay.slice(1)])).toBe('Buka 6 hari seminggu');
    expect(hoursSummary(Array.from({ length: 7 }, () => 'CLOSED'))).toBe('Jam buka belum diisi');
  });
});
