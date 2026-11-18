import { describe, expect, it } from 'vitest';
import { countLabel, failureAction } from './hasil';

const CONTEXT = {
  isFiltered: false,
  clearHref: '/app/titipan',
  currentHref: '/app/titipan?cursor=rusak',
  paging: { pathname: '/app/titipan', filters: { q: '', cursor: 'rusak' } },
};

describe('29.9 hasil daftar dan pulih dari galat', () => {
  it('jumlah baris menyebut halaman bila daftar berhalaman', () => {
    expect(countLabel(25, 'titipan', true)).toBe('25 titipan di halaman ini');
    expect(countLabel(12, 'mitra', false)).toBe('12 mitra');
  });

  it('galat dengan saringan aktif menawarkan Hapus saringan', () => {
    expect(failureAction({ field: 'q' }, { ...CONTEXT, isFiltered: true })).toEqual({
      label: 'Hapus saringan',
      href: '/app/titipan',
    });
  });

  it('kursor rusak kembali ke halaman pertama', () => {
    expect(failureAction({ field: 'cursor' }, CONTEXT)).toEqual({
      label: 'Halaman pertama',
      href: '/app/titipan',
    });
  });

  it('galat lain menawarkan Coba lagi ke alamat yang sama', () => {
    expect(failureAction({ field: null }, CONTEXT)).toEqual({
      label: 'Coba lagi',
      href: '/app/titipan?cursor=rusak',
    });
  });
});
