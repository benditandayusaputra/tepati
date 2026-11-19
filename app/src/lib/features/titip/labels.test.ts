import { describe, expect, it } from 'vitest';
import { evidencePlaceOf } from './labels';

describe('evidencePlaceOf', () => {
  it.each([
    ['NEAR', 'Di lokasi Toko Sari, kurang dari 150 m'],
    ['MID', 'Sekitar 150 sampai 500 m dari Toko Sari'],
    ['FAR', 'Lebih dari 500 m dari Toko Sari'],
    ['UNKNOWN', 'Lokasi tidak dibagikan'],
    ['', 'Lokasi tidak dibagikan'],
  ])('menyebut tempat foto %s relatif ke toko', (bucket, expected) => {
    expect(evidencePlaceOf(bucket, 'Toko Sari')).toBe(expected);
  });
});
