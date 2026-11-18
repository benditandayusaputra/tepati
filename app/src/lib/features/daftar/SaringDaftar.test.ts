import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import { DATE_FIELDS, searchField, statusField } from './fields';
import SaringDaftar from './SaringDaftar.svelte';

const FIELDS = [
  searchField('Cari nomor atau mitra'),
  statusField({ CONFIRMED: 'Sesuai' }),
  ...DATE_FIELDS,
];
const EMPTY = { q: '', status: '', dari: '', sampai: '', cursor: '' };

function formOf(values: Record<string, string>): string {
  return render(SaringDaftar, {
    props: { label: 'Titipan', fields: FIELDS, values, clearHref: '/app/titipan' },
  }).body;
}

describe('FR-DRP-10 saringan daftar di formulir GET', () => {
  it('formulir pencarian bernama dan isian cari dibatasi 100 huruf', () => {
    const body = formOf(EMPTY);
    expect(body).toMatch(
      /<form[^>]*method="GET"[^>]*role="search"[^>]*aria-label="Saring Titipan"/,
    );
    expect(body).toMatch(/<input[^>]*type="search"[^>]*maxlength="100"/);
  });

  it('saringan lain tertutup bila belum ada yang aktif, tanpa Hapus saringan', () => {
    const body = formOf(EMPTY);
    expect(body).toMatch(/<details(?![^>]*open)[^>]*>/);
    expect(body).not.toContain('Hapus saringan');
  });

  it('status aktif membuka saringan lain dan menampilkan Hapus saringan', () => {
    const body = formOf({ ...EMPTY, status: 'CONFIRMED' });
    expect(body).toMatch(/<details[^>]*open/);
    expect(body).toContain('Saringan lain (1 aktif)');
    expect(body).toMatch(/<a href="\/app\/titipan"[^>]*>Hapus saringan<\/a>/);
  });

  it('tanggal Sampai tidak boleh sebelum Dari', () => {
    const body = formOf({ ...EMPTY, dari: '2026-11-01', sampai: '2026-11-17' });
    expect(body).toMatch(/<input[^>]*name="sampai"[^>]*min="2026-11-01"/);
    expect(body).toMatch(/<input[^>]*name="dari"[^>]*max="2026-11-17"/);
  });
});
