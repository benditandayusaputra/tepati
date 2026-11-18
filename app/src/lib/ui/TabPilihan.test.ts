import { createRawSnippet } from 'svelte';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import TabPilihan from './TabPilihan.svelte';

const TABS = [
  { key: 'penjualan', label: 'Penjualan' },
  { key: 'setoran', label: 'Setoran' },
];

const panel = createRawSnippet((key: () => string) => ({ render: () => `<p>Isi ${key()}</p>` }));

function tabOf(body: string, label: string): string {
  return body.match(new RegExp(`<button[^>]*>\\s*${label}`))?.[0] ?? '';
}

describe('NFR-12 tab bisa dipakai dengan papan ketik', () => {
  it('daftar tab bernama dan tab pertama terpilih bila tidak ditentukan', () => {
    const { body } = render(TabPilihan, { props: { label: 'Jenis laporan', tabs: TABS, panel } });
    expect(body).toMatch(/role="tablist"[^>]*aria-label="Jenis laporan"/);
    expect(tabOf(body, 'Penjualan')).toMatch(/aria-selected="true"[^>]*tabindex="0"/);
    expect(tabOf(body, 'Setoran')).toMatch(/aria-selected="false"[^>]*tabindex="-1"/);
    expect(body).toContain('<p>Isi penjualan</p>');
  });

  it('panel mengikuti tab yang dipilih', () => {
    const { body } = render(TabPilihan, {
      props: { label: 'Jenis laporan', tabs: TABS, selected: 'setoran', panel },
    });
    expect(tabOf(body, 'Setoran')).toContain('aria-selected="true"');
    expect(body).toMatch(/role="tabpanel" aria-labelledby="[^"]*-tab-setoran"/);
    expect(body).toContain('<p>Isi setoran</p>');
  });
});
