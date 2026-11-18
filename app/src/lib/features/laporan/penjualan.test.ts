import { describe, expect, it } from 'vitest';
import { workbookOf } from '#lib/domain/laporan.ts';
import { LABELS } from './labels';
import { returnPoints, salesPoints, salesSheet, shareSlices } from './penjualan';
import { emptySalesReport, figures, salesReport } from './testing';

describe('FR-RPT-04 ringkasan penjualan', () => {
  it('ada enam angka berurutan dengan label bagian penitip menurut sisi', () => {
    const store = salesSheet(salesReport('STORE'), 'mitra', 'Warung Bu Sri');
    expect(store.kpis.map((kpi) => kpi.label)).toEqual([
      'Unit terjual',
      'Omzet',
      'Untung toko',
      'Harus setor',
      'Unit dikembalikan',
      'Persen dikembalikan',
    ]);
    expect(salesSheet(salesReport('CONSIGNOR'), 'mitra', 'Roti').kpis[3]?.label).toBe(
      'Hak penitip',
    );
  });

  it('BR-CNT-15 keterangan kedaluwarsa saat toko tutup hanya muncul bila ada unitnya', () => {
    expect(salesSheet(salesReport(), 'mitra', 'A').kpis[0]?.caption).toBe('');
    const report = salesReport();
    report.totals = { ...figures({ store_fault_units: 2 }), paid_amount: 0 };
    const sold = salesSheet(report, 'mitra', 'A').kpis[0];
    expect(sold?.caption).toBe('2 unit kedaluwarsa saat toko tutup');
    expect(sold?.tone).toBe('peringatan');
  });
});

describe('FR-RPT-02 FR-RPT-03 kelompok mitra, produk, hari', () => {
  it('blok mitra berjudul Penitip untuk toko dan Toko untuk penitip', () => {
    expect(salesSheet(salesReport('STORE'), 'mitra', 'A').blocks[0]?.columns[0]?.label).toBe(
      'Penitip',
    );
    expect(salesSheet(salesReport('CONSIGNOR'), 'mitra', 'A').blocks[0]?.columns[0]?.label).toBe(
      'Toko',
    );
  });

  it('baris tanpa produk ditulis Penyesuaian nilai dan produk toko memuat nama penitip', () => {
    const rows = salesSheet(salesReport('STORE'), 'produk', 'A').blocks[0]?.rows ?? [];
    expect(rows.map((row) => row.values.name)).toEqual([
      'Roti Manis, Roti Mas Anton',
      'Penyesuaian nilai',
    ]);
  });

  it('baris total sama dengan totals dan baris hari berjenis tanggal', () => {
    const day = salesSheet(salesReport(), 'hari', 'A').blocks[0];
    expect(day?.total?.values).toMatchObject({ name: 'Total', gross: 8000, consignor: 7000 });
    expect(day?.columns[0]?.kind).toBe('date');
    expect(day?.rows).toHaveLength(3);
    expect(() => workbookOf(salesSheet(salesReport(), 'hari', 'A'))).not.toThrow();
  });
});

describe('FR-RPT-05 grafik omzet harian', () => {
  it('satu titik per hari bernilai omzet dengan label sumbu', () => {
    const points = salesPoints(salesReport());
    expect(points.map((point) => point.value)).toEqual([0, 0, 8000]);
    expect(points.every((point) => point.tick !== '')).toBe(true);
  });
});

describe('FR-RPT-04 grafik pembagian dan pengembalian', () => {
  it('pembagian omzet: bagian penitip lalu untung toko, berjumlah omzet', () => {
    const slices = shareSlices(salesReport('CONSIGNOR'));
    expect(slices.map((slice) => slice.label)).toEqual(['Hak penitip', 'Untung toko']);
    expect(slices.reduce((sum, slice) => sum + slice.value, 0)).toBe(8000);
  });

  it('pengembalian hanya produk yang dikembalikan, terurut, paling banyak enam', () => {
    const report = salesReport();
    report.products = Array.from({ length: 8 }, (_, index) => ({
      ...figures({ units_returned: index, returned_bps: index * 1000 }),
      product_id: `x${index}`,
      product_name: `Produk ${index}`,
      partner_name: '',
    }));
    const points = returnPoints(report);
    expect(points.map((point) => point.value)).toEqual([7, 6, 5, 4, 3, 2]);
    expect(points.at(-1)?.detail).toBe('20% dari unit masuk');
  });

  it('kalimat pembuka laporan kosong berbeda dari pesan blok dan grafik', () => {
    const lead = salesSheet(emptySalesReport(), 'mitra', 'A').lead;
    expect(lead).toBe('Belum ada penjualan pada rentang ini.');
    const others = [
      LABELS.blockEmpty,
      LABELS.dailyChartEmpty,
      LABELS.shareChartEmpty,
      LABELS.returnChartEmpty,
    ];
    expect(others).not.toContain(lead);
  });
});
