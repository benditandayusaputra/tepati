import { shareSummary, type DonutSlice } from '#lib/domain/grafik.ts';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import GrafikDonat from './GrafikDonat.svelte';

const SLICES: DonutSlice[] = [
  { key: 'toko', label: 'Untung toko', value: 1000, valueLabel: 'Rp1.000', tone: 'karbon' },
  { key: 'penitip', label: 'Hak penitip', value: 3000, valueLabel: 'Rp3.000', tone: 'kuning' },
];

function renderDonut(slices: DonutSlice[]): string {
  return render(GrafikDonat, {
    props: {
      title: 'Pembagian omzet',
      slices,
      totalLabel: 'Omzet',
      totalValue: 'Rp4.000',
      labelHeader: 'Pihak',
      valueHeader: 'Jumlah',
      emptyMessage: 'Belum ada omzet.',
    },
  }).body;
}

describe('FR-RPT-04 donat pembagian omzet', () => {
  it('gambar berlabel ringkasan bagian dan kotak pandang dari ukuran donat', () => {
    const body = renderDonut(SLICES);
    expect(body).toContain(`aria-label="${shareSummary('Pembagian omzet', SLICES)}"`);
    expect(body).toMatch(/<svg viewBox="0 0 176 176"[^>]*role="img"/);
  });

  it('keterangan mengikuti urutan irisan dan memuat angka serta persen', () => {
    const body = renderDonut(SLICES);
    const legend = body.slice(body.indexOf('<ul'));
    expect(legend.indexOf('Untung toko')).toBeLessThan(legend.indexOf('Hak penitip'));
    expect(legend).toMatch(/Untung toko[\s\S]*Rp1\.000[\s\S]*25%[\s\S]*Hak penitip/);
    expect(legend).toMatch(/Hak penitip[\s\S]*Rp3\.000[\s\S]*75%/);
  });

  it('semua nol menampilkan keadaan kosong', () => {
    const body = renderDonut(SLICES.map((slice) => ({ ...slice, value: 0 })));
    expect(body).toContain('Belum ada omzet.');
    expect(body).not.toContain('role="img"');
  });
});
