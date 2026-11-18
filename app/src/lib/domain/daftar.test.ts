import { describe, expect, it } from 'vitest';
import {
  filtersOf,
  isFiltered,
  mapList,
  matchesText,
  pagingHrefs,
  rowsOf,
  toApiQuery,
  withQuery,
} from './daftar';

const FILTERS = ['q', 'status', 'cursor'] as const;

describe('26.8 saringan daftar di URL dan kursor', () => {
  it('filtersOf hanya mengambil nama yang dikenal, dipangkas, kosong bila tidak ada', () => {
    const url = new URL('https://tepati.test/app/titipan?q=%20TM-1%20&lain=x&status=CONFIRMED');
    expect(filtersOf(url, FILTERS)).toEqual({ q: 'TM-1', status: 'CONFIRMED', cursor: '' });
  });

  it('withQuery membuang nilai kosong dan tidak menulis tanda tanya tanpa isi', () => {
    expect(withQuery('/drops', { status: 'CONFIRMED', q: 'TM 1', cursor: '' })).toBe(
      '/drops?status=CONFIRMED&q=TM+1',
    );
    expect(withQuery('/drops', { q: '' })).toBe('/drops');
  });

  it('toApiQuery mengganti dari dan sampai menjadi from dan to', () => {
    expect(toApiQuery({ dari: '2026-11-01', sampai: '2026-11-17', q: 'roti' })).toEqual({
      from: '2026-11-01',
      to: '2026-11-17',
      q: 'roti',
    });
  });

  it('isFiltered mengabaikan kursor', () => {
    expect(isFiltered({ q: '', cursor: 'abc' })).toBe(false);
    expect(isFiltered({ q: '', status: 'PAID' })).toBe(true);
  });
});

describe('26.8 tautan halaman dan hasil daftar', () => {
  it('pagingHrefs menjaga saringan lain di kedua tautan', () => {
    const paging = { pathname: '/app/titipan', filters: { status: 'CONFIRMED', cursor: 'c1' } };
    expect(pagingHrefs(paging, 'c2')).toEqual({
      next: '?status=CONFIRMED&cursor=c2',
      first: '/app/titipan?status=CONFIRMED',
    });
  });

  it('pagingHrefs tanpa kursor dan tanpa halaman berikutnya tidak memberi tautan', () => {
    const paging = { pathname: '/app/titipan', filters: { status: '', cursor: '' } };
    expect(pagingHrefs(paging, null)).toEqual({ next: null, first: null });
  });

  it('mapList mengubah data yang berhasil dan meneruskan kegagalan', () => {
    expect(mapList(rowsOf([1, 2, 3]), (items) => items.length)).toEqual({
      ok: true,
      data: 3,
      nextCursor: null,
    });
    const failure = { ok: false, message: 'Gagal.', field: null } as const;
    expect(mapList(failure, () => 0)).toBe(failure);
  });

  it('matchesText mencari potongan di nilai mana pun tanpa membedakan huruf', () => {
    expect(matchesText(['Warung Bu Sri', 'TM-0001'], 'bu sri')).toBe(true);
    expect(matchesText(['Warung Bu Sri'], 'kios')).toBe(false);
    expect(matchesText(['Warung Bu Sri'], '  ')).toBe(true);
  });
});
