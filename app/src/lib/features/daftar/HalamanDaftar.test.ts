import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import HalamanDaftar from './HalamanDaftar.svelte';

describe('26.8 tautan halaman daftar berkursor', () => {
  it('tanpa tautan tidak merender navigasi', () => {
    const { body } = render(HalamanDaftar, {
      props: { label: 'Daftar Titipan', hrefs: { first: null, next: null } },
    });
    expect(body).not.toContain('<nav');
  });

  it('halaman pertama dan berikutnya tampil sebagai tautan', () => {
    const { body } = render(HalamanDaftar, {
      props: {
        label: 'Daftar Titipan',
        hrefs: { first: '/app/titipan', next: '?cursor=abc' },
      },
    });
    expect(body).toMatch(/<nav aria-label="Halaman Daftar Titipan"/);
    expect(body).toMatch(/<a href="\/app\/titipan"[^>]*>(?:<!---->)?Halaman pertama/);
    expect(body).toMatch(/<a href="\?cursor=abc"[^>]*>(?:<!---->)?Halaman berikutnya/);
  });
});
