import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import KeadaanKosong from './KeadaanKosong.svelte';

const action = createRawSnippet(() => ({
  render: () => '<a href="/app/catat">Catat Hitung Sisa</a>',
}));

describe('29.9 keadaan kosong punya pesan dan satu ajakan', () => {
  it('pesan dan ajakan tampil', () => {
    const { body } = render(KeadaanKosong, {
      props: { message: 'Belum ada penjualan 30 hari terakhir.', children: action },
    });
    expect(body).toContain('Belum ada penjualan 30 hari terakhir.');
    expect(body).toContain('<a href="/app/catat">Catat Hitung Sisa</a>');
  });

  it('ilustrasi dekoratif disembunyikan dari pembaca layar', () => {
    const { body } = render(KeadaanKosong, {
      props: { message: 'Belum ada data.', illustration: 'IL-06' },
    });
    expect(body).toMatch(/<svg[^>]*aria-hidden="true"/);
  });
});
