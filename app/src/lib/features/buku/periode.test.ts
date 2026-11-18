import { describe, expect, it } from 'vitest';
import { checkChip, checkLabel, periodRows } from './periode';
import type { ClosingCheck } from './types-laporan';

function checkOf(overrides: Partial<ClosingCheck>): ClosingCheck {
  return {
    code: 'MONTH_ENDED',
    is_passed: true,
    is_blocking: true,
    count: 0,
    names: [],
    ...overrides,
  };
}

describe('BR-AKT-37 daftar periksa tutup buku', () => {
  it('label lulus dan gagal memuat nama dan jumlah', () => {
    expect(checkLabel(checkOf({}))).toBe('Bulan sudah berakhir');
    expect(
      checkLabel(
        checkOf({ code: 'NO_NEGATIVE_STOCK', is_passed: false, names: ['Roti Manis', 'Bolu'] }),
      ),
    ).toBe('Stok minus: Roti Manis, Bolu');
    expect(
      checkLabel(
        checkOf({ code: 'NO_OPEN_DISPUTES', is_passed: false, is_blocking: false, count: 2 }),
      ),
    ).toBe('2 sanggahan masih terbuka');
  });

  it('chip beres, belum, atau perhatian', () => {
    expect(checkChip(checkOf({}))).toBe('beres');
    expect(checkChip(checkOf({ is_passed: false }))).toBe('belum');
    expect(checkChip(checkOf({ is_passed: false, is_blocking: false }))).toBe('perhatian');
  });
});

describe('BR-AKT-38 periode tertutup', () => {
  it('BR-AKT-38 status periode yang dibuka kembali', () => {
    const rows = periodRows(
      [
        {
          month: '2026-10',
          closed_at: '2026-11-03T02:00:00Z',
          reopened_at: '2026-11-05T03:00:00Z',
          reopen_reason: 'Salah catat',
          can_reopen: false,
        },
        {
          month: '2026-09',
          closed_at: '2026-10-03T02:00:00Z',
          reopened_at: null,
          reopen_reason: '',
          can_reopen: true,
        },
      ],
      'Asia/Jakarta',
    );
    expect(rows[0]?.cells.status).toBe('Dibuka kembali 5 Nov 2026 10.00 WIB: Salah catat');
    expect(rows[1]?.cells).toMatchObject({ bulan: 'September 2026', status: 'Tertutup' });
  });
});
