import { describe, expect, it } from 'vitest';
import { axisOf, type ChartPoint, type DonutSlice } from './grafik';
import {
  lineShapeOf,
  stackSegmentsOf,
  stackSummary,
  stackTable,
  type StackBar,
} from './grafik-bentuk';

function pointsOf(values: number[]): ChartPoint[] {
  return values.map((value, index) => ({
    key: `p${index}`,
    label: `Hari ${index + 1}`,
    tick: `${index + 1}`,
    value,
    valueLabel: `Rp${value}`,
  }));
}

function slice(key: string, value: number): DonutSlice {
  return { key, label: key, value, valueLabel: `Rp${value}`, tone: 'karbon' };
}

const BARS: StackBar[] = [
  {
    key: 'aset',
    label: 'Aset',
    valueLabel: 'Rp100',
    slices: [slice('lancar', 60), slice('tetap', 40)],
  },
  { key: 'dana', label: 'Dana', valueLabel: 'Rp50', slices: [slice('utang', 50)] },
];

describe('NFR-12 grafik garis menggambar tren di tengah tiap slot', () => {
  it('titik di tengah slot dan tinggi mengikuti sumbu', () => {
    const points = pointsOf([0, 50, 100]);
    const shape = lineShapeOf(points, axisOf([0, 50, 100]));
    expect(shape.dots.map((dot) => dot.x)).toEqual([16.7, 50, 83.3]);
    expect(shape.dots.map((dot) => dot.y)).toEqual([100, 50, 0]);
    expect(shape.line).toBe('M16.7,100 L50,50 L83.3,0');
    expect(shape.area).toBe('M16.7,100 L16.7,100 L50,50 L83.3,0 L83.3,100 Z');
  });

  it('nilai negatif turun di bawah garis nol', () => {
    const shape = lineShapeOf(pointsOf([-10, 10]), axisOf([-10, 10]));
    expect(shape.area.startsWith('M25,50 ')).toBe(true);
    expect(shape.dots[0]?.y).toBe(100);
  });

  it('tanpa titik menghasilkan jalur kosong', () => {
    expect(lineShapeOf([], axisOf([]))).toEqual({ line: '', area: '', dots: [] });
  });
});

describe('NFR-12 grafik tumpuk membandingkan susunan beberapa batang', () => {
  it('lebar dihitung terhadap batang terpanjang', () => {
    const segments = stackSegmentsOf(BARS);
    expect(segments[0]?.map((segment) => segment.width)).toEqual([60, 40]);
    expect(segments[1]?.map((segment) => segment.width)).toEqual([50]);
  });

  it('bagian negatif tidak digambar dan semua nol tetap aman', () => {
    const negative = [{ ...BARS[1]!, slices: [slice('ekuitas', -20), slice('utang', 10)] }];
    expect(stackSegmentsOf(negative)[0]?.map((segment) => segment.width)).toEqual([0, 100]);
    const empty = [{ ...BARS[1]!, slices: [slice('utang', 0)] }];
    expect(stackSegmentsOf(empty)[0]?.[0]?.width).toBe(0);
  });

  it('tabel cadangan memuat batang dan setiap bagiannya', () => {
    const table = stackTable(BARS, { label: 'Pos', value: 'Jumlah' });
    expect(table.rows.map((row) => row.cells.label)).toEqual([
      'Aset',
      'Aset: lancar',
      'Aset: tetap',
      'Dana',
      'Dana: utang',
    ]);
    expect(table.columns[1]?.isNumeric).toBe(true);
  });

  it('ringkasan terbaca pembaca layar', () => {
    expect(stackSummary('Struktur', BARS)).toBe(
      'Struktur. Aset Rp100: lancar Rp60, tetap Rp40; Dana Rp50: utang Rp50.',
    );
  });
});
