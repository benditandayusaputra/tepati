import { describe, expect, it } from 'vitest';
import {
  apiRangeQuery,
  dayQuery,
  rangeChoiceOf,
  rangeHref,
  RANGE_PRESETS,
  type PresetKey,
} from './range';
import { PAGE_TITLES, tabOf, TABS_BY_ROLE } from './tabs';

const url = (query: string) => new URL(`https://tepati.test/app/laporan${query}`);

describe('FR-RPT-11 rentang cepat', () => {
  it('bawaan 30 hari', () => {
    const choice = rangeChoiceOf(url(''));
    expect(choice.key).toBe('30-hari');
    expect(apiRangeQuery(choice)).toBe('preset=LAST_30');
  });

  it('setiap pilihan dipetakan ke preset API', () => {
    for (const [key, preset] of Object.entries(RANGE_PRESETS)) {
      expect(apiRangeQuery({ key: key as PresetKey, from: '', to: '' })).toBe(`preset=${preset}`);
    }
  });

  it('atur sendiri mengirim tanggal, tanpa tanggal kembali ke 30 hari', () => {
    const custom = rangeChoiceOf(url('?rentang=atur&dari=2026-10-01&sampai=2026-10-31'));
    expect(apiRangeQuery(custom)).toBe('from=2026-10-01&to=2026-10-31');
    expect(apiRangeQuery(rangeChoiceOf(url('?rentang=atur')))).toBe('preset=LAST_30');
  });

  it('tautan rentang menjaga tanggal rekap dan tab', () => {
    expect(rangeHref(url('?tanggal=2026-11-17'), '7-hari', 'harian')).toBe(
      '?rentang=7-hari&tab=harian&tanggal=2026-11-17',
    );
  });

  it('rekap harian tanpa tanggal berarti hari ini', () => {
    expect(dayQuery(url(''))).toBe('preset=TODAY');
    expect(dayQuery(url('?tanggal=2026-11-17'))).toBe('from=2026-11-17&to=2026-11-17');
  });
});

describe('BR-RPT-01 tab laporan per peran', () => {
  it('toko punya lima tab dan pemesan hanya pengeluaran', () => {
    expect(TABS_BY_ROLE.toko).toEqual(['penjualan', 'harian', 'setoran', 'sanggahan', 'pembukuan']);
    expect(TABS_BY_ROLE.pemesan).toEqual(['pengeluaran']);
  });

  it('judul halaman pemesan Pengeluaran, peran usaha Laporan', () => {
    expect(PAGE_TITLES.pemesan).toBe('Pengeluaran');
    expect([PAGE_TITLES.toko, PAGE_TITLES.penitip, PAGE_TITLES.jastiper]).toEqual([
      'Laporan',
      'Laporan',
      'Laporan',
    ]);
  });

  it('tab yang tidak boleh kembali ke tab pertama', () => {
    expect(tabOf(url('?tab=harian'), 'penitip')).toBe('penjualan');
    expect(tabOf(url('?tab=harian'), 'toko')).toBe('harian');
  });
});
