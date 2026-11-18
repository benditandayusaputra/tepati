import { describe, expect, it } from 'vitest';
import type { Role } from '#lib/features/navigasi/roles.ts';
import { adviceOf } from './saran';
import type { Insight, InsightCode } from './types';

const ZONE = 'Asia/Jakarta';
const BUSINESS_CODES: InsightCode[] = ['INS-01', 'INS-02', 'INS-03', 'INS-06', 'INS-16'];
const JASTIPER_CODES: InsightCode[] = ['INS-11', 'INS-12'];

function insight(code: InsightCode, overrides: Partial<Insight> = {}): Insight {
  return {
    code,
    level: 'MEDIUM',
    subject_id: 'subjek-1',
    partnership_id: 'mitra-1',
    subject_name: 'Roti Manis',
    partner_name: 'Warung Bu Sri',
    number: 'ST-202611-0007',
    units: 4,
    days: 2,
    amount: 150000,
    due_at: '2026-11-18T03:00:00Z',
    ...overrides,
  };
}

const CASES: [InsightCode, Role][] = [
  ...BUSINESS_CODES.flatMap((code): [InsightCode, Role][] => [
    [code, 'penitip'],
    [code, 'toko'],
  ]),
  ...JASTIPER_CODES.map((code): [InsightCode, Role] => [code, 'jastiper']),
];

describe('19.3 saran punya judul, penjelasan, dan satu aksi', () => {
  it.each(CASES)('%s untuk %s lengkap dan menuju halaman aplikasi', (code, role) => {
    const advice = adviceOf(insight(code), role, ZONE);
    expect(advice.title).not.toBe('');
    expect(advice.body).not.toBe('');
    expect(advice.actionLabel).not.toBe('');
    expect(advice.href.startsWith('/app/')).toBe(true);
    expect(advice.levelLabel).toBe('Perlu dilihat');
  });

  it('INS-06 untuk toko mengajak mencatat bayar Setoran', () => {
    const advice = adviceOf(insight('INS-06', { level: 'HIGH' }), 'toko', ZONE);
    expect(advice.actionLabel).toBe('Catat bayar');
    expect(advice.href).toBe('/app/setoran/subjek-1');
    expect(advice.body).toBe(
      'Anda belum melunasi Rp150.000 ke Warung Bu Sri. Lewat 2 hari dari jatuh tempo.',
    );
  });

  it('INS-02 penting menambah kalimat perkiraan tidak habis terjual', () => {
    const advice = adviceOf(insight('INS-02', { level: 'HIGH' }), 'penitip', ZONE);
    expect(advice.body).toBe(
      '4 unit di Warung Bu Sri kedaluwarsa dalam 2 hari. Perkiraan tidak habis terjual sebelum tanggalnya.',
    );
    expect(advice.levelLabel).toBe('Penting');
  });

  it('INS-02 dengan sisa 0 hari menyebut hari ini', () => {
    const advice = adviceOf(insight('INS-02', { days: 0 }), 'toko', ZONE);
    expect(advice.body).toBe('4 unit di Warung Bu Sri kedaluwarsa hari ini.');
  });

  it('INS-03 dengan sisa 0 hari menyebut perkiraan habis hari ini', () => {
    const advice = adviceOf(insight('INS-03', { units: 1, days: 0 }), 'toko', ZONE);
    expect(advice.body).toBe('Sisa 1 unit di Warung Bu Sri, perkiraan habis hari ini.');
  });

  it('INS-12 menyebut nilai dan batas waktu dalam zona jastiper', () => {
    const advice = adviceOf(insight('INS-12', { number: 'JP-202611-0003' }), 'jastiper', ZONE);
    expect(advice.body).toBe(
      'Kembalikan Rp150.000 ke Warung Bu Sri paling lambat 18 Nov 2026 10.00 WIB.',
    );
  });
});
