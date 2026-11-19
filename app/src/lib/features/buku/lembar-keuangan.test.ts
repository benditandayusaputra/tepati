import { describe, expect, it } from 'vitest';
import {
  asOfCaption,
  cashFlowLines,
  incomeLines,
  periodCaption,
  positionLines,
  type StatementLine,
} from './lembar-keuangan';
import { cashFlowOf, incomeOf, positionOf } from './testing';

function find(lines: StatementLine[], label: string): StatementLine | undefined {
  return lines.find((line) => line.label === label);
}

describe('FR-AKT-14 laba rugi bertingkat menurut SAK EMKM', () => {
  it('bagian, subjumlah, dan jumlah akhir berurutan dari angka server', () => {
    const lines = incomeLines(incomeOf(), null);
    expect(lines.map((line) => [line.kind, line.label])).toEqual([
      ['bagian', 'Pendapatan usaha'],
      ['pos', 'Penjualan'],
      ['subjumlah', 'Jumlah pendapatan usaha'],
      ['pos', 'Harga pokok penjualan'],
      ['subjumlah', 'Laba kotor'],
      ['bagian', 'Beban usaha'],
      ['pos', 'Beban kemasan'],
      ['subjumlah', 'Jumlah beban usaha'],
      ['subjumlah', 'Laba usaha'],
      ['subjumlah', 'Laba sebelum pajak'],
      ['pos', 'Beban pajak penghasilan'],
      ['jumlah', 'Laba bersih'],
    ]);
    expect(find(lines, 'Laba bersih')).toEqual({
      kind: 'jumlah',
      label: 'Laba bersih',
      amount: 44_500,
      previous: null,
    });
  });

  it('pendapatan dan beban lain hanya tampil bila ada barisnya', () => {
    const other = incomeOf({
      other: [{ code: '7101', name: 'Pendapatan bunga', amount: 2_000 }],
      total_other: 2_000,
    });
    expect(find(incomeLines(other, null), 'Jumlah pendapatan dan beban lain')?.amount).toBe(2_000);
    expect(find(incomeLines(incomeOf(), other), 'Pendapatan bunga')).toEqual({
      kind: 'pos',
      label: 'Pendapatan bunga',
      amount: 0,
      previous: 2_000,
    });
  });
});

describe('FR-AKT-14 pembanding periode lalu', () => {
  it('akun yang hanya ada di salah satu periode tetap tampil dengan nol', () => {
    const previous = incomeOf({
      expenses: [{ code: '6201', name: 'Beban listrik', amount: 4_000 }],
      net_profit: 30_000,
    });
    const lines = incomeLines(incomeOf(), previous);
    expect(find(lines, 'Beban kemasan')).toMatchObject({ amount: 15_000, previous: 0 });
    expect(find(lines, 'Beban listrik')).toMatchObject({ amount: 0, previous: 4_000 });
    expect(find(lines, 'Laba bersih')).toMatchObject({ amount: 44_500, previous: 30_000 });
  });
});

describe('FR-AKT-14 posisi keuangan dengan subjumlah tiap kelompok', () => {
  it('aset lancar, aset tetap, liabilitas, dan ekuitas punya jumlahnya sendiri', () => {
    const lines = positionLines(positionOf(), positionOf({ total_assets: 90_000 }));
    const totals = lines.filter((line) => line.kind !== 'pos' && line.kind !== 'bagian');
    expect(totals.map((line) => [line.label, line.amount])).toEqual([
      ['Jumlah aset lancar', 80_000],
      ['Jumlah aset tetap', 20_000],
      ['Jumlah aset', 100_000],
      ['Jumlah liabilitas', 30_000],
      ['Jumlah ekuitas', 70_000],
      ['Jumlah liabilitas dan ekuitas', 100_000],
    ]);
    expect(find(lines, 'Jumlah aset')).toMatchObject({ kind: 'jumlah', previous: 90_000 });
  });
});

describe('FR-AKT-14 arus kas per aktivitas', () => {
  it('setiap aktivitas punya judul dan kas bersih, lalu kas akhir sebagai jumlah', () => {
    const lines = cashFlowLines(cashFlowOf(), cashFlowOf({ ending: 10_000 }));
    expect(find(lines, 'Arus kas dari aktivitas investasi')?.kind).toBe('bagian');
    expect(find(lines, 'Penerimaan dari pelanggan')).toMatchObject({
      amount: 50_000,
      previous: 50_000,
    });
    expect(lines.at(-1)).toEqual({
      kind: 'jumlah',
      label: 'Kas dan bank akhir periode',
      amount: 60_000,
      previous: 10_000,
    });
  });
});

describe('FR-AKT-14 keterangan periode', () => {
  it('menyebut periode pembanding bila ada', () => {
    const period = { from: '2026-11-01', to: '2026-11-19' };
    const previous = { from: '2026-10-01', to: '2026-10-31' };
    expect(periodCaption(period, null)).toBe('1 Nov sampai 19 Nov 2026');
    expect(periodCaption(period, previous)).toBe(
      '1 Nov sampai 19 Nov 2026, dibanding 1 Okt sampai 31 Okt 2026',
    );
    expect(asOfCaption(period, previous)).toBe('Per 19 Nov 2026, dibanding per 31 Okt 2026');
  });
});
