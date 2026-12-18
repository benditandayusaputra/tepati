import { describe, expect, it } from 'vitest';
import {
  hasActiveFilter,
  homeHrefOf,
  hrefWith,
  isSameOriginReferrer,
  joinHref,
  nextPageHref,
  noticesOf,
  originLabel,
  originOf,
  pointHref,
  viewOf,
} from './search';

const url = (path: string) => new URL(`https://tepati.test${path}`);

describe('alamat pencarian menyimpan filter (FR-DIR-11)', () => {
  it('mengganti tampilan tanpa membawa kursor halaman', () => {
    expect(hrefWith(url('/cari/toko?q=roti&cursor=20'), { tampilan: 'peta' })).toBe(
      '/cari/toko?q=roti&tampilan=peta',
    );
  });

  it('menghapus filter yang dikosongkan', () => {
    expect(hrefWith(url('/cari/toko?q=roti'), { q: '' })).toBe('/cari/toko');
  });

  it('membaca tampilan peta dan memakai daftar sebagai bawaan', () => {
    expect(viewOf(url('/cari/toko?tampilan=peta'))).toBe('peta');
    expect(viewOf(url('/cari/toko?tampilan=lain'))).toBe('daftar');
  });

  it('nilai bawaan, urutan, tampilan, dan titik asal bukan filter aktif', () => {
    const defaults = 'q=&radius=0&sort=deadline&tampilan=peta&asal=perangkat&lat=-6.9&lng=110.4';
    expect(hasActiveFilter(url('/cari/jastip'))).toBe(false);
    expect(hasActiveFilter(url(`/cari/jastip?${defaults}`))).toBe(false);
    expect(hasActiveFilter(url('/cari/jastip?q=apel'))).toBe(true);
    expect(hasActiveFilter(url('/cari/toko?radius=5'))).toBe(true);
  });
});

describe('titik asal jarak (FR-DIR-03)', () => {
  it('membulatkan titik pilihan ke tiga desimal', () => {
    expect(pointHref(url('/cari/toko'), { latitude: -6.966712, longitude: 110.416789 })).toBe(
      '/cari/toko?asal=perangkat&lat=-6.967&lng=110.417',
    );
  });

  it('membaca titik hanya bila asalnya perangkat', () => {
    expect(originOf(url('/cari/toko?asal=perangkat&lat=-6.9&lng=110.4'))).toEqual({
      latitude: -6.9,
      longitude: 110.4,
    });
    expect(originOf(url('/cari/toko?lat=-6.9&lng=110.4'))).toBeNull();
  });

  it('menjelaskan asal jarak kepada pengguna', () => {
    expect(originLabel(url('/cari/toko'), true)).toContain('lokasi usaha');
    expect(originLabel(url('/cari/toko'), false)).toContain('Pilih titik asal');
  });
});

describe('ajakan kerja sama tamu diarahkan ke halaman masuk', () => {
  it('membawa tujuan asal lewat parameter ke', () => {
    expect(joinHref('/app/ajuan/baru?toko=1', false)).toBe(
      '/masuk?ke=%2Fapp%2Fajuan%2Fbaru%3Ftoko%3D1',
    );
    expect(joinHref('/app/ajuan/baru?toko=1', true)).toBe('/app/ajuan/baru?toko=1');
  });
});

describe('pemberitahuan hasil pencarian', () => {
  it('memberi tahu perluasan jarak (BR-DIR-03)', () => {
    expect(noticesOf({ radius_km: 10, is_radius_wider: true, needs_origin: false }, false)).toEqual(
      ['Hasil di jarak itu kurang dari lima, jadi pencarian diperluas sampai 10 km.'],
    );
  });

  it('mengajak pengguna masuk mengisi lokasi usaha bila belum ada (BR-DIR-04)', () => {
    expect(
      noticesOf({ radius_km: 0, is_radius_wider: false, needs_origin: true }, true)[0],
    ).toContain('Lokasi usaha Anda belum diisi');
    expect(noticesOf({ radius_km: 0, is_radius_wider: false, needs_origin: true }, false)).toEqual(
      [],
    );
  });

  it('membuat tautan halaman berikutnya hanya bila ada kursor (BR-DIR-05)', () => {
    expect(nextPageHref(url('/cari/toko?q=a'), '20')).toBe('/cari/toko?q=a&cursor=20');
    expect(nextPageHref(url('/cari/toko'), '')).toBeNull();
  });
});

describe('tombol kembali di halaman cari', () => {
  it('kembali ke riwayat hanya bila halaman sebelumnya dari Tepati sendiri', () => {
    expect(isSameOriginReferrer('https://tepati.test/app/mitra', 'https://tepati.test')).toBe(true);
    expect(isSameOriginReferrer('https://google.com/search', 'https://tepati.test')).toBe(false);
    expect(isSameOriginReferrer('', 'https://tepati.test')).toBe(false);
    expect(isSameOriginReferrer('bukan url', 'https://tepati.test')).toBe(false);
  });

  it('tanpa riwayat, pengguna yang sudah masuk kembali ke Dashboard', () => {
    expect(homeHrefOf(true)).toBe('/app');
    expect(homeHrefOf(false)).toBe('/');
  });
});
