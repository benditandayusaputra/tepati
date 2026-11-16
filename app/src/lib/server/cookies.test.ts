import { describe, expect, it } from 'vitest';
import { parseSetCookie } from './cookies';

describe('NFR-06 cookie sesi dari API diteruskan apa adanya', () => {
  it('membaca nama, nilai, dan umur', () => {
    expect(parseSetCookie('tp_akses=abc.def; max-age=900; path=/; HttpOnly; SameSite=Lax')).toEqual(
      {
        name: 'tp_akses',
        value: 'abc.def',
        maxAge: 900,
        isExpired: false,
      },
    );
  });

  it('menganggap nilai kosong atau umur negatif sebagai hapus', () => {
    expect(parseSetCookie('tp_segar=; max-age=-1; path=/')?.isExpired).toBe(true);
    expect(parseSetCookie('tp_segar=x; expires=Tue, 10 Nov 2009 23:00:00 GMT')?.isExpired).toBe(
      true,
    );
  });

  it('menolak header tanpa nama', () => {
    expect(parseSetCookie('=abc')).toBeNull();
    expect(parseSetCookie('')).toBeNull();
  });
});
