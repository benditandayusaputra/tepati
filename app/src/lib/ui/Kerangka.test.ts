import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import Kerangka from './Kerangka.svelte';

function blockCount(body: string): number {
  return body.match(/animate-pulse/g)?.length ?? 0;
}

describe('29.9 kerangka saat memuat', () => {
  it('wilayah status memuat teks untuk pembaca layar', () => {
    const { body } = render(Kerangka, { props: { label: 'Memuat grafik', shape: 'grafik' } });
    expect(body).toMatch(/role="status"[^>]*>\s*<span class="sr-only">Memuat grafik<\/span>/);
    expect(blockCount(body)).toBe(1);
  });

  it('bentuk teks dan baris diulang sebanyak baris', () => {
    expect(blockCount(render(Kerangka, { props: { lines: 4 } }).body)).toBe(4);
    expect(blockCount(render(Kerangka, { props: { shape: 'baris', lines: 2 } }).body)).toBe(2);
  });
});
