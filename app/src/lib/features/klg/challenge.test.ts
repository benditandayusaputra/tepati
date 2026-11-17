import { describe, expect, it } from 'vitest';
import { dropPayload } from '#lib/domain/inperson.ts';
import { challengeText, parseChallenge } from './challenge';

const payload = dropPayload('titipan-0001', 'mitra-1', [{ product_id: 'roti', qty: 20 }]);

describe('FR-KLG-01 dan FR-KLG-03 QR tantangan', () => {
  it('membawa muatan, nama barang, dan pencatat', () => {
    const text = challengeText({ payload, names: ['Roti Manis'], recorder: 'Warung Bu Sri' });
    expect(parseChallenge(text)).toEqual({
      payload,
      names: ['Roti Manis'],
      recorder: 'Warung Bu Sri',
    });
  });

  it('menolak isi QR yang bukan tantangan', () => {
    expect(parseChallenge('https://contoh.id')).toBeNull();
    expect(parseChallenge(JSON.stringify({ t: 'KLG1', p: { v: 2 }, n: [], r: 'x' }))).toBeNull();
  });
});
