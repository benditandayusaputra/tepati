import type { StackBar } from '#lib/domain/grafik-bentuk.ts';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import GrafikTumpuk from './GrafikTumpuk.svelte';

function barsOf(current: number, fixed: number): StackBar[] {
  return [
    {
      key: 'aset',
      label: 'Aset',
      valueLabel: `Rp${current + fixed}`,
      slices: [
        {
          key: 'lancar',
          label: 'Aset lancar',
          value: current,
          valueLabel: `Rp${current}`,
          tone: 'karbon',
        },
        {
          key: 'tetap',
          label: 'Aset tetap',
          value: fixed,
          valueLabel: `Rp${fixed}`,
          tone: 'hijau',
        },
      ],
    },
  ];
}

const PROPS = {
  title: 'Struktur',
  labelHeader: 'Pos',
  valueHeader: 'Jumlah',
  emptyMessage: 'Kosong.',
};

describe('NFR-12 grafik tumpuk terbaca sebagai ringkasan dan tabel', () => {
  it('setiap bagian digambar selebar porsinya', () => {
    const { body } = render(GrafikTumpuk, { props: { ...PROPS, bars: barsOf(75, 25) } });
    expect(body).toContain('aria-label="Struktur. Aset Rp100: Aset lancar Rp75, Aset tetap Rp25."');
    expect(body).toContain('width: 75%');
    expect(body).toContain('width: 25%');
    expect(body).toContain('Lihat sebagai tabel');
  });

  it('semua nol menampilkan keadaan kosong', () => {
    const { body } = render(GrafikTumpuk, { props: { ...PROPS, bars: barsOf(0, 0) } });
    expect(body).toContain('Kosong.');
    expect(body).not.toContain('role="img"');
  });
});
