import type { AppNotification } from '#lib/features/titip/records.ts';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import SpandukMendesak from './SpandukMendesak.svelte';

const CLOSURE: AppNotification = {
  id: 'ntf-1',
  type: 'STORE_CLOSURE',
  urgency: 'URGENT',
  title: 'Warung Bu Sri mengumumkan tutup (PT-202612-0001)',
  body: 'Toko tutup besok.',
  link: '/app/jadwal/toko/warung-bu-sri',
  read_at: null,
  created_at: '2026-12-13T05:00:00Z',
};

const noop = () => undefined;

describe('FR-NTF-10 spanduk mendesak', () => {
  it('tampil sebagai alert dengan judul dan aksi Lihat', () => {
    const { body } = render(SpandukMendesak, { props: { notification: CLOSURE, onDismiss: noop } });
    expect(body).toMatch(/<div role="alert"/);
    expect(body).toContain('Warung Bu Sri mengumumkan tutup (PT-202612-0001)');
    expect(body).toContain('href="/app/jadwal/toko/warung-bu-sri"');
  });

  it('mengalir di bawah kepala aplikasi, tidak melayang menutupi judul halaman', () => {
    const { body } = render(SpandukMendesak, { props: { notification: CLOSURE, onDismiss: noop } });
    expect(body).not.toMatch(/role="alert"[^>]*class="[^"]*\b(fixed|absolute)\b/);
  });

  it('tanpa pemberitahuan mendesak tidak menampilkan apa pun', () => {
    const { body } = render(SpandukMendesak, { props: { notification: null, onDismiss: noop } });
    expect(body).not.toContain('role="alert"');
  });
});
