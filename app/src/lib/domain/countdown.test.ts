import { describe, expect, it } from 'vitest';
import { countdown } from './countdown';

const NOW = Date.parse('2026-12-01T03:00:00Z');

describe('FR-DSH-02 dan FR-DSH-04 hitung mundur Kotak Tugas', () => {
  it('jam untuk tenggat di bawah dua hari', () => {
    const result = countdown('Dianggap sesuai', '2026-12-02T10:30:00Z', NOW);
    expect(result).toEqual({
      text: 'Dianggap sesuai dalam 31 jam',
      isUrgent: false,
      isLive: false,
      isPast: false,
    });
  });

  it('hari untuk tenggat yang jauh', () => {
    expect(countdown('Ajuan kedaluwarsa', '2026-12-15T03:00:00Z', NOW).text).toBe(
      'Ajuan kedaluwarsa dalam 14 hari',
    );
  });

  it('peringatan di bawah satu jam dan diperbarui per detik di bawah sepuluh menit', () => {
    const urgent = countdown('Ditolak otomatis', '2026-12-01T03:45:00Z', NOW);
    expect(urgent.isUrgent).toBe(true);
    expect(urgent.isLive).toBe(false);
    const live = countdown('Ditolak otomatis', '2026-12-01T03:09:30Z', NOW);
    expect(live).toMatchObject({ text: 'Ditolak otomatis dalam 10 menit', isLive: true });
  });

  it('tenggat yang lewat', () => {
    expect(countdown('Dianggap diterima', '2026-12-01T02:00:00Z', NOW)).toMatchObject({
      text: 'Dianggap diterima sudah lewat',
      isPast: true,
    });
  });
});
