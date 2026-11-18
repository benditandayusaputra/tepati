import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import Chip from './Chip.svelte';

describe('29.9 chip status dengan nada', () => {
  it('nada umum menjadi bawaan', () => {
    const { body } = render(Chip, { props: { label: 'Berjalan' } });
    expect(body).toMatch(/<span class="[^"]*bg-karbon-lembut text-karbon[^"]*">Berjalan<\/span>/);
  });

  it.each([
    ['peringatan', 'border-cap-kuning bg-lembar text-cap-kuning'],
    ['bahaya', 'border-cap-merah bg-lembar text-cap-merah'],
  ] as const)('nada %s memakai garis dan teks cap', (tone, classes) => {
    const { body } = render(Chip, { props: { label: 'Lewat tempo', tone } });
    expect(body).toContain(classes);
    expect(body).toContain('rounded-cap');
  });
});
