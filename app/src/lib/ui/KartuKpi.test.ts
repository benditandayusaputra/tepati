import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import KartuKpi from './KartuKpi.svelte';

describe('19.2 kartu angka kunci', () => {
  it('label menjadi istilah dan nilai menjadi definisi', () => {
    const { body } = render(KartuKpi, { props: { label: 'Omzet 30 hari', value: 'Rp1.240.000' } });
    expect(body).toMatch(/<dt[^>]*>Omzet 30 hari<\/dt>/);
    expect(body).toMatch(/<dd[^>]*>\s*Rp1\.240\.000\s*<\/dd>/);
  });

  it('keterangan memakai warna nada', () => {
    const { body } = render(KartuKpi, {
      props: {
        label: 'Setoran lewat tempo',
        value: 'Rp150.000',
        caption: '1 Setoran',
        tone: 'bahaya',
      },
    });
    expect(body).toMatch(/<dd class="[^"]*text-cap-merah[^"]*">1 Setoran<\/dd>/);
  });

  it('tanpa keterangan hanya satu definisi', () => {
    const { body } = render(KartuKpi, { props: { label: 'Unit titipan', value: '120' } });
    expect(body.match(/<dd/g)).toHaveLength(1);
  });

  it('ikon tampil di baris label dengan warna aksen', () => {
    const { body } = render(KartuKpi, {
      props: { label: 'Omzet 30 hari', value: 'Rp1.240.000', icon: 'struk', accent: 'untung' },
    });
    expect(body).toMatch(/<dt[^>]*>.*Omzet 30 hari.*<svg/s);
    expect(body).toContain('text-cap-hijau');
    expect(body).toContain('border-cap-hijau');
  });
});
