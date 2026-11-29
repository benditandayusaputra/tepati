import { describe, expect, it } from 'vitest';
import { amountRowsOf, isTotalRow } from './baris';

describe('dokumen laporan keuangan tampil sebagai tabel', () => {
  it('bagian yang setiap barisnya nama dan rupiah menjadi baris tabel', () => {
    expect(amountRowsOf(['Penjualan titip jual: Rp422.000', 'Beban listrik: -Rp1.500'])).toEqual([
      { label: 'Penjualan titip jual', amount: 'Rp422.000' },
      { label: 'Beban listrik', amount: '-Rp1.500' },
    ]);
  });

  it('bagian berupa kalimat tetap menjadi paragraf', () => {
    expect(amountRowsOf(['1. Umum: Roti Mas Anton, usaha perorangan.'])).toBeNull();
    expect(amountRowsOf([])).toBeNull();
  });

  it('baris jumlah dan laba ditebalkan sebagai subjumlah', () => {
    expect(isTotalRow({ label: 'Laba kotor', amount: 'Rp1' })).toBe(true);
    expect(isTotalRow({ label: 'Jumlah aset', amount: 'Rp1' })).toBe(true);
    expect(isTotalRow({ label: 'Kas', amount: 'Rp1' })).toBe(false);
  });
});
