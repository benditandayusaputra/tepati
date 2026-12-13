import { describe, expect, it } from 'vitest';
import {
  filterRows,
  nextSort,
  pageOf,
  sortFromChoice,
  sortRows,
  sortChoiceOf,
  type TableRow,
} from './tabel';

function rowOf(name: string, sold: number): TableRow {
  return {
    key: name,
    cells: { name, sold: `${sold} unit` },
    sortValues: { sold },
  };
}

const ROWS = [rowOf('Warung Bu Sri', 20), rowOf('Toko Pak Dedi', 5), rowOf('Kios Ani', 120)];

function namesOf(rows: TableRow[]): string[] {
  return rows.map((row) => row.cells.name ?? '');
}

describe('FR-RPT-02 tabel laporan: urut', () => {
  it('angka diurutkan menurut nilai urut, naik dan turun', () => {
    expect(namesOf(sortRows(ROWS, { key: 'sold', direction: 'ascending' }))).toEqual([
      'Toko Pak Dedi',
      'Warung Bu Sri',
      'Kios Ani',
    ]);
    expect(namesOf(sortRows(ROWS, { key: 'sold', direction: 'descending' }))).toEqual([
      'Kios Ani',
      'Warung Bu Sri',
      'Toko Pak Dedi',
    ]);
  });

  it('teks diurutkan dengan susunan bahasa Indonesia', () => {
    const rows = [rowOf('warung', 1), rowOf('Apotek', 1), rowOf('kios', 1)];
    expect(namesOf(sortRows(rows, { key: 'name', direction: 'ascending' }))).toEqual([
      'Apotek',
      'kios',
      'warung',
    ]);
  });

  it('nilai sama tetap pada urutan semula', () => {
    const rows = [rowOf('B', 7), rowOf('A', 7), rowOf('C', 7)];
    expect(namesOf(sortRows(rows, { key: 'sold', direction: 'descending' }))).toEqual([
      'B',
      'A',
      'C',
    ]);
  });

  it('tanpa urutan memberi salinan', () => {
    const copy = sortRows(ROWS, null);
    expect(copy).toEqual(ROWS);
    expect(copy).not.toBe(ROWS);
  });
});

describe('FR-RPT-02 tabel laporan: cari, halaman, dan arah urut', () => {
  it('pencarian tidak peka huruf besar dan mengabaikan spasi di tepi', () => {
    expect(namesOf(filterRows(ROWS, '  pak DEDI '))).toEqual(['Toko Pak Dedi']);
    expect(namesOf(filterRows(ROWS, '120 unit'))).toEqual(['Kios Ani']);
    expect(filterRows(ROWS, '   ')).toHaveLength(3);
  });

  it('halaman dijepit ke rentang yang ada', () => {
    const rows = Array.from({ length: 12 }, (_, index) => rowOf(`Mitra ${index}`, index));
    expect(pageOf(rows, 0, 5)).toMatchObject({ page: 1, pageCount: 3 });
    const last = pageOf(rows, 99, 5);
    expect(last).toMatchObject({ page: 3, pageCount: 3 });
    expect(namesOf(last.rows)).toEqual(['Mitra 10', 'Mitra 11']);
    expect(pageOf([], 1, 5)).toEqual({ rows: [], page: 1, pageCount: 1 });
  });

  it('urutan berikutnya membalik arah pada kolom yang sama dan mulai naik pada kolom baru', () => {
    expect(nextSort(null, 'sold')).toEqual({ key: 'sold', direction: 'ascending' });
    expect(nextSort({ key: 'sold', direction: 'ascending' }, 'sold')).toEqual({
      key: 'sold',
      direction: 'descending',
    });
    expect(nextSort({ key: 'sold', direction: 'descending' }, 'sold')).toEqual({
      key: 'sold',
      direction: 'ascending',
    });
    expect(nextSort({ key: 'sold', direction: 'descending' }, 'name')).toEqual({
      key: 'name',
      direction: 'ascending',
    });
  });
});

describe('FR-RPT-02 tabel kartu: urut lewat pilihan', () => {
  const COLUMNS = [
    { key: 'produk', label: 'Produk' },
    { key: 'sisa', label: 'Sisa' },
  ];

  it('urutan menjadi nilai pilihan dan kembali utuh', () => {
    const sort = { key: 'sisa', direction: 'descending' } as const;
    expect(sortFromChoice(sortChoiceOf(sort), COLUMNS)).toEqual(sort);
  });

  it('tanpa urutan memakai pilihan kosong', () => {
    expect(sortChoiceOf(null)).toBe('');
    expect(sortFromChoice('', COLUMNS)).toBeNull();
  });

  it.each(['harga|ascending', 'sisa|acak', 'sisa'])(
    'pilihan tak dikenal %s diabaikan',
    (choice) => {
      expect(sortFromChoice(choice, COLUMNS)).toBeNull();
    },
  );
});
