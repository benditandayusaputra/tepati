import { describe, expect, it } from 'vitest';
import { NAVIGATION, currentPlace, roleOf, type Role } from './roles';

const ROLES: Role[] = ['penitip', 'toko', 'jastiper', 'pemesan'];
const EXISTING_ROUTES = [
  '/app',
  '/app/tugas',
  '/app/mitra',
  '/app/antar',
  '/app/titipan',
  '/app/hitung',
  '/app/setoran',
  '/app/sanggahan',
  '/app/produk',
  '/app/stok',
  '/app/ajuan',
  '/app/dokumen',
  '/app/catat',
  '/app/jadwal',
  '/app/jastip/sesi',
  '/app/jastip/sesi/baru',
  '/app/jastip/belanja',
  '/app/jastip/pesanan',
  '/app/jastip/uang',
  '/app/buku',
  '/app/buku/laporan',
  '/app/laporan',
  '/app/buku/jurnal',
  '/app/buku/neraca-saldo',
  '/app/pemberitahuan',
  '/app/pindai',
  '/app/usaha',
  '/app/usaha/baru',
  '/app/pengaturan',
  '/cari/toko',
  '/cari/penitip',
  '/cari/jastip',
];

describe('29.7 navigasi per peran', () => {
  it.each(ROLES)('%s hanya menaut ke halaman yang ada', (role) => {
    const hrefs = NAVIGATION[role].groups.flatMap((group) => group.items.map((item) => item.href));
    for (const href of hrefs) expect(EXISTING_ROUTES, href).toContain(href);
  });

  it.each(ROLES)('%s punya empat butir utama di HP yang juga ada di menu', (role) => {
    const { primary, groups } = NAVIGATION[role];
    const hrefs = groups.flatMap((group) => group.items.map((item) => item.href));
    expect(primary).toHaveLength(4);
    for (const item of primary) expect(hrefs).toContain(item.href);
  });

  it('beranda hanya aktif di /app persis, butir terpanjang yang menang', () => {
    const groups = NAVIGATION.penitip.groups;
    expect(currentPlace(groups, '/app')?.item.label).toBe('Dashboard');
    expect(currentPlace(groups, '/app/mitra/123')?.item.label).toBe('Mitra');
    expect(currentPlace(groups, '/app/buku/laporan')?.item.label).toBe('Laporan keuangan');
    expect(currentPlace(groups, '/app/buku/aset')?.item.label).toBe('Ringkasan buku');
    expect(currentPlace(groups, '/app/buku/aset')?.group).toBe('Buku');
  });
});

describe('29.7 BR-RPT-01 Laporan di menu', () => {
  it.each(['penitip', 'toko', 'jastiper'] as const)('%s membuka Laporan dari grup Buku', (role) => {
    expect(currentPlace(NAVIGATION[role].groups, '/app/laporan')).toEqual({
      group: 'Buku',
      item: expect.objectContaining({ label: 'Laporan' }),
    });
    expect(currentPlace(NAVIGATION[role].groups, '/app/buku/laporan')?.item.label).toBe(
      'Laporan keuangan',
    );
  });

  it('pemesan membuka Pengeluaran dari grup Belanja', () => {
    expect(currentPlace(NAVIGATION.pemesan.groups, '/app/laporan')).toEqual({
      group: 'Belanja',
      item: expect.objectContaining({ label: 'Pengeluaran' }),
    });
  });
});

describe('29.7 daftar catatan titip jual di menu', () => {
  it.each(['penitip', 'toko'] as const)(
    '%s punya Titipan dan Hitung Sisa di Ruang kerja',
    (role) => {
      const groups = NAVIGATION[role].groups;
      const workspace = groups.find((group) => group.label === 'Ruang kerja');
      const labels = workspace?.items.map((item) => item.label);
      expect(labels).toEqual(expect.arrayContaining(['Titipan', 'Hitung Sisa']));
      expect(currentPlace(groups, '/app/titipan/surat-jalan')?.item.label).toBe('Titipan');
      expect(currentPlace(groups, '/app/hitung/baru')?.item.label).toBe('Hitung Sisa');
      expect(currentPlace(groups, '/app/stok/a/b')?.item.label).toBe('Stok');
    },
  );
});

describe('29.7 navigasi peran tanpa titip jual', () => {
  it('jastiper dan pemesan tidak lagi menaut ke halaman yang tidak ada', () => {
    const hrefs = [...NAVIGATION.jastiper.primary, ...NAVIGATION.pemesan.primary].map(
      (i) => i.href,
    );
    expect(hrefs).not.toContain('/app/sesi');
    expect(hrefs).not.toContain('/app/belanja');
    expect(hrefs).not.toContain('/app/pesanan');
  });

  it('29.7 jastiper di HP: Beranda, Sesi, Belanja, Uang', () => {
    expect(NAVIGATION.jastiper.primary.map((item) => item.label)).toEqual([
      'Dashboard',
      'Sesi',
      'Belanja',
      'Uang',
    ]);
    const groups = NAVIGATION.jastiper.groups;
    expect(currentPlace(groups, '/app/jastip/sesi/baru')?.item.label).toBe('Buka sesi');
    expect(currentPlace(groups, '/app/jastip/sesi/abc/belanja')?.item.label).toBe('Sesi');
    expect(currentPlace(groups, '/app/jastip/pesanan/abc')?.item.label).toBe('Pesanan');
  });

  it('29.7 pemesan membuka Pesanan saya di daftar pesanan jastip', () => {
    const groups = NAVIGATION.pemesan.groups;
    expect(currentPlace(groups, '/app/jastip/pesanan/abc')?.item.label).toBe('Pesanan saya');
  });

  it('peran mengikuti tipe usaha, tanpa usaha berarti pemesan', () => {
    expect(roleOf('STORE')).toBe('toko');
    expect(roleOf('CONSIGNOR')).toBe('penitip');
    expect(roleOf('JASTIPER')).toBe('jastiper');
    expect(roleOf(null)).toBe('pemesan');
  });
});
