import { columnSummary, type ChartPoint } from '#lib/domain/grafik.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import GrafikKolom from './GrafikKolom.svelte';

function pointsOf(values: number[]): ChartPoint[] {
  return values.map((value, index) => ({
    key: `hari-${index}`,
    label: `${index + 1} Nov`,
    tick: `${index + 1}`,
    value,
    valueLabel: formatRupiah(value),
  }));
}

function propsOf(points: ChartPoint[]) {
  return {
    title: 'Omzet harian',
    points,
    formatValue: formatRupiah,
    labelHeader: 'Tanggal',
    valueHeader: 'Omzet',
    emptyMessage: 'Belum ada penjualan.',
  };
}

describe('NFR-12 grafik kolom terbaca sebagai ringkasan dan tabel', () => {
  it('grafik berupa gambar berlabel ringkasan dengan pilihan lihat sebagai tabel', () => {
    const points = pointsOf([10000, 40000, 5000]);
    const { body } = render(GrafikKolom, { props: propsOf(points) });
    const summary = columnSummary('Omzet harian', points, formatRupiah(55000));
    expect(body).toContain(`role="img" aria-label="${summary}"`);
    expect(body).toContain('Lihat sebagai tabel');
    expect(body).toMatch(/<section aria-labelledby="([^"]+)"[\s\S]*<h2 id="\1"/);
  });

  it('hari negatif tetap digambar di bawah garis nol', () => {
    const points = pointsOf([-30000, 0, 20000]);
    const { body } = render(GrafikKolom, { props: propsOf(points) });
    expect(body).toContain('class="fill-cap-merah"');
    expect(body).not.toContain('Belum ada data');
    expect(body).toContain('Tertinggi Rp20.000 pada 3 Nov');
  });

  it('semua nol menampilkan keadaan kosong tanpa pilihan tabel', () => {
    const { body } = render(GrafikKolom, { props: propsOf(pointsOf([0, 0])) });
    expect(body).toContain('Belum ada penjualan.');
    expect(body).not.toContain('role="img"');
    expect(body).not.toContain('Lihat sebagai tabel');
  });
});
