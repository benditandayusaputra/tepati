import { describe, expect, it } from 'vitest';
import { photoStampText } from './photo-stamp';

describe('BR-SIG-07 tanda di sudut foto', () => {
  it('memuat nomor dokumen, tahap, tanggal, jam, dan zona', () => {
    const text = photoStampText({
      documentNumber: 'SJ-202612-00001',
      stage: 'TIBA',
      takenAt: new Date('2026-12-09T02:05:00Z'),
      timezone: 'Asia/Makassar',
    });
    expect(text).toMatch(/^Tepati, SJ-202612-00001, TIBA, 09\/12\/2026 10[.:]05 WITA$/);
  });

  it('mengosongkan tahap untuk foto selain serah terima', () => {
    const text = photoStampText({
      documentNumber: 'BAP-202612-00002',
      takenAt: new Date('2026-12-09T02:05:00Z'),
      timezone: 'Asia/Jayapura',
    });
    expect(text).toMatch(/^Tepati, BAP-202612-00002, 09\/12\/2026 11[.:]05 WIT$/);
  });
});
