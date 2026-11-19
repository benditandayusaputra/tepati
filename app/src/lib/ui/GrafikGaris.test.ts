import { columnSummary, type ChartPoint } from '#lib/domain/grafik.ts';
import { formatRupiah } from '#lib/domain/rupiah.ts';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import GrafikGaris from './GrafikGaris.svelte';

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

describe('NFR-12 grafik garis terbaca sebagai ringkasan dan tabel', () => {
  it('garis dan area digambar dengan ringkasan sebagai label gambar', () => {
    const points = pointsOf([10000, 40000, 5000]);
    const { body } = render(GrafikGaris, { props: propsOf(points) });
    const summary = columnSummary('Omzet harian', points, formatRupiah(55000));
    expect(body).toContain(`role="img" aria-label="${summary}"`);
    expect(body).toContain('class="stroke-karbon"');
    expect(body).toContain('class="fill-karbon/15"');
    expect(body).toContain('Lihat sebagai tabel');
  });

  it('semua nol menampilkan keadaan kosong', () => {
    const { body } = render(GrafikGaris, { props: propsOf(pointsOf([0, 0])) });
    expect(body).toContain('Belum ada penjualan.');
    expect(body).not.toContain('role="img"');
  });
});
