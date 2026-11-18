import { describe, expect, it } from 'vitest';
import { consignedRows, depositRows, inventoryRows } from './catatan';
import type { Notes } from './types-laporan';

const NOTES = {
  inventory: [
    { code: '1305', name: 'Persediaan di toko mitra', location: 'Warung Bu Sri', amount: 2582 },
    { code: '1301', name: 'Persediaan bahan baku', location: '', amount: 300000 },
  ],
  deposits: [
    { code: 'SBY-1124', title: 'Titip oleh-oleh Surabaya', amount: 127000 },
    { code: '', title: 'Tanpa sesi', amount: 5000 },
  ],
  consigned: [{ consignor_name: 'Roti Mas Anton', units: 20, retail_value: 40000 }],
} as Pick<Notes, 'inventory' | 'deposits' | 'consigned'> as Notes;

describe('FR-AKT-14 catatan atas laporan keuangan', () => {
  it('persediaan menyebut lokasi toko', () => {
    expect(inventoryRows(NOTES).map((row) => row.name)).toEqual([
      'Persediaan di toko mitra, Warung Bu Sri',
      'Persediaan bahan baku',
    ]);
  });

  it('titipan dana per sesi termasuk sisa tanpa sesi', () => {
    expect(depositRows(NOTES).map((row) => row.name)).toEqual([
      'SBY-1124 Titip oleh-oleh Surabaya',
      'Tanpa sesi',
    ]);
  });

  it('barang titipan pihak lain per penitip', () => {
    expect(consignedRows(NOTES)[0]?.cells).toEqual({
      penitip: 'Roti Mas Anton',
      unit: '20',
      nilai: 'Rp40.000',
    });
  });
});
