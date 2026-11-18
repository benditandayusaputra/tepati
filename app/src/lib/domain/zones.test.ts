import { describe, expect, it } from 'vitest';
import {
  clockToMinutes,
  formatDateTimeInZone,
  formatTimeInZone,
  isoToLocalInput,
  localToISO,
  minutesToClock,
  zoneLabel,
} from './zones';

describe('BR-ORG-08 waktu ditampilkan dalam zona usaha', () => {
  it('menampilkan WIB, WITA, dan WIT untuk saat yang sama', () => {
    const instant = '2026-12-09T09:00:00Z';
    expect(formatDateTimeInZone(instant, 'Asia/Jakarta')).toMatch(/16[.:]00 WIB$/);
    expect(formatDateTimeInZone(instant, 'Asia/Makassar')).toMatch(/17[.:]00 WITA$/);
    expect(formatDateTimeInZone(instant, 'Asia/Jayapura')).toMatch(/18[.:]00 WIT$/);
  });

  it('memakai WIB untuk zona yang tidak dikenal', () => {
    expect(zoneLabel('Europe/London')).toBe('WIB');
  });
});

describe('FR-JDW-01 jam buka sebagai menit', () => {
  it('mengubah menit menjadi jam dan sebaliknya', () => {
    expect(minutesToClock(1020)).toBe('17.00');
    expect(clockToMinutes('06:30')).toBe(390);
    expect(clockToMinutes('17.00')).toBe(1020);
  });

  it('menolak jam yang tidak sah', () => {
    expect(clockToMinutes('25:00')).toBeNull();
    expect(clockToMinutes('jam lima')).toBeNull();
  });
});

describe('localToISO', () => {
  it('menambahkan selisih zona usaha', () => {
    expect(localToISO('2026-12-18T09:30', 'Asia/Makassar')).toBe('2026-12-18T09:30:00+08:00');
    expect(localToISO('2026-12-18T09:30', 'Eropa/Lain')).toBe('2026-12-18T09:30:00+07:00');
  });
});

describe('17.2 jam sesi jastip', () => {
  it('isi datetime-local mengikuti zona sesi', () => {
    expect(isoToLocalInput('2026-12-18T02:30:00Z', 'Asia/Makassar')).toBe('2026-12-18T10:30');
    expect(isoToLocalInput('2026-12-18T17:05:00Z', 'Asia/Jakarta')).toBe('2026-12-19T00:05');
  });

  it('jam saja untuk keterangan KPI', () => {
    expect(formatTimeInZone('2026-12-14T03:00:00Z', 'Asia/Jakarta')).toMatch(/^10[.:]00 WIB$/);
  });
});
