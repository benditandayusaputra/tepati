import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import Isian from './Isian.svelte';

describe('isian kata sandi bisa diintip', () => {
  it('isian kata sandi punya tombol tampilkan yang belum ditekan', () => {
    const { body } = render(Isian, {
      props: { label: 'Kata sandi', name: 'password', type: 'password' },
    });
    expect(body).toMatch(/<input[^>]*type="password"/);
    expect(body).toMatch(/<button[^>]*aria-label="Tampilkan kata sandi"[^>]*aria-pressed="false"/);
  });

  it('isian biasa tidak punya tombol tampilkan', () => {
    const { body } = render(Isian, { props: { label: 'Surel', name: 'email', type: 'email' } });
    expect(body).toMatch(/<input[^>]*type="email"/);
    expect(body).not.toContain('<button');
  });
});
