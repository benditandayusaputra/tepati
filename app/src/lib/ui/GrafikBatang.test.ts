import type { ChartPoint } from '#lib/domain/grafik.ts';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import GrafikBatang from './GrafikBatang.svelte';

const POINTS: ChartPoint[] = [
  {
    key: 'roti',
    label: 'Roti Manis',
    tick: 'Roti Manis',
    value: 240000,
    valueLabel: 'Rp240.000',
    detail: '120 unit terjual',
    href: '/app/produk/roti',
  },
  { key: 'bolu', label: 'Kue Bolu', tick: 'Kue Bolu', value: 160000, valueLabel: 'Rp160.000' },
];

function renderRanking(points: ChartPoint[]): string {
  return render(GrafikBatang, {
    props: {
      title: 'Produk terlaris',
      points,
      labelHeader: 'Produk',
      valueHeader: 'Omzet',
      emptyMessage: 'Belum ada produk terjual.',
    },
  }).body;
}

describe('FR-RPT-05 peringkat produk', () => {
  it('daftar bernomor berlabel dengan tautan hanya untuk titik bertautan', () => {
    const body = renderRanking(POINTS);
    expect(body).toMatch(/<ol aria-label="Produk terlaris"/);
    expect(body).toMatch(/<a href="\/app\/produk\/roti"[^>]*>\s*Roti Manis/);
    expect(body.match(/<a /g)).toHaveLength(1);
    expect(body).toContain('120 unit terjual');
  });

  it('tanpa titik menampilkan keadaan kosong', () => {
    const body = renderRanking([]);
    expect(body).toContain('Belum ada produk terjual.');
    expect(body).not.toContain('<ol');
  });
});
