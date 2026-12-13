import type { TableColumn, TableRow } from '#lib/domain/tabel.ts';
import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import Tabel from './Tabel.svelte';

const NARROW_COLUMNS: TableColumn[] = [
  { key: 'mitra', label: 'Mitra' },
  { key: 'omzet', label: 'Omzet', isNumeric: true },
];

const WIDE_COLUMNS: TableColumn[] = [
  ...NARROW_COLUMNS,
  { key: 'terjual', label: 'Terjual', isNumeric: true },
  { key: 'hak', label: 'Hak penitip', isNumeric: true },
];

function rowOf(partner: string, gross: number): TableRow {
  return {
    key: partner,
    cells: { mitra: partner, omzet: `Rp${gross}`, terjual: '1 unit', hak: 'Rp1' },
    sortValues: { omzet: gross },
  };
}

const ROWS = [rowOf('Warung Bu Sri', 200), rowOf('Kios Ani', 900), rowOf('Toko Pak Dedi', 50)];
const BY_GROSS = { key: 'omzet', direction: 'descending' } as const;

describe('FR-RPT-02 tabel laporan', () => {
  it('kolom terurut ditandai aria-sort dan baris mengikuti urutan', () => {
    const { body } = render(Tabel, {
      props: {
        caption: 'Penjualan per mitra',
        columns: NARROW_COLUMNS,
        rows: ROWS,
        initialSort: BY_GROSS,
      },
    });
    expect(body).toMatch(/<th[^>]*aria-sort="descending"[^>]*>(?:(?!<\/th>)[\s\S])*Omzet/);
    expect(body.match(/aria-sort=/g)).toHaveLength(1);
    expect(body).toMatch(/<caption[^>]*>Penjualan per mitra<\/caption>/);
    const order = ['Kios Ani', 'Warung Bu Sri', 'Toko Pak Dedi'].map((name) => body.indexOf(name));
    expect(order).not.toContain(-1);
    expect(order).toEqual(order.toSorted((a, b) => a - b));
  });

  it('tabel dua kolom tetap tabel di semua lebar', () => {
    const { body } = render(Tabel, {
      props: { caption: 'Penjualan', columns: NARROW_COLUMNS, rows: ROWS },
    });
    expect(body).not.toContain('<ul');
  });

  it('tabel empat kolom juga punya tampilan kartu untuk HP', () => {
    const { body } = render(Tabel, {
      props: { caption: 'Penjualan', columns: WIDE_COLUMNS, rows: ROWS },
    });
    expect(body).toContain('<table');
    expect(body).toMatch(/<ul aria-label="Penjualan"/);
  });

  it('tabel tanpa baris menampilkan keadaan kosong', () => {
    const { body } = render(Tabel, {
      props: { caption: 'Penjualan', columns: NARROW_COLUMNS, rows: [], emptyMessage: 'Kosong.' },
    });
    expect(body).toContain('Kosong.');
    expect(body).not.toContain('<table');
  });
});

const LINKED_ROWS: TableRow[] = [
  {
    key: 'tm-1',
    cells: { mitra: 'TM-0001', omzet: 'Rp200', terjual: 'Sengketa', hak: 'Rp1' },
    href: '/app/titipan/tm-1',
    tones: { terjual: 'bahaya' },
  },
];

describe('26.8 tabel daftar dengan tautan baris dan tanda status', () => {
  it('baris ber-href menaut dari sel pertama tabel dan judul kartu', () => {
    const { body } = render(Tabel, {
      props: { caption: 'Daftar Titipan', columns: WIDE_COLUMNS, rows: LINKED_ROWS },
    });
    const links = body.match(/<a href="\/app\/titipan\/tm-1"[^>]*>TM-0001<\/a>/g) ?? [];
    expect(links).toHaveLength(2);
    expect(body).toMatch(/<a href="\/app\/titipan\/tm-1"[^>]*after:inset-0/);
  });

  it('tanda status menambah kelas warna, teksnya tetap menyebut keadaan', () => {
    const { body } = render(Tabel, {
      props: { caption: 'Daftar Titipan', columns: WIDE_COLUMNS, rows: LINKED_ROWS },
    });
    expect(body).toMatch(/<td[^>]*text-cap-merah[^>]*>(?:<!--[^>]*-->)?Sengketa/);
    expect(body).toMatch(/<dd[^>]*text-cap-merah[^>]*>\s*Sengketa/);
  });

  it('tabel tanpa urut tidak punya tombol dan aria-sort di kepala kolom', () => {
    const { body } = render(Tabel, {
      props: {
        caption: 'Daftar Titipan',
        columns: NARROW_COLUMNS,
        rows: ROWS,
        initialSort: BY_GROSS,
        isSortable: false,
      },
    });
    expect(body).not.toContain('aria-sort');
    expect(body).not.toMatch(/<th[^>]*>(?:(?!<\/th>)[\s\S])*<button/);
  });

  it('baris tanpa href dan tanpa tanda tetap teks biasa', () => {
    const { body } = render(Tabel, {
      props: { caption: 'Penjualan', columns: WIDE_COLUMNS, rows: ROWS },
    });
    expect(body).not.toContain('<a ');
    expect(body).not.toContain('text-cap-');
  });
});

describe('FR-PRT-01 foto mini di baris tabel', () => {
  it('baris berfoto menampilkan foto mini, tanpa foto memakai ikon', () => {
    const rows: TableRow[] = [
      { ...rowOf('Warung Bu Sri', 200), imageFileID: 'logo-sri' },
      { ...rowOf('Kios Ani', 900), imageFileID: null },
    ];
    const { body } = render(Tabel, {
      props: { caption: 'Daftar Mitra', columns: WIDE_COLUMNS, rows, thumbnailIcon: 'toko' },
    });
    expect(body).toContain('src="/api/files/logo-sri"');
    expect(body).toContain('alt=""');
    expect(body.match(/<img /g)).toHaveLength(2);
    expect(body).toMatch(/<span aria-hidden="true" class="flex size-10[^"]*bg-karbon-lembut/);
  });

  it('baris tanpa kolom foto tidak menampilkan foto mini', () => {
    const { body } = render(Tabel, {
      props: { caption: 'Penjualan', columns: WIDE_COLUMNS, rows: ROWS },
    });
    expect(body).not.toContain('<img');
    expect(body).not.toContain('size-10');
  });
});

describe('FR-RPT-02 tabel kartu di HP bisa diurutkan', () => {
  it('tampilan kartu HP punya pilihan urut untuk setiap kolom dan arah', () => {
    const { body } = render(Tabel, {
      props: { caption: 'Penjualan', columns: WIDE_COLUMNS, rows: ROWS, initialSort: BY_GROSS },
    });
    expect(body).toMatch(/<label[^>]*>Urutkan<\/label>/);
    expect(body.match(/<option value="[a-z]+\|(?:ascending|descending)"/g)).toHaveLength(8);
    expect(body).toMatch(/<option value="omzet\|descending"[^>]*selected/);
  });

  it('tabel kartu tanpa urut tidak menampilkan pilihan urut', () => {
    const { body } = render(Tabel, {
      props: { caption: 'Penjualan', columns: WIDE_COLUMNS, rows: ROWS, isSortable: false },
    });
    expect(body).not.toContain('Urutkan');
  });
});
