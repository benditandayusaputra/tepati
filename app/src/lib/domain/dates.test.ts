import { describe, expect, it } from 'vitest';
import { formatDate, formatLocalDate, formatLocalMonth } from './dates';

describe('NFR-13 tanggal Indonesia dengan label zona', () => {
  it('memakai tanggal di zona WIB', () => {
    expect(formatDate('2026-12-06T18:30:00Z')).toBe('7 Des 2026 WIB');
  });
});

describe('BR-RPT-04 tanggal lokal usaha tanpa geser zona', () => {
  it.each([
    ['2026-11-17', '17 Nov 2026'],
    ['2026-11-17T00:00:00Z', '17 Nov 2026'],
    ['2026-01-01', '1 Jan 2026'],
    ['2026-12-31', '31 Des 2026'],
  ])('tanggal %s menjadi %s', (value, label) => {
    expect(formatLocalDate(value)).toBe(label);
  });

  it.each([
    ['2026-11', 'November 2026'],
    ['2026-10-01', 'Oktober 2026'],
    ['2026-08', 'Agustus 2026'],
  ])('bulan %s menjadi %s', (value, label) => {
    expect(formatLocalMonth(value)).toBe(label);
  });
});
