import { describe, expect, it } from 'vitest';
import { NAVIGATION, isCurrentItem, roleOf } from './roles';

describe('29.7 navigasi bawah per peran', () => {
  it.each([
    ['penitip', ['Beranda', 'Mitra', 'Antar', 'Buku', 'Akun']],
    ['toko', ['Beranda', 'Catat', 'Mitra', 'Buku', 'Akun']],
    ['jastiper', ['Beranda', 'Sesi', 'Belanja', 'Uang', 'Akun']],
    ['pemesan', ['Jastip', 'Pesanan', 'Tugas', 'Pindai', 'Akun']],
  ] as const)('%s punya lima butir', (role, labels) => {
    expect(NAVIGATION[role].map((item) => item.label)).toEqual(labels);
  });

  it('beranda hanya aktif di /app persis', () => {
    const home = NAVIGATION.penitip[0]!;
    expect(isCurrentItem(home, '/app')).toBe(true);
    expect(isCurrentItem(home, '/app/mitra')).toBe(false);
    expect(isCurrentItem(NAVIGATION.penitip[1]!, '/app/mitra/123')).toBe(true);
  });

  it('peran mengikuti tipe usaha, tanpa usaha berarti pemesan', () => {
    expect(roleOf('STORE')).toBe('toko');
    expect(roleOf('CONSIGNOR')).toBe('penitip');
    expect(roleOf('JASTIPER')).toBe('jastiper');
    expect(roleOf(null)).toBe('pemesan');
  });
});
