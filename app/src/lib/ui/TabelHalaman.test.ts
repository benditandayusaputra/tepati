import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import TabelHalaman from './TabelHalaman.svelte';

function buttonOf(body: string, label: string): string {
  const markup = body.replaceAll(/<!--[^>]*-->/g, '');
  return markup.match(new RegExp(`<button[^>]*>\\s*${label}`))?.[0] ?? '';
}

describe('FR-RPT-02 halaman tabel', () => {
  it('di halaman pertama Sebelumnya ditandai tidak aktif tanpa disabled', () => {
    const { body } = render(TabelHalaman, {
      props: { label: 'Penjualan', page: 1, pageCount: 3, onChange: () => undefined },
    });
    const previous = buttonOf(body, 'Sebelumnya');
    expect(previous).toContain('aria-disabled="true"');
    expect(previous).not.toMatch(/\sdisabled[\s=>]/);
    expect(buttonOf(body, 'Berikutnya')).not.toContain('aria-disabled="true"');
  });

  it('navigasi bernama dan menyebut posisi halaman', () => {
    const { body } = render(TabelHalaman, {
      props: { label: 'Penjualan', page: 3, pageCount: 3, onChange: () => undefined },
    });
    expect(body).toContain('aria-label="Halaman Penjualan"');
    expect(body).toContain('Halaman 3 dari 3');
    expect(buttonOf(body, 'Berikutnya')).toContain('aria-disabled="true"');
  });
});
