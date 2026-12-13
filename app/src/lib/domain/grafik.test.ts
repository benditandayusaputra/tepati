import { describe, expect, it } from 'vitest';
import {
  arcsOf,
  axisOf,
  chartTable,
  columnSummary,
  columnsOf,
  percentOf,
  pointIndexAt,
  tooltipAnchorOf,
  shareSummary,
  sharePercents,
  shareTable,
  type ChartPoint,
  type DonutSlice,
} from './grafik';
import { sortRows } from './tabel';

function pointsOf(values: number[]): ChartPoint[] {
  return values.map((value, index) => ({
    key: `p${index}`,
    label: `Hari ${index + 1}`,
    tick: `${index + 1}`,
    value,
    valueLabel: `Rp${value}`,
  }));
}

function slicesOf(values: number[]): DonutSlice[] {
  return values.map((value, index) => ({
    key: `s${index}`,
    label: `Bagian ${index + 1}`,
    value,
    valueLabel: `Rp${value}`,
    tone: 'karbon',
  }));
}

describe('FR-RPT-05 sumbu grafik dibulatkan ke angka rapi', () => {
  it.each([
    { values: [0, 0], ceiling: 1, ticks: [0, 1] },
    { values: [3], ceiling: 3, ticks: [0, 1, 2, 3] },
    { values: [37], ceiling: 40, ticks: [0, 10, 20, 30, 40] },
    { values: [100], ceiling: 100, ticks: [0, 50, 100] },
    { values: [412500], ceiling: 600000, ticks: [0, 200000, 400000, 600000] },
  ])('puncak $values memberi batas atas $ceiling', ({ values, ceiling, ticks }) => {
    const axis = axisOf(values);
    expect(axis.ceiling).toBe(ceiling);
    expect(axis.ticks.map((tick) => tick.value)).toEqual(ticks);
  });

  it('persen garis bantu untuk batas atas 40', () => {
    expect(axisOf([37]).ticks.map((tick) => tick.percent)).toEqual([0, 25, 50, 75, 100]);
  });

  it.each([
    { values: [-5, 35], floor: -10, ceiling: 40, percents: [0, 20, 40, 60, 80, 100] },
    { values: [-30, 0], floor: -30, ceiling: 0, percents: [0, 33.3, 66.7, 100] },
  ])(
    'nilai negatif $values menurunkan batas bawah ke $floor',
    ({ values, floor, ceiling, percents }) => {
      const axis = axisOf(values);
      expect([axis.floor, axis.ceiling]).toEqual([floor, ceiling]);
      expect(axis.ticks.map((tick) => tick.percent)).toEqual(percents);
    },
  );
});

describe('FR-RPT-05 kolom grafik harian', () => {
  it('posisi, lebar, dan tinggi kolom dalam persen', () => {
    const values = [0, 10, 20, 40];
    const columns = columnsOf(pointsOf(values), axisOf(values));
    expect(columns.map((column) => column.left)).toEqual([4.5, 29.5, 54.5, 79.5]);
    expect(columns.map((column) => column.width)).toEqual([16, 16, 16, 16]);
    expect(columns.map((column) => column.height)).toEqual([0, 25, 50, 100]);
    expect(columns.map((column) => column.top)).toEqual([100, 75, 50, 0]);
  });

  it('tanpa titik memberi daftar kosong', () => {
    expect(columnsOf([], axisOf([]))).toEqual([]);
  });

  it('kolom negatif turun dari garis nol', () => {
    const values = [-5, 35];
    const columns = columnsOf(pointsOf(values), axisOf(values));
    expect(columns.map((column) => column.height)).toEqual([10, 70]);
    expect(columns.map((column) => column.top)).toEqual([80, 10]);
  });
});

describe('FR-RPT-04 donat pembagian omzet', () => {
  it('panjang busur sebanding nilai dan mulai dari sudut sebenarnya', () => {
    const arcs = arcsOf(slicesOf([1, 3]), 100, 0);
    expect(arcs.map((arc) => arc.length)).toEqual([25, 75]);
    expect(arcs.map((arc) => arc.offset)).toEqual([0, -25]);
  });

  it('celah memisahkan irisan bertetangga tanpa menggeser awalnya', () => {
    const arcs = arcsOf(slicesOf([1, 3]), 100, 2);
    expect(arcs.map((arc) => arc.length)).toEqual([23, 73]);
    expect(arcs.map((arc) => arc.offset)).toEqual([0, -25]);
  });

  it('satu irisan penuh tanpa celah', () => {
    expect(arcsOf(slicesOf([0, 4]), 100, 2).map((arc) => arc.length)).toEqual([0, 100]);
  });

  it('semua nol memberi busur kosong', () => {
    expect(arcsOf(slicesOf([0, 0]), 100, 2).map((arc) => arc.length)).toEqual([0, 0]);
  });

  it('persen bagian dibulatkan dan nol bila total nol', () => {
    expect(sharePercents([1, 3])).toEqual([25, 75]);
    expect(sharePercents([0, 0])).toEqual([0, 0]);
  });

  it('persen bagian selalu berjumlah 100', () => {
    expect(sharePercents([75000, 925000])).toEqual([8, 92]);
  });
});

describe('NFR-12 grafik punya ringkasan setara', () => {
  it('ringkasan kolom tanpa data', () => {
    expect(columnSummary('Omzet harian', pointsOf([0, 0]), 'Rp0')).toBe(
      'Omzet harian. Belum ada data pada rentang ini.',
    );
  });

  it('ringkasan kolom menyebut total dan puncak', () => {
    expect(columnSummary('Omzet harian', pointsOf([5, 40, 12]), 'Rp57')).toBe(
      'Omzet harian. Total Rp57. Tertinggi Rp40 pada Hari 2.',
    );
  });

  it('ringkasan kolom tetap menyebut puncak bila ada hari negatif', () => {
    expect(columnSummary('Untung toko harian', pointsOf([-30, 0]), 'Rp-30')).toBe(
      'Untung toko harian. Total Rp-30. Tertinggi Rp0 pada Hari 2.',
    );
  });

  it('ringkasan donat menyebut setiap bagian dan persennya', () => {
    expect(shareSummary('Pembagian omzet', slicesOf([1, 3]))).toBe(
      'Pembagian omzet. Bagian 1 Rp1, 25%; Bagian 2 Rp3, 75%.',
    );
  });
});

describe('NFR-12 grafik punya tabel setara', () => {
  it('tabel grafik mengurutkan kolom label menurut urutan titik', () => {
    const table = chartTable(pointsOf([30, 10, 20]), { label: 'Tanggal', value: 'Omzet' });
    expect(table.columns).toEqual([
      { key: 'label', label: 'Tanggal' },
      { key: 'value', label: 'Omzet', isNumeric: true },
    ]);
    const descending = sortRows(table.rows, { key: 'label', direction: 'descending' });
    expect(descending.map((row) => row.cells.label)).toEqual(['Hari 3', 'Hari 2', 'Hari 1']);
    const byValue = sortRows(table.rows, { key: 'value', direction: 'ascending' });
    expect(byValue.map((row) => row.cells.value)).toEqual(['Rp10', 'Rp20', 'Rp30']);
  });

  it('tabel donat menambah kolom bagian dalam persen', () => {
    const table = shareTable(slicesOf([1, 3]), {
      label: 'Pihak',
      value: 'Jumlah',
      share: 'Bagian',
    });
    expect(table.columns.map((column) => column.label)).toEqual(['Pihak', 'Jumlah', 'Bagian']);
    expect(table.rows.map((row) => row.cells.share)).toEqual(['25%', '75%']);
  });

  it('persen dari keseluruhan dibatasi 0 sampai 100', () => {
    expect(percentOf(5, 0)).toBe(0);
    expect(percentOf(1, 3)).toBe(33.3);
    expect(percentOf(5, 4)).toBe(100);
    expect(percentOf(-5, 4)).toBe(0);
  });
});

describe('FR-RPT-05 titik grafik yang disorot', () => {
  it.each([
    { ratio: 0, count: 7, index: 0 },
    { ratio: 0.5, count: 7, index: 3 },
    { ratio: 0.99, count: 7, index: 6 },
    { ratio: 1, count: 7, index: 6 },
    { ratio: -0.2, count: 7, index: 0 },
    { ratio: 1.3, count: 30, index: 29 },
  ])('posisi $ratio dari lebar memilih titik $index', ({ ratio, count, index }) => {
    expect(pointIndexAt(ratio, count)).toBe(index);
  });

  it.each([
    { index: 0, count: 30, anchor: 'start' },
    { index: 15, count: 30, anchor: 'center' },
    { index: 29, count: 30, anchor: 'end' },
    { index: 3, count: 7, anchor: 'center' },
    { index: 0, count: 1, anchor: 'center' },
  ])('keterangan titik $index dari $count menempel di $anchor', ({ index, count, anchor }) => {
    expect(tooltipAnchorOf(index, count)).toBe(anchor);
  });
});
