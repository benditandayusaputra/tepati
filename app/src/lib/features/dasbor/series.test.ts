import { describe, expect, it } from 'vitest';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import { dailyPoints, dayTicks, localDateLabel, MAX_TICKS, periodLabel } from './series';

const DAY_MS = 86_400_000;

function datesFrom(first: string, count: number): string[] {
  const start = new Date(`${first}T00:00:00Z`).getTime();
  return Array.from({ length: count }, (_, index) =>
    new Date(start + index * DAY_MS).toISOString().slice(0, 10),
  );
}

describe('BR-ORG-08 tanggal grafik dalam zona usaha', () => {
  it('tanggal lokal ditulis dengan hari dan bulan singkat', () => {
    expect(localDateLabel('2026-11-17')).toBe('Sel, 17 Nov');
  });

  it('30 hari diberi label tiap 7 hari dari hari ini dengan bulan saat berganti', () => {
    const ticks = dayTicks(datesFrom('2026-10-19', 30));
    const labelled = ticks.flatMap((tick, index) => (tick === '' ? [] : [[index, tick]]));
    expect(labelled).toEqual([
      [1, '20 Okt'],
      [8, '27'],
      [15, '3 Nov'],
      [22, '10'],
      [29, '17'],
    ]);
  });

  it('FR-RPT-11 rentang 366 hari diberi paling banyak delapan label dan hari terakhir selalu berlabel', () => {
    const ticks = dayTicks(datesFrom('2025-11-17', 366));
    expect(ticks.filter((tick) => tick !== '').length).toBeLessThanOrEqual(MAX_TICKS);
    expect(ticks.at(-1)).not.toBe('');
  });

  it('7 hari diberi label semua', () => {
    expect(dayTicks(datesFrom('2026-11-11', 7))).toEqual([
      '11 Nov',
      '12',
      '13',
      '14',
      '15',
      '16',
      '17',
    ]);
  });
});

describe('BR-ORG-08 rentang dan titik grafik dalam zona usaha', () => {
  it('periode ditulis dari tanggal awal sampai akhir', () => {
    expect(periodLabel({ from: '2026-10-19', to: '2026-11-17' })).toBe('19 Okt sampai 17 Nov 2026');
  });

  it('periode yang melewati pergantian tahun menulis tahun di kedua tanggal', () => {
    expect(periodLabel({ from: '2026-12-04', to: '2027-01-02' })).toBe(
      '4 Des 2026 sampai 2 Jan 2027',
    );
  });

  it('titik grafik memakai nilai metrik dan nol bila kosong', () => {
    const metric = {
      key: 'gross_amount',
      label: 'Omzet',
      title: 'Omzet harian',
      format: formatRupiah,
    } as const;
    const points = dailyPoints(
      [{ date: '2026-11-17', gross_amount: 8000 }, { date: '2026-11-18' }],
      metric,
    );
    expect(points.map((point) => [point.label, point.value, point.valueLabel])).toEqual([
      ['Sel, 17 Nov', 8000, 'Rp8.000'],
      ['Rab, 18 Nov', 0, 'Rp0'],
    ]);
  });
});
