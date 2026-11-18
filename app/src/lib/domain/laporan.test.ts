import { describe, expect, it } from 'vitest';
import {
  durationLabel,
  formatValue,
  rangeLabel,
  tableOf,
  workbookOf,
  type ReportBlock,
  type ReportSheet,
} from './laporan';

const BLOCK: ReportBlock = {
  key: 'produk',
  title: 'Penjualan per produk',
  note: 'Catatan blok',
  columns: [
    { key: 'name', label: 'Produk', kind: 'text' },
    { key: 'gross', label: 'Omzet', kind: 'rupiah' },
    { key: 'returned', label: '% dikembalikan', kind: 'bps' },
  ],
  rows: [{ key: 'roti', values: { name: 'Roti Manis', gross: 8000, returned: 667 } }],
  total: { key: 'total', values: { name: 'Total', gross: 8000, returned: 667 } },
  emptyMessage: 'Tidak ada baris.',
  span: 'full',
};

const SHEET: ReportSheet = {
  name: 'Penjualan',
  title: 'Laporan penjualan',
  subtitle: 'Warung Bu Sri, 17 Nov 2026 (WITA)',
  lead: 'Terjual 4 unit.',
  kpis: [
    { key: 'gross', label: 'Omzet', value: 8000, kind: 'rupiah', caption: '', tone: 'umum' },
    {
      key: 'average',
      label: 'Rata-rata',
      value: null,
      kind: 'hours',
      caption: 'Belum selesai',
      tone: 'umum',
    },
  ],
  blocks: [BLOCK],
};

describe('FR-RPT-12 lembar laporan sama dengan tabel di layar', () => {
  it('tableOf menandai kolom angka, memformat nilai, dan menyimpan nilai mentah', () => {
    const table = tableOf(BLOCK);
    expect(table.columns.map((column) => column.isNumeric)).toEqual([false, true, true]);
    expect(table.rows[0]?.cells).toEqual({
      name: 'Roti Manis',
      gross: 'Rp8.000',
      returned: '6,67%',
    });
    expect(table.rows[0]?.sortValues).toEqual({ name: 'Roti Manis', gross: 8000, returned: 667 });
  });

  it('tableOf tidak memasukkan baris total ke tabel layar', () => {
    expect(tableOf(BLOCK).rows.map((row) => row.key)).toEqual(['roti']);
  });
});

const FIRST_COLUMN = [
  'Laporan penjualan',
  'Warung Bu Sri, 17 Nov 2026 (WITA)',
  'Terjual 4 unit.',
  '',
  'Ringkasan',
  'Angka',
  'Omzet',
  'Rata-rata',
  '',
  'Penjualan per produk',
  'Catatan blok',
  'Produk',
  'Roti Manis',
  'Total',
  '',
];

describe('FR-RPT-12 buku kerja Excel dari lembar laporan', () => {
  it('workbookOf menulis judul, ringkasan, lalu blok dengan baris total berurutan', () => {
    const [sheet] = workbookOf(SHEET).sheets;
    expect(sheet?.frozenRows).toBe(0);
    expect(sheet?.name).toBe('Penjualan');
    const firstValues = sheet?.rows.map((row) => row[0]?.value ?? '');
    expect(firstValues).toEqual(FIRST_COLUMN);
    expect(sheet?.rows[4]?.[0]?.style).toBe('heading');
    expect(sheet?.rows[6]?.[1]).toEqual({ value: 8000, style: 'rupiah' });
    expect(sheet?.rows[7]?.[1]).toEqual({ value: 'Belum ada', style: 'text' });
    expect(sheet?.rows[12]?.[2]).toEqual({ value: 0.0667, style: 'percent' });
    expect(sheet?.rows[13]?.map((cell) => cell.style)).toEqual([
      'totalText',
      'totalRupiah',
      'totalPercent',
    ]);
  });

  it('lebar kolom dibatasi antara 10 dan 48', () => {
    const long = {
      ...BLOCK,
      rows: [{ key: 'x', values: { name: 'x'.repeat(80), gross: 1, returned: 0 } }],
    };
    const [sheet] = workbookOf({ ...SHEET, kpis: [], blocks: [long] }).sheets;
    expect(sheet?.columnWidths).toEqual([48, 10, 16]);
  });
});

describe('FR-RPT-10 FR-RPT-11 label durasi, rentang, dan bulan', () => {
  it('durasi ditulis dalam jam dan hari', () => {
    expect(durationLabel(5)).toBe('5 jam');
    expect(durationLabel(24)).toBe('1 hari');
    expect(durationLabel(30)).toBe('1 hari 6 jam');
  });

  it('rentang satu hari ditulis sekali, rentang panjang memakai kata sampai', () => {
    expect(rangeLabel({ from: '2026-11-17', to: '2026-11-17' })).toBe('17 Nov 2026');
    expect(rangeLabel({ from: '2026-10-19', to: '2026-11-17' })).toBe(
      '19 Okt 2026 sampai 17 Nov 2026',
    );
  });

  it('bulan ditulis penuh dan nilai kosong ditulis Belum ada', () => {
    expect(formatValue('2026-11', 'month')).toBe('November 2026');
    expect(formatValue(null, 'rupiah')).toBe('Belum ada');
    expect(formatValue('Total', 'month')).toBe('Total');
    expect(formatValue('Total', 'date')).toBe('Total');
  });
});
