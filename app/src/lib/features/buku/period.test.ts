import { describe, expect, it } from 'vitest';
import { dateParam, monthParam, pageParam, permilLabel, yearParam } from './period';

const TODAY = '2026-11-18';

function urlOf(query: string): URL {
  return new URL(`https://tepati.test/app/buku?${query}`);
}

describe('FR-AKT-17 parameter periode dari alamat', () => {
  it('bulan hanya YYYY-MM, selain itu kosong', () => {
    expect(monthParam(urlOf('bulan=2026-10'), 'bulan')).toBe('2026-10');
    expect(monthParam(urlOf('bulan=2026-13'), 'bulan')).toBe('');
    expect(monthParam(urlOf(''), 'bulan')).toBe('');
  });

  it('halaman tidak sah menjadi 1', () => {
    expect(pageParam(urlOf('halaman=3'))).toBe(3);
    expect(pageParam(urlOf('halaman=0'))).toBe(1);
    expect(pageParam(urlOf('halaman=abc'))).toBe(1);
    expect(pageParam(urlOf(''))).toBe(1);
  });

  it('tahun bawaan dari hari ini', () => {
    expect(yearParam(urlOf('tahun=2025'), TODAY)).toBe(2025);
    expect(yearParam(urlOf('tahun=20x5'), TODAY)).toBe(2026);
  });

  it('tanggal tidak sah memakai hari ini', () => {
    expect(dateParam(urlOf('per=2026-09-30'), 'per', TODAY)).toBe('2026-09-30');
    expect(dateParam(urlOf('per=kemarin'), 'per', TODAY)).toBe(TODAY);
  });

  it('BR-AKT-45 permil ditulis sebagai persen satu desimal', () => {
    expect(permilLabel(158)).toBe('15,8%');
    expect(permilLabel(-5)).toBe('-0,5%');
  });
});
